#!/bin/bash
# Install process-compose for CI (linux amd64).
#
# Usage: install-process-compose.sh [dest-dir]
# Default: ./bin/process-compose

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

PC_VERSION="${PROCESS_COMPOSE_VERSION:-1.46.0}"
dest="${1:-./bin/process-compose}"
dest_dir="$(dirname "${dest}")"
mkdir -p "${dest_dir}"

if [ -x "${dest}" ]; then
  log_info "process-compose already present at ${dest}"
  exit 0
fi

case "$(uname -s)/$(uname -m)" in
  Linux/x86_64) arch=linux_amd64 ;;
  Linux/aarch64|Linux/arm64) arch=linux_arm64 ;;
  *)
    log_error "install-process-compose: unsupported OS/arch $(uname -s)/$(uname -m)"
    exit 1
    ;;
esac

url="https://github.com/F1bonacc1/process-compose/releases/download/v${PC_VERSION}/process-compose_${PC_VERSION}_${arch}.tar.gz"
log_info "Downloading ${url}"
tmpdir="$(mktemp -d)"
trap 'rm -rf "${tmpdir}"' EXIT
curl -fsSL -o "${tmpdir}/pc.tgz" "${url}"
tar xzf "${tmpdir}/pc.tgz" -C "${tmpdir}"
if [ -f "${tmpdir}/process-compose" ]; then
  mv "${tmpdir}/process-compose" "${dest}"
else
  find "${tmpdir}" -name process-compose -type f | head -1 | xargs -I{} mv {} "${dest}"
fi
chmod +x "${dest}"
log_info "Installed ${dest}"
