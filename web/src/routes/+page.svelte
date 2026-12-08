<script lang="ts">
    import { onMount } from "svelte";

    interface EvidenceBin {
        start: string;
        value: number;
        z: number;
    }

    interface SavedAnomaly {
        id: string;
        source_id: string;
        detected_at: string;
        feature: string;
        evidence: {
            threshold_z: number;
            bins: EvidenceBin[];
        };
    }

    const API_PATH = "/api/events";
    const DATE = new Intl.DateTimeFormat("en-GB", { day: "2-digit", month: "short", timeZone: "UTC" });
    const CLOCK = new Intl.DateTimeFormat("en-GB", {
        hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23", timeZone: "UTC",
    });

    let events = $state<SavedAnomaly[] | null>(null);
    let pending = $state(true);
    let failed = $state(false);
    let request: AbortController | undefined;

    const latest = $derived(events?.[0]);
    const sourceCount = $derived(new Set(events?.map((event) => event.source_id)).size);
    const connection = $derived(pending ? "Checking API" : failed ? "API unavailable" : "API connected");

    function isRecord(value: unknown): value is Record<string, unknown> {
        return typeof value === "object" && value !== null;
    }

    function isTimestamp(value: unknown): value is string {
        return typeof value === "string" && Number.isFinite(Date.parse(value));
    }

    function isNumber(value: unknown): value is number {
        return typeof value === "number" && Number.isFinite(value);
    }

    function isEvidenceBin(value: unknown): value is EvidenceBin {
        return isRecord(value) && isTimestamp(value.start) && isNumber(value.value) && isNumber(value.z);
    }

    function isSavedAnomaly(value: unknown): value is SavedAnomaly {
        if (!isRecord(value) || !isRecord(value.evidence)) {
            return false;
        }

        const { evidence } = value;
        return typeof value.id === "string" && typeof value.source_id === "string"
            && typeof value.feature === "string" && isTimestamp(value.detected_at)
            && isNumber(evidence.threshold_z) && Array.isArray(evidence.bins)
            && evidence.bins.length > 0 && evidence.bins.every(isEvidenceBin);
    }

    async function loadEvents() {
        request?.abort();
        const controller = new AbortController();
        request = controller;
        pending = true;
        failed = false;

        try {
            const response = await fetch(API_PATH, {
                headers: { Accept: "application/json" },
                signal: AbortSignal.any([controller.signal, AbortSignal.timeout(5000)]),
            });
            if (!response.ok) {
                throw new Error("Event request failed");
            }

            const payload: unknown = await response.json();
            if (!Array.isArray(payload) || !payload.every(isSavedAnomaly)) {
                throw new Error("Unexpected event response");
            }
            if (!controller.signal.aborted) {
                events = payload;
            }
        } catch {
            if (!controller.signal.aborted) {
                failed = true;
            }
        } finally {
            if (!controller.signal.aborted) {
                pending = false;
            }
        }
    }

    function formatDate(timestamp: string) {
        return DATE.format(new Date(timestamp));
    }

    function formatTime(timestamp: string) {
        return CLOCK.format(new Date(timestamp));
    }

    function formatFeature(feature: string) {
        return feature === "request_rate" ? "Request rate" : feature.replaceAll("_", " ");
    }

    function formatZ(z: number) {
        return `${z > 0 ? "+" : ""}${z.toFixed(2)}`;
    }

    onMount(() => {
        void loadEvents();
        return () => request?.abort();
    });
</script>

<svelte:head>
    <title>Anomaly log · Shoal</title>
    <meta name="description" content="Inspect anomaly decisions and their evidence in Shoal." />
</svelte:head>

<header class="topbar">
    <div class="frame topbar-inner">
        <div class="brand">
            <span class="brand-mark" aria-hidden="true">
                <svg viewBox="0 0 32 32" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round">
                    <path d="M4 18h5l3-8 5 13 4-10 2 5h5" />
                    <path d="M4 24h5m14 0h5" opacity=".4" />
                </svg>
            </span>
            <span>Shoal</span>
            <span class="brand-caption">Anomaly detection</span>
        </div>
        <span class="connection" class:ready={!pending && !failed} class:failed role="status">
            <span class="status-dot" aria-hidden="true"></span>{connection}
        </span>
    </div>
