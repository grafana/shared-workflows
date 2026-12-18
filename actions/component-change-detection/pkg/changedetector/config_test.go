package changedetector

import (
	"slices"
	"strings"
	"testing"
)

func TestParseConfig_ValidAndDefaults(t *testing.T) {
	raw := `
global_excludes:
  - 'docs/**'
global_test_excludes:
  - '**/*.md'
components:
  migrator:
    paths:
      - 'migrations/**'
  api:
    dry_run: true
    paths:
      - 'api/**'
    test_paths:
      - 'api/test/**'
    test_dependencies:
      - 'migrator'
  smoke_tests:
    deployable: false
    paths:
      - 'smoke/**'
  shared_libs:
    paths: []
    test_paths:
      - 'libs/**'
`
	cfg, err := ParseConfig([]byte(raw))
	if err != nil {
		t.Fatalf("ParseConfig failed: %v", err)
	}

	wantOrder := []string{"migrator", "api", "smoke_tests", "shared_libs"}
	if !slices.Equal(cfg.ComponentOrder, wantOrder) {
		t.Fatalf("ComponentOrder = %v, want %v", cfg.ComponentOrder, wantOrder)
	}
	if !cfg.Components["migrator"].IsDeployable() {
		t.Error("expected migrator to default to deployable=true")
	}
	if !cfg.Components["api"].DryRun {
		t.Error("expected api dry_run=true")
	}
	if cfg.Components["smoke_tests"].IsDeployable() {
		t.Error("expected smoke_tests deployable=false")
	}
	if cfg.Components["shared_libs"].IsDeployable() {
		t.Error("expected shared_libs with paths:[] to default to deployable=false")
	}
}

func TestParseConfig_Errors(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantErr string
	}{
		{
			name:    "unknown top-level field",
			yaml:    "extra: []\ncomponents:\n  a:\n    paths: ['a/**']\n",
			wantErr: "not found",
		},
		{
			name:    "unknown component field",
			yaml:    "components:\n  a:\n    paths: ['a/**']\n    bogus: true\n",
			wantErr: "not found",
		},
		{
			name:    "duplicate component",
			yaml:    "components:\n  a:\n    paths: ['a/**']\n  a:\n    paths: ['b/**']\n",
			wantErr: "duplicate component",
		},
		{
			name:    "empty paths and test_paths",
			yaml:    "components:\n  a:\n    paths: []\n",
			wantErr: "at least one entry",
		},
		{
			name:    "deployable true without paths",
			yaml:    "components:\n  a:\n    deployable: true\n    paths: []\n    test_paths: ['t/**']\n",
			wantErr: "deployable=true without paths",
		},
		{
			name:    "undefined dependency",
			yaml:    "components:\n  a:\n    paths: ['a/**']\n    dependencies: ['missing']\n",
			wantErr: "undefined component",
		},
		{
			name:    "undefined test dependency",
			yaml:    "components:\n  a:\n    paths: ['a/**']\n    test_dependencies: ['missing']\n",
			wantErr: "undefined component",
		},
		{
			name:    "self dependency",
			yaml:    "components:\n  a:\n    paths: ['a/**']\n    dependencies: ['a']\n",
			wantErr: "circular dependency",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseConfig([]byte(tt.yaml))
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tt.wantErr)
			}
		})
	}
}
