package changedetector

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

const (
	maxReasonItems = 50

	tagNone = "none"

	statusEvaluated              = "evaluated"
	statusNoPreviousDeployment   = "no_previous_deployment"
	statusPreviousCommitNotFound = "previous_commit_not_found"
	statusGitOperationFailed     = "git_operation_failed"

	reasonUnchanged                   = "unchanged"
	reasonMatchingFilesChanged        = "matching_files_changed"
	reasonUpstreamDependencyChanged   = "upstream_dependency_changed"
	reasonExternalOverrideChanged     = "external_override_changed"
	reasonExternalOverrideFailed      = "external_override_failed"
	reasonBuildChanged                = "build_changed"
	reasonMatchingTestFilesChanged    = "matching_test_files_changed"
	reasonUpstreamTestDependencyMoved = "upstream_test_dependency_changed"
	reasonForced                      = "forced"
)

// DetectorOptions configures extra exclusions, external overrides, fail-open, and force flags.
type DetectorOptions struct {
	ExtraExcludes     []string
	ExtraTestExcludes []string
	Overrides         *ExternalOverrides
	FailOpenReason    string
	ForceAll          bool
	ForceComponents   []string
}

// Detector evaluates build, test, and deploy change decisions for configured components.
type Detector struct {
	config  *Config
	git     GitOperations
	tagMeta map[string]TagMeta
	target  string
	opts    DetectorOptions
}

// NewDetector creates a Detector for config, baseline tag metadata, target ref, and options.
func NewDetector(
	config *Config,
	tagMeta map[string]TagMeta,
	target string,
	opts DetectorOptions,
) *Detector {
	return &Detector{
		config:  config,
		git:     newCachedGitOps(NewGitOps()),
		tagMeta: tagMeta,
		target:  target,
		opts:    opts,
	}
}

// SetGit overrides the GitOperations implementation (wrapped with per-run caching).
func (d *Detector) SetGit(git GitOperations) {
	d.git = newCachedGitOps(git)
}

type componentEvalState struct {
	status          string
	baseSHA         string
	buildFiles      []FileCommitPair
	testFiles       []FileCommitPair
	buildExternal   []string
	buildExtTotal   int
	buildExtError   string
	testExternal    []string
	testExtTotal    int
	testExtError    string
	rawBuildChanged bool
	rawTestChanged  bool
}

// Detect runs single-pass path matching, external override merging, dependency propagation, and dry_run evaluation.
func (d *Detector) Detect() (*DetectionResult, error) {
	if err := ValidateNoCycles(d.config); err != nil {
		return nil, fmt.Errorf("error validating dependency graph: %w", err)
	}

	componentNames := d.orderedComponentNames()
	if d.opts.FailOpenReason != "" {
		return d.buildDetectionResult(componentNames, nil), nil
	}

	fallbackSHA := d.findFallbackBaselineSHA(componentNames)
	states := make(map[string]*componentEvalState, len(componentNames))

	for _, name := range componentNames {
		comp := d.config.Components[name]
		state, err := d.evaluateComponentDirect(name, comp, fallbackSHA)
		if err != nil {
			return nil, fmt.Errorf("error detecting changes for %q: %w", name, err)
		}
		d.applyExternalOverrides(name, comp, state)
		states[name] = state
	}

	d.propagateChanges(componentNames, states)
	return d.buildDetectionResult(componentNames, states), nil
}

func (d *Detector) applyExternalOverrides(name string, comp ComponentConfig, state *componentEvalState) {
	if d.opts.Overrides == nil {
		return
	}
	hasBuildPaths := len(comp.Paths) > 0
	if hasBuildPaths {
		if ov, ok := d.opts.Overrides.Build[name]; ok && ov.Changed {
			state.rawBuildChanged = true
			state.rawTestChanged = true
			state.buildExternal, state.buildExtTotal = capStrings(ov.Reasons)
			state.buildExtError = ov.Error
		}
	}
	if ov, ok := d.opts.Overrides.Test[name]; ok && ov.Changed {
		state.rawTestChanged = true
		state.testExternal, state.testExtTotal = capStrings(ov.Reasons)
		state.testExtError = ov.Error
	}
}

