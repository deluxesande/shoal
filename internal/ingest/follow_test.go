// SPDX-License-Identifier: Apache-2.0

package ingest

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFollowFileWaitsForCompleteNewLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	if err := os.WriteFile(path, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	writer, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	waits := 0
	wait := func(_ context.Context) error {
		waits++

		switch waits {
		case 1:
			_, err := writer.WriteString("hel")
			return err
		case 2:
			_, err := writer.WriteString("lo\n")
			return err
		default:
			t.Fatalf("follower waited %d times without delivering the line", waits)
			return nil
		}
	}

	var got []string
	err = followFile(ctx, path, wait, func(line []byte) error {
		got = append(got, string(line))
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("followFile error = %v, want context.Canceled", err)
	}

	if len(got) != 1 || got[0] != "hello" {
		t.Fatalf("received lines = %q, want [\"hello\"]", got)
	}
}

func TestFollowFileReadsReplacementFromBeginning(t *testing.T) {
	path := filepath.Join(t.TempDir(), "access.log")
	if err := os.WriteFile(path, []byte("old\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	writer, err := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer writer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	waits := 0
	wait := func(ctx context.Context) error {
		waits++
		switch waits {
		case 1:
			if _, err := writer.WriteString("unfinished"); err != nil {
				return err
			}
			return os.Rename(path, path+".1")
		case 2:
			return os.WriteFile(path, []byte("new entry\n"), 0o600)
		case 3:
			cancel()
			return ctx.Err()
		default:
			t.Fatalf("unexpected wait %d", waits)
			return nil
		}
	}

	var got []string
	err = followFile(ctx, path, wait, func(line []byte) error {
		got = append(got, string(line))
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("followFile error = %v, want context.Canceled", err)
	}

	if len(got) != 1 || got[0] != "new entry" {
		t.Fatalf("received lines = %q, want [\"new entry\"]", got)
	}
}
