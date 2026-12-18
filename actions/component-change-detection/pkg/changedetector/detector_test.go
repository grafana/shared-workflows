package changedetector

import (
	"slices"
	"testing"
)

func boolPtr(v bool) *bool { return &v }

type countingGitOps struct {
	inner               GitOperations
	refExistsCalls      int
	commitsBetweenCalls int
	filesInCommitCalls  int
}

func (c *countingGitOps) RefExists(ref string) (bool, error) {
	c.refExistsCalls++
	return c.inner.RefExists(ref)
}

func (c *countingGitOps) GetCommitsBetween(from, to string) ([]string, error) {
	c.commitsBetweenCalls++
	return c.inner.GetCommitsBetween(from, to)
}

func (c *countingGitOps) GetFilesChangedInCommit(commit string) ([]string, error) {
	c.filesInCommitCalls++
	return c.inner.GetFilesChangedInCommit(commit)
}

func (c *countingGitOps) NewestCommit(refs []string) (string, error) {
	return c.inner.NewestCommit(refs)
}

func TestDetector_BuildTestDeployAndDryRun(t *testing.T) {
	cfg := &Config{
		ComponentOrder:     []string{"migrator", "api", "portal", "smoke_tests", "shared_libs"},
		GlobalExcludes:     []string{"**/*.spec.ts", "docs/**"},
		GlobalTestExcludes: []string{"docs/**"},
		Components: map[string]ComponentConfig{
			"migrator": {
				Paths:     []string{"migrations/**"},
				TestPaths: []string{"scripts/test-migrations.sh"},
			},
			"api": {
				Paths:            []string{"api/**"},
				TestPaths:        []string{"vitest.config.mts"},
				TestDependencies: []string{"migrator"},
			},
			"portal": {
				DryRun:    true,
				Paths:     []string{"portal/**"},
				TestPaths: []string{"e2e/portal/**"},
			},
			"smoke_tests": {
				Deployable: boolPtr(false),
				Paths:      []string{"smoke/**"},
			},
			"shared_libs": {
				Paths:     []string{},
				TestPaths: []string{"libs/**"},
			},
		},
	}

	tags := map[string]TagMeta{
		"migrator":    {CommitSHA: "base", Digest: "base@sha256:111"},
		"api":         {CommitSHA: "base", Digest: "base@sha256:222"},
		"portal":      {CommitSHA: "base", Digest: "base@sha256:333"},
		"smoke_tests": {CommitSHA: "base"},
	}

	mockGit := &MockGitOps{
		ExistingRefs:   map[string]bool{"base": true},
		CommitsBetween: map[string]map[string][]string{"base": {"HEAD": {"c1"}}},
		FilesInCommit: map[string][]string{
			"c1": {
				"migrations/001.sql",
				"smoke/check.js",
				"docs/readme.md",
			},
		},
	}

	det := NewDetector(cfg, tags, "HEAD", DetectorOptions{})
	det.SetGit(mockGit)

	res, err := det.Detect()
	if err != nil {
		t.Fatalf("Detect() failed: %v", err)
	}

	if !slices.Equal(res.DeployableComponents, []string{"migrator", "api", "portal"}) {
		t.Fatalf("DeployableComponents = %v, want [migrator api portal]", res.DeployableComponents)
	}

	mig := res.Components["migrator"]
	if !mig.Build || !mig.Test || !mig.Deploy || !mig.Detected.Build {
		t.Errorf("expected migrator build/test/deploy=true, got %+v", mig)
	}

	api := res.Components["api"]
	if api.Build || api.Deploy || !api.Test || api.Detected.Build || !api.Detected.Test {
		t.Errorf("expected api build=false deploy=false test=true (via test_dependencies), got %+v", api)
	}

	portal := res.Components["portal"]
	if !portal.Build || !portal.Test || portal.Deploy || portal.Detected.Build || portal.Detected.Test {
		t.Errorf("expected portal build/test=true via dry_run, deploy=false, detected=false, got %+v", portal)
	}

	smoke := res.Components["smoke_tests"]
	if !smoke.Build || !smoke.Test || smoke.Deploy || smoke.Deployable {
		t.Errorf("expected smoke_tests build=true test=true deploy=false, got %+v", smoke)
	}

	libs := res.Components["shared_libs"]
	if libs.Build || libs.Test || libs.Deploy || libs.Deployable {
		t.Errorf("expected shared_libs all false, got %+v", libs)
	}
}

