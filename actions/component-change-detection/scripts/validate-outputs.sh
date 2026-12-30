#!/usr/bin/env bash

set -euo pipefail

# Validate component change detection outputs

validate_json_env() {
  local name="$1"
  local value="$2"
  echo "Validating ${name}..."
  echo "${value}" | jq . >/dev/null || {
    echo "Error: ${name} is not valid JSON"
    exit 1
  }
}

validate_json_env "CHANGES_JSON" "${CHANGES_JSON}"
validate_json_env "BUILD_CHANGES_JSON" "${BUILD_CHANGES_JSON}"
validate_json_env "TEST_CHANGES_JSON" "${TEST_CHANGES_JSON}"
validate_json_env "DEPLOY_CHANGES_JSON" "${DEPLOY_CHANGES_JSON}"
validate_json_env "COMPONENTS_JSON" "${COMPONENTS_JSON}"
validate_json_env "DEPLOYABLE_COMPONENTS_JSON" "${DEPLOYABLE_COMPONENTS_JSON}"
if [ -n "${CHANGED_BUILD_COMPONENTS_JSON:-}" ]; then
  validate_json_env "CHANGED_BUILD_COMPONENTS_JSON" "${CHANGED_BUILD_COMPONENTS_JSON}"
fi
if [ -n "${CHANGED_TEST_COMPONENTS_JSON:-}" ]; then
  validate_json_env "CHANGED_TEST_COMPONENTS_JSON" "${CHANGED_TEST_COMPONENTS_JSON}"
fi
if [ -n "${ANY_BUILD_CHANGED:-}" ] && [ "${ANY_BUILD_CHANGED}" != "true" ] && [ "${ANY_BUILD_CHANGED}" != "false" ]; then
  echo "Error: ANY_BUILD_CHANGED must be true or false, got '${ANY_BUILD_CHANGED}'"
  exit 1
fi
if [ -n "${ANY_TEST_CHANGED:-}" ] && [ "${ANY_TEST_CHANGED}" != "true" ] && [ "${ANY_TEST_CHANGED}" != "false" ]; then
  echo "Error: ANY_TEST_CHANGED must be true or false, got '${ANY_TEST_CHANGED}'"
  exit 1
fi

echo "Validating expected components are present..."
for comp in detector cli action; do
  echo "${COMPONENTS_JSON}" | jq -e --arg comp "$comp" 'index($comp) != null' >/dev/null || {
    echo "Error: Expected component '${comp}' not found in COMPONENTS_JSON"
    exit 1
  }
done

if [ -n "${RESULTS_FILE:-}" ]; then
  echo "Validating RESULTS_FILE (${RESULTS_FILE})..."
  jq -e '.components | length > 0' "${RESULTS_FILE}" >/dev/null || {
    echo "Error: RESULTS_FILE is missing or invalid"
    exit 1
  }
fi

echo "All validations passed!"
