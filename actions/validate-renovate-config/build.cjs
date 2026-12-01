const {
  readFileSync,
  mkdirSync,
  copyFileSync,
  writeFileSync,
} = require("node:fs");
const { createHash } = require("node:crypto");
const { buildSync } = require("esbuild");
const hash = createHash("sha256");
for (const file of [
  "check-policy.cjs",
  "policy.cjs",
  "cli.cjs",
  "build.cjs",
  "package.json",
  "package-lock.json",
  "../../LICENSE",
]) {
  hash.update(file).update(readFileSync(file));
}
const checkerVersion = "1." + hash.digest("hex");
mkdirSync("dist", { recursive: true });
buildSync({
  entryPoints: ["cli.cjs"],
  bundle: true,
  platform: "node",
  target: "node24",
  outfile: "dist/policy.cjs",
  define: { CHECKER_VERSION: JSON.stringify(checkerVersion) },
});
copyFileSync("node_modules/json5/LICENSE.md", "dist/JSON5-LICENSE.md");
copyFileSync("../../LICENSE", "dist/LICENSE");
writeFileSync(
  "dist/SHA256SUMS",
  ["policy.cjs", "JSON5-LICENSE.md", "LICENSE"]
    .map(
      (name) =>
        createHash("sha256")
          .update(readFileSync("dist/" + name))
          .digest("hex") +
        "  " +
        name +
        "\n",
    )
    .join(""),
);
