package changedetector

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// ParseTagsBytes parses either flat {"comp":"sha"} or rich {"comp":{"commitSHA":"sha","digest":"..."}} JSON.
func ParseTagsBytes(data []byte) (map[string]TagMeta, error) {
	var rawMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &rawMap); err != nil {
		return nil, fmt.Errorf("error parsing tags JSON: %w", err)
	}

	meta := make(map[string]TagMeta, len(rawMap))
	for comp, rawVal := range rawMap {
		var strVal string
		if err := json.Unmarshal(rawVal, &strVal); err == nil {
			meta[comp] = TagMeta{CommitSHA: strVal}
			continue
		}

		var objVal TagMeta
		if err := json.Unmarshal(rawVal, &objVal); err == nil {
			meta[comp] = objVal
			continue
		}

		return nil, fmt.Errorf("error parsing tags JSON for %q", comp)
	}

	return meta, nil
}

// LoadTagsWithMeta reads a component-tags JSON file into a TagMeta map.
func LoadTagsWithMeta(path string) (map[string]TagMeta, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading tags file: %w", err)
	}
	return ParseTagsBytes(data)
}

// BuildTagsFromBaseSHA assigns the same baseline commit SHA to every component in cfg.
func BuildTagsFromBaseSHA(cfg *Config, baseSHA string) map[string]TagMeta {
	sha := strings.TrimSpace(baseSHA)
	tags := make(map[string]TagMeta, len(cfg.Components))
	for name := range cfg.Components {
		tags[name] = TagMeta{CommitSHA: sha}
	}
	return tags
}

// LoadExternalOverrides reads a pre-step external overrides JSON file.
func LoadExternalOverrides(path string) (*ExternalOverrides, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("error reading overrides file: %w", err)
	}
	var overrides ExternalOverrides
	if err := json.Unmarshal(data, &overrides); err != nil {
		return nil, fmt.Errorf("error parsing overrides JSON: %w", err)
	}
	return &overrides, nil
}
