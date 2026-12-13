package ingest

import (
	"bufio"
	"bytes"
	"context"
	"errors"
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
// consume without its line ending. After rename-and-create rotation it reads
// the replacement from the beginning. It stops on cancellation or error and
// does not handle in-place truncation.
func FollowFile(ctx context.Context, path string, consume func([]byte) error) error {
	return followFile(ctx, path, waitForAppend, consume)
}

func followFile(ctx context.Context, path string, wait func(context.Context) error, consume func([]byte) error) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open log file: %w", err)
	}
	defer func() {
		file.Close()
	}()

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
			// The line exceeded the read buffer, so continue reading.
			continue
		case io.EOF:
			replacement, err := openReplacement(path, file)
			if err != nil {
				return err
			}
			if replacement != nil {
				file.Close()
				file = replacement
				reader.Reset(file)
				line = nil // Don't join an old fragment to the new file
				continue
			}

			// Keep any partial line and wait for more bytes.
			if err := wait(ctx); err != nil {
				return err
			}
		default:
			return fmt.Errorf("read log line: %w", err)
		}
	}
}

func openReplacement(path string, current *os.File) (*os.File, error) {
	pathInfo, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil // The replacement may not have been created yet
	}
	if err != nil {
		return nil, fmt.Errorf("stat log path: %w", err)
	}

	currentInfo, err := current.Stat()
	if err != nil {
		return nil, fmt.Errorf("stat open log file: %w", err)
	}
	if os.SameFile(currentInfo, pathInfo) {
		return nil, nil // The file has not been replaced
	}

	replacement, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil // The replacement may have been removed before we could open it
	}
	if err != nil {
		return nil, fmt.Errorf("open replacement log file: %w", err)
	}

	replacementInfo, err := replacement.Stat()
	if err != nil {
		replacement.Close()
		return nil, fmt.Errorf("stat replacement log file: %w", err)
	}
	if os.SameFile(currentInfo, replacementInfo) {
		replacement.Close()
		return nil, nil // The file has not been replaced
	}

	return replacement, nil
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
