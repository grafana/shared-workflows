// github-script loads this file with require, so it is CommonJS.
/* eslint-disable @typescript-eslint/no-require-imports */
const { createHash } = require("node:crypto");

const docs =
  "https://enghub.grafana-ops.net/docs/default/component/deployment-tools/platform/vault/";

function guidance(version) {
  const release =
    version === "v1"
      ? " For release jobs, add secrets_prod.tf and set environment: secrets-prod."
      : "";
  return `Move the secret under open/, skip the read on this ref, or run on refs/heads/main or refs/heads/master.${release} See ${docs}`;
}

const operationDocs =
  "https://enghub.grafana-ops.net/docs/default/component/deployment-tools/platform/continuous-integration/ci-gates/";
const GRAFANA_ORG_ID = "7195757";

function operationGuidance(operation, role) {
  return `Vault refused the role ${role} for the operation ${operation}. Check that the job sets the operation's environment, that it runs in the blessed workflow at a commit the catalog lists, on an allowed event, and from a protected main or master, or from a branch or tag in the repository's CI gates config in deployment_tools. See ${operationDocs}`;
}

function isMainOrMaster(ref) {
  return ref === "refs/heads/main" || ref === "refs/heads/master";
}

// The names are a contract with the Vault roles in deployment_tools. The hash
// keeps "a" + "b-c" and "a-b" + "c" apart.
function selectOperationRole(
  operation,
  { ref, repository, repository_owner_id: ownerId },
) {
  if (!operation || !repository) {
    throw new Error("Unable to determine the Vault role of the operation.");
  }
  if (ownerId === GRAFANA_ORG_ID && isMainOrMaster(ref)) {
    return `blessed-${operation}`;
  }
  const hash = createHash("sha256")
    .update(`${repository}:${operation}`)
    .digest("hex")
    .slice(0, 8);
  return `blessed-${operation}-${repository.replace("/", "-")}-${hash}`;
}

// A deployment created from a SHA has an empty ref.
function selectRole({ VERSION, OWNER, TIER, OPERATION }, claims) {
  if (TIER === "operation") {
    return { role: selectOperationRole(OPERATION, claims) };
  }
  const { ref = "", environment } = claims;
  if (typeof ref !== "string" || !["open", "prod"].includes(TIER)) {
    throw new Error("Unable to determine the Vault tier or OIDC ref.");
  }
  const base = VERSION === "v1" ? "vault-github-actions" : `ci-${OWNER}`;
  if (TIER === "open") return { role: `${base}-open` };
  if (VERSION === "v1" && environment === "secrets-prod") {
    return { role: `${base}-release` };
  }
  if (isMainOrMaster(ref)) {
    return { role: base };
  }
  return {
    role: base,
    warning: `Vault will refuse this prod-tier login on ${ref || "an empty ref"} once tiering is enforced. ${guidance(VERSION)}`,
  };
}

function isVaultRefusal(message) {
  const match = message.match(
    /^failed to retrieve vault token\..*?message: Response code (?:400|403)\b.*?, vaultResponse: (.*)$/s,
  );
  if (!match) return false;
  try {
    const body = JSON.parse(match[1]);
    const response = typeof body === "string" ? JSON.parse(body) : body;
    return Array.isArray(response?.errors) && response.errors.length > 0;
  } catch {
    return false;
  }
}

module.exports = { guidance, isVaultRefusal, operationGuidance, selectRole };
