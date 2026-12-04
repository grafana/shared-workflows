import { expect, test } from "bun:test";
import roles from "./tier-role.js";

const ref = "refs/pull/42/merge";
for (const [VERSION, TIER, environment, expected, warn] of [
  ["v1", "open", "secrets-prod", "vault-github-actions-open", false],
  ["v2", "open", undefined, "ci-Grafana-Appsec-open", false],
  ["v1", "prod", "secrets-prod", "vault-github-actions-release", false],
  ["v1", "prod", "Secrets-Prod", "vault-github-actions", true],
  ["v1", "prod", undefined, "vault-github-actions", true],
  ["v2", "prod", "secrets-prod", "ci-Grafana-Appsec", true],
]) {
  test(`${VERSION} ${TIER} ${environment}`, () => {
    const { role, warning } = roles.selectRole(
      { VERSION, OWNER: "Grafana-Appsec", TIER },
      { ref, environment },
    );
    expect(role).toBe(expected);
    if (warn) {
      expect(warning).toContain(ref);
      expect(warning.includes("secrets_prod.tf")).toBe(VERSION === "v1");
    } else expect(warning).toBeUndefined();
  });
}

for (const branch of ["main", "master"]) {
  test(`prod reads on ${branch} are quiet`, () => {
    expect(
      roles.selectRole(
        { VERSION: "v1", TIER: "prod" },
        { ref: `refs/heads/${branch}` },
      ),
    ).toEqual({ role: "vault-github-actions" });
  });
}

test("a tag named main still warns before login", () => {
  const { warning } = roles.selectRole(
    { VERSION: "v1", TIER: "prod" },
    { ref: "refs/tags/main" },
  );
  expect(warning).toContain("refs/tags/main");
});

for (const claims of [{ ref: "" }, {}]) {
  test(`an empty or missing ref selects a role (${JSON.stringify(claims)})`, () => {
    expect(roles.selectRole({ VERSION: "v1", TIER: "open" }, claims)).toEqual({
      role: "vault-github-actions-open",
    });
    const { role, warning } = roles.selectRole(
      { VERSION: "v1", TIER: "prod" },
      claims,
    );
    expect(role).toBe("vault-github-actions");
    expect(warning).toContain("an empty ref");
  });
}

test("only annotates refused Vault logins with Vault errors", () => {
  const message = (code, body) =>
    `failed to retrieve vault token. code: ERR_NON_2XX_3XX_RESPONSE, message: Response code ${code} (Error), vaultResponse: ${JSON.stringify(body)}`;
  const body = { errors: ["claim validation failed"] };
  for (const encoded of [body, JSON.stringify(body)]) {
    expect(roles.isVaultRefusal(message(400, encoded))).toBe(true);
    expect(roles.isVaultRefusal(message(403, encoded))).toBe(true);
  }
  expect(roles.isVaultRefusal(message(503, body))).toBe(false);
  expect(roles.isVaultRefusal(message(403, "proxy unavailable"))).toBe(false);
  expect(roles.isVaultRefusal("Unable to retrieve result")).toBe(false);
});
