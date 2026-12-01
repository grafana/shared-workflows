# get-vault-secrets

> [!NOTE]
> If you are at Grafana Labs, follow these steps in the [internal documentation](https://enghub.grafana-ops.net/docs/default/component/deployment-tools/platform/continuous-integration/#vault-storing-your-secrets) for Vault instructions and best practices.

From a `grafana/` org repository, get a secret from the Grafana vault instance.
The secret format is defined here: <https://github.com/hashicorp/vault-action>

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
        uses: grafana/shared-workflows/actions/get-vault-secrets@get-vault-secrets/v2.1.0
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

## Inputs

<!-- BEGIN_INPUTS -->

| Name             | Type    | Required | Default | Description                                                                                                                                                                                                                                                            |
| ---------------- | ------- | -------- | ------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `common_secrets` | String  | No       |         | Common secrets mapping. Only Grafana Labs employees can list these secrets in Vault. These secrets are stored in the `ci/data/common/<secret path>` path in Vault. Ex: `repo_secrets: \| ENVVAR1=secretpath:key ENVVAR2=secretpath:key2`                               |
| `ignore_missing` | Boolean | No       | `false` | When set to true, prevents the action from failing when a secret does not exist.                                                                                                                                                                                       |
| `repo_secrets`   | String  | No       |         | Repository-specific secret mapping. Only Grafana Labs employees can list these secrets in Vault. These secrets are stored in the `ci/data/repo/grafana/<repo name>/<secret path>` path in Vault. Ex: `repo_secrets: \| ENVVAR1=secretpath:key ENVVAR2=secretpath:key2` |
| `vault_instance` | String  | No       | `ops`   | The Vault instance to use (`dev` or `ops`). Defaults to `ops`.                                                                                                                                                                                                         |
| `version`        | String  | No       | `v1`    | Version of the vault-secrets schema to use. Valid values are `v1` or `v2`. `v1` (default) reads from the shared `ci` mount using the `vault-github-actions` role. `v2` reads from a per-org `ci-<owner>` mount using the `ci-<owner>` role.                            |

<!-- END_INPUTS -->

## Cloud credential warnings

After the action reads the secrets, it checks each value for a static cloud
provider credential and writes a warning to the workflow log for each match.
The action detects these types:

- AWS access key ID and secret access key
- GCP service account key and API key
- Azure storage and Service Bus connection strings, storage account keys, and client secrets

The warning contains the output variable name and the credential type only. The
action never prints a secret value. The check is advisory, so it never fails the
workflow. If you get a warning, replace the static credential with OIDC and
short-lived credentials.

## Outputs

<!-- BEGIN_OUTPUTS -->

| Name      | Description                            |
| --------- | -------------------------------------- |
| `secrets` | JSON object containing all the secrets |

<!-- END_OUTPUTS -->
