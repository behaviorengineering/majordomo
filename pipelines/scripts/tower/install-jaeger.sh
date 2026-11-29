#!/bin/bash
# Install jaeger-all-in-one for CI (linux amd64). Cortex jaeger-install pattern.
#
# Usage: install-jaeger.sh [dest-dir]
# Default dest-dir: ./bin

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

JAEGER_VERSION="${JAEGER_VERSION:-1.60.0}"
dest_dir="${1:-./bin}"
mkdir -p "${dest_dir}"

stamp="${dest_dir}/.jaeger-${JAEGER_VERSION}.installed"
bin="${dest_dir}/jaeger-all-in-one"

if [ -f "${stamp}" ] && [ -x "${bin}" ]; then
  log_info "jaeger ${JAEGER_VERSION} already installed at ${bin}"
  exit 0
fi

case "$(uname -s)/$(uname -m)" in
  Linux/x86_64) arch=linux-amd64 ;;
  Linux/aarch64|Linux/arm64) arch=linux-arm64 ;;
  *)
    log_error "install-jaeger: unsupported OS/arch $(uname -s)/$(uname -m) (CI expects linux amd64)"
    exit 1
    ;;
esac

url="https://github.com/jaegertracing/jaeger/releases/download/v${JAEGER_VERSION}/jaeger-${JAEGER_VERSION}-${arch}.tar.gz"
log_info "Downloading ${url}"
curl -fsSL -o "${dest_dir}/jaeger.tgz" "${url}"
tar xzf "${dest_dir}/jaeger.tgz" -C "${dest_dir}" --strip-components=1 "jaeger-${JAEGER_VERSION}-${arch}/jaeger-all-in-one"
rm -f "${dest_dir}/jaeger.tgz"
chmod +x "${bin}"
touch "${stamp}"
log_info "Installed ${bin}"