func (d *Detector) propagateChanges(componentNames []string, states map[string]*componentEvalState) {
	buildPropagated := true
	for buildPropagated {
		buildPropagated = false
		for _, name := range componentNames {
			comp := d.config.Components[name]
			if len(comp.Paths) == 0 {
				continue
			}
			state := states[name]
			if state.rawBuildChanged {
				continue
			}
			for _, dep := range comp.Dependencies {
				if states[dep] != nil && states[dep].rawBuildChanged {
					state.rawBuildChanged = true
					state.rawTestChanged = true
					buildPropagated = true
					break
				}
			}
		}
	}

	testPropagated := true
	for testPropagated {
		testPropagated = false
		for _, name := range componentNames {
			state := states[name]
			if state.rawTestChanged {
				continue
			}
			comp := d.config.Components[name]
			allDeps := append([]string{}, comp.Dependencies...)
			allDeps = append(allDeps, comp.TestDependencies...)
			for _, dep := range allDeps {
				if d.depTriggersTest(dep, states) {
					state.rawTestChanged = true
					testPropagated = true
					break
				}
			}
		}
	}
}

func (d *Detector) depTriggersTest(dep string, states map[string]*componentEvalState) bool {
	depState := states[dep]
	if depState == nil {
		return false
	}
	if len(d.config.Components[dep].Paths) > 0 {
		return depState.rawBuildChanged
	}
	return depState.rawTestChanged
}

func (d *Detector) buildDetectionResult(
	componentNames []string,
	states map[string]*componentEvalState,
) *DetectionResult {
	forcedSet := make(map[string]bool, len(d.opts.ForceComponents))
	for _, comp := range d.opts.ForceComponents {
		forcedSet[strings.TrimSpace(comp)] = true
	}

	externalSource := ""
	if d.opts.Overrides != nil {
		externalSource = d.opts.Overrides.Source
	}

	decisions := make(map[string]ComponentDecision, len(componentNames))
	buildChanges := make(map[string]bool, len(componentNames))
	testChanges := make(map[string]bool, len(componentNames))
	deployChanges := make(map[string]bool, len(componentNames))
	deployable := make([]string, 0, len(componentNames))

	for _, name := range componentNames {
		comp := d.config.Components[name]
		hasBuild := len(comp.Paths) > 0
		isDeployable := comp.IsDeployable()
		if isDeployable {
			deployable = append(deployable, name)
		}

		var rawBuild, rawTest, effectiveBuild, effectiveTest, effectiveDeploy bool
		var compReasons ComponentReasons
		if d.opts.FailOpenReason != "" {
			rawBuild, effectiveBuild = hasBuild, hasBuild
			rawTest, effectiveTest = true, true
			effectiveDeploy = isDeployable && hasBuild
			buildReason := reasonUnchanged
			if hasBuild {
				buildReason = d.opts.FailOpenReason
			}
			compReasons = ComponentReasons{
				Build: emptyScopeReason(buildReason),
				Test:  emptyScopeReason(d.opts.FailOpenReason),
			}
		} else {
			state := states[name]
			forced := d.opts.ForceAll || forcedSet[name]
			rawBuild = hasBuild && state.rawBuildChanged
			rawTest = state.rawTestChanged
			effectiveBuild = hasBuild && (rawBuild || comp.DryRun || forced)
			effectiveTest = rawTest || comp.DryRun || forced
			// Deploy ignores dry_run so existing selective production deploys stay selective during CI dry-run rollout.
			effectiveDeploy = isDeployable && (rawBuild || forced)
			compReasons = d.buildComponentReasons(comp, state, states, externalSource, forced, rawBuild, rawTest)
		}

		rawDeploy := isDeployable && rawBuild

		meta := d.tagMeta[name]
		decisions[name] = ComponentDecision{
			Build:          effectiveBuild,
			Test:           effectiveTest,
			Deploy:         effectiveDeploy,
			Detected:       DetectedFlags{Build: rawBuild, Test: rawTest, Deploy: rawDeploy},
			DryRun:         comp.DryRun,
			Deployable:     isDeployable,
			BaselineSHA:    meta.CommitSHA,
			BaselineDigest: meta.Digest,
			Reasons:        compReasons,
		}
		buildChanges[name] = effectiveBuild
		testChanges[name] = effectiveTest
		deployChanges[name] = effectiveDeploy
	}

	return &DetectionResult{
		Components:           decisions,
		ComponentOrder:       componentNames,
		DeployableComponents: deployable,
		BuildChanges:         buildChanges,
		TestChanges:          testChanges,
		DeployChanges:        deployChanges,
	}
}

