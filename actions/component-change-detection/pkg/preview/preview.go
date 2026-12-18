// Package preview renders markdown pull request preview comments from detection results.
package preview

import (
	"fmt"
	"strings"

	"github.com/grafana/shared-workflows/actions/component-change-detection/pkg/changedetector"
)

const (
	defaultMarker    = "<!-- component-change-detection:preview -->"
	defaultTitle     = "Deployment preview"
	maxCommentLength = 60000
)

// Options configures markdown rendering for a deployment and test preview comment.
type Options struct {
	BuildResults        *changedetector.DetectionResult
	TestResults         *changedetector.DetectionResult
	BaselineTags        map[string]changedetector.TagMeta
	Marker              string
	Title               string
	BaselineSHA         string
	BaselineSourceLabel string
	BaselineSourceURL   string
	BaselineHeadSHA     string
	TestBaselineSHA     string
	TestBaselineLabel   string
	DetailsLink         string
}

type previewRow struct {
	component string
	decision  string
	mode      string
	reason    string
}

// Format renders a markdown comment summarizing build/deploy and test decisions.
func Format(opts Options) string {
	marker := opts.Marker
	if marker == "" {
		marker = defaultMarker
	}
	title := opts.Title
	if title == "" {
		title = defaultTitle
	}
	testBaselineLabel := opts.TestBaselineLabel
	if testBaselineLabel == "" {
		testBaselineLabel = "PR base"
	}

	baselineShort := shortSHA(opts.BaselineSHA, 7)
	testBaselineShort := shortSHA(opts.TestBaselineSHA, 7)
	headShort := shortSHA(opts.BaselineHeadSHA, 7)

	baselineSource := opts.BaselineSourceLabel
	if baselineSource == "" {
		baselineSource = "baseline"
	}
	if opts.BaselineSourceURL != "" {
		baselineSource = fmt.Sprintf("[%s](%s)", baselineSource, opts.BaselineSourceURL)
	}

	var metaParts []string
	if testBaselineShort != "" {
		metaParts = append(metaParts, fmt.Sprintf("Build baseline: `%s` (%s)", baselineShort, baselineSource))
		metaParts = append(metaParts, fmt.Sprintf("Test baseline: `%s` (%s)", testBaselineShort, testBaselineLabel))
	} else {
		metaParts = append(metaParts, fmt.Sprintf("Baseline: `%s` (%s)", baselineShort, baselineSource))
	}
	if headShort != "" {
		metaParts = append(metaParts, fmt.Sprintf("Baseline head: `%s`", headShort))
	}
	if opts.DetailsLink != "" {
		metaParts = append(metaParts, fmt.Sprintf("Logs: %s", opts.DetailsLink))
	}

	var buildRows, skipBuildRows []previewRow
	if opts.BuildResults != nil {
		for _, comp := range opts.BuildResults.DeployableComponents {
			decision, ok := opts.BuildResults.Components[comp]
			if !ok {
				continue
			}
			mode := resolveMode(decision.DryRun)
			reasonText := formatScopeReason(decision, "build")
			if decision.Detected.Build {
				buildRows = append(buildRows, previewRow{
					component: comp,
					decision:  "Build",
					mode:      mode,
					reason:    reasonText,
				})
				continue
			}

			digest := decision.BaselineDigest
			if tagMeta, hasTag := opts.BaselineTags[comp]; hasTag && tagMeta.Digest != "" {
				digest = tagMeta.Digest
			}
			decisionLabel := "Skip and reuse baseline digest"
			if shortDigest := formatShortDigest(digest); shortDigest != "" {
				decisionLabel = fmt.Sprintf("Skip and reuse baseline digest (%s)", inlineCode(shortDigest))
			}
			skipBuildRows = append(skipBuildRows, previewRow{
				component: comp,
				decision:  decisionLabel,
				mode:      mode,
				reason:    reasonText,
			})
		}
	}

	testSource := opts.BuildResults
	if opts.TestResults != nil {
		testSource = opts.TestResults
	}

	var runTestRows, skipTestRows []previewRow
	if testSource != nil {
		for _, comp := range testSource.ComponentOrder {
			decision, ok := testSource.Components[comp]
			if !ok {
				continue
			}
			mode := resolveMode(decision.DryRun)
			reasonText := formatScopeReason(decision, "test")
			if decision.Detected.Test {
				runTestRows = append(runTestRows, previewRow{
					component: comp,
					decision:  "Run tests",
					mode:      mode,
					reason:    reasonText,
				})
			} else {
				skipTestRows = append(skipTestRows, previewRow{
					component: comp,
					decision:  "Skip tests",
					mode:      mode,
					reason:    reasonText,
				})
			}
		}
	}

	buildHeading := "### Build and deploy decisions"
	testHeading := "### Test decisions"
	if testBaselineShort != "" {
		buildHeading = "### Build and deploy decisions (vs baseline)"
		testHeading = fmt.Sprintf("### Test decisions (vs %s)", testBaselineLabel)
	}

	showMode := hasAnyDryRun(opts.BuildResults) || hasAnyDryRun(testSource)

	lines := []string{
		marker,
		"## " + title,
		"",
		strings.Join(metaParts, " · "),
		"",
		buildHeading,
		"",
	}
	lines = append(lines, formatDecisionTableBlock("Build", buildRows, true, showMode)...)
	lines = append(lines, "")
	lines = append(lines, formatDecisionTableBlock("Skip and reuse baseline digest", skipBuildRows, false, showMode)...)
	lines = append(lines, "", testHeading, "")
	lines = append(lines, formatDecisionTableBlock("Run tests", runTestRows, true, showMode)...)
	lines = append(lines, "")
	lines = append(lines, formatDecisionTableBlock("Skip tests", skipTestRows, false, showMode)...)

	fullMarkdown := strings.Join(lines, "\n")
	if len(fullMarkdown) <= maxCommentLength {
		return fullMarkdown
	}
	return fullMarkdown[:maxCommentLength-120] + "\n\n... *(truncated, see workflow step summary for full details)*"
}

