package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-kit/log"
	"github.com/go-kit/log/level"

	"github.com/grafana/shared-workflows/actions/component-change-detection/pkg/changedetector"
	"github.com/grafana/shared-workflows/actions/component-change-detection/pkg/preview"
)

const (
	subcmdDetect        = "detect"
	subcmdFormatPreview = "format-preview"
	subcmdHelp          = "help"

	outcomeSuccess = "success"

	failOpenBaselineTagsUnavailable     = "baseline_tags_unavailable"
	failOpenNoBaselineProvided          = "no_baseline_provided"
	failOpenExternalOverridesFailed     = "external_overrides_failed"
	failOpenExternalOverridesUnreadable = "external_overrides_unreadable"
)

func main() {
	if len(os.Args) > 1 && !strings.HasPrefix(os.Args[1], "-") {
		if err := dispatchSubcommand(os.Args[1], os.Args[2:]); err != nil {
			_, _ = fmt.Fprintf(os.Stderr, "changed-components %s: %v\n", os.Args[1], err)
			os.Exit(1)
		}
		return
	}

	if err := runDetect(os.Args[1:]); err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "changed-components: %v\n", err)
		os.Exit(1)
	}
}

func dispatchSubcommand(cmd string, args []string) error {
	switch cmd {
	case subcmdDetect:
		return runDetect(args)
	case subcmdFormatPreview:
		return runFormatPreview(args)
	case subcmdHelp:
		printUsage()
		return nil
	default:
		printUsage()
		return fmt.Errorf("unknown subcommand %q", cmd)
	}
}

func printUsage() {
	_, _ = fmt.Fprintln(os.Stderr, `Usage:
  changed-components detect [--config .component-deps.yaml] (--tags <path> | --base-sha <sha>) [flags]
  changed-components format-preview --results <path> [flags]`)
}

func runDetect(args []string) error {
	opts, err := parseDetectFlags(args)
	if err != nil {
		return err
	}

	logger := log.NewLogfmtLogger(log.NewSyncWriter(os.Stderr))
	if !opts.verbose {
		logger = level.NewFilter(logger, level.AllowNone())
	}

	cfg, err := changedetector.LoadConfig(opts.configPath)
	if err != nil {
		return fmt.Errorf("loading config %s: %w", opts.configPath, err)
	}
	level.Info(logger).Log("msg", "configuration loaded", "components", len(cfg.Components))

	detectorOpts := changedetector.DetectorOptions{
		ExtraExcludes:     opts.excludes,
		ExtraTestExcludes: opts.testExcludes,
		ForceAll:          opts.forceAll,
		ForceComponents:   splitCSV(opts.forceComponents),
	}

	var tagMeta map[string]changedetector.TagMeta
	switch {
	case opts.baseSHA != "":
		tagMeta = changedetector.BuildTagsFromBaseSHA(cfg, opts.baseSHA)
	case opts.tagsPath != "":
		loaded, loadErr := changedetector.LoadTagsWithMeta(opts.tagsPath)
		if loadErr != nil {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: could not load tags %s (%v); failing open\n", opts.tagsPath, loadErr)
			detectorOpts.FailOpenReason = failOpenBaselineTagsUnavailable
		} else {
			tagMeta = loaded
		}
	default:
		detectorOpts.FailOpenReason = failOpenNoBaselineProvided
	}

	if detectorOpts.FailOpenReason == "" {
		if opts.overridesOutcome != "" && opts.overridesOutcome != outcomeSuccess {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: external overrides step had outcome %q; failing open\n", opts.overridesOutcome)
			detectorOpts.FailOpenReason = failOpenExternalOverridesFailed
		} else if opts.overridesPath != "" {
			overrides, ovErr := changedetector.LoadExternalOverrides(opts.overridesPath)
			if ovErr != nil {
				_, _ = fmt.Fprintf(os.Stderr, "Warning: could not load overrides %s (%v); failing open\n", opts.overridesPath, ovErr)
				detectorOpts.FailOpenReason = failOpenExternalOverridesUnreadable
			} else {
				detectorOpts.Overrides = overrides
			}
		}
	}

	detector := changedetector.NewDetector(cfg, tagMeta, opts.target, detectorOpts)
	result, err := detector.Detect()
	if err != nil {
		return fmt.Errorf("detecting changes: %w", err)
	}

	encoded, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Errorf("marshalling detection result: %w", err)
	}

	if err := writeOutput(opts.outputPath, append(encoded, '\n')); err != nil {
		return err
	}

	if opts.githubOutputPath != "" {
		changedBuild := collectChanged(result.DeployableComponents, result.BuildChanges)
		changedTest := collectChanged(result.ComponentOrder, result.TestChanges)
		lines := []string{
			fmt.Sprintf("changes_json=%s", mustMarshalJSON(result.BuildChanges)),
			fmt.Sprintf("build_changes_json=%s", mustMarshalJSON(result.BuildChanges)),
			fmt.Sprintf("test_changes_json=%s", mustMarshalJSON(result.TestChanges)),
			fmt.Sprintf("deploy_changes_json=%s", mustMarshalJSON(result.DeployChanges)),
			fmt.Sprintf("components_json=%s", mustMarshalJSON(result.ComponentOrder)),
			fmt.Sprintf("deployable_components_json=%s", mustMarshalJSON(result.DeployableComponents)),
			fmt.Sprintf("any_build_changed=%t", len(changedBuild) > 0),
			fmt.Sprintf("any_test_changed=%t", len(changedTest) > 0),
			fmt.Sprintf("changed_build_components_json=%s", mustMarshalJSON(changedBuild)),
			fmt.Sprintf("changed_test_components_json=%s", mustMarshalJSON(changedTest)),
		}
		if opts.outputPath != "" {
			lines = append(lines, fmt.Sprintf("results_file=%s", opts.outputPath))
		}
		if err := appendLines(opts.githubOutputPath, lines); err != nil {
			return fmt.Errorf("writing GITHUB_OUTPUT: %w", err)
		}
	}

	level.Info(logger).Log("msg", "detection complete", "components", len(result.ComponentOrder))
	return nil
}