func emptyScopeReason(reason string) ScopeReason {
	return ScopeReason{
		Reason:       reason,
		Files:        []FileCommitPair{},
		Dependencies: []string{},
		External:     []string{},
	}
}

func (d *Detector) buildComponentReasons(
	comp ComponentConfig,
	state *componentEvalState,
	states map[string]*componentEvalState,
	externalSource string,
	forced bool,
	rawBuild bool,
	rawTest bool,
) ComponentReasons {
	hasBuild := len(comp.Paths) > 0
	buildUpstreamDeps := []string{}
	if hasBuild {
		buildUpstreamDeps = collectTriggeredDeps(comp.Dependencies, func(dep string) bool {
			return states[dep] != nil && states[dep].rawBuildChanged
		})
	}

	allTestDeps := append([]string{}, comp.Dependencies...)
	allTestDeps = append(allTestDeps, comp.TestDependencies...)
	testUpstreamDeps := collectTriggeredDeps(allTestDeps, func(dep string) bool {
		return d.depTriggersTest(dep, states)
	})

	buildFiles, buildTotal, buildTrunc := capFilePairs(state.buildFiles)
	testFiles, testTotal, testTrunc := capFilePairs(state.testFiles)

	return ComponentReasons{
		Build: ScopeReason{
			Reason:         classifyBuildReason(hasBuild, state, forced, rawBuild),
			Files:          buildFiles,
			FilesTotal:     buildTotal,
			FilesTruncated: buildTrunc,
			Dependencies:   buildUpstreamDeps,
			External:       nonNilStrings(state.buildExternal),
			ExternalTotal:  state.buildExtTotal,
			ExternalSource: externalSource,
			ExternalError:  state.buildExtError,
		},
		Test: ScopeReason{
			Reason:         classifyTestReason(state, forced, rawBuild, rawTest),
			Files:          testFiles,
			FilesTotal:     testTotal,
			FilesTruncated: testTrunc,
			Dependencies:   testUpstreamDeps,
			External:       nonNilStrings(state.testExternal),
			ExternalTotal:  state.testExtTotal,
			ExternalSource: externalSource,
			ExternalError:  state.testExtError,
		},
	}
}

func classifyBuildReason(hasBuild bool, state *componentEvalState, forced, rawBuild bool) string {
	if !hasBuild {
		return reasonUnchanged
	}
	if state.status != "" && state.status != statusEvaluated {
		return state.status
	}
	if !rawBuild {
		if forced {
			return reasonForced
		}
		return reasonUnchanged
	}
	switch {
	case len(state.buildFiles) > 0:
		return reasonMatchingFilesChanged
	case state.buildExtError != "":
		return reasonExternalOverrideFailed
	case len(state.buildExternal) > 0 || state.buildExtTotal > 0:
		return reasonExternalOverrideChanged
	default:
		return reasonUpstreamDependencyChanged
	}
}

