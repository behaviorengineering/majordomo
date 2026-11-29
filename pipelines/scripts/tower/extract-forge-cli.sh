#!/bin/bash
# Pull a majordomo-glab image and copy glab into the workspace bin dir (for host VM jobs).
#
# Usage: extract-forge-cli.sh <glab-image-ref> [dest-dir]
# Default dest-dir: ./bin (installs ./bin/glab)
# Env: SCM must be gitlab when this script is used.

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

require_args "$0" 1 $#
require_command docker

image_ref="$1"
dest_dir="${2:-./bin}"
dest="${dest_dir}/glab"

if [ -z "${image_ref}" ]; then
  log_error "glab image ref is empty (set MAJORDOMO_GLAB_IMAGE)"
  exit 1
fi

mkdir -p "${dest_dir}"

log_info "Resolving ${image_ref}"
if ! docker image inspect "${image_ref}" >/dev/null 2>&1; then
  log_info "Pulling ${image_ref}"
  docker pull "${image_ref}"
fi

cid="$(docker create "${image_ref}")"
cleanup() {
  docker rm -f "${cid}" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker cp "${cid}:/usr/local/bin/glab" "${dest}"
chmod +x "${dest}"
if [ ! -s "${dest}" ]; then
  log_error "Extracted glab is empty: ${dest}"
  exit 1
fi
log_info "Extracted glab to ${dest}"
