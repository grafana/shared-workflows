function byNewest(left, right) {
  const byCreatedAt =
    (Date.parse(right.created_at) || 0) - (Date.parse(left.created_at) || 0);
  return byCreatedAt !== 0 ? byCreatedAt : right.id - left.id;
}

async function findArtifactRun({
  github,
  context,
  core,
  workflow,
  branch,
  artifactName,
}) {
  const notFound = () => {
    core.setOutput("run-id", "");
    return { runId: "" };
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
        const artifact = artifacts[0];
        const runId = String(run.id);
        const headSha = run.head_sha || "unknown";
        console.log(
          `Selected ${artifactName} artifact ${artifact.id} created at ${artifact.created_at} from commit ${headSha} by run ${runId}`,
        );
        core.setOutput("run-id", runId);
        return { runId };
      }
    } catch (error) {
      console.log(
        `Listing ${artifactName} artifacts for run ${run.id} failed: ${error.message}`,
      );
    }
  }

  console.log(
    `No unexpired ${artifactName} artifact found in the last ${runs.length} successful ${workflow} runs on ${branch}`,
  );
  return notFound();
}

module.exports = { byNewest, findArtifactRun };
