package changedetector

import (
	"strings"
	"testing"
)

func TestValidateNoCycles(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "acyclic build and test dependencies",
			config: &Config{
				Components: map[string]ComponentConfig{
					"migrator": {Paths: []string{"migrations/**"}},
					"api":      {Paths: []string{"api/**"}, TestDependencies: []string{"migrator"}},
					"e2e":      {TestPaths: []string{"e2e/**"}, TestDependencies: []string{"api", "migrator"}},
				},
			},
			wantErr: false,
		},
		{
			name: "build dependency cycle",
			config: &Config{
				Components: map[string]ComponentConfig{
					"a": {Paths: []string{"a/**"}, Dependencies: []string{"b"}},
					"b": {Paths: []string{"b/**"}, Dependencies: []string{"a"}},
				},
			},
			wantErr: true,
		},
		{
			name: "test dependency cycle",
			config: &Config{
				Components: map[string]ComponentConfig{
					"a": {Paths: []string{"a/**"}, TestDependencies: []string{"b"}},
					"b": {Paths: []string{"b/**"}, Dependencies: []string{"a"}},
				},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNoCycles(tt.config)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ValidateNoCycles() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && !strings.Contains(err.Error(), "circular dependency") {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
