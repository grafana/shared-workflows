/* eslint-disable @typescript-eslint/no-require-imports */
const assert = require("node:assert/strict");
const { test } = require("node:test");
const { findArtifactRun } = require("./find-artifact-run.js");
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

const context = { repo: { owner: "grafana", repo: "example" } };

test("selects newest trusted run artifact and ignores forks", async () => {
  const core = makeCore();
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
                ],
              },
            };
          }
          throw new Error(`unexpected run ${run_id}`);
        },
      },
    },
  };

  const result = await findArtifactRun({
    github,
    context,
    core,
    workflow: "deploy-prod.yml",
    branch: "main",
    artifactName: "component-tags",
  });

  assert.deepEqual(inspectedRuns, [250, 200]);
  assert.deepEqual(result, { runId: "200" });
  assert.deepEqual(core.outputs, { "run-id": "200" });
});

test("skips failing run artifact lookup and checks older runs", async () => {
  const core = makeCore();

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
      },
    },
  };

  const result = await findArtifactRun({
    github,
    context,
    core,
    workflow: "deploy-prod.yml",
    branch: "main",
    artifactName: "component-tags",
  });

  assert.deepEqual(result, { runId: "1" });
  assert.deepEqual(core.outputs, { "run-id": "1" });
});

test("returns empty run-id on list failure or missing artifact", async () => {
  const core1 = makeCore();
  const result1 = await findArtifactRun({
    github: {
      rest: {
        actions: {
          async listWorkflowRuns() {
            throw new Error("Not Found");
          },
        },
      },
    },
    context,
    core: core1,
    workflow: "missing.yml",
    branch: "main",
    artifactName: "component-tags",
  });

  assert.deepEqual(result1, { runId: "" });
  assert.deepEqual(core1.outputs, { "run-id": "" });

  const core2 = makeCore();
  const result2 = await findArtifactRun({
    github: {
      rest: {
        actions: {
          async listWorkflowRuns() {
            return {
              data: {
                workflow_runs: [
                  {
                    id: 10,
                    created_at: "2026-12-17T00:00:00Z",
                    head_sha: "sha10",
                    head_repository: { id: 1 },
                    repository: { id: 1 },
                  },
                ],
              },
            };
          },
          async listWorkflowRunArtifacts() {
            return { data: { artifacts: [] } };
          },
        },
      },
    },
    context,
    core: core2,
    workflow: "deploy-prod.yml",
    branch: "main",
    artifactName: "component-tags",
  });

  assert.deepEqual(result2, { runId: "" });
  assert.deepEqual(core2.outputs, { "run-id": "" });
});
