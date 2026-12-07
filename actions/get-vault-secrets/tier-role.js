const docs =
  "https://enghub.grafana-ops.net/docs/default/component/deployment-tools/platform/vault/";

function guidance(version) {
  const release =
    version === "v1"
      ? " For release jobs, add secrets_prod.tf and set environment: secrets-prod."
      : "";
  return `Move the secret under open/, skip the read on this ref, or run on refs/heads/main or refs/heads/master.${release} See ${docs}`;
}

// A deployment created from a SHA has an empty ref.
function selectRole({ VERSION, OWNER, TIER }, { ref = "", environment }) {
  if (typeof ref !== "string" || !["open", "prod"].includes(TIER)) {
    throw new Error("Unable to determine the Vault tier or OIDC ref.");
  }
  const base = VERSION === "v1" ? "vault-github-actions" : `ci-${OWNER}`;
  if (TIER === "open") return { role: `${base}-open` };
  if (VERSION === "v1" && environment === "secrets-prod") {
    return { role: `${base}-release` };
  }
  if (ref === "refs/heads/main" || ref === "refs/heads/master") {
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

module.exports = { guidance, isVaultRefusal, selectRole };
