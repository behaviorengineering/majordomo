#!/bin/bash
# Start isolated Polypus + Jaeger for CI via process-compose.
#
# Usage: pc-ci-up.sh
# Env: POLYPUS_CONFIG, JAEGER_* ports, PC_PORT_NUM, PC_SOCKET_PATH, TOWER_SCRIPTS

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

require_command curl

export JAEGER_UI_PORT="${JAEGER_UI_PORT:-16687}"
export JAEGER_OTLP_GRPC_PORT="${JAEGER_OTLP_GRPC_PORT:-14317}"
export JAEGER_OTLP_HTTP_PORT="${JAEGER_OTLP_HTTP_PORT:-14318}"
export POLYPUS_CONFIG="${POLYPUS_CONFIG:-${PWD}/ci-generated/polypus.config.yaml}"
export PC_PORT_NUM="${PC_PORT_NUM:-18081}"
export PC_SOCKET_PATH="${PC_SOCKET_PATH:-${PWD}/.pc/ci.sock}"

pc="${PWD}/bin/process-compose"
if [ ! -x "${pc}" ]; then
  pc="$(command -v process-compose || true)"
fi
if [ -z "${pc}" ] || [ ! -x "${pc}" ]; then
  log_error "process-compose not found (run install-process-compose.sh)"
  exit 1
fi

pc_config="${TOWER_SCRIPTS:-${SCRIPT_DIR}}/process-compose.ci.yaml"
if [ ! -f "${pc_config}" ]; then
  log_error "Missing ${pc_config}"
  exit 1
fi

mkdir -p "$(dirname "${PC_SOCKET_PATH}")" ./bin

if curl -sf "http://127.0.0.1:${JAEGER_UI_PORT}/" >/dev/null 2>&1 && \
   curl -sf "http://127.0.0.1:1320/health" >/dev/null 2>&1; then
  log_info "Polypus + Jaeger already up"
  exit 0
fi

ok=0
attempt=0
while [ "${attempt}" -lt 5 ]; do
  if PC_PORT_NUM="${PC_PORT_NUM}" PC_SOCKET_PATH="${PC_SOCKET_PATH}" \
    "${pc}" -f "${pc_config}" up -D -t=false; then
    ok=1
    break
  fi
  attempt=$((attempt + 1))
  sleep 2
done
if [ "${ok}" -ne 1 ]; then
  log_error "process-compose failed to start CI stack"
  exit 1
fi

log_info "Waiting for Jaeger UI on ${JAEGER_UI_PORT} and Polypus /health..."
i=0
while [ "${i}" -lt 45 ]; do
  if curl -sf "http://127.0.0.1:${JAEGER_UI_PORT}/" >/dev/null 2>&1 && \
     curl -sf "http://127.0.0.1:1320/health" >/dev/null 2>&1; then
    log_info "CI stack ready (Jaeger UI :${JAEGER_UI_PORT}, Polypus :1320, OTLP :${JAEGER_OTLP_GRPC_PORT})"
    exit 0
  fi
  i=$((i + 1))
  sleep 1
done
log_error "CI stack did not become ready in time"
exit 1
