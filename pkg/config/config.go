package config

import (
	"errors"
	"fmt"
	"os"

	"github.com/goccy/go-yaml"
	"github.com/santhosh-tekuri/jsonschema/v5"

	"monitor/pkg/models"
)

func Load(path string, schemaPath string) (*models.Config, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	// Unmarshal YAML to generic interface for schema validation.
	var anyDoc any
	if err := yaml.Unmarshal(raw, &anyDoc); err != nil {
		return nil, fmt.Errorf("yaml parse: %w", err)
	}

	// Validate via JSON Schema.
	sch, err := compileSchema(schemaPath)
	if err != nil {
		return nil, err
	}
	if err := sch.Validate(anyDoc); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	// Safe to decode into typed struct.
	var cfg models.Config
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("yaml decode typed: %w", err)
	}
	return &cfg, nil
}

func compileSchema(schemaPath string) (*jsonschema.Schema, error) {
	f, err := os.Open(schemaPath)
	if err != nil {
		return nil, fmt.Errorf("open schema: %w", err)
	}
	defer f.Close()

	c := jsonschema.NewCompiler()
	if err := c.AddResource("schema.json", f); err != nil {
		return nil, fmt.Errorf("add schema: %w", err)
	}
	sch, err := c.Compile("schema.json")
	if err != nil {
		return nil, fmt.Errorf("compile schema: %w", err)
	}
	return sch, nil
}

var ErrInvalid = errors.New("invalid configuration")
