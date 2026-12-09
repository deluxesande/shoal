// SPDX-License-Identifier: Apache-2.0

package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/deluxesande/shoal/internal/config"
)

const validConfig = `sources:
  - id: edge
    type: caddy_file
    path: /var/log/caddy/access.log
    profile: http
`

func TestLoadCaddySource(t *testing.T) {
	got, err := config.LoadCaddySource(writeConfig(t, validConfig))
	if err != nil {
		t.Fatal(err)
	}

	want := config.CaddySource{
		ID:      "edge",
		Type:    "caddy_file",
		Path:    "/var/log/caddy/access.log",
		Profile: "http",
	}
	if got != want {
		t.Errorf("source = %+v, want %+v", got, want)
	}
}

func TestLoadCaddySourceRejectsInvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr string
	}{
		{
			name:    "no sources",
			input:   "sources: []\n",
			wantErr: "exactly one source",
		},
		{
			name:    "missing path",
			input:   strings.Replace(validConfig, "    path: /var/log/caddy/access.log\n", "", 1),
			wantErr: "source path is required",
		},
		{
			name:    "unknown field",
			input:   strings.Replace(validConfig, "path:", "paths:", 1),
			wantErr: "field paths not found",
		},
		{
			name:    "unsupported source type",
			input:   strings.Replace(validConfig, "caddy_file", "generic_json", 1),
			wantErr: "source type must be caddy_file",
		},
		{
			name:    "unsupported profile",
			input:   strings.Replace(validConfig, "profile: http", "profile: flow", 1),
			wantErr: "source profile must be http",
		},
		{
			name:    "second YAML document",
			input:   validConfig + "---\n" + validConfig,
			wantErr: "only one YAML document",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := config.LoadCaddySource(writeConfig(t, tt.input))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}

func writeConfig(t *testing.T, contents string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "source.yaml")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
