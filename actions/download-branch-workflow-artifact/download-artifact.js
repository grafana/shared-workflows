// `actions/github-script` loads this file with require(), so it has to stay CommonJS.
/* eslint-disable @typescript-eslint/no-require-imports */
const fs = require("node:fs");
/* eslint-enable @typescript-eslint/no-require-imports */

function byNewest(left, right) {
  const byCreatedAt =
    (Date.parse(right.created_at) || 0) - (Date.parse(left.created_at) || 0);
  return byCreatedAt !== 0 ? byCreatedAt : right.id - left.id;
}

async function downloadBranchWorkflowArtifact({
  github,
  context,
  core,
  workflow,
  branch,
  artifactName,
  zipPath,
}) {
  const notFound = () => {
    core.setOutput("found", "false");
    core.setOutput("run-id", "");
    return { found: false, runId: "" };
  };

  let workflowRuns;
  try {
    const { data } = await github.rest.actions.listWorkflowRuns({
      owner: context.repo.owner,
      repo: context.repo.repo,
      workflow_id: workflow,
      branch,
      status: "success",
      per_page: 20,
    });
    workflowRuns = data.workflow_runs || [];
  } catch (error) {
    console.log(
      `Listing workflow runs for ${workflow} on ${branch} failed: ${error.message}`,
    );
    return notFound();
  }

  const runs = workflowRuns
    .filter(
      (run) =>
        run.head_repository &&
        run.repository &&
        run.head_repository.id === run.repository.id,
    )
    .sort(byNewest);

  let selectedRun = null;
  let selectedArtifact = null;

  for (const run of runs) {
    try {
      const { data } = await github.rest.actions.listWorkflowRunArtifacts({
        owner: context.repo.owner,
        repo: context.repo.repo,
        run_id: run.id,
        name: artifactName,
        per_page: 100,
      });

      const artifacts = (data.artifacts || [])
        .filter(
          (artifact) => artifact.name === artifactName && !artifact.expired,
        )
        .sort(byNewest);

      if (artifacts.length > 0) {
        selectedRun = run;
        selectedArtifact = artifacts[0];
        break;
      }
    } catch (error) {
      console.log(
        `Listing ${artifactName} artifacts for run ${run.id} failed: ${error.message}`,
      );
    }
  }

  if (!selectedArtifact || !selectedRun) {
    console.log(
      `No unexpired ${artifactName} artifact found in the last ${runs.length} successful ${workflow} runs on ${branch}`,
    );
    return notFound();
  }

  const runId = String(selectedRun.id);
  const headSha = selectedRun.head_sha || "unknown";
  console.log(
    `Selected ${artifactName} artifact ${selectedArtifact.id} created at ${selectedArtifact.created_at} from commit ${headSha} by run ${runId}`,
  );

  try {
    const download = await github.rest.actions.downloadArtifact({
      owner: context.repo.owner,
      repo: context.repo.repo,
      artifact_id: selectedArtifact.id,
      archive_format: "zip",
    });
    fs.writeFileSync(zipPath, Buffer.from(download.data));
  } catch (error) {
    console.log(
      `Downloading artifact ${selectedArtifact.id} failed: ${error.message}`,
    );
    return notFound();
  }

  core.setOutput("found", "true");
  core.setOutput("run-id", runId);
  core.setOutput("zip-path", zipPath);
  return { found: true, runId, zipPath };
}

module.exports = { byNewest, downloadBranchWorkflowArtifact };