func TestDetector_ExtraExcludesAndExternalOverrides(t *testing.T) {
	cfg := &Config{
		ComponentOrder: []string{"lib_consumer", "downstream", "unrelated"},
		Components: map[string]ComponentConfig{
			"lib_consumer": {Paths: []string{"packages/a/**", "yarn.lock"}},
			"downstream":   {Paths: []string{"packages/b/**"}, Dependencies: []string{"lib_consumer"}},
			"unrelated":    {Paths: []string{"packages/c/**", "yarn.lock"}},
		},
	}
	tags := BuildTagsFromBaseSHA(cfg, "base")
	mockGit := &MockGitOps{
		ExistingRefs:   map[string]bool{"base": true},
		CommitsBetween: map[string]map[string][]string{"base": {"HEAD": {"c1"}}},
		FilesInCommit:  map[string][]string{"c1": {"yarn.lock"}},
	}

	overrides := &ExternalOverrides{
		Source: "yarn.lock",
		Build: map[string]ExternalScopeOverride{
			"lib_consumer": {Changed: true, Reasons: []string{"+zod@npm:4.0.0"}},
			"unrelated":    {Changed: false},
		},
	}

	det := NewDetector(cfg, tags, "HEAD", DetectorOptions{
		ExtraExcludes:     []string{"yarn.lock", "**/package.json"},
		ExtraTestExcludes: []string{"yarn.lock", "packages/*/package.json"},
		Overrides:         overrides,
	})
	det.SetGit(mockGit)

	res, err := det.Detect()
	if err != nil {
		t.Fatalf("Detect() failed: %v", err)
	}

	if !res.BuildChanges["lib_consumer"] || !res.BuildChanges["downstream"] {
		t.Errorf("expected lib_consumer and downstream changed via override + propagation, got %+v", res.BuildChanges)
	}
	if res.BuildChanges["unrelated"] || res.TestChanges["unrelated"] {
		t.Errorf("expected unrelated unchanged when yarn.lock excluded, got build=%v test=%v", res.BuildChanges["unrelated"], res.TestChanges["unrelated"])
	}
	reason := res.Components["lib_consumer"].Reasons.Build
	if reason.ExternalSource != "yarn.lock" || len(reason.External) != 1 {
		t.Errorf("unexpected external reason: %+v", reason)
	}
}

func TestDetector_FailOpenAndForce(t *testing.T) {
	cfg := &Config{
		ComponentOrder: []string{"api", "shared_libs"},
		Components: map[string]ComponentConfig{
			"api":         {Paths: []string{"api/**"}},
			"shared_libs": {Paths: []string{}, TestPaths: []string{"libs/**"}},
		},
	}

	det := NewDetector(cfg, nil, "HEAD", DetectorOptions{FailOpenReason: "external_overrides_failed"})
	res, err := det.Detect()
	if err != nil {
		t.Fatalf("Detect() failed: %v", err)
	}

	if !res.BuildChanges["api"] || !res.DeployChanges["api"] || !res.TestChanges["api"] {
		t.Errorf("expected api fail-open build/deploy/test=true, got %+v", res.Components["api"])
	}
	if res.BuildChanges["shared_libs"] || res.DeployChanges["shared_libs"] || !res.TestChanges["shared_libs"] {
		t.Errorf("expected shared_libs fail-open build=false deploy=false test=true, got %+v", res.Components["shared_libs"])
	}
}

func TestDetector_GitCaching(t *testing.T) {
	cfg := &Config{
		ComponentOrder: []string{"a", "b", "c"},
		Components: map[string]ComponentConfig{
			"a": {Paths: []string{"a/**"}},
			"b": {Paths: []string{"b/**"}},
			"c": {Paths: []string{"c/**"}},
		},
	}
	tags := BuildTagsFromBaseSHA(cfg, "base")
	counter := &countingGitOps{
		inner: &MockGitOps{
			ExistingRefs:   map[string]bool{"base": true},
			CommitsBetween: map[string]map[string][]string{"base": {"HEAD": {"c1"}}},
			FilesInCommit:  map[string][]string{"c1": {"a/file.go"}},
		},
	}

	det := NewDetector(cfg, tags, "HEAD", DetectorOptions{})
	det.SetGit(counter)
	if _, err := det.Detect(); err != nil {
		t.Fatalf("Detect() failed: %v", err)
	}

	if counter.refExistsCalls != 1 || counter.commitsBetweenCalls != 1 || counter.filesInCommitCalls != 1 {
		t.Errorf("expected 1 call each due to caching, got ref=%d commits=%d files=%d",
			counter.refExistsCalls, counter.commitsBetweenCalls, counter.filesInCommitCalls)
	}
}

