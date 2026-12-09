package config

import (
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type CaddySource struct {
	ID      string `yaml:"id"`
	Type    string `yaml:"type"`
	Path    string `yaml:"path"`
	Profile string `yaml:"profile"`
}

type configFile struct {
	Sources []CaddySource `yaml:"sources"`
}

func LoadCaddySource(path string) (CaddySource, error) {
	file, err := os.Open(path)
	if err != nil {
		return CaddySource{}, fmt.Errorf("open config: %w", err)
	}
	defer file.Close()

	decoder := yaml.NewDecoder(file)
	decoder.KnownFields(true)

	var cfg configFile
	if err := decoder.Decode(&cfg); err != nil {
		return CaddySource{}, fmt.Errorf("decode config: %w", err)
	}

	var extra any
	if err := decoder.Decode(&extra); err == nil {
		return CaddySource{}, fmt.Errorf("config must contain only one YAML document")
	} else if err != io.EOF {
		return CaddySource{}, fmt.Errorf("decode trailing config: %w", err)
	}

	if len(cfg.Sources) != 1 {
		return CaddySource{}, fmt.Errorf("config file must contain exactly one source")
	}

	source := cfg.Sources[0]
	if strings.TrimSpace(source.ID) == "" {
		return CaddySource{}, fmt.Errorf("source id is required")
	}
	if strings.TrimSpace(source.Path) == "" {
		return CaddySource{}, fmt.Errorf("source path is required")
	}
	if source.Type != "caddy_file" {
		return CaddySource{}, fmt.Errorf("source type must be caddy_file")
	}
	if source.Profile != "http" {
		return CaddySource{}, fmt.Errorf("source profile must be http")
	}

	return source, nil
}