</header>

<main class="frame">
    <div class="page-heading">
        <div>
            <h1>Anomaly log</h1>
            <p>Inspect saved decisions and the traffic that triggered them.</p>
        </div>
        <button class="refresh" type="button" onclick={loadEvents} disabled={pending}>
            <svg aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
                <path d="M20 10a8 8 0 0 0-14-4L4 8m0-5v5h5m-5 6a8 8 0 0 0 14 4l2-2m0 5v-5h-5" />
            </svg>
            {pending ? "Loading…" : "Refresh"}
        </button>
    </div>

    <dl class="overview">
        <div>
            <dt>Events shown</dt>
            <dd>{events === null ? "—" : events.length}</dd>
        </div>
        <div>
            <dt>Sources represented</dt>
            <dd>{events === null ? "—" : sourceCount}</dd>
        </div>
        <div>
            <dt>Latest anomaly</dt>
            <dd>
                {#if latest}
                    <time datetime={latest.detected_at}>{formatDate(latest.detected_at)} <span>{formatTime(latest.detected_at)}</span></time>
                {:else}
                    —
                {/if}
            </dd>
        </div>
    </dl>

    <section class="event-log" aria-labelledby="recent-heading" aria-busy={pending}>
        <div class="section-heading">
            <h2 id="recent-heading">Recent anomalies</h2>
            <span>Latest 20 · UTC</span>
        </div>

        {#if failed}
            <div class="notice" role="alert">
                <strong>Couldn’t load anomalies</strong>
                <p>{events === null ? "Start Shoal with --serve and a replay database, then refresh." : "Refresh failed. The last loaded results are shown below."}</p>
            </div>
        {/if}

        {#if events === null && pending}
            <div class="loading" aria-hidden="true"><span></span><span></span></div>
        {:else if events?.length === 0}
            <div class="empty">
                <strong>No anomalies saved yet</strong>
                <p>Replay a log with <code>--db</code> to save anomaly records, then refresh this view.</p>
            </div>
        {:else if events}
            <div class="event-columns" aria-hidden="true">
                <span>Detected at</span><span>Source</span><span>Feature</span><span>Peak score</span><span></span>
            </div>
            {#each events as event, index (event.id)}
                {@const peak = Math.max(...event.evidence.bins.map((bin) => Math.abs(bin.z)))}
                <details open={index === 0}>
                    <summary class="event-row">
                        <time datetime={event.detected_at} class="event-time">
                            {formatTime(event.detected_at)} <span>{formatDate(event.detected_at)}</span>
                        </time>
                        <span class="source"><span class="mobile-label">Source</span>{event.source_id}</span>
                        <span class="feature"><span class="mobile-label">Feature</span>{formatFeature(event.feature)}</span>
                        <span class="score"><span class="mobile-label">Peak score</span>{peak.toFixed(2)} <span class="unit">σ</span></span>
                        <svg class="chevron" aria-hidden="true" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round">
                            <path d="m6 9 6 6 6-6" />
                        </svg>
                    </summary>

                    <!-- Keep the measured value and threshold in view together. -->
                    <div class="evidence">
                        <div class="evidence-heading">
                            <h3>Qualifying bins</h3>
                            <p>Threshold <strong>±{event.evidence.threshold_z.toFixed(1)} σ</strong></p>
                        </div>
                        <table>
                            <thead>
                                <tr>
                                    <th scope="col">Bin start</th>
                                    <th scope="col">{event.feature === "request_rate" ? "Requests / s" : "Value"}</th>
                                    <th scope="col">Z-score</th>
                                </tr>
                            </thead>
                            <tbody>
                                {#each event.evidence.bins as bin}
                                    <tr>
                                        <td><time datetime={bin.start}>{formatTime(bin.start)}</time></td>
                                        <td>{bin.value.toFixed(2)}</td>
                                        <td>{formatZ(bin.z)} <span class="unit">σ</span></td>
                                    </tr>
                                {/each}
                            </tbody>
                        </table>
                    </div>
                </details>
            {/each}
        {/if}
    </section>

    <footer><span>Read-only view of saved anomalies</span><code>GET /api/events</code></footer>
</main>

<style>
    :global(:root) {
        color-scheme: dark;
        --bg: #0b0f14;
        --surface: #111821;
        --surface-active: #17212c;
        --border: #293747;
        --text: #e6edf3;
        --muted: #a6b3c2;
        --accent: #58a6ff;
        --warning: #f0c579;
        --ok: #65c984;
        --error: #ff9b95;
        --mono: "IBM Plex Mono", "SFMono-Regular", Consolas, monospace;
    }

    :global(body) {
        margin: 0;
        background: var(--bg);
        color: var(--text);
        font-family: "IBM Plex Sans", "Segoe UI", "Noto Sans", sans-serif;
        line-height: 1.5;
    }

    :global(::selection) { background: #254b72; color: #fff; }
    :global(button) { font: inherit; }
    :global(:focus-visible) { outline: 2px solid var(--accent); outline-offset: 3px; }

    .frame { width: min(1080px, calc(100% - 64px)); margin-inline: auto; }
    .topbar { border-bottom: 1px solid var(--border); }
    .topbar-inner, .brand, .connection, .page-heading, .refresh, .section-heading, .evidence-heading, footer {
        display: flex;
        align-items: center;
    }
    .topbar-inner, .page-heading, .section-heading, .evidence-heading, footer { justify-content: space-between; }
    .topbar-inner { min-height: 66px; gap: 16px; }
    .brand { gap: 10px; font-size: 1.125rem; font-weight: 690; white-space: nowrap; }
    .brand-mark { display: grid; width: 32px; height: 32px; place-items: center; color: var(--accent); }
    .brand-mark svg { width: 32px; height: 32px; }
    .brand-caption { margin-inline-start: 4px; padding-inline-start: 14px; border-inline-start: 1px solid var(--border); }
    .brand-caption, .connection { color: var(--muted); font-size: 0.8125rem; font-weight: 500; }
    .connection { gap: 8px; }
    .status-dot { width: 7px; height: 7px; flex: none; border-radius: 50%; background: currentColor; }
    .connection.ready .status-dot { color: var(--ok); }
    .connection.failed { color: var(--error); }

    main { padding-block: 55px 40px; }
    .page-heading { align-items: flex-end; gap: 20px; margin-bottom: 29px; }
    h1, h2, h3, p { margin: 0; }
    h1 { font-size: 2.75rem; font-weight: 680; letter-spacing: -0.035em; line-height: 1.12; }
    .page-heading p { margin-top: 10px; color: var(--muted); }
    .refresh {
        gap: 8px;
        min-height: 42px;
        padding: 7px 13px;
        border: 1px solid var(--border);
        border-radius: 6px;
        background: var(--surface);
        color: var(--text);
        cursor: pointer;
    }
    .refresh svg, .chevron { width: 17px; height: 17px; flex: none; }
    .refresh:hover:not(:disabled), .refresh:active:not(:disabled) { background: var(--surface-active); border-color: var(--accent); }
    .refresh:disabled { color: var(--muted); cursor: wait; }

    .overview {
        display: grid;
        grid-template-columns: 1fr 1fr 1.5fr;
        margin: 0 0 38px;
        background: var(--surface);
        border-block: 1px solid var(--border);
    }
    .overview > div { min-width: 0; padding: 14px 19px; }
    .overview > div + div { border-inline-start: 1px solid var(--border); }
    dt { color: var(--muted); font-size: 0.8125rem; }
    dd { margin: 3px 0 0; font: 500 1rem/1.45 var(--mono); font-variant-numeric: tabular-nums; }
    dd span { color: var(--muted); white-space: nowrap; }

    .section-heading { gap: 10px; padding: 0 0 12px; }
    h2 { font-size: 1.25rem; font-weight: 650; letter-spacing: -0.02em; }
    .section-heading > span { color: var(--muted); font-size: 0.8125rem; white-space: nowrap; }
    .event-columns, .event-row {
        display: grid;
        grid-template-columns: minmax(145px, 1.2fr) minmax(90px, 1fr) minmax(110px, 1.15fr) 94px 18px;
        align-items: center;
        column-gap: 16px;
        padding-inline: 17px;
    }
    .event-columns { padding-block: 9px; border-block: 1px solid var(--border); color: var(--muted); font-size: 0.8125rem; }
    details { border-bottom: 1px solid var(--border); }
    summary { list-style: none; }
    summary::-webkit-details-marker { display: none; }
    summary:focus-visible { outline-offset: -2px; }
    .event-row { min-height: 61px; padding-block: 10px; cursor: pointer; }
    .event-row:hover, .event-row:active { background: var(--surface-active); }
    details[open] > .event-row { background: var(--surface); }
    details[open] > .event-row:hover { background: var(--surface-active); }
    .event-time, .source, .score, td { font: 500 0.875rem/1.5 var(--mono); font-variant-numeric: tabular-nums; }
    .event-time span { margin-inline-start: 4px; color: var(--muted); white-space: nowrap; }
    .source, .feature { overflow-wrap: anywhere; }
    .feature { font-size: 0.875rem; }
    .score { color: var(--warning); }
    .unit, .chevron { color: var(--muted); }
    .chevron { transition: transform 150ms ease-out; }
    details[open] .chevron { transform: rotate(180deg); }
    .mobile-label { display: none; }

    .evidence { padding: 17px 18px 20px; border-top: 1px solid var(--border); }
    .evidence-heading { gap: 10px; margin-bottom: 9px; }
    h3 { font-size: 0.9375rem; font-weight: 650; }
    .evidence-heading p { color: var(--muted); font-size: 0.8125rem; }
    .evidence-heading strong { color: var(--warning); font: 500 0.8125rem var(--mono); white-space: nowrap; }
    table { width: 100%; border-collapse: collapse; }
    th, td { padding: 7px 9px; text-align: left; border-top: 1px solid var(--border); }
    th { color: var(--muted); font-size: 0.8125rem; font-weight: 500; }
    td:last-child { color: var(--warning); }

    .notice, .empty { padding: 20px 17px; border-block: 1px solid var(--border); }
    .notice strong { color: var(--error); }
    .notice p, .empty p { margin-top: 4px; color: var(--muted); font-size: 0.875rem; }
    code { font-family: var(--mono); }
    .loading { display: grid; gap: 14px; padding: 21px 17px; border-block: 1px solid var(--border); }
    .loading span { display: block; width: 61%; height: 15px; border-radius: 3px; background: var(--surface-active); }
    .loading span + span { width: 47%; }
    footer { gap: 12px; margin-top: 23px; color: var(--muted); font-size: 0.75rem; }

    @media (max-width: 760px) {
        .frame { width: calc(100% - 32px); }
        main { padding-top: 36px; }
        h1 { font-size: 2.25rem; }
        .brand-caption, .event-columns { display: none; }
        .event-row { position: relative; grid-template-columns: 1fr 1fr; gap: 10px 13px; padding: 13px 35px 13px 13px; }
        .event-time { grid-column: 1 / -1; }
        .mobile-label { display: block; font: 500 0.75rem/1.4 "Segoe UI", sans-serif; color: var(--muted); }
        .chevron { position: absolute; right: 10px; top: 14px; }
        .section-heading { border-bottom: 1px solid var(--border); }
        .evidence { padding-inline: 12px; }
    }

    @media (max-width: 460px) {
        .page-heading { align-items: flex-start; flex-direction: column; gap: 13px; }
        .overview { margin-bottom: 29px; grid-template-columns: 1fr 1fr; }
        .overview > div { padding-inline: 12px; }
        .overview > div:last-child { grid-column: 1 / -1; border-inline-start: 0; border-top: 1px solid var(--border); }
        footer { align-items: flex-start; flex-direction: column; gap: 3px; }
    }

    @media (prefers-reduced-motion: reduce) {
        .chevron { transition: none; }
    }
</style>
