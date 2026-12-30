package config

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

func LoadFleet(path string) (*Fleet, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read fleet config %q: %w", path, err)
	}

	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)

	var fleet Fleet
	if err := decoder.Decode(&fleet); err != nil {
		if err == io.EOF {
			return nil, fmt.Errorf("parse fleet config %q: missing YAML document: %w", path, err)
		}
		return nil, fmt.Errorf("parse fleet config %q: %w", path, err)
	}

	var extra yaml.Node
	switch err := decoder.Decode(&extra); err {
	case io.EOF:
		fleet.applyDefaults()
		return &fleet, nil
	case nil:
		return nil, fmt.Errorf("parse fleet config %q: multiple YAML documents are not allowed", path)
	default:
		return nil, fmt.Errorf("parse fleet config %q: %w", path, err)
	}
}