func formatScopeReason(decision changedetector.ComponentDecision, phase string) string {
	if phase == "build" {
		if !decision.Detected.Build {
			return "No matching build changes"
		}
		if text := formatTriggerParts(decision.Reasons.Build); text != "" {
			return text
		}
		return "Changed"
	}

	if !decision.Detected.Test {
		return "No matching test changes"
	}
	if decision.Detected.Build {
		if buildDetails := formatTriggerParts(decision.Reasons.Build); buildDetails != "" {
			return fmt.Sprintf("Build changed (%s)", buildDetails)
		}
		return "Build changed"
	}
	if text := formatTriggerParts(decision.Reasons.Test); text != "" {
		return text
	}
	return "Changed"
}

func formatTriggerParts(scope changedetector.ScopeReason) string {
	var parts []string

	if len(scope.Files) > 0 {
		limit := min(len(scope.Files), 5)
		shown := make([]string, 0, limit)
		for _, item := range scope.Files[:limit] {
			commitShort := shortSHA(item.Commit, 7)
			if commitShort != "" {
				shown = append(shown, fmt.Sprintf("%s (%s)", inlineCode(item.File), inlineCode(commitShort)))
			} else {
				shown = append(shown, inlineCode(item.File))
			}
		}
		total := scope.FilesTotal
		if total == 0 {
			total = len(scope.Files)
		}
		suffix := ""
		if total > 5 {
			suffix = fmt.Sprintf(" (+%d more)", total-5)
		}
		parts = append(parts, fmt.Sprintf("files: %s%s", strings.Join(shown, ", "), suffix))
	}

	if len(scope.Dependencies) > 0 {
		deps := make([]string, 0, len(scope.Dependencies))
		for _, dep := range scope.Dependencies {
			deps = append(deps, inlineCode(dep))
		}
		parts = append(parts, fmt.Sprintf("upstream: %s", strings.Join(deps, ", ")))
	}

	if scope.ExternalError != "" {
		parts = append(parts, fmt.Sprintf("external override failed (%s)", scope.ExternalError))
	} else if len(scope.External) > 0 {
		limit := min(len(scope.External), 5)
		shown := make([]string, 0, limit)
		for _, entry := range scope.External[:limit] {
			shown = append(shown, inlineCode(entry))
		}
		total := scope.ExternalTotal
		if total == 0 {
			total = len(scope.External)
		}
		suffix := ""
		if total > 5 {
			suffix = fmt.Sprintf(" (+%d more)", total-5)
		}
		label := scope.ExternalSource
		if label == "" {
			label = "external"
		}
		parts = append(parts, fmt.Sprintf("%s: %s%s", label, strings.Join(shown, ", "), suffix))
	}

	if len(parts) > 0 {
		return strings.Join(parts, "; ")
	}
	return scope.Reason
}

