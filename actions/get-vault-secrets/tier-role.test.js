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

const operationRole = (claims) =>
  roles.selectRole(
    { VERSION: "v1", TIER: "operation", OPERATION: "publish_plugin" },
    {
      repository: "grafana/my-plugin",
      repository_owner_id: "7195757",
      ...claims,
    },
  );

for (const branch of ["main", "master"]) {
  test(`an operation on ${branch} uses the shared role`, () => {
    expect(operationRole({ ref: `refs/heads/${branch}` })).toEqual({
      role: "blessed-publish_plugin",
    });
  });
}

// The expected names were computed with Terraform, which names the Vault roles.
for (const [name, claims, role] of [
  [
    "a tag",
    { ref: "refs/tags/v1.0.0" },
    "blessed-publish_plugin-grafana-my-plugin-2b86c0c0",
  ],
  [
    "a tag named main",
    { ref: "refs/tags/main" },
    "blessed-publish_plugin-grafana-my-plugin-2b86c0c0",
  ],
  [
    "another branch",
    { ref: "refs/heads/release/1.0" },
    "blessed-publish_plugin-grafana-my-plugin-2b86c0c0",
  ],
  [
    "an empty ref",
    { ref: "" },
    "blessed-publish_plugin-grafana-my-plugin-2b86c0c0",
  ],
  [
    "main in another org",
    {
      ref: "refs/heads/main",
      repository: "example-org/my-plugin",
      repository_owner_id: "1",
    },
    "blessed-publish_plugin-example-org-my-plugin-b44ca264",
  ],
]) {
  test(`an operation on ${name} uses the repository's own role`, () => {
    expect(operationRole(claims)).toEqual({ role });
  });
}

test("an operation needs a name and a repository claim", () => {
  const error = "Vault role of the operation";
  expect(() => operationRole({ repository: undefined })).toThrow(error);
  expect(() =>
    roles.selectRole(
      { VERSION: "v1", TIER: "operation", OPERATION: "" },
      { ref: "refs/heads/main", repository: "grafana/my-plugin" },
    ),
  ).toThrow(error);
});

test("a refused operation says what to check", () => {
  const message = roles.operationGuidance("publish_plugin", "blessed-x");
  for (const part of [
    "role blessed-x",
    "operation publish_plugin",
    "operation's environment",
    "blessed workflow",
    "allowed event",
    "config in deployment_tools",
  ]) {
    expect(message).toContain(part);
  }
});