func classifyTestReason(state *componentEvalState, forced, rawBuild, rawTest bool) string {
	if state.status != "" && state.status != statusEvaluated {
		return state.status
	}
	if !rawTest {
		if forced {
			return reasonForced
		}
		return reasonUnchanged
	}
	switch {
	case rawBuild:
		return reasonBuildChanged
	case len(state.testFiles) > 0:
		return reasonMatchingTestFilesChanged
	case state.testExtError != "":
		return reasonExternalOverrideFailed
	case len(state.testExternal) > 0 || state.testExtTotal > 0:
		return reasonExternalOverrideChanged
	default:
		return reasonUpstreamTestDependencyMoved
	}
}

func (d *Detector) orderedComponentNames() []string {
	if len(d.config.ComponentOrder) == len(d.config.Components) {
		return slices.Clone(d.config.ComponentOrder)
	}
	names := make([]string, 0, len(d.config.Components))
	for name := range d.config.Components {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (d *Detector) findFallbackBaselineSHA(componentNames []string) string {
	var uniqueSHAs []string
	seen := make(map[string]bool)

	addSHA := func(raw string) {
		sha := strings.TrimSpace(raw)
		if sha == "" || sha == tagNone || seen[sha] {
			return
		}
		seen[sha] = true
		uniqueSHAs = append(uniqueSHAs, sha)
	}

	for _, name := range componentNames {
		addSHA(d.tagMeta[name].CommitSHA)
	}
	extraKeys := make([]string, 0, len(d.tagMeta))
	for key := range d.tagMeta {
		extraKeys = append(extraKeys, key)
	}
	sort.Strings(extraKeys)
	for _, key := range extraKeys {
		addSHA(d.tagMeta[key].CommitSHA)
	}

	if len(uniqueSHAs) == 0 {
		return ""
	}
	if len(uniqueSHAs) == 1 {
		return uniqueSHAs[0]
	}

	existingSHAs := make([]string, 0, len(uniqueSHAs))
	for _, sha := range uniqueSHAs {
		if exists, err := d.git.RefExists(sha); err == nil && exists {
			existingSHAs = append(existingSHAs, sha)
		}
	}
	if len(existingSHAs) == 0 {
		return uniqueSHAs[0]
	}
	if len(existingSHAs) == 1 {
		return existingSHAs[0]
	}
	if newest, err := d.git.NewestCommit(existingSHAs); err == nil && newest != "" {
		return newest
	}
	return existingSHAs[0]
}

func (d *Detector) resolveComponentBaseSHA(name string, comp ComponentConfig, fallbackSHA string) string {
	rawTag := strings.TrimSpace(d.tagMeta[name].CommitSHA)
	if rawTag != "" && rawTag != tagNone {
		return rawTag
	}
	if len(comp.Paths) == 0 {
		return fallbackSHA
	}
	return ""
}

func (d *Detector) evaluateComponentDirect(
	name string,
	comp ComponentConfig,
	fallbackSHA string,
) (*componentEvalState, error) {
	hasBuild := len(comp.Paths) > 0
	effectiveBaseSHA := d.resolveComponentBaseSHA(name, comp, fallbackSHA)
	if effectiveBaseSHA == "" {
		return &componentEvalState{
			status:          statusNoPreviousDeployment,
			rawBuildChanged: hasBuild,
			rawTestChanged:  true,
		}, nil
	}

	exists, err := d.git.RefExists(effectiveBaseSHA)
	if err != nil {
		return nil, fmt.Errorf("error checking if tag exists: %w", err)
	}
	if !exists {
		return &componentEvalState{
			status:          statusPreviousCommitNotFound,
			baseSHA:         effectiveBaseSHA,
			rawBuildChanged: hasBuild,
			rawTestChanged:  true,
		}, nil
	}

	commits, err := d.git.GetCommitsBetween(effectiveBaseSHA, d.target)
	if err != nil {
		return &componentEvalState{
			status:          statusGitOperationFailed,
			baseSHA:         effectiveBaseSHA,
			rawBuildChanged: hasBuild,
			rawTestChanged:  true,
		}, nil
	}

	buildExcludes := make([]string, 0, len(d.config.GlobalExcludes)+len(comp.Excludes)+len(d.opts.ExtraExcludes))
	buildExcludes = append(buildExcludes, d.config.GlobalExcludes...)
	buildExcludes = append(buildExcludes, comp.Excludes...)
	buildExcludes = append(buildExcludes, d.opts.ExtraExcludes...)

	testIncludes := make([]string, 0, len(comp.Paths)+len(comp.TestPaths))
	testIncludes = append(testIncludes, comp.Paths...)
	testIncludes = append(testIncludes, comp.TestPaths...)

	testExcludes := make([]string, 0, len(d.config.GlobalTestExcludes)+len(comp.TestExcludes)+len(d.opts.ExtraTestExcludes))
	testExcludes = append(testExcludes, d.config.GlobalTestExcludes...)
	testExcludes = append(testExcludes, comp.TestExcludes...)
	testExcludes = append(testExcludes, d.opts.ExtraTestExcludes...)

	var buildMatched []FileCommitPair
	var testMatched []FileCommitPair
	seenBuild := make(map[string]bool)
	seenTest := make(map[string]bool)

	for _, commit := range commits {
		changedFiles, err := d.git.GetFilesChangedInCommit(commit)
		if err != nil {
			return &componentEvalState{
				status:          statusGitOperationFailed,
				baseSHA:         effectiveBaseSHA,
				rawBuildChanged: hasBuild,
				rawTestChanged:  true,
			}, nil
		}

		for _, file := range changedFiles {
			key := commit + ":" + file
			if hasBuild && !seenBuild[key] {
				matched, err := MatchPaths(file, comp.Paths, buildExcludes)
				if err != nil {
					return nil, fmt.Errorf("error matching paths: %w", err)
				}
				if matched {
					seenBuild[key] = true
					buildMatched = append(buildMatched, FileCommitPair{File: file, Commit: commit})
				}
			}

			if len(testIncludes) > 0 && !seenTest[key] {
				matched, err := MatchPaths(file, testIncludes, testExcludes)
				if err != nil {
					return nil, fmt.Errorf("error matching test paths: %w", err)
				}
				if matched {
					seenTest[key] = true
					testMatched = append(testMatched, FileCommitPair{File: file, Commit: commit})
				}
			}
		}
	}

	rawBuildChanged := len(buildMatched) > 0
	rawTestChanged := rawBuildChanged || len(testMatched) > 0

	return &componentEvalState{
		status:          statusEvaluated,
		baseSHA:         effectiveBaseSHA,
		buildFiles:      buildMatched,
		testFiles:       testMatched,
		rawBuildChanged: rawBuildChanged,
		rawTestChanged:  rawTestChanged,
	}, nil
}

func collectTriggeredDeps(deps []string, isTriggered func(string) bool) []string {
	triggered := []string{}
	seen := make(map[string]bool)
	for _, dep := range deps {
		if !seen[dep] && isTriggered(dep) {
			seen[dep] = true
			triggered = append(triggered, dep)
		}
	}
	return triggered
}

func capFilePairs(pairs []FileCommitPair) ([]FileCommitPair, int, bool) {
	total := len(pairs)
	if total == 0 {
		return []FileCommitPair{}, 0, false
	}
	if total > maxReasonItems {
		return pairs[:maxReasonItems], total, true
	}
	return pairs, total, false
}

func capStrings(items []string) ([]string, int) {
	total := len(items)
	if total == 0 {
		return []string{}, 0
	}
	if total > maxReasonItems {
		return slices.Clone(items[:maxReasonItems]), total
	}
	return slices.Clone(items), total
}

func nonNilStrings(items []string) []string {
	if len(items) == 0 {
		return []string{}
	}
	return items
}