func runFormatPreview(args []string) error {
	opts, err := parseFormatPreviewFlags(args)
	if err != nil {
		return err
	}

	buildResults, err := readDetectionResult(opts.resultsPath)
	if err != nil {
		return fmt.Errorf("reading %s: %w", opts.resultsPath, err)
	}

	var testResults *changedetector.DetectionResult
	effectiveTestBaselineSHA := ""
	if opts.testResultsPath != "" && (opts.testOutcome == "" || opts.testOutcome == outcomeSuccess) {
		if parsed, readErr := readDetectionResult(opts.testResultsPath); readErr == nil {
			testResults = parsed
			effectiveTestBaselineSHA = opts.testBaselineSHA
		} else {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: could not read test results %s: %v\n", opts.testResultsPath, readErr)
		}
	}

	var baselineTags map[string]changedetector.TagMeta
	if opts.tagsPath != "" {
		if loaded, loadErr := changedetector.LoadTagsWithMeta(opts.tagsPath); loadErr == nil {
			baselineTags = loaded
		} else {
			_, _ = fmt.Fprintf(os.Stderr, "Warning: could not load tags %s: %v\n", opts.tagsPath, loadErr)
		}
	}

	markdown := preview.Format(preview.Options{
		BuildResults:        buildResults,
		TestResults:         testResults,
		BaselineTags:        baselineTags,
		Marker:              opts.marker,
		Title:               opts.title,
		BaselineSHA:         opts.baselineSHA,
		BaselineSourceLabel: opts.baselineSourceLabel,
		BaselineSourceURL:   opts.baselineSourceURL,
		BaselineHeadSHA:     opts.baselineHeadSHA,
		TestBaselineSHA:     effectiveTestBaselineSHA,
		TestBaselineLabel:   opts.testBaselineLabel,
		DetailsLink:         opts.detailsLink,
	})

	return writeOutput(opts.outputPath, []byte(markdown+"\n"))
}

func writeOutput(path string, content []byte) error {
	if path == "" {
		_, err := os.Stdout.Write(content)
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, content, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

func readDetectionResult(path string) (*changedetector.DetectionResult, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var res changedetector.DetectionResult
	if err := json.Unmarshal(raw, &res); err != nil {
		return nil, err
	}
	return &res, nil
}

func splitCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func collectChanged(order []string, changes map[string]bool) []string {
	out := make([]string, 0, len(order))
	for _, comp := range order {
		if changes[comp] {
			out = append(out, comp)
		}
	}
	return out
}

func mustMarshalJSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(raw)
}

func appendLines(path string, lines []string) error {
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.WriteString(strings.Join(lines, "\n") + "\n")
	return err
}
