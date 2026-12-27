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
  Linux/x86_64) arch=linux_amd64 default_sha256=06ac4a617209e41dfcfa022e2a6d99e8e00f0db5b4fc01b10ac598e2cf7bf715 ;;
  Linux/aarch64|Linux/arm64) arch=linux_arm64 default_sha256=bd295cc19ef0add9fb118faa0982e1d5593991d0634f43bbe4428d1e65cc6ff1 ;;
  *)
    log_error "install-process-compose: unsupported OS/arch $(uname -s)/$(uname -m)"
    exit 1
    ;;
esac

# The built-in checksums are for the default version only.
if [ "${PC_VERSION}" != "1.46.0" ] && [ -z "${PROCESS_COMPOSE_SHA256:-}" ]; then
  log_error "Set PROCESS_COMPOSE_SHA256 to the archive's checksum when you change the version (got ${PC_VERSION})"
  exit 1
fi
sha256="${PROCESS_COMPOSE_SHA256:-${default_sha256}}"

url="https://github.com/F1bonacc1/process-compose/releases/download/v${PC_VERSION}/process-compose_${arch}.tar.gz"
log_info "Downloading ${url}"
tmpdir="$(mktemp -d)"
trap 'rm -rf "${tmpdir}"' EXIT
curl -fsSL --proto '=https' -o "${tmpdir}/pc.tgz" "${url}"
echo "${sha256}  ${tmpdir}/pc.tgz" | sha256sum -c -
tar xzf "${tmpdir}/pc.tgz" -C "${tmpdir}"
if [ -f "${tmpdir}/process-compose" ]; then
  mv "${tmpdir}/process-compose" "${dest}"
else
  find "${tmpdir}" -name process-compose -type f | head -1 | xargs -I{} mv {} "${dest}"
fi
chmod +x "${dest}"
log_info "Installed ${dest}"
