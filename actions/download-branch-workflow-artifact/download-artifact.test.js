/* eslint-disable @typescript-eslint/no-require-imports */
const assert = require("node:assert/strict");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const { test } = require("node:test");
const { downloadBranchWorkflowArtifact } = require("./download-artifact.js");
/* eslint-enable @typescript-eslint/no-require-imports */

function makeCore() {
  const outputs = {};
  return {
    outputs,
    setOutput(key, value) {
      outputs[key] = value;
    },
  };
}

function makeTempZipPath(t) {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "dl-artifact-test-"));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  return path.join(dir, "artifact.zip");
}

const context = { repo: { owner: "grafana", repo: "example" } };

test("selects newest trusted run artifact and ignores forks", async (t) => {
  const core = makeCore();
  const zipPath = makeTempZipPath(t);
  const inspectedRuns = [];

  const github = {
    rest: {
      actions: {
        async listWorkflowRuns(params) {
          assert.equal(params.workflow_id, "deploy-prod.yml");
          assert.equal(params.branch, "main");
          assert.equal(params.status, "success");
          assert.equal(params.per_page, 20);
          return {
            data: {
              workflow_runs: [
                {
                  id: 100,
                  created_at: "2026-12-15T10:00:00Z",
                  head_sha: "oldsha",
                  head_repository: { id: 1 },
                  repository: { id: 1 },
                },
                {
                  id: 300,
                  created_at: "2026-12-17T10:00:00Z",
                  head_sha: "forksha",
                  head_repository: { id: 999 },
                  repository: { id: 1 },
                },
                {
                  id: 250,
                  created_at: "2026-12-16T12:00:00Z",
                  head_sha: "emptyrunsha",
                  head_repository: { id: 1 },
                  repository: { id: 1 },
                },
                {
                  id: 200,
                  created_at: "2026-12-16T10:00:00Z",
                  head_sha: "goodsha",
                  head_repository: { id: 1 },
                  repository: { id: 1 },
                },
              ],
            },
          };
        },
        async listWorkflowRunArtifacts({ run_id }) {
          inspectedRuns.push(run_id);
          if (run_id === 250) {
            return {
              data: {
                artifacts: [
                  {
                    id: 1,
                    name: "component-tags",
                    expired: true,
                    created_at: "2026-12-16T12:05:00Z",
                  },
                ],
              },
            };
          }
          if (run_id === 200) {
            return {
              data: {
                artifacts: [
                  {
                    id: 10,
                    name: "component-tags",
                    expired: false,
                    created_at: "2026-12-16T10:01:00Z",
                  },
                  {
                    id: 11,
                    name: "component-tags",
                    expired: false,
                    created_at: "2026-12-16T10:02:00Z",
                  },
                ],
              },
            };
          }
          throw new Error(`unexpected run ${run_id}`);
        },
        async downloadArtifact({ artifact_id }) {
          assert.equal(artifact_id, 11);
          return { data: Buffer.from("zip-bytes") };
        },
      },
    },
  };

  const result = await downloadBranchWorkflowArtifact({
    github,
    context,
    core,
    workflow: "deploy-prod.yml",
    branch: "main",
    artifactName: "component-tags",
    zipPath,
  });

  assert.deepEqual(inspectedRuns, [250, 200]);
  assert.deepEqual(result, { found: true, runId: "200", zipPath });
  assert.deepEqual(core.outputs, {
    found: "true",
    "run-id": "200",
    "zip-path": zipPath,
  });
  assert.equal(fs.readFileSync(zipPath, "utf8"), "zip-bytes");
});

test("skips failing lookup and handles download errors", async (t) => {
  const core = makeCore();
  const zipPath = makeTempZipPath(t);

  const github = {
    rest: {
      actions: {
        async listWorkflowRuns() {
          return {
            data: {
              workflow_runs: [
                {
                  id: 2,
                  created_at: "2026-12-17T00:00:00Z",
                  head_sha: "sha2",
                  head_repository: { id: 1 },
                  repository: { id: 1 },
                },
                {
                  id: 1,
                  created_at: "2026-12-16T00:00:00Z",
                  head_sha: "sha1",
                  head_repository: { id: 1 },
                  repository: { id: 1 },
                },
              ],
            },
          };
        },
        async listWorkflowRunArtifacts({ run_id }) {
          if (run_id === 2) {
            throw new Error("transient failure");
          }
          return {
            data: {
              artifacts: [
                {
                  id: 50,
                  name: "component-tags",
                  expired: false,
                  created_at: "2026-12-16T00:01:00Z",
                },
              ],
            },
          };
        },
        async downloadArtifact() {
          throw new Error("download failed");
        },
      },
    },
  };

  const result = await downloadBranchWorkflowArtifact({
    github,
    context,
    core,
    workflow: "deploy-prod.yml",
    branch: "main",
    artifactName: "component-tags",
    zipPath,
  });

  assert.deepEqual(result, { found: false, runId: "" });
  assert.deepEqual(core.outputs, { found: "false", "run-id": "" });
  assert.equal(fs.existsSync(zipPath), false);
});

test("returns found=false when listWorkflowRuns fails", async (t) => {
  const core = makeCore();
  const zipPath = makeTempZipPath(t);

  const github = {
    rest: {
      actions: {
        async listWorkflowRuns() {
          throw new Error("Not Found");
        },
      },
    },
  };

  const result = await downloadBranchWorkflowArtifact({
    github,
    context,
    core,
    workflow: "missing.yml",
    branch: "main",
    artifactName: "component-tags",
    zipPath,
  });

  assert.deepEqual(result, { found: false, runId: "" });
  assert.deepEqual(core.outputs, { found: "false", "run-id": "" });
});
