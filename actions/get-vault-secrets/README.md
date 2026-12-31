# get-vault-secrets

> [!NOTE]
> If you are at Grafana Labs, follow these steps in the [internal documentation](https://enghub.grafana-ops.net/docs/default/component/deployment-tools/platform/continuous-integration/#vault-storing-your-secrets) for Vault instructions and best practices.

From a `grafana/` org repository, get a secret from the Grafana vault instance.
The secret format is defined here: <https://github.com/hashicorp/vault-action>

The action selects the open role when every repository path starts with `open/`
or when only common secrets are requested. A mixed request uses the prod role.
For v1, a prod-tier job in the `secrets-prod` GitHub Environment uses the release
role. Common secrets are supported on v1 only.

For a CI gates operation, set `operation` and `operation_secrets`. This only works
inside the operation's blessed workflow. The action uses the operation's shared
role on `main` and `master` of a `grafana` repository, and the repository's own
role everywhere else.

## Examples

To access the secrets, you need to read from the JSON `secrets` output of the action: `${{ fromJSON(steps.get-secrets.outputs.secrets).SECRET1 }}`.

_Secrets are no longer automatically exposed as environment variables, as these are accessible to all steps and can easily be leaked by malicious code. Instead, secrets should be exposed as environment variables only to the trusted steps that require them._

<!-- x-release-please-start-version -->

```yaml
name: CI
on:
  pull_request:

# These permissions are needed to assume roles from Github's OIDC.
permissions:
  contents: read
  id-token: write

jobs:
  build:
    runs-on: ubuntu-latest

    steps:
      - id: get-secrets
        uses: grafana/shared-workflows/actions/get-vault-secrets@get-vault-secrets/v2.2.1
        with:
          # Secrets placed in the ci/common/<path> path in Vault
          common_secrets: |
            SECRET1=test-secret:testing
          # Secrets placed in the ci/repo/grafana/<repo>/<path> path in Vault
          repo_secrets: |
            SECRET2=test-secret:key1

      # Use the secrets from the JSON output in the env block
      - name: echo
        env:
          ENVVAR1: ${{ fromJSON(steps.get-secrets.outputs.secrets).SECRET1 }}
          ENVVAR2: ${{ fromJSON(steps.get-secrets.outputs.secrets).SECRET2 }}
        run: |
          echo "$ENVVAR1"
          echo "${ENVVAR2}"
```

<!-- x-release-please-end-version -->

In a blessed workflow, read the secrets of its operation. These come from the
`ci/operations/<operation>/<path>` path in Vault. The job must set the
operation's `environment`, or Vault refuses the login:

```yaml
jobs:
  publish:
    runs-on: ubuntu-latest
    environment: publish_artifact # The environment in the operation's catalog entry
    permissions:
      id-token: write
    steps:
      - id: get-secrets
        uses: grafana/shared-workflows/actions/get-vault-secrets@<commit SHA>
        with:
          operation: publish_artifact
          operation_secrets: |
            TOKEN=registry:token
```

For an operation on the dev Vault, also set `vault_instance: dev`. The default,
`ops`, is the instance the catalog calls `prod`.

## Inputs

<!-- BEGIN_INPUTS -->

| Name                | Type    | Required | Default | Description                                                                                                                                                                                                                                                            |
| ------------------- | ------- | -------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `common_secrets`    | String  | No       |         | Common secrets mapping. Only Grafana Labs employees can list these secrets in Vault. These secrets are stored in the `ci/data/common/<secret path>` path in Vault. Ex: `repo_secrets: \| ENVVAR1=secretpath:key ENVVAR2=secretpath:key2`                               |
| `ignore_missing`    | Boolean | No       | `false` | When set to true, prevents the action from failing when a secret does not exist.                                                                                                                                                                                       |
| `operation`         | String  | No       |         | CI gates operation to read secrets for, as named in its catalog entry. Only works inside the operation's blessed workflow. Requires `operation_secrets`, and cannot be combined with `repo_secrets`, `common_secrets` or `version: v2`.                                |
| `operation_secrets` | String  | No       |         | Operation secrets mapping. Only Grafana Labs employees can list these secrets in Vault. These secrets are stored in the `ci/data/operations/<operation>/<secret path>` path in Vault. Ex: `operation_secrets: \| ENVVAR1=secretpath:key ENVVAR2=secretpath:key2`       |
| `repo_secrets`      | String  | No       |         | Repository-specific secret mapping. Only Grafana Labs employees can list these secrets in Vault. These secrets are stored in the `ci/data/repo/grafana/<repo name>/<secret path>` path in Vault. Ex: `repo_secrets: \| ENVVAR1=secretpath:key ENVVAR2=secretpath:key2` |
| `vault_instance`    | String  | No       | `ops`   | The Vault instance to use (`dev` or `ops`). Defaults to `ops`.                                                                                                                                                                                                         |
| `version`           | String  | No       | `v1`    | Vault schema version. `v1` (default) reads from the shared `ci` mount. `v2` reads from the per-org `ci-<owner>` mount.                                                                                                                                                 |

<!-- END_INPUTS -->

## Outputs

<!-- BEGIN_OUTPUTS -->

| Name      | Description                            |
| --------- | -------------------------------------- |
| `secrets` | JSON object containing all the secrets |

<!-- END_OUTPUTS -->
