#!/bin/bash
set -e -x -o pipefail

REPO=github.com/obot-platform/enterprise-providers
REPO_DIR=/fragai-providers/enterprise-providers
REPO_NAME=$(basename $REPO)

if [[ -x "${REPO_DIR}/scripts/build.sh" ]]; then
    (
        echo "Running build script for ${REPO}..."
        cd "${REPO_DIR}"
        ./scripts/build.sh
        echo "Build script for ${REPO} complete!"
    )
else
    echo "No build script found in ${REPO}"
fi

FRAGAI_SERVER_VERSIONS="$(
    cat <<VERSIONS
${REPO}=$(cd /fragai-providers/enterprise-providers && git rev-parse --short HEAD)
VERSIONS
)"

cd /fragai-providers
cat <<EOF >.envrc.providers.enterprise
export FRAGAI_SERVER_PROVIDER_REGISTRIES="/fragai-providers/enterprise-providers"
export FRAGAI_SERVER_VERSIONS="${FRAGAI_SERVER_VERSIONS}"
EOF
