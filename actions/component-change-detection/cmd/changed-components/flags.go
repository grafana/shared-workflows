package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

type stringListFlag []string

func (s *stringListFlag) String() string {
	return strings.Join(*s, ",")
}

func (s *stringListFlag) Set(val string) error {
	trimmed := strings.TrimSpace(val)
	if trimmed != "" {
		*s = append(*s, trimmed)
	}
	return nil
}

type detectOptions struct {
	configPath       string
	tagsPath         string
	baseSHA          string
	target           string
	excludes         stringListFlag
	testExcludes     stringListFlag
	overridesPath    string
	overridesOutcome string
	forceAll         bool
	forceComponents  string
	outputPath       string
	githubOutputPath string
	verbose          bool
}

func parseDetectFlags(args []string) (detectOptions, error) {
	fs := flag.NewFlagSet("detect", flag.ContinueOnError)
	var opts detectOptions
	fs.StringVar(&opts.configPath, "config", ".component-deps.yaml", "path to component dependency YAML file")
	fs.StringVar(&opts.tagsPath, "tags", "", "path to component-tags JSON file")
	fs.StringVar(&opts.baseSHA, "base-sha", "", "single baseline commit SHA (alternative to --tags)")
	fs.StringVar(&opts.target, "target", "HEAD", "target git ref to compare against")
	fs.Var(&opts.excludes, "exclude", "extra glob pattern to exclude from build path matching (repeatable)")
	fs.Var(&opts.testExcludes, "test-exclude", "extra glob pattern to exclude from test path matching (repeatable)")
	fs.StringVar(&opts.overridesPath, "overrides", "", "optional path to external overrides JSON file")
	fs.StringVar(&opts.overridesOutcome, "overrides-outcome", "", "outcome of the external overrides pre-step (fails open if non-empty and not 'success')")
	fs.BoolVar(&opts.forceAll, "force-all", false, "force all components to run")
	fs.StringVar(&opts.forceComponents, "force-components", "", "comma-separated list of components to force")
	fs.StringVar(&opts.outputPath, "output", "", "path to write DetectionResult JSON (stdout if empty)")
	fs.StringVar(&opts.githubOutputPath, "github-output", os.Getenv("GITHUB_OUTPUT"), "path to GITHUB_OUTPUT file")
	fs.BoolVar(&opts.verbose, "verbose", false, "enable verbose logging")
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if opts.tagsPath != "" && opts.baseSHA != "" {
		return opts, fmt.Errorf("--tags and --base-sha are mutually exclusive")
	}
	return opts, nil
}

type formatPreviewOptions struct {
	resultsPath         string
	testResultsPath     string
	testOutcome         string
	tagsPath            string
	marker              string
	title               string
	baselineSHA         string
	baselineSourceLabel string
	baselineSourceURL   string
	baselineHeadSHA     string
	testBaselineSHA     string
	testBaselineLabel   string
	detailsLink         string
	outputPath          string
}

func parseFormatPreviewFlags(args []string) (formatPreviewOptions, error) {
	fs := flag.NewFlagSet("format-preview", flag.ContinueOnError)
	var opts formatPreviewOptions
	fs.StringVar(&opts.resultsPath, "results", "", "path to build DetectionResult JSON")
	fs.StringVar(&opts.testResultsPath, "test-results", "", "path to optional test DetectionResult JSON")
	fs.StringVar(&opts.testOutcome, "test-outcome", "", "outcome of the test detection step")
	fs.StringVar(&opts.tagsPath, "tags", "", "optional path to baseline component-tags.json for digest display")
	fs.StringVar(&opts.marker, "marker", "", "HTML comment marker for PR comment deduplication")
	fs.StringVar(&opts.title, "title", "Deployment preview", "markdown heading title")
	fs.StringVar(&opts.baselineSHA, "baseline-sha", "", "build baseline commit SHA")
	fs.StringVar(&opts.baselineSourceLabel, "baseline-source-label", "", "human-readable baseline source label")
	fs.StringVar(&opts.baselineSourceURL, "baseline-source-url", "", "optional URL for baseline source link")
	fs.StringVar(&opts.baselineHeadSHA, "baseline-head-sha", "", "optional baseline workflow head SHA")
	fs.StringVar(&opts.testBaselineSHA, "test-baseline-sha", "", "optional test baseline commit SHA")
	fs.StringVar(&opts.testBaselineLabel, "test-baseline-label", "PR base", "label for test baseline")
	fs.StringVar(&opts.detailsLink, "details-link", "", "markdown link to workflow details")
	fs.StringVar(&opts.outputPath, "output", "", "path to write markdown output (stdout if empty)")
	if err := fs.Parse(args); err != nil {
		return opts, err
	}
	if opts.resultsPath == "" {
		return opts, fmt.Errorf("--results is required")
	}
	return opts, nil
}
