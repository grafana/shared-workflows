//go:build integration
// +build integration

package changedetector

import (
	"os/exec"
	"strings"
	"testing"
)

func getRepoRootPath(t *testing.T) string {
	t.Helper()
	output, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatalf("failed to find git repo root: %v", err)
	}
	return strings.TrimSpace(string(output))
}

func TestChangeDetection_NoChangesAtHEAD(t *testing.T) {
	output, err := exec.Command("git", "rev-parse", "HEAD").Output()
	if err != nil {
		t.Fatalf("failed to get HEAD commit: %v", err)
	}
	head := strings.TrimSpace(string(output))

	cfg, err := LoadConfig(getRepoRootPath(t) + "/.component-deps.yaml")
	if err != nil {
		t.Fatalf("LoadConfig failed: %v", err)
	}

	det := NewDetector(cfg, BuildTagsFromBaseSHA(cfg, head), "HEAD", DetectorOptions{})
	res, err := det.Detect()
	if err != nil {
		t.Fatalf("Detect failed: %v", err)
	}

	for comp, decision := range res.Components {
		if decision.Detected.Build || decision.Detected.Test {
			t.Errorf("expected %q unchanged at HEAD, got %+v", comp, decision.Detected)
		}
	}
}
