#!/bin/bash
# Dump Jaeger query API JSON and related logs before tearing down CI stack.
#
# Usage: dump-jaeger-traces.sh [output-dir]
# Default output-dir: ./traces

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

out="${1:-./traces}"
JAEGER_UI_PORT="${JAEGER_UI_PORT:-16687}"
base="http://127.0.0.1:${JAEGER_UI_PORT}"

mkdir -p "${out}"

dump() {
  local path="$1"
  local file="$2"
  if curl -sf "${base}${path}" -o "${file}"; then
    log_info "Wrote ${file}"
  else
    log_error "Failed to fetch ${base}${path} (continuing)"
  fi
}

dump "/api/services" "${out}/services.json"

maj_svc="github.com/behaviorengineering/majordomo"
dump "/api/traces?service=${maj_svc}&limit=100" "${out}/majordomo-traces.json"

if [ -f "${out}/services.json" ]; then
  if command -v jq >/dev/null 2>&1; then
    while IFS= read -r svc; do
      [ -z "${svc}" ] && continue
      safe="$(echo "${svc}" | tr '/:' '_')"
      dump "/api/traces?service=${svc}&limit=50" "${out}/traces-${safe}.json" || true
    done < <(jq -r '.data[]? // .[]?' "${out}/services.json" 2>/dev/null | head -20)
  fi
fi

if [ -d "${PWD}/.pc" ]; then
  find "${PWD}/.pc" -name '*polypus*' -type f 2>/dev/null | head -5 | while read -r f; do
    cp "${f}" "${out}/" 2>/dev/null || true
  done
fi

log_info "Trace dump complete under ${out}"
