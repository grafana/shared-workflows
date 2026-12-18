# component-change-detection

This is a composite GitHub Action that determines which components need building, testing, and deploying by analyzing git history, dependency relationships, path globs, and optional external overrides.

<!-- x-release-please-start-version -->

```yaml
name: Build with selective deployment
on:
  push:
    branches:
      - main

jobs:
  build:
    runs-on: ubuntu-latest
    permissions:
      actions: read
      contents: read
    steps:
      - name: Checkout with history
        uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1
        with:
          fetch-depth: 0

      - name: Detect changed components
        id: detect
        uses: grafana/shared-workflows/actions/component-change-detection@component-change-detection/v1.0.2
        with:
          config-file: ".component-deps.yaml"
          previous-tags-source: "deploy-prod.yml"

      - name: Build apiserver (if changed)
        if: fromJSON(steps.detect.outputs.build_changes_json).apiserver == true
        run: make build-apiserver

      - name: Test apiserver (if changed)
        if: fromJSON(steps.detect.outputs.test_changes_json).apiserver == true
        run: make test-apiserver
```

<!-- x-release-please-end-version -->

## Inputs

<!-- BEGIN_INPUTS -->

| Name                   | Type    | Required | Default                | Description                                                                                                      |
| ---------------------- | ------- | -------- | ---------------------- | ---------------------------------------------------------------------------------------------------------------- |
| `base-sha`             | String  | No       |                        | Single baseline commit SHA (mutually exclusive with previous-tags-source and tags-file)                          |
| `config-file`          | String  | No       | `.component-deps.yaml` | Path to component dependencies YAML file                                                                         |
| `excludes`             | String  | No       |                        | Extra glob patterns to exclude from build detection (newline-separated)                                          |
| `force-all`            | Boolean | No       | `false`                | Force all components to build, test, and deploy                                                                  |
| `force-components`     | String  | No       |                        | Comma-separated list of components to force                                                                      |
| `force-rebuild-all`    | Boolean | No       | `false`                | Alias for force-all (kept for backwards compatibility)                                                           |
| `output-file`          | String  | No       |                        | Path to write full DetectionResult JSON                                                                          |
| `overrides-file`       | String  | No       |                        | Optional path to external overrides JSON file                                                                    |
| `overrides-outcome`    | String  | No       |                        | Outcome of external overrides pre-step (fails open if non-empty and not success)                                 |
| `previous-tags-source` | String  | No       |                        | Workflow name to download previous component-tags artifact from (mutually exclusive with tags-file and base-sha) |
| `tags-file`            | String  | No       |                        | Path to component-tags JSON file (mutually exclusive with previous-tags-source and base-sha)                     |
| `target-ref`           | String  | No       | `HEAD`                 | Git ref to compare against                                                                                       |
| `test-excludes`        | String  | No       |                        | Extra glob patterns to exclude from test detection (newline-separated)                                           |

<!-- END_INPUTS -->

## Outputs

<!-- BEGIN_OUTPUTS -->

| Name                         | Description                                                                             |
| ---------------------------- | --------------------------------------------------------------------------------------- |
| `build_changes_json`         | Effective build changes as JSON object                                                  |
| `changed_components_bin`     | Path to the compiled changed-components binary                                          |
| `changes_json`               | Effective build changes as JSON object (e.g., {"apiserver": true, "controller": false}) |
| `components_json`            | List of all components as JSON array (e.g., ["apiserver", "controller"])                |
| `deploy_changes_json`        | Effective deploy changes as JSON object                                                 |
| `deployable_components_json` | List of deployable components as JSON array                                             |
| `results_file`               | Path to full DetectionResult JSON file                                                  |
| `test_changes_json`          | Effective test changes as JSON object                                                   |

<!-- END_OUTPUTS -->

## Configuration File

Create a `.component-deps.yaml` file in your repository root:

```yaml
# Global build exclusions applied to all components
global_excludes:
  - "**/*.test.ts"
  - "docs/**"
  - "**/*.md"

# Global test exclusions applied to all components
global_test_excludes:
  - "docs/**"
  - "**/*.md"

components:
  migrator:
    paths:
      - "database/migrations/**"
    test_paths:
      - "scripts/test-migrations.sh"
    excludes: []
    dependencies: []

  apiserver:
    paths:
      - "cmd/apiserver/**"
    test_paths:
      - "vitest.config.mts"
    excludes:
      - "database/migrations/**"
    dependencies: []
    test_dependencies:
      - migrator
```

### Fields

- `global_excludes`: build-only global exclusions.
- `global_test_excludes`: global exclusions for test detection. Test detection matches `(paths + test_paths)` minus `global_test_excludes`, so test files inside component `paths` still trigger tests.
- `paths`: globs that trigger a build (and tests). Leave empty (`[]`) for test-only components.
- `test_paths`: extra globs outside `paths` that trigger tests without triggering a build.
- `excludes` / `test_excludes`: per-component build and test exclusions.
- `dependencies` / `test_dependencies`: upstream components whose changes propagate to builds or tests.
- `deployable`: defaults to `true` when `paths` is non-empty and `false` when `paths` is empty. Set `deployable: false` for components that build a non-deployable image.
- `dry_run`: defaults to `false`. When `true`, `build_changes_json` and `test_changes_json` stay `true` while raw detected flags are reported in `results_file`. `deploy_changes_json` ignores `dry_run` so selective production deployments remain selective during CI dry-run rollouts.

## Baseline Modes

Provide at most one baseline input (`previous-tags-source`, `tags-file`, or `base-sha`):

- `previous-tags-source`: downloads the `component-tags` artifact from the latest successful run of that workflow on `main`.
- `tags-file`: reads a local `component-tags.json` file directly. Supports both `{"comp": {"commitSHA": "...", "digest": "..."}}` and flat `{"comp": "sha"}` formats.
- `base-sha`: compares every component against a single commit SHA (for example, a pull request base commit).
- None provided (or missing/unreadable tags file): fails open and marks all components as changed.

## CLI Subcommands

The compiled binary (`changed_components_bin`) provides two subcommands:

- `changed-components detect`: computes build, test, and deploy decisions and writes `DetectionResult` JSON plus `$GITHUB_OUTPUT`.
- `changed-components format-preview`: renders a markdown pull request preview comment from one or two `DetectionResult` JSON files.

## Requirements

- **Git history**: Checkout with `fetch-depth: 0` (or enough commits to reach baseline commits).
- **Go**: Installed automatically on binary cache miss via `actions/setup-go`.

## Permissions

```yaml
permissions:
  actions: read # Required only when using previous-tags-source
  contents: read # Checkout code and read git history
```
