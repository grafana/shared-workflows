package changedetector

// ComponentConfig defines change-detection rules for one component.
type ComponentConfig struct {
	Paths            []string `yaml:"paths" json:"paths"`
	Excludes         []string `yaml:"excludes" json:"excludes"`
	Dependencies     []string `yaml:"dependencies" json:"dependencies"`
	TestPaths        []string `yaml:"test_paths,omitempty" json:"test_paths"`
	TestExcludes     []string `yaml:"test_excludes,omitempty" json:"test_excludes"`
	TestDependencies []string `yaml:"test_dependencies,omitempty" json:"test_dependencies"`
	DryRun           bool     `yaml:"dry_run,omitempty" json:"dry_run"`
	Deployable       *bool    `yaml:"deployable,omitempty" json:"deployable,omitempty"`
}

// IsDeployable reports whether this component deploys to production.
// Components with build paths default to deployable unless explicitly set to false.
func (c ComponentConfig) IsDeployable() bool {
	if c.Deployable != nil {
		return *c.Deployable
	}
	return len(c.Paths) > 0
}

// Config holds the parsed component dependency configuration.
type Config struct {
	GlobalExcludes     []string                   `yaml:"global_excludes,omitempty" json:"global_excludes"`
	GlobalTestExcludes []string                   `yaml:"global_test_excludes,omitempty" json:"global_test_excludes"`
	Components         map[string]ComponentConfig `yaml:"components" json:"components"`
	ComponentOrder     []string                   `yaml:"-" json:"component_order,omitempty"`
}

// TagMeta holds the baseline commit SHA and optional artifact digest for a component.
type TagMeta struct {
	CommitSHA string `json:"commitSHA"`
	Digest    string `json:"digest,omitempty"`
}

// FileCommitPair records a matching file and the commit that changed it.
type FileCommitPair struct {
	File   string `json:"file"`
	Commit string `json:"commit"`
}

// ExternalScopeOverride holds one component's override result from an external pre-step.
type ExternalScopeOverride struct {
	Changed bool     `json:"changed"`
	Reasons []string `json:"reasons,omitempty"`
	Error   string   `json:"error,omitempty"`
}

// ExternalOverrides holds build and test overrides produced by a repo-specific pre-step.
type ExternalOverrides struct {
	Source string                           `json:"source,omitempty"`
	Build  map[string]ExternalScopeOverride `json:"build,omitempty"`
	Test   map[string]ExternalScopeOverride `json:"test,omitempty"`
}

// ScopeReason describes why a component's build or test scope changed or did not change.
type ScopeReason struct {
	Reason         string           `json:"reason"`
	Files          []FileCommitPair `json:"files"`
	FilesTotal     int              `json:"files_total"`
	FilesTruncated bool             `json:"files_truncated,omitempty"`
	Dependencies   []string         `json:"dependencies"`
	External       []string         `json:"external"`
	ExternalTotal  int              `json:"external_total"`
	ExternalSource string           `json:"external_source,omitempty"`
	ExternalError  string           `json:"external_error,omitempty"`
}

// ComponentReasons holds build and test change reasons for a component.
type ComponentReasons struct {
	Build ScopeReason `json:"build"`
	Test  ScopeReason `json:"test"`
}

// DetectedFlags holds raw detection outcomes before dry_run or force overrides.
type DetectedFlags struct {
	Build  bool `json:"build"`
	Test   bool `json:"test"`
	Deploy bool `json:"deploy"`
}

// ComponentDecision holds the effective and raw decisions for one component.
type ComponentDecision struct {
	Build          bool             `json:"build"`
	Test           bool             `json:"test"`
	Deploy         bool             `json:"deploy"`
	Detected       DetectedFlags    `json:"detected"`
	DryRun         bool             `json:"dry_run"`
	Deployable     bool             `json:"deployable"`
	BaselineSHA    string           `json:"baseline_sha,omitempty"`
	BaselineDigest string           `json:"baseline_digest,omitempty"`
	Reasons        ComponentReasons `json:"reasons"`
}

// DetectionResult is the complete output emitted by the change detector.
type DetectionResult struct {
	Components           map[string]ComponentDecision `json:"components"`
	ComponentOrder       []string                     `json:"component_order"`
	DeployableComponents []string                     `json:"deployable_components"`
	BuildChanges         map[string]bool              `json:"build_changes"`
	TestChanges          map[string]bool              `json:"test_changes"`
	DeployChanges        map[string]bool              `json:"deploy_changes"`
}
