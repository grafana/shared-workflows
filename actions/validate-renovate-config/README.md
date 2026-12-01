# validate-renovate-config

Validates JSON and JSON5 Renovate configuration files using [renovate-config-validator](https://docs.renovatebot.com/config-validation/) and rejects top-level `enabled: false`, `force.enabled: false`, or direct references to the `:disableRenovate` preset. Scoped disabling through package rules or update-type settings is allowed. The policy checks the supplied file; it does not resolve inherited presets or detect catch-all disabling rules.

## Inputs

<!-- BEGIN_INPUTS -->

| Name   | Type   | Required | Default         | Description                                                          |
| ------ | ------ | -------- | --------------- | -------------------------------------------------------------------- |
| `path` | String | No       | `renovate.json` | Path to the Renovate config file to validate (e.g., 'renovate.json') |

<!-- END_INPUTS -->

## Example workflow

<!-- x-release-please-start-version -->

```yaml
name: Validate Renovate Config

on:
  pull_request:
    paths:
      - "renovate.json"
  push:
    branches:
      - main
    paths:
      - "renovate.json"

jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v4
        with:
          persist-credentials: false
      - name: Validate Renovate Config
        uses: grafana/shared-workflows/actions/validate-renovate-config@validate-renovate-config/v0.1.4
```

## Validating multiple files

To validate multiple config files, call the action multiple times:

```yaml
- name: Validate main config
  uses: grafana/shared-workflows/actions/validate-renovate-config@validate-renovate-config/v0.1.4
  with:
    path: renovate.json

- name: Validate preset
  uses: grafana/shared-workflows/actions/validate-renovate-config@validate-renovate-config/v0.1.4
  with:
    path: presets/default.json
```

<!-- x-release-please-end-version -->

## Shared policy CLI

The action and the Kubernetes Renovate webhook listener consume the same checked-in
`dist/policy.cjs` bundle. `validatePolicy()` remains the single policy implementation;
the CLI adds parsing and a transport contract. The validation action still runs
`renovate-config-validator` first and fails on repository-wide disabling. Consumers
of the JSON protocol decide how to report findings; the listener only warns.

Build and test with Node 24:

```sh
npm ci --ignore-scripts
npm run build
npm test
```

Run `node dist/policy.cjs --metadata` for protocol version 1, the supported config
precedence, 1 MiB limit, and checker version. Send one JSON object on stdin:

```json
{ "filename": "renovate.json5", "contents": "{enabled:false}" }
```

The response contains `status` (`allowed`, `disabled`, or `invalid`), `reasonCodes`,
and `checkerVersion`. Disabled reasons are `ROOT_DISABLED`, `FORCE_DISABLED`, and
`DISABLE_PRESET`; all matching reasons are returned in that order. Invalid results
cover parsing, root shape, policy field types, encoding/size safeguards supplied by
the consumer, and invalid input. No source text or parse-error excerpts are returned.
`package.json` uses its `renovate` property; an absent property returns
`NO_REPOSITORY_CONFIG`, instructing the listener to use its trusted global defaults.

`allowed` is a policy result, not full Renovate schema validation. JSON/JSONC/JSON5
are parsed without evaluating JavaScript. Parsing preserves the original action's
JSON5 support for `.json` files. Scoped exclusions are allowed; inherited preset
resolution and catch-all disabling detection remain outside this checker's scope.
The full validator remains in the action. `--file PATH` is the action adapter: it
preserves a nonzero exit status and the policy error message. The stdin protocol
exits zero for all three inspection results and exits 2 for protocol/runtime errors.

### Distribution

Follow the existing checked-in action bundle and component tag conventions; there
is no npm publication. The existing `validate-renovate-config/v*` release process
can carry this artifact. `checkerVersion` is protocol major `1` plus the SHA-256 of
sources, build script, package manifest, and dependency lock. It changes whenever
the implementation changes, even before a release tag exists. CI rebuilds and checks
bundle drift. `dist/SHA256SUMS` covers the standalone script and JSON5 license.

The listener vendors these exact files, checks their hashes during image build,
and uses a digest-pinned Node image. Updating the listener requires a reviewed
checker commit in its provenance file and matching bundle/checksums. No event-time
network download, dependency installation, repository checkout, or repository code
execution is needed. Publishing a release is separate from this change.
