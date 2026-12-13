# SPDX-License-Identifier: Apache-2.0

import argparse
from contextlib import contextmanager
from datetime import datetime, timezone
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
from queue import Queue
import signal
import subprocess
import tempfile
from threading import Thread
import time


def caddy_line(timestamp):
    return json.dumps({
        "ts": timestamp,
        "request": {"client_ip": "192.0.2.10", "method": "GET", "uri": "/"},
        "size": 100,
        "status": 200,
    }) + "\n"


def utc_second(timestamp):
    return datetime.fromtimestamp(timestamp, timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")


def follower_at_end(pid, log, expected_offset):
    # Check the read cursor so we don't append before the follower seeks to EOF.
    proc_dir = Path(f"/proc/{pid}")
    for fd in (proc_dir / "fd").glob("*"):
        try:
            if Path(os.readlink(fd)) != log:
                continue
            info = (proc_dir / "fdinfo" / fd.name).read_text()
        except FileNotFoundError:
            continue

        for line in info.splitlines():
            if line.startswith("pos:"):
                return int(line.split()[1]) == expected_offset

    return False


def wait_for(check, process, stderr, message):
    deadline = time.monotonic() + 10
    while not check():
        if process.poll() is not None or time.monotonic() >= deadline:
            raise RuntimeError(f"{message}\n{stderr.read_text()}")
        time.sleep(0.02)


@contextmanager
def webhook_receiver(status):
    deliveries = Queue()

    class Receiver(BaseHTTPRequestHandler):
        def do_POST(self):
            size = int(self.headers["Content-Length"])
            body = self.rfile.read(size)
            self.send_response(status)
            self.end_headers()
            deliveries.put((self.path, self.headers.get("Content-Type"), body))

        def log_message(self, format, *args):
            pass

    with ThreadingHTTPServer(("127.0.0.1", 0), Receiver) as server:
        worker = Thread(target=server.serve_forever, daemon=True)
        worker.start()
        try:
            yield f"http://127.0.0.1:{server.server_port}/alerts", deliveries
        finally:
            server.shutdown()
            worker.join()


def append_counts(log, start, counts):
    with log.open("a") as writer:
        for second, count in enumerate(counts):
            writer.write(caddy_line(start + second) * count)


def saved_webhook_status(binary, db, expected_status):
    result = subprocess.run(
        [binary, "--db", db, "--list-anomalies"], capture_output=True, text=True, timeout=5
    )
    if result.returncode != 0:
        return False
    saved = [json.loads(line) for line in result.stdout.splitlines()]
    return len(saved) == 1 and saved[0].get("webhook_status") == expected_status


def test_live_follow(webhook=None, expected_status=None, *, shutdown_signal=signal.SIGINT):
    if not Path("/proc/self/fdinfo").is_dir():
        raise RuntimeError("This test requires Linux /proc to check follower readiness")

    with tempfile.TemporaryDirectory(prefix="shoal-live-") as work:
        root = Path(work).resolve()
        binary = root / "anomalyd"
        log = root / "access.log"
        config = root / "source.yaml"
        db = root / "live.db"
        stdout = root / "stdout"
        stderr = root / "stderr"

        subprocess.run(["go", "build", "-o", binary, "./cmd/anomalyd"], check=True)

        old_timestamp = int(time.time()) - 60
        log.write_text(caddy_line(old_timestamp))
        initial_size = log.stat().st_size
        yaml = (
            f"sources:\n  - id: edge-test\n    type: caddy_file\n"
            f"    path: {log}\n    profile: http\n"
        )
        if webhook is not None:
            endpoint, deliveries = webhook
            yaml += f"    webhook_url: {json.dumps(endpoint)}\n"
        config.write_text(yaml)

        with stdout.open("w") as out, stderr.open("w") as err:
            process = subprocess.Popen(
                [binary, "--follow-config", config, "--warmup=0s", "--db", db],
                stdout=out,
                stderr=err,
            )
            try:
                wait_for(
                    lambda: follower_at_end(process.pid, log, initial_size),
                    process, stderr, "Follower did not reach the end of the log",
                )

                # Two normal seconds, two burst seconds, then close the burst.
                start = int(time.time())
                append_counts(log, start, [1, 1, 20, 20, 1])

                wait_for(
                    lambda: any(line.startswith("{") for line in stdout.read_text().splitlines()),
                    process, stderr, "Follower did not emit a live anomaly",
                )

                if webhook is not None:
                    wait_for(
                        lambda: not deliveries.empty(), process, stderr,
                        "Receiver did not get a webhook POST",
                    )
                    # Wait for the worker to save the result before stopping it.
                    wait_for(
                        lambda: saved_webhook_status(binary, db, expected_status),
                        process, stderr, f"Expected saved webhook status {expected_status!r}",
                    )
                    # Prove the follower can still process new traffic after the response.
                    later = max(start + 5, int(time.time()))
                    append_counts(log, later, [1, 1])
                    wait_for(
                        lambda: f"{utc_second(later)}: 1 requests," in stdout.read_text(),
                        process, stderr, "Follower stopped processing after webhook delivery",
                    )

                process.send_signal(shutdown_signal)
                if process.wait(timeout=5) != 0:
                    raise RuntimeError(f"Follower did not exit cleanly on {shutdown_signal.name}\n{stderr.read_text()}")
            finally:
                if process.poll() is None:
                    process.kill()
                    process.wait()

        assert utc_second(old_timestamp) not in stdout.read_text(), "Old log line was replayed"

        result = subprocess.check_output(
            [binary, "--db", db, "--list-anomalies"], text=True
        )
        saved = [json.loads(line) for line in result.splitlines()]
        assert len(saved) == 1, f"Expected one saved anomaly; got {saved}"
        assert saved[0]["source_id"] == "edge-test", saved[0]
        assert saved[0].get("webhook_status") == expected_status, saved[0]

        evidence = saved[0]["evidence"]
        assert evidence["first_bin"] == utc_second(start + 2), evidence
        assert evidence["last_bin"] == utc_second(start + 3), evidence
        if webhook is not None:
            path, content_type, body = deliveries.get_nowait()
            assert path == "/alerts", path
            assert content_type == "application/json", content_type
            assert json.loads(body) == {"source_id": "edge-test", "anomaly": evidence}, body
            assert deliveries.empty(), "The receiver got more than one POST"


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--webhook", action="store_true", help="Also test live webhook delivery")
    args = parser.parse_args()

    test_live_follow(shutdown_signal=signal.SIGTERM)
    print("PASS: skipped the old line, saved one live anomaly under edge-test, and exited cleanly on SIGTERM", flush=True)

    if args.webhook:
        for status, expected in ((204, "delivered"), (500, "failed")):
            with webhook_receiver(status) as receiver:
                test_live_follow(receiver, expected)
            print(f"PASS: HTTP {status}: status={expected}, one matching POST, follower kept running")