func TestDetector_TestDependenciesPropagation(t *testing.T) {
	cfg := &Config{
		ComponentOrder:     []string{"api", "test_only_lib", "e2e"},
		GlobalExcludes:     []string{"**/*.test.ts"},
		GlobalTestExcludes: []string{},
		Components: map[string]ComponentConfig{
			"api": {
				Paths:     []string{"api/**"},
				TestPaths: []string{"vitest.config.mts"},
			},
			"test_only_lib": {
				Deployable: boolPtr(false),
				Paths:      []string{},
				TestPaths:  []string{"test-lib/**"},
			},
			"e2e": {
				Deployable:       boolPtr(false),
				Paths:            []string{},
				TestPaths:        []string{"e2e/**"},
				TestDependencies: []string{"api", "test_only_lib"},
			},
		},
	}

	run := func(t *testing.T, files []string) *DetectionResult {
		t.Helper()
		tags := BuildTagsFromBaseSHA(cfg, "base")
		mockGit := &MockGitOps{
			ExistingRefs:   map[string]bool{"base": true},
			CommitsBetween: map[string]map[string][]string{"base": {"HEAD": {"c1"}}},
			FilesInCommit:  map[string][]string{"c1": files},
		}
		det := NewDetector(cfg, tags, "HEAD", DetectorOptions{})
		det.SetGit(mockGit)
		res, err := det.Detect()
		if err != nil {
			t.Fatalf("Detect() failed: %v", err)
		}
		return res
	}

	t.Run("unit-test-only change in buildable upstream does not propagate to test_dependencies", func(t *testing.T) {
		res := run(t, []string{"api/handler.test.ts"})
		if res.BuildChanges["api"] || !res.TestChanges["api"] {
			t.Fatalf("expected api build=false test=true, got build=%v test=%v", res.BuildChanges["api"], res.TestChanges["api"])
		}
		if res.TestChanges["e2e"] {
			t.Fatalf("expected e2e test=false when upstream build did not change, got reasons=%+v", res.Components["e2e"].Reasons.Test)
		}
		if len(res.Components["e2e"].Reasons.Test.Dependencies) != 0 {
			t.Errorf("expected no triggered upstream deps on e2e, got %v", res.Components["e2e"].Reasons.Test.Dependencies)
		}
	})

	t.Run("build change in buildable upstream propagates to test_dependencies", func(t *testing.T) {
		res := run(t, []string{"api/handler.ts"})
		if !res.BuildChanges["api"] || !res.TestChanges["api"] {
			t.Fatalf("expected api build=true test=true, got build=%v test=%v", res.BuildChanges["api"], res.TestChanges["api"])
		}
		if !res.TestChanges["e2e"] {
			t.Fatal("expected e2e test=true when upstream build changed")
		}
		if !slices.Equal(res.Components["e2e"].Reasons.Test.Dependencies, []string{"api"}) {
			t.Errorf("expected e2e upstream deps [api], got %v", res.Components["e2e"].Reasons.Test.Dependencies)
		}
	})

	t.Run("test change in non-buildable upstream still propagates to test_dependencies", func(t *testing.T) {
		res := run(t, []string{"test-lib/helper.ts"})
		if res.BuildChanges["test_only_lib"] || !res.TestChanges["test_only_lib"] {
			t.Fatalf("expected test_only_lib build=false test=true, got build=%v test=%v", res.BuildChanges["test_only_lib"], res.TestChanges["test_only_lib"])
		}
		if !res.TestChanges["e2e"] {
			t.Fatal("expected e2e test=true when non-buildable upstream test changed")
		}
		if !slices.Equal(res.Components["e2e"].Reasons.Test.Dependencies, []string{"test_only_lib"}) {
			t.Errorf("expected e2e upstream deps [test_only_lib], got %v", res.Components["e2e"].Reasons.Test.Dependencies)
		}
	})
}