func resolveMode(dryRun bool) string {
	if dryRun {
		return "Dry-Run (still running)"
	}
	return "Active"
}

func formatShortDigest(digest string) string {
	if digest == "" || digest == "preview" || digest == "baseline" {
		return ""
	}
	if strings.HasPrefix(digest, "sha256:") {
		rest := digest[len("sha256:"):]
		if len(rest) > 12 {
			rest = rest[:12]
		}
		return "sha256:" + rest
	}
	if len(digest) > 12 {
		return digest[:12]
	}
	return digest
}

func escapeMarkdownTableCell(text string) string {
	text = strings.ReplaceAll(text, "|", `\|`)
	text = strings.ReplaceAll(text, "\r\n", " ")
	text = strings.ReplaceAll(text, "\n", " ")
	return text
}

func inlineCode(value string) string {
	if strings.Contains(value, "`") {
		return fmt.Sprintf("`` %s ``", value)
	}
	return fmt.Sprintf("`%s`", value)
}

func hasAnyDryRun(results *changedetector.DetectionResult) bool {
	if results == nil {
		return false
	}
	for _, decision := range results.Components {
		if decision.DryRun {
			return true
		}
	}
	return false
}

func formatDecisionTableBlock(summaryLabel string, rows []previewRow, openByDefault, showMode bool) []string {
	count := len(rows)
	openAttr := ""
	if openByDefault && count > 0 {
		openAttr = " open"
	}
	plural := "s"
	if count == 1 {
		plural = ""
	}
	header := fmt.Sprintf("<details%s><summary>%s (%d component%s)</summary>", openAttr, summaryLabel, count, plural)
	if count == 0 {
		return []string{header, "", "None", "", "</details>"}
	}
	var lines []string
	if showMode {
		lines = []string{
			header,
			"",
			"| Component | Decision | Mode | Reason |",
			"| :--- | :--- | :--- | :--- |",
		}
		for _, row := range rows {
			lines = append(lines, fmt.Sprintf(
				"| %s | %s | %s | %s |",
				escapeMarkdownTableCell(inlineCode(row.component)),
				escapeMarkdownTableCell(row.decision),
				escapeMarkdownTableCell(row.mode),
				escapeMarkdownTableCell(row.reason),
			))
		}
	} else {
		lines = []string{
			header,
			"",
			"| Component | Decision | Reason |",
			"| :--- | :--- | :--- |",
		}
		for _, row := range rows {
			lines = append(lines, fmt.Sprintf(
				"| %s | %s | %s |",
				escapeMarkdownTableCell(inlineCode(row.component)),
				escapeMarkdownTableCell(row.decision),
				escapeMarkdownTableCell(row.reason),
			))
		}
	}
	lines = append(lines, "", "</details>")
	return lines
}

func shortSHA(sha string, n int) string {
	if len(sha) <= n {
		return sha
	}
	return sha[:n]
}
