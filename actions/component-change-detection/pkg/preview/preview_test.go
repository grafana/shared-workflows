package preview

import (
	"strings"
	"testing"

	"github.com/grafana/shared-workflows/actions/component-change-detection/pkg/changedetector"
)

func TestFormat_BuildAndTestBaselines(t *testing.T) {
	buildResults := &changedetector.DetectionResult{
		ComponentOrder:       []string{"api", "portal", "shared_libs"},
		DeployableComponents: []string{"api", "portal"},
		Components: map[string]changedetector.ComponentDecision{
			"api": {
				Build:          true,
				Test:           true,
				Deploy:         true,
				Detected:       changedetector.DetectedFlags{Build: true, Test: true, Deploy: true},
				DryRun:         false,
				Deployable:     true,
				BaselineDigest: "preview",
				Reasons: changedetector.ComponentReasons{
					Build: changedetector.ScopeReason{
						Files: []changedetector.FileCommitPair{{File: "packages/api/main.ts", Commit: "1234567890abcdef"}},
					},
				},
			},
			"portal": {
				Build:          true,
				Test:           true,
				Deploy:         true,
				Detected:       changedetector.DetectedFlags{Build: false, Test: false, Deploy: false},
				DryRun:         true,
				Deployable:     true,
				BaselineDigest: "preview",
			},
			"shared_libs": {
				Build:      false,
				Test:       false,
				Deploy:     false,
				Detected:   changedetector.DetectedFlags{},
				DryRun:     false,
				Deployable: false,
			},
		},
	}

	testResults := &changedetector.DetectionResult{
		ComponentOrder:       []string{"api", "portal", "shared_libs"},
		DeployableComponents: []string{"api", "portal"},
		Components: map[string]changedetector.ComponentDecision{
			"api": {
				Build:    false,
				Test:     true,
				Detected: changedetector.DetectedFlags{Test: true},
				DryRun:   false,
				Reasons: changedetector.ComponentReasons{
					Test: changedetector.ScopeReason{
						External:       []string{"+zod@npm:4.0.0"},
						ExternalTotal:  1,
						ExternalSource: "yarn.lock",
					},
				},
			},
			"portal": {
				Build:    false,
				Test:     false,
				Detected: changedetector.DetectedFlags{},
				DryRun:   true,
			},
			"shared_libs": {
				Build:    false,
				Test:     false,
				Detected: changedetector.DetectedFlags{},
				DryRun:   false,
			},
		},
	}

	markdown := Format(Options{
		BuildResults: buildResults,
		TestResults:  testResults,
		BaselineTags: map[string]changedetector.TagMeta{
			"portal": {CommitSHA: "abcdef1234567", Digest: "sha256:0123456789abcdef0123456789abcdef"},
		},
		Marker:              "<!-- custom:preview -->",
		BaselineSHA:         "1111111222222",
		BaselineSourceLabel: "deploy-prod run 42",
		BaselineSourceURL:   "https://example.test/runs/42",
		BaselineHeadSHA:     "3333333444444",
		TestBaselineSHA:     "5555555666666",
		DetailsLink:         "[Detect step](https://example.test/step)",
	})

	for _, expected := range []string{
		"<!-- custom:preview -->",
		"Build baseline: `1111111` ([deploy-prod run 42](https://example.test/runs/42))",
		"Test baseline: `5555555` (PR base)",
		"Baseline head: `3333333`",
		"| Component | Decision | Mode | Reason |",
		"`packages/api/main.ts` (`1234567`)",
		"Skip and reuse baseline digest (`sha256:0123456789ab`)",
		"Dry-Run (still running)",
		"yarn.lock: `+zod@npm:4.0.0`",
		"<details open><summary>Run tests (1 component)</summary>",
		"<details><summary>Skip tests (2 components)</summary>",
	} {
		if !strings.Contains(markdown, expected) {
			t.Errorf("expected markdown to contain %q\nfull output:\n%s", expected, markdown)
		}
	}
}

func TestFormat_OmitsModeColumnWhenNoDryRun(t *testing.T) {
	results := &changedetector.DetectionResult{
		ComponentOrder:       []string{"api", "portal"},
		DeployableComponents: []string{"api", "portal"},
		Components: map[string]changedetector.ComponentDecision{
			"api": {
				Build:      true,
				Test:       true,
				Deploy:     true,
				Detected:   changedetector.DetectedFlags{Build: true, Test: true, Deploy: true},
				Deployable: true,
			},
			"portal": {
				Build:      false,
				Test:       false,
				Deploy:     false,
				Detected:   changedetector.DetectedFlags{},
				Deployable: true,
			},
		},
	}

	markdown := Format(Options{
		BuildResults: results,
		BaselineSHA:  "1111111222222",
	})

	if !strings.Contains(markdown, "| Component | Decision | Reason |") {
		t.Errorf("expected 3-column table without Mode when no component has DryRun\nfull output:\n%s", markdown)
	}
	if strings.Contains(markdown, "| Mode |") {
		t.Errorf("did not expect Mode column when no component has DryRun\nfull output:\n%s", markdown)
	}
}
