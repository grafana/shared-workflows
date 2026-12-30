//go:build integration
// +build integration

package changedetector

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestChangeDetection_NoChangesAtHEAD(t *testing.T) {
	output, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("failed to get HEAD commit: %v", err)
	}
	head := strings.TrimSpace(string(output))

	cfg, err := LoadConfig(filepath.Join("..", "..", "test-fixtures", ".component-deps.yaml"))
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	det := NewDetector(cfg, BuildTagsFromBaseSHA(cfg, head), "HEAD", DetectorOptions{})
	res, err := det.Detect()
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}

	for comp, decision := range res.Components {
		if decision.Build || decision.Test {
			t.Errorf("expected %q unchanged at HEAD, got %+v", comp, decision)
		}
	}
}
