#!/usr/bin/env bash
# verify-parity.sh — verify extracted upstream CLI JSON is up to date.
# Runs the extractor against the pinned main.rs and diffs against the
# checked-in JSON.  Exits non-zero on extractor failure or stale JSON.
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
pin_file="${repo_root}/hack/openshell-pin"

if [[ ! -f "${pin_file}" ]]; then
  echo "verify-parity: ${pin_file} not found" >&2
  exit 1
fi

pin_tag="$(awk 'NR==1{print $1}' "${pin_file}")"
if [[ -z "${pin_tag}" ]]; then
  echo "verify-parity: could not read pin tag from ${pin_file}" >&2
  exit 1
fi

src="${repo_root}/hack/parity/extract/testdata/main_${pin_tag}.rs"
json="${repo_root}/hack/parity/upstream_cli_${pin_tag}.json"

if [[ ! -f "${src}" ]]; then
  echo "verify-parity: upstream source not found: ${src}" >&2
  exit 1
fi
if [[ ! -f "${json}" ]]; then
  echo "verify-parity: upstream CLI JSON not found: ${json}" >&2
  echo "  generate with: go run ./hack/parity/extract/ --tag ${pin_tag} ${src} > ${json}" >&2
  exit 1
fi

tmpfile="$(mktemp)"
trap 'rm -f "${tmpfile}"' EXIT

echo "verify-parity: extracting CLI tree from main_${pin_tag}.rs..."
if ! go run "${repo_root}/hack/parity/extract/" --tag "${pin_tag}" "${src}" > "${tmpfile}" 2>&1; then
  echo "verify-parity: extractor failed — go run ./hack/parity/extract/ exited non-zero" >&2
  cat "${tmpfile}" >&2
  exit 1
fi

if ! diff -q "${json}" "${tmpfile}" >/dev/null 2>&1; then
  echo "verify-parity: ${json} is stale — regenerate with:" >&2
  echo "  go run ./hack/parity/extract/ --tag ${pin_tag} ${src} > ${json}" >&2
  exit 1
fi

echo "verify-parity: OK"
