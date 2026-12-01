const { readFileSync } = require("node:fs");

function validatePolicy(config) {
  const reasonCodes = [];
  if (config.enabled === false) reasonCodes.push("ROOT_DISABLED");
  if (config.force?.enabled === false) reasonCodes.push("FORCE_DISABLED");
  if (config.extends?.includes(":disableRenovate"))
    reasonCodes.push("DISABLE_PRESET");
  if (
    reasonCodes.includes("ROOT_DISABLED") ||
    reasonCodes.includes("FORCE_DISABLED")
  ) {
    throw Object.assign(
      new Error(
        "Disabling Renovate repository-wide is prohibited. Use scoped packageRules to disable specific updates.",
      ),
      { reasonCodes },
    );
  }

  if (reasonCodes.includes("DISABLE_PRESET")) {
    throw Object.assign(
      new Error("The :disableRenovate preset is prohibited."),
      { reasonCodes },
    );
  }
}

if (require.main === module) {
  try {
    validatePolicy(JSON.parse(readFileSync(process.argv[2], "utf8")));
  } catch (error) {
    console.error(error.message);
    process.exitCode = 1;
  }
}

module.exports = { validatePolicy };
