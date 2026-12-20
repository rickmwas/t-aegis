#!/usr/bin/env bash
set -euo pipefail

if BUILD_GIT_REVISION=$(git rev-parse HEAD 2>/dev/null); then
  if [[ -z "${IGNORE_DIRTY_TREE:-}" ]] && [[ -n "$(git status --porcelain 2>/dev/null)" ]]; then
    BUILD_GIT_REVISION=${BUILD_GIT_REVISION}"-dirty"
  fi
elif BUILD_GIT_REVISION=$(jj log -r @ -T 'commit_id' --no-graph 2>/dev/null); then
  if [[ -z "${IGNORE_DIRTY_TREE:-}" ]] && [[ -n "$(jj diff --name-only 2>/dev/null)" ]]; then
    BUILD_GIT_REVISION=${BUILD_GIT_REVISION}"-dirty"
  fi
else
  BUILD_GIT_REVISION=unknown
fi

echo "t-aegis.terraseptsolutions.com.buildVersion=${VERSION:-$BUILD_GIT_REVISION}"
echo "t-aegis.terraseptsolutions.com.buildGitRevision=${GIT_REVISION:-$BUILD_GIT_REVISION}"
echo "t-aegis.terraseptsolutions.com.buildOS=$(uname -s)"
echo "t-aegis.terraseptsolutions.com.buildArch=$(uname -m)"
