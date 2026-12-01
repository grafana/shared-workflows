#!/usr/bin/env bash

# Detect long-lived cloud provider credentials in the secrets that Vault
# returned, and write a warning to the workflow log for each one.
#
# The script never prints a secret value. It prints only the name of the
# output variable and the type of credential that it matched.
#
# Input env:
# - SECRETS => JSON object with the secrets: {"ENVVAR1": "value", ...}
# Output: GitHub Actions workflow commands on stdout.

set -euo pipefail

if [ -z "${SECRETS:-}" ]; then
	echo "No secrets to inspect."
	exit 0
fi

if ! printf '%s' "$SECRETS" | jq -e 'type == "object"' >/dev/null 2>&1; then
	echo "::warning title=Cloud credential check skipped::The secrets output is not a JSON object."
	exit 0
fi

# Match a value against an extended regular expression.
value_matches() {
	local value="$1" pattern="$2"
	printf '%s' "$value" | grep -Eq "$pattern"
}

# Return the credential type of a secret, or an empty string.
classify_secret() {
	local name="$1" value="$2"
	local upper_name
	upper_name="$(printf '%s' "$name" | tr '[:lower:]' '[:upper:]')"

	# --- Amazon Web Services ---
	# Access key ID: a fixed prefix and 16 more uppercase alphanumeric characters.
	if value_matches "$value" '(^|[^A-Z0-9])(AKIA|ASIA|ABIA|ACCA|AGPA|AIDA|AIPA|ANPA|ANVA|AROA|APKA)[A-Z0-9]{16}([^A-Z0-9]|$)'; then
		echo "AWS access key ID"
		return
	fi
	# Secret access key: 40 base64 characters. The value alone is ambiguous, so
	# the name must also point to AWS.
	if [[ "$upper_name" == *AWS* || "$upper_name" == *SECRET_ACCESS_KEY* ]] &&
		value_matches "$value" '^[A-Za-z0-9/+=]{40}$'; then
		echo "AWS secret access key"
		return
	fi

	# --- Google Cloud Platform ---
	if value_matches "$value" '"type"[[:space:]]*:[[:space:]]*"(service_account|authorized_user|external_account)"'; then
		echo "GCP service account key"
		return
	fi
	if value_matches "$value" '\.iam\.gserviceaccount\.com' &&
		value_matches "$value" 'BEGIN( RSA)? PRIVATE KEY'; then
		echo "GCP service account key"
		return
	fi
	if value_matches "$value" '^AIza[0-9A-Za-z_-]{35}$'; then
		echo "GCP API key"
		return
	fi

	# --- Microsoft Azure ---
	if value_matches "$value" 'AccountKey=' && value_matches "$value" 'core\.windows\.net'; then
		echo "Azure storage connection string"
		return
	fi
	if value_matches "$value" 'SharedAccessKey=' && value_matches "$value" 'servicebus\.windows\.net'; then
		echo "Azure Service Bus connection string"
		return
	fi
	if value_matches "$value" '^[A-Za-z0-9+/]{86}==$'; then
		echo "Azure storage account key"
		return
	fi
	# Azure AD (Entra ID) application secret. The value alone is ambiguous, so
	# the name must also point to Azure.
	if [[ "$upper_name" == *AZURE* || "$upper_name" == *ARM_* ]] &&
		value_matches "$value" '^[A-Za-z0-9_.~-]{32,44}$'; then
		echo "Azure client secret"
		return
	fi

	echo ""
}

found=0

while IFS= read -r -d '' name && IFS= read -r -d '' value; do
	[ -n "$value" ] || continue

	kind="$(classify_secret "$name" "$value")"
	if [ -n "$kind" ]; then
		found=$((found + 1))
		echo "::warning title=Cloud credential detected::The secret ${name} looks like a ${kind}. Use OIDC and short-lived credentials instead of a static cloud credential."
	fi
done < <(printf '%s' "$SECRETS" | jq -j 'to_entries[] | (.key, "\u0000", (.value | tostring), "\u0000")')

if [ "$found" -eq 0 ]; then
	echo "No static cloud provider credentials detected."
else
	echo "Detected ${found} possible static cloud provider credential(s)."
fi
