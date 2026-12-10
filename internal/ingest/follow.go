package ingest

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"
)

const (
	followPollInterval = 200 * time.Millisecond
	maxFollowLineBytes = 1024 * 1024
)

// FollowFile starts at the end of path and passes each new, complete line to
// consume without its line ending. At EOF it waits for more data, keeping any
// partial line. It stops on cancellation or error and does not handle log
// rotation or truncation.
func FollowFile(ctx context.Context, path string, consume func([]byte) error) error {
	return followFile(ctx, path, waitForAppend, consume)
}

func followFile(ctx context.Context, path string, wait func(context.Context) error, consume func([]byte) error) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer file.Close()

	if _, err := file.Seek(0, io.SeekEnd); err != nil {
		return fmt.Errorf("seek to end of log file: %w", err)
	}

	reader := bufio.NewReader(file)
	var line []byte
	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		part, err := reader.ReadSlice('\n')
		if len(line)+len(part) > maxFollowLineBytes {
			return fmt.Errorf("line exceeds maximum length of %d bytes", maxFollowLineBytes)
		}
		line = append(line, part...)

		switch err {
		case nil:
			record := bytes.TrimSuffix(line, []byte("\n"))
			record = bytes.TrimSuffix(record, []byte("\r"))
			if err := consume(record); err != nil {
				return fmt.Errorf("consume log line: %w", err)
			}
			line = nil
		case bufio.ErrBufferFull:
			// The line was longer that the read buffer. keep reading
			continue
		case io.EOF:
			// Keep any partial line and wait for more bytes
			if err := wait(ctx); err != nil {
				return err
			}
		default:
			return fmt.Errorf("read log line: %w", err)
		}
	}
}

func waitForAppend(ctx context.Context) error {
	timer := time.NewTimer(followPollInterval)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
