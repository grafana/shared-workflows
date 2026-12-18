package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/grafana/shared-workflows/actions/component-change-detection/pkg/changedetector"
)

func writeTempFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestRunDetect_FailOpenAndGithubOutput(t *testing.T) {
	dir := t.TempDir()
	cfgPath := writeTempFile(t, dir, ".component-deps.yaml", `
components:
  api:
    paths:
      - 'api/**'
  shared_libs:
    paths: []
    test_paths:
      - 'libs/**'
`)
	resultsPath := filepath.Join(dir, "results.json")
	ghOutputPath := filepath.Join(dir, "github_output")

	err := runDetect([]string{
		"--config", cfgPath,
		"--tags", filepath.Join(dir, "missing-tags.json"),
		"--output", resultsPath,
		"--github-output", ghOutputPath,
	})
	if err != nil {
		t.Fatalf("runDetect failed: %v", err)
	}

	raw, err := os.ReadFile(resultsPath)
	if err != nil {
		t.Fatalf("read results: %v", err)
	}
	var res changedetector.DetectionResult
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("unmarshal results: %v", err)
	}
	if !res.BuildChanges["api"] || !res.DeployChanges["api"] || !res.TestChanges["api"] {
		t.Errorf("expected api fail-open true, got %+v", res.Components["api"])
	}
	if res.BuildChanges["shared_libs"] || res.DeployChanges["shared_libs"] || !res.TestChanges["shared_libs"] {
		t.Errorf("expected shared_libs build/deploy=false test=true, got %+v", res.Components["shared_libs"])
	}

	ghRaw, err := os.ReadFile(ghOutputPath)
	if err != nil {
		t.Fatalf("read github_output: %v", err)
	}
	ghOut := string(ghRaw)
	for _, key := range []string{
		"changes_json=",
		"build_changes_json=",
		"test_changes_json=",
		"deploy_changes_json=",
		"components_json=",
		"deployable_components_json=[\"api\"]",
		"any_build_changed=true",
		"any_test_changed=true",
		"changed_build_components_json=[\"api\"]",
		"changed_test_components_json=[\"api\",\"shared_libs\"]",
		"results_file=" + resultsPath,
	} {
		if !strings.Contains(ghOut, key) {
			t.Errorf("github_output missing %q:\n%s", key, ghOut)
		}
	}
}

func TestRunDetect_OverridesFailureFailsOpen(t *testing.T) {
	dir := t.TempDir()
	cfgPath := writeTempFile(t, dir, ".component-deps.yaml", `
components:
  api:
    paths:
      - 'api/**'
`)
	resultsPath := filepath.Join(dir, "results.json")

	err := runDetect([]string{
		"--config", cfgPath,
		"--base-sha", "HEAD",
		"--overrides-outcome", "failure",
		"--output", resultsPath,
		"--github-output", "",
	})
	if err != nil {
		t.Fatalf("runDetect failed: %v", err)
	}

	res, err := readDetectionResult(resultsPath)
	if err != nil {
		t.Fatalf("readDetectionResult: %v", err)
	}
	if !res.BuildChanges["api"] {
		t.Errorf("expected fail-open build=true when overrides-outcome=failure")
	}
	if res.Components["api"].Reasons.Build.Reason != failOpenExternalOverridesFailed {
		t.Errorf("unexpected fallback reason: %q", res.Components["api"].Reasons.Build.Reason)
	}
}

func TestRunFormatPreview(t *testing.T) {
	dir := t.TempDir()
	res := changedetector.DetectionResult{
		ComponentOrder:       []string{"api"},
		DeployableComponents: []string{"api"},
		BuildChanges:         map[string]bool{"api": true},
		TestChanges:          map[string]bool{"api": true},
		DeployChanges:        map[string]bool{"api": true},
		Components: map[string]changedetector.ComponentDecision{
			"api": {
				Build:      true,
				Test:       true,
				Deploy:     true,
				Deployable: true,
				Reasons: changedetector.ComponentReasons{
					Build: changedetector.ScopeReason{
						Reason: "matched_files",
						Files:  []changedetector.FileCommitPair{{File: "api/main.go", Commit: "1234567"}},
					},
				},
			},
		},
	}
	encoded, _ := json.Marshal(res)
	resPath := writeTempFile(t, dir, "results.json", string(encoded))
	outPath := filepath.Join(dir, "preview.md")

	err := runFormatPreview([]string{
		"--results", resPath,
		"--marker", "<!-- preview -->",
		"--title", "Preview",
		"--baseline-sha", "abcdef1234567",
		"--output", outPath,
	})
	if err != nil {
		t.Fatalf("runFormatPreview failed: %v", err)
	}
	md, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read preview: %v", err)
	}
	if !strings.Contains(string(md), "<!-- preview -->") || !strings.Contains(string(md), "`api`") {
		t.Errorf("unexpected preview output:\n%s", string(md))
	}
}
