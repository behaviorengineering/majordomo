#!/bin/bash
# Fail closed when required Polypus secrets from generated config are empty in the environment.
#
# Usage: require-polypus-secrets.sh <polypus.config.yaml>

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
# shellcheck source=../lib/common.sh
source "${SCRIPT_DIR}/../lib/common.sh"

require_args "$0" 1 $#
cfg="$1"

if [ ! -f "${cfg}" ]; then
  log_error "Polypus config not found: ${cfg}"
  exit 1
fi

missing=0
in_secrets=0
while IFS= read -r line; do
  if [ "${line}" = "secrets:" ]; then
    in_secrets=1
    continue
  fi
  if [ "${in_secrets}" -eq 1 ] && [ -n "${line}" ] && ! echo "${line}" | grep -q '^[[:space:]]'; then
    in_secrets=0
  fi
  if [ "${in_secrets}" -eq 1 ]; then
    name="$(echo "${line}" | sed -n 's/^[[:space:]]*-[[:space:]]*//p')"
    [ -z "${name}" ] && continue
    if [ -z "${!name:-}" ]; then
      log_error "Required secret env ${name} is empty (set repository secret before pc-ci-up)"
      missing=1
    fi
  fi
done < "${cfg}"

if [ "${missing}" -ne 0 ]; then
  exit 1
fi
log_info "Polypus secret env names present"
