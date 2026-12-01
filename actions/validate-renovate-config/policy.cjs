const JSON5 = require("json5");
const { validatePolicy } = require("./check-policy.cjs");

// https://docs.renovatebot.com/configuration-options/#locations-for-configuration-filenames
const configPaths = [
  "renovate.json",
  "renovate.jsonc",
  "renovate.json5",
  ".github/renovate.json",
  ".github/renovate.jsonc",
  ".github/renovate.json5",
  ".gitlab/renovate.json",
  ".gitlab/renovate.jsonc",
  ".gitlab/renovate.json5",
  ".renovaterc",
  ".renovaterc.json",
  ".renovaterc.jsonc",
  ".renovaterc.json5",
  "package.json",
];
const maxConfigBytes = 1024 * 1024;
const isObject = (value) =>
  value !== null && typeof value === "object" && !Array.isArray(value);

function inspectConfig(filename, contents) {
  if (typeof filename !== "string" || typeof contents !== "string") {
    return { status: "invalid", reasonCodes: ["INVALID_INPUT"] };
  }
  if (Buffer.byteLength(contents, "utf8") > maxConfigBytes) {
    return { status: "invalid", reasonCodes: ["CONFIG_TOO_LARGE"] };
  }
  let config;
  try {
    // Preserve the action's JSON5 support for both .json and .json5.
    config =
      filename === "package.json"
        ? JSON.parse(contents)
        : JSON5.parse(contents);
  } catch {
    return { status: "invalid", reasonCodes: ["PARSE_ERROR"] };
  }
  if (!isObject(config))
    return { status: "invalid", reasonCodes: ["ROOT_NOT_OBJECT"] };
  if (filename === "package.json") {
    if (!Object.hasOwn(config, "renovate")) {
      return { status: "allowed", reasonCodes: ["NO_REPOSITORY_CONFIG"] };
    }
    config = config.renovate;
    if (!isObject(config))
      return { status: "invalid", reasonCodes: ["ROOT_NOT_OBJECT"] };
  }
  // Reject malformed policy fields before checking for disablement.
  if (
    (Object.hasOwn(config, "enabled") && typeof config.enabled !== "boolean") ||
    (Object.hasOwn(config, "force") &&
      (!isObject(config.force) ||
        (Object.hasOwn(config.force, "enabled") &&
          typeof config.force.enabled !== "boolean"))) ||
    (Object.hasOwn(config, "extends") &&
      (!Array.isArray(config.extends) ||
        !config.extends.every((value) => typeof value === "string")))
  ) {
    return { status: "invalid", reasonCodes: ["POLICY_FIELD_TYPE"] };
  }
  try {
    validatePolicy(config);
    return { status: "allowed", reasonCodes: [] };
  } catch (error) {
    if (!error.reasonCodes) throw error;
    return {
      status: "disabled",
      reasonCodes: error.reasonCodes,
      message: error.message,
    };
  }
}
module.exports = { inspectConfig, configPaths, maxConfigBytes };
