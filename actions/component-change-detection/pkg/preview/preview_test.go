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
				Deployable:     true,
				BaselineDigest: "preview",
				Reasons: changedetector.ComponentReasons{
					Build: changedetector.ScopeReason{
						Files: []changedetector.FileCommitPair{{File: "packages/api/main.ts", Commit: "1234567890abcdef"}},
					},
				},
			},
			"portal": {
				Build:          false,
				Test:           false,
				Deploy:         false,
				Deployable:     true,
				BaselineDigest: "preview",
			},
			"shared_libs": {
				Build:      false,
				Test:       false,
				Deploy:     false,
				Deployable: false,
			},
		},
	}

	testResults := &changedetector.DetectionResult{
		ComponentOrder:       []string{"api", "portal", "shared_libs"},
		DeployableComponents: []string{"api", "portal"},
		Components: map[string]changedetector.ComponentDecision{
			"api": {
				Build: false,
				Test:  true,
				Reasons: changedetector.ComponentReasons{
					Test: changedetector.ScopeReason{
						External:       []string{"+zod@npm:4.0.0"},
						ExternalTotal:  1,
						ExternalSource: "yarn.lock",
					},
				},
			},
			"portal": {
				Build: false,
				Test:  false,
			},
			"shared_libs": {
				Build: false,
				Test:  false,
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
		"| Component | Decision | Reason |",
		"`packages/api/main.ts` (`1234567`)",
		"Skip and reuse baseline digest (`sha256:0123456789ab`)",
		"yarn.lock: `+zod@npm:4.0.0`",
		"<details open><summary>Run tests (1 component)</summary>",
		"<details><summary>Skip tests (2 components)</summary>",
	} {
		if !strings.Contains(markdown, expected) {
			t.Errorf("expected markdown to contain %q\nfull output:\n%s", expected, markdown)
		}
	}
	if strings.Contains(markdown, "| Mode |") {
		t.Errorf("did not expect Mode column\nfull output:\n%s", markdown)
	}
}

func TestFormat_InfersBaselineLabelFromTags(t *testing.T) {
	res := &changedetector.DetectionResult{
		ComponentOrder:       []string{"api", "worker"},
		DeployableComponents: []string{"api", "worker"},
		Components: map[string]changedetector.ComponentDecision{
			"api":    {Deployable: true},
			"worker": {Deployable: true},
		},
	}

	single := Format(Options{
		BuildResults: res,
		BaselineTags: map[string]changedetector.TagMeta{
			"api":    {CommitSHA: "aaaaaaa111111"},
			"worker": {CommitSHA: "aaaaaaa111111"},
		},
		BaselineSourceLabel: "deploy-prod.yml",
	})
	if !strings.Contains(single, "Baseline: `aaaaaaa` (deploy-prod.yml)") {
		t.Errorf("expected inferred single SHA, got:\n%s", single)
	}

	multi := Format(Options{
		BuildResults: res,
		BaselineTags: map[string]changedetector.TagMeta{
			"api":    {CommitSHA: "aaaaaaa111111"},
			"worker": {CommitSHA: "bbbbbbb222222"},
		},
		BaselineSourceLabel: "deploy-prod.yml",
	})
	if !strings.Contains(multi, "Baseline: per-component (deploy-prod.yml)") {
		t.Errorf("expected per-component label, got:\n%s", multi)
	}

	none := Format(Options{
		BuildResults:        res,
		BaselineSourceLabel: "deploy-prod.yml",
	})
	if !strings.Contains(none, "Baseline: none (deploy-prod.yml)") {
		t.Errorf("expected none label, got:\n%s", none)
	}
}
