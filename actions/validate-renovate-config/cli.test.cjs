const assert = require("node:assert/strict");
const { test } = require("node:test");
const { spawnSync } = require("node:child_process");
const { mkdtempSync, writeFileSync, rmSync } = require("node:fs");
const { tmpdir } = require("node:os");
const { join } = require("node:path");
const { validatePolicy } = require("./check-policy.cjs");
const { inspectConfig, configPaths, maxConfigBytes } = require("./policy.cjs");
const fixtures = [
  {},
  { enabled: true },
  { enabled: false },
  { force: { enabled: false } },
  { extends: ["config:recommended", ":disableRenovate"] },
  { enabled: false, force: { enabled: false }, extends: [":disableRenovate"] },
  {
    packageRules: [
      { matchManagers: ["gomod"], matchUpdateTypes: ["major"], enabled: false },
    ],
  },
  { major: { enabled: false } },
  { extends: ["local>org/preset"] },
  { packageRules: [{ matchPackageNames: ["*"], enabled: false }] },
];
function cli(input, args = []) {
  return spawnSync(process.execPath, ["dist/policy.cjs", ...args], {
    input: input === undefined ? undefined : JSON.stringify(input),
    encoding: "utf8",
    env: {},
    timeout: 5000,
  });
}
test("bundle, parser and original validatePolicy agree on all valid fixtures", () => {
  for (const config of fixtures) {
    let expected = "allowed";
    try {
      validatePolicy(config);
    } catch {
      expected = "disabled";
    }
    for (const filename of configPaths) {
      const contents = JSON.stringify(
        filename === "package.json" ? { renovate: config } : config,
      );
      const process = cli({ filename, contents });
      assert.equal(process.status, 0, process.stderr);
      const result = JSON.parse(process.stdout);
      assert.equal(result.status, expected, filename + contents);
      assert.match(result.checkerVersion, /^1\.[a-f0-9]{64}$/);
      assert.deepEqual(
        result.reasonCodes,
        inspectConfig(filename, contents).reasonCodes,
      );
    }
  }
});
test("JSON5 and JSONC comments, BOM, and trailing commas are data", () => {
  for (const contents of [
    "{enabled:false,}",
    "{/* comment */ enabled: false}",
    "\uFEFF{enabled:false}",
  ]) {
    assert.equal(inspectConfig("renovate.json5", contents).status, "disabled");
  }
});
test("all simultaneous disabling settings have stable reason codes", () => {
  assert.deepEqual(
    inspectConfig("renovate.json", JSON.stringify(fixtures[5])).reasonCodes,
    ["ROOT_DISABLED", "FORCE_DISABLED", "DISABLE_PRESET"],
  );
});
test("malformed selected config is invalid, including malformed policy types", () => {
  for (const contents of [
    "{",
    "null",
    "[]",
    "true",
    '{"enabled":"false"}',
    '{"enabled":false,"force":[]}',
    '{"enabled":false,"extends":":disableRenovate"}',
  ]) {
    assert.equal(
      inspectConfig("renovate.json", contents).status,
      "invalid",
      contents,
    );
  }
  assert.equal(
    inspectConfig("package.json", "{renovate:{enabled:false}}").status,
    "invalid",
  );
  assert.equal(
    inspectConfig("package.json", '{"renovate":null}').status,
    "invalid",
  );
  assert.deepEqual(inspectConfig("package.json", "{}").reasonCodes, [
    "NO_REPOSITORY_CONFIG",
  ]);
});
test("1 MiB boundary is byte-based", () => {
  assert.equal(
    inspectConfig("renovate.json", "{}" + " ".repeat(maxConfigBytes - 2))
      .status,
    "allowed",
  );
  assert.deepEqual(
    inspectConfig("renovate.json", "{}" + " ".repeat(maxConfigBytes - 1))
      .reasonCodes,
    ["CONFIG_TOO_LARGE"],
  );
  assert.equal(
    inspectConfig("renovate.json", "é".repeat(maxConfigBytes)).status,
    "invalid",
  );
});
test("CLI action adapter preserves success/failure and policy message", () => {
  const dir = mkdtempSync(join(tmpdir(), "policy-"));
  try {
    const file = join(dir, "renovate.json5");
    for (const [contents, status] of [
      ["{major:{enabled:false}}", 0],
      ["{enabled:false}", 1],
      ["{", 1],
    ]) {
      writeFileSync(file, contents);
      const result = cli(undefined, ["--file", file]);
      assert.equal(result.status, status);
      if (contents === "{enabled:false}")
        assert.match(result.stderr, /repository-wide/);
    }
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
});
test("invalid protocol input is an operational error", () => {
  const result = spawnSync(process.execPath, ["dist/policy.cjs"], {
    input: "{",
    encoding: "utf8",
  });
  assert.equal(result.status, 2);
  assert.equal(result.stdout, "");
});
test("metadata provides the shared precedence and immutable checker version", () => {
  const result = cli(undefined, ["--metadata"]);
  const meta = JSON.parse(result.stdout);
  assert.deepEqual(meta.configPaths, configPaths);
  assert.equal(meta.maxConfigBytes, maxConfigBytes);
  assert.equal(meta.protocolVersion, 1);
});
