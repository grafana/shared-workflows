const { readFileSync } = require("node:fs");
const { basename } = require("node:path");
const { inspectConfig, configPaths, maxConfigBytes } = require("./policy.cjs");
// The reproducible build supplies a version derived from source and dependency hashes.
const checkerVersion = CHECKER_VERSION;
async function main() {
  if (process.argv[2] === "--metadata") {
    console.log(
      JSON.stringify({
        checkerVersion,
        protocolVersion: 1,
        configPaths,
        maxConfigBytes,
      }),
    );
    return;
  }
  let input;
  if (process.argv[2] === "--file" && process.argv.length === 4) {
    input = {
      filename: basename(process.argv[3]),
      contents: readFileSync(process.argv[3], "utf8"),
    };
  } else if (process.argv.length === 2) {
    const chunks = [];
    let size = 0;
    for await (const chunk of process.stdin) {
      size += chunk.length;
      if (size > 6 * maxConfigBytes + 4096)
        throw new Error("Input envelope too large");
      chunks.push(chunk);
    }
    input = JSON.parse(Buffer.concat(chunks).toString("utf8"));
  } else {
    throw new Error("Usage: policy.cjs [--metadata | --file PATH]");
  }
  const result = {
    ...inspectConfig(input.filename, input.contents),
    checkerVersion,
  };
  if (process.argv[2] === "--file") {
    if (result.status !== "allowed") {
      console.error(
        result.message ||
          "Invalid Renovate configuration: " + result.reasonCodes.join(", "),
      );
      process.exitCode = 1;
    }
  } else {
    console.log(JSON.stringify(result));
  }
}
main().catch(() => {
  console.error("Renovate policy checker failed (input or runtime error)");
  process.exitCode = 2;
});
