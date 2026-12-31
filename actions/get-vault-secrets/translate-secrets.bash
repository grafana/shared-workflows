#!/usr/bin/env bash

# Input env:
# - VERSION => vault-secrets schema version (v1 or v2). Selects the Vault mount:
#     v1 uses the shared `ci` mount; v2 uses a per-org `ci-${REPO_OWNER}` mount.
# - REPO => Repository name (owner/repo)
# - REPO_OWNER => Repository owner/org (only required for v2)
# - COMMON_SECRETS => Common secrets (in the <mount>/data/common/<path> vault path): {{ Env Variable Name }}={{ Secret Path }}:{{ Secret Key }}
# - REPO_SECRETS => Repo secrets (in the <mount>/data/repo/${REPO}/<path> vault path): {{ Env Variable Name }}={{ Secret Path }}:{{ Secret Key }}
# - OPERATION => CI gates operation. Cannot be combined with COMMON_SECRETS or REPO_SECRETS, and needs v1
# - OPERATION_SECRETS => Operation secrets (in the ci/data/operations/${OPERATION}/<path> vault path): {{ Env Variable Name }}={{ Secret Path }}:{{ Secret Key }}
# Output format: "{{ Secret Path }} {{ Secret Key }} | {{ Env Variable Name }}" in the $GITHUB_OUTPUT file

# Check if the REPO environment variable is set
if [ -z "$REPO" ]; then
	echo "Error: REPO environment variable is not set."
	exit 1
fi

# Check if the GITHUB_OUTPUT environment variable is set. It should be set by Github Actions.
if [ -z "$GITHUB_OUTPUT" ]; then
	echo "Error: GITHUB_OUTPUT environment variable is not set."
	exit 1
fi

# Determine the Vault mount from the schema version. Only the mount changes
# between versions; the rest of the secret path is identical.
# - v1 (default): the shared `ci` mount.
# - v2: a per-org `ci-${REPO_OWNER}` mount.
if [ "$VERSION" = "v2" ]; then
	if [ -z "$REPO_OWNER" ]; then
		echo "Error: REPO_OWNER environment variable is not set."
		exit 1
	fi
	MOUNT="ci-${REPO_OWNER}"
else
	MOUNT="ci"
fi

# An operation has its own Vault role, and a login uses one role.
if [ -n "$OPERATION" ] || [ -n "$OPERATION_SECRETS" ]; then
	if [ -z "$OPERATION" ] || [ -z "$OPERATION_SECRETS" ]; then
		echo "Error: operation and operation_secrets must be set together."
		exit 1
	fi
	if [ -n "$COMMON_SECRETS" ] || [ -n "$REPO_SECRETS" ]; then
		echo "Error: operation_secrets cannot be combined with common_secrets or repo_secrets. Use a separate step."
		exit 1
	fi
	if [ "$VERSION" = "v2" ]; then
		echo "Error: operation_secrets are only supported with version v1."
		exit 1
	fi
	if [[ ! $OPERATION =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]]; then
		echo "Error: invalid operation name."
		exit 1
	fi
fi

readonly COMMON_SECRETS GITHUB_OUTPUT MOUNT OPERATION OPERATION_SECRETS REPO REPO_OWNER REPO_SECRETS VERSION

RESULT=""
tier=open
# Mappings are whitespace separated. Treat wildcard selectors literally.
set -f

split_string() {
	local mapping='^([^=]+)=([^=:]+):([^:]+)$'
	if [[ ! $1 =~ $mapping ]]; then
		echo "Invalid secret mapping. Expected NAME=path:key." >&2
		exit 1
	fi
	env_variable_name=${BASH_REMATCH[1]}
	secret_path=${BASH_REMATCH[2]}
	secret_key=${BASH_REMATCH[3]}
}

# Translate the common secrets
if [ -n "$COMMON_SECRETS" ]; then
	for common_secret in $COMMON_SECRETS; do
		split_string "$common_secret"
		RESULT="${RESULT}${MOUNT}/data/common/$secret_path $secret_key | $env_variable_name;"$'\n'
	done
fi

# Translate the repo secrets
if [ -n "$REPO_SECRETS" ]; then
	for repo_secret in $REPO_SECRETS; do
		split_string "$repo_secret"
		if [[ $secret_path != open/* ]]; then
			tier=prod
		fi
		RESULT="${RESULT}${MOUNT}/data/repo/$REPO/$secret_path $secret_key | $env_variable_name;"$'\n'
	done
fi

# Translate the operation secrets
if [ -n "$OPERATION" ]; then
	tier=operation
	for operation_secret in $OPERATION_SECRETS; do
		split_string "$operation_secret"
		RESULT="${RESULT}${MOUNT}/data/operations/$OPERATION/$secret_path $secret_key | $env_variable_name;"$'\n'
	done
	if [ -z "$RESULT" ]; then
		echo "Error: operation_secrets is empty."
		exit 1
	fi
fi

readonly RESULT

# Print the contents of the output file
printf 'Secrets that will be queried from Vault:\n%s' "$RESULT"
printf 'secrets<<EOF\n%sEOF\ntier=%s\n' "$RESULT" "$tier" >>"$GITHUB_OUTPUT"
