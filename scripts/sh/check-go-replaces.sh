#!/usr/bin/env bash
# Validates that every pkg.krewire.com/go/* module referenced in go.mod has a
# matching local replace directive pointing to an existing directory, and that
# the module compiles standalone with GOWORK=off.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
MOD_FILE="${ROOT}/go.mod"

if [ ! -f "${MOD_FILE}" ]; then
  echo "ERROR: missing ${MOD_FILE}" >&2
  exit 1
fi

missing=0
while read -r mod path; do
  target="${ROOT}/${path}"
  if [ ! -d "${target}" ] || [ ! -f "${target}/go.mod" ]; then
    echo "ERROR: replace target missing for ${mod} -> ${path} (${target})" >&2
    missing=1
  fi
done < <(awk '
  /^replace[[:space:]]+pkg\.krewire\.com\/go\// { print $2, $4 }
  /^replace[[:space:]]*\(/ { inrep=1; next }
  inrep && /^\)/ { inrep=0; next }
  inrep && /pkg\.krewire\.com\/go\// { print $1, $3 }
' "${MOD_FILE}")

if [ "${missing}" -ne 0 ]; then
  exit 1
fi

while read -r mod; do
  if ! awk -v m="${mod}" '
    $1 == "replace" && $2 == m { found=1 }
    /^replace[[:space:]]*\(/ { inrep=1; next }
    inrep && /^\)/ { inrep=0; next }
    inrep && $1 == m { found=1 }
    END { exit found ? 0 : 1 }
  ' "${MOD_FILE}"; then
    echo "ERROR: ${mod} in go.mod is missing a local replace directive" >&2
    missing=1
  fi
done < <(awk '
  /^require[[:space:]]+pkg\.krewire\.com\/go\// { print $2 }
  /^require[[:space:]]*\(/ { inreq=1; next }
  inreq && /^\)/ { inreq=0; next }
  inreq && /pkg\.krewire\.com\/go\// { print $1 }
' "${MOD_FILE}")

if [ "${missing}" -ne 0 ]; then
  exit 1
fi

cd "${ROOT}"
GOWORK=off CGO_ENABLED=0 go build ./...
echo "✓ go.mod replace guard passed for ${ROOT}"
