package changedetector

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/bmatcuk/doublestar/v4"
	"gopkg.in/yaml.v3"
)

// LoadConfig reads, parses, and validates a YAML component dependency file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading config file: %w", err)
	}
	return ParseConfig(data)
}

// ParseConfig parses and validates YAML configuration bytes.
func ParseConfig(data []byte) (*Config, error) {
	componentOrder, err := extractComponentOrder(data)
	if err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	var config Config
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&config); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("error parsing YAML config: %w", err)
	}

	config.ComponentOrder = componentOrder
	normalizeConfigSlices(&config)

	if err := validateConfig(&config); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

func extractComponentOrder(data []byte) ([]string, error) {
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("error parsing YAML config: %w", err)
	}
	if len(root.Content) == 0 {
		return nil, nil
	}

	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return nil, errors.New("top-level YAML document must be a mapping")
	}

	for idx := 0; idx+1 < len(doc.Content); idx += 2 {
		keyNode := doc.Content[idx]
		valNode := doc.Content[idx+1]
		if keyNode.Value != "components" || valNode.Kind != yaml.MappingNode {
			continue
		}

		seen := make(map[string]bool, len(valNode.Content)/2)
		order := make([]string, 0, len(valNode.Content)/2)
		for cIdx := 0; cIdx+1 < len(valNode.Content); cIdx += 2 {
			name := valNode.Content[cIdx].Value
			if seen[name] {
				return nil, fmt.Errorf("duplicate component %q", name)
			}
			seen[name] = true
			order = append(order, name)
		}
		return order, nil
	}

	return nil, nil
}

func normalizeConfigSlices(config *Config) {
	if config.GlobalExcludes == nil {
		config.GlobalExcludes = []string{}
	}
	if config.GlobalTestExcludes == nil {
		config.GlobalTestExcludes = []string{}
	}
	for name, comp := range config.Components {
		if comp.Paths == nil {
			comp.Paths = []string{}
		}
		if comp.Excludes == nil {
			comp.Excludes = []string{}
		}
		if comp.Dependencies == nil {
			comp.Dependencies = []string{}
		}
		if comp.TestPaths == nil {
			comp.TestPaths = []string{}
		}
		if comp.TestExcludes == nil {
			comp.TestExcludes = []string{}
		}
		if comp.TestDependencies == nil {
			comp.TestDependencies = []string{}
		}
		config.Components[name] = comp
	}
}

func validateConfig(config *Config) error {
	if len(config.Components) == 0 {
		return errors.New("configuration must define at least one component")
	}

	for _, pattern := range config.GlobalExcludes {
		if err := validateGlobPattern(pattern); err != nil {
			return fmt.Errorf("global_excludes has invalid pattern %q: %w", pattern, err)
		}
	}

	for _, pattern := range config.GlobalTestExcludes {
		if err := validateGlobPattern(pattern); err != nil {
			return fmt.Errorf("global_test_excludes has invalid pattern %q: %w", pattern, err)
		}
	}

	for name, comp := range config.Components {
		if len(comp.Paths) == 0 && len(comp.TestPaths) == 0 {
			return fmt.Errorf("component %q must define at least one entry in paths or test_paths", name)
		}
		if comp.Deployable != nil && *comp.Deployable && len(comp.Paths) == 0 {
			return fmt.Errorf("component %q cannot set deployable=true without paths", name)
		}

		for _, dep := range comp.Dependencies {
			if dep == name {
				return fmt.Errorf("circular dependency: component %q cannot depend on itself", name)
			}
			if _, exists := config.Components[dep]; !exists {
				return fmt.Errorf("component %q depends on undefined component %q", name, dep)
			}
		}

		for _, dep := range comp.TestDependencies {
			if dep == name {
				return fmt.Errorf("circular dependency: component %q cannot depend on itself", name)
			}
			if _, exists := config.Components[dep]; !exists {
				return fmt.Errorf("component %q test_dependencies references undefined component %q", name, dep)
			}
		}

		for _, pattern := range comp.Paths {
			if err := validateGlobPattern(pattern); err != nil {
				return fmt.Errorf("component %q has invalid path pattern %q: %w", name, pattern, err)
			}
		}
		for _, pattern := range comp.Excludes {
			if err := validateGlobPattern(pattern); err != nil {
				return fmt.Errorf("component %q has invalid exclude pattern %q: %w", name, pattern, err)
			}
		}
		for _, pattern := range comp.TestPaths {
			if err := validateGlobPattern(pattern); err != nil {
				return fmt.Errorf("component %q has invalid test_paths pattern %q: %w", name, pattern, err)
			}
		}
		for _, pattern := range comp.TestExcludes {
			if err := validateGlobPattern(pattern); err != nil {
				return fmt.Errorf("component %q has invalid test_excludes pattern %q: %w", name, pattern, err)
			}
		}
	}

	return nil
}

func validateGlobPattern(pattern string) error {
	_, err := doublestar.Match(pattern, "test")
	return err
}
