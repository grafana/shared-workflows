#!/usr/bin/env bash
set -euo pipefail

# Optional env vars
: "${CLOUDSMITH_REPO:=}"         # default, empty
: "${CLOUDSMITH_IMAGE:=}"        # default, empty
: "${CLOUDSMITH_SERVICE_SLUG:=}" # default, empty

# Required env vars (provided in workflow yaml)
: "${REGISTRY:?REGISTRY env var is required}"
: "${GH_REPO:?GH_REPO env var is required}"

gh_repo_name="$(echo "${GH_REPO}" | awk -F'/' '{print $2}')" # ex: grafana/repo -> repo

########################################
# Resolve the Cloudsmith repository. It defaults to the repository's dev
# repository: images reach other environments by promotion, not by pushing.
########################################
cloudsmith_repo="${CLOUDSMITH_REPO}"
if [ -z "${cloudsmith_repo}" ]; then
  cloudsmith_repo="${gh_repo_name//_/-}-dev"
fi
echo "cloudsmith_repo=${cloudsmith_repo}"

########################################
# Resolve Image Name
########################################
cloudsmith_image="${CLOUDSMITH_IMAGE}"
if [ -z "${cloudsmith_image}" ]; then
  cloudsmith_image="${gh_repo_name}"
fi
echo "cloudsmith_image=${cloudsmith_image}"

########################################
# Resolve the service account the job logs in as
########################################
service_slug="${CLOUDSMITH_SERVICE_SLUG}"
if [ -z "${service_slug}" ]; then
  service_slug="${gh_repo_name//_/-}-ci"
fi
echo "service-slug=${service_slug}" | tee -a "${GITHUB_OUTPUT}"

########################################
# Build image path. The registry host already identifies the workspace, so the
# path is just <repository>/<image>.
########################################
echo "image=${REGISTRY}/${cloudsmith_repo}/${cloudsmith_image}" | tee -a "${GITHUB_OUTPUT}"
