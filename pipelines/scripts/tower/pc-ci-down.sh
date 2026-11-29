#!/bin/bash
# Stop isolated Polypus + Jaeger CI stack.
#
# Usage: pc-ci-down.sh

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

export PC_PORT_NUM="${PC_PORT_NUM:-18081}"
export PC_SOCKET_PATH="${PC_SOCKET_PATH:-${PWD}/.pc/ci.sock}"

pc="${PWD}/bin/process-compose"
if [ ! -x "${pc}" ]; then
  pc="$(command -v process-compose || true)"
fi
if [ -z "${pc}" ]; then
  log_info "process-compose not found; skip down"
  exit 0
fi

pc_config="${TOWER_SCRIPTS:-${SCRIPT_DIR}}/process-compose.ci.yaml"
PC_PORT_NUM="${PC_PORT_NUM}" PC_SOCKET_PATH="${PC_SOCKET_PATH}" \
  "${pc}" -f "${pc_config}" down 2>/dev/null || true
log_info "CI stack stopped"
