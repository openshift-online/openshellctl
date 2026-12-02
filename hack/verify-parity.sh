#!/usr/bin/env bash
# verify-parity.sh — verify extracted upstream CLI JSON is up to date.
# Requires a path to an upstream main.rs as the first argument.
# Optionally accepts a tag as the second argument or UPSTREAM_TAG env var;
# defaults to line 1 of hack/openshell-pin.
#
# Usage:
#   hack/verify-parity.sh /path/to/main.rs [tag]
#   UPSTREAM_TAG=v0.1.10 hack/verify-parity.sh /path/to/main.rs
set -euo pipefail

if [[ $# -lt 1 ]]; then
  echo "Usage: verify-parity.sh <path/to/upstream/main.rs> [tag]" >&2
  echo "" >&2
  echo "  Regenerates the upstream CLI JSON from the given main.rs and" >&2
  echo "  diffs it against the committed JSON. Exits non-zero on drift." >&2
  echo "" >&2
  echo "  tag: optional upstream tag (default: line 1 of hack/openshell-pin)." >&2
  echo "       Can also be set via UPSTREAM_TAG env var." >&2
  exit 2
fi

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

# Resolve src to an absolute path before any cd.
src="$(cd "$(dirname "$1")" && pwd)/$(basename "$1")"
pin_file="${repo_root}/hack/openshell-pin"

# Resolve tag: arg 2 > UPSTREAM_TAG env > line 1 of hack/openshell-pin.
if [[ $# -ge 2 ]]; then
  pin_tag="$2"
elif [[ -n "${UPSTREAM_TAG:-}" ]]; then
  pin_tag="${UPSTREAM_TAG}"
else
  if [[ ! -f "${pin_file}" ]]; then
    echo "verify-parity: ${pin_file} not found and no tag provided" >&2
    exit 1
  fi
  pin_tag="$(awk 'NR==1{print $1}' "${pin_file}")"
  if [[ -z "${pin_tag}" ]]; then
    echo "verify-parity: could not read pin tag from ${pin_file}" >&2
    exit 1
  fi
fi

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
tmperr="$(mktemp)"
trap 'rm -f "${tmpfile}" "${tmperr}"' EXIT

echo "verify-parity: extracting CLI tree from ${src} (tag ${pin_tag})..."
if ! (cd "${repo_root}" && go run ./hack/parity/extract/ --tag "${pin_tag}" "${src}") > "${tmpfile}" 2>"${tmperr}"; then
  echo "verify-parity: extractor failed — go run ./hack/parity/extract/ exited non-zero" >&2
  cat "${tmperr}" >&2
  exit 1
fi

if ! diff -q "${json}" "${tmpfile}" >/dev/null 2>&1; then
  echo "verify-parity: ${json} is stale — regenerate with:" >&2
  echo "  go run ./hack/parity/extract/ --tag ${pin_tag} ${src} > ${json}" >&2
  exit 1
fi

echo "verify-parity: OK"
