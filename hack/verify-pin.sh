#!/usr/bin/env bash
# verify-pin.sh — assert that hack/openshell-pin, the upstream tag's commit,
# the SDK tag in go.mod, and the compiled-in default all agree. The pin file
# now carries two lines:
#   <openshell-tag> <openshell-commit>
#   sdk-go <sdk-tag> <sdk-commit>
# Fails loudly on drift (spec §4).
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
pin_file="${repo_root}/hack/openshell-pin"
go_mod="${repo_root}/go.mod"

if [[ ! -f "${pin_file}" ]]; then
  echo "verify-pin: ${pin_file} not found" >&2
  exit 1
fi
if [[ ! -s "${pin_file}" ]]; then
  echo "verify-pin: ${pin_file} exists but is empty" >&2
  exit 1
fi

# --- Line 1: OpenShell tag + commit ---
read -r pin_tag pin_commit < <(head -1 "${pin_file}")
if [[ -z "${pin_tag}" || -z "${pin_commit}" ]]; then
  echo "verify-pin: hack/openshell-pin line 1 must contain '<tag> <commit>'" >&2
  exit 1
fi

echo "verify-pin: OpenShell pinned to ${pin_tag} (${pin_commit})"

# Regression guard: the Makefile extracts the pin with awk NR==1{print $1}.
# If that value contains whitespace or is not a single tag, ldflags break.
makefile_pin="$(awk 'NR==1{print $1}' "${pin_file}")"
if [[ -z "${makefile_pin}" ]]; then
  echo "verify-pin: Makefile awk extraction yielded empty pin — check hack/openshell-pin line 1" >&2
  exit 1
fi
if [[ "${makefile_pin}" != "${makefile_pin%%[[:space:]]*}" ]]; then
  echo "verify-pin: Makefile pin contains whitespace: '${makefile_pin}' — ldflags will break" >&2
  exit 1
fi
if ! [[ "${makefile_pin}" =~ ^v[0-9]+\.[0-9]+\.[0-9] ]]; then
  echo "verify-pin: Makefile pin '${makefile_pin}' does not look like a version tag" >&2
  exit 1
fi
echo "verify-pin: Makefile pin extraction OK (${makefile_pin})"

# --- Line 2: sdk-go tag + commit (required) ---
sdk_line="$(sed -n '2p' "${pin_file}")"
if [[ -z "${sdk_line}" ]]; then
  echo "verify-pin: hack/openshell-pin line 2 missing — must be 'sdk-go <tag> <commit>'" >&2
  exit 1
fi
sdk_prefix="" sdk_tag="" sdk_commit=""
read -r sdk_prefix sdk_tag sdk_commit <<< "${sdk_line}"
if [[ "${sdk_prefix}" != "sdk-go" || -z "${sdk_tag}" || -z "${sdk_commit}" ]]; then
  echo "verify-pin: hack/openshell-pin line 2 must be 'sdk-go <tag> <commit>'" >&2
  exit 1
fi
echo "verify-pin: sdk-go pinned to ${sdk_tag} (${sdk_commit})"

# Cross-check: OpenShell tag and sdk-go tag should track the same release.
# Set VERIFY_PIN_ALLOW_TAG_DIVERGENCE=1 for a deliberate, documented divergence.
if [[ "${pin_tag}" != "${sdk_tag}" ]]; then
  if [[ "${VERIFY_PIN_ALLOW_TAG_DIVERGENCE:-0}" == "1" ]]; then
    echo "verify-pin: OpenShell tag ${pin_tag} differs from sdk-go tag ${sdk_tag} (divergence allowed by VERIFY_PIN_ALLOW_TAG_DIVERGENCE=1)" >&2
  else
    echo "verify-pin: ERROR: OpenShell tag ${pin_tag} differs from sdk-go tag ${sdk_tag}" >&2
    echo "verify-pin: (the two are expected to track the same release)" >&2
    echo "verify-pin: set VERIFY_PIN_ALLOW_TAG_DIVERGENCE=1 to override for a deliberate divergence" >&2
    exit 1
  fi
fi

# 0. The compiled-in default pin must match the pin file.
version_go="${repo_root}/internal/version/version.go"
escaped_pin_tag="$(printf '%s' "${pin_tag}" | sed 's/[.[\*^$()+?{|]/\\&/g')"
if ! grep -qE '^[[:space:]]*const[[:space:]]+defaultOpenShellPin[[:space:]]*=[[:space:]]*"'"${escaped_pin_tag}"'"' "${version_go}"; then
  echo "verify-pin: internal/version/version.go defaultOpenShellPin != ${pin_tag}" >&2
  grep "defaultOpenShellPin" "${version_go}" >&2 || true
  exit 1
fi
echo "verify-pin: source default pin matches ${pin_tag} — OK"

# 1. Verify go.mod SDK dependency matches the sdk-go pin (exact version comparison).
gomod_sdk_version="$(awk '/github[.]com\/ai-openshell\/sdk-go[[:space:]]/ {print $2}' "${go_mod}")"
if [[ -z "${gomod_sdk_version}" ]]; then
  echo "verify-pin: go.mod does not require github.com/ai-openshell/sdk-go — it must be a dependency" >&2
  exit 1
fi
if [[ "${gomod_sdk_version}" != "${sdk_tag}" ]]; then
  echo "verify-pin: go.mod SDK version ${gomod_sdk_version} != pinned ${sdk_tag}" >&2
  exit 1
fi
echo "verify-pin: go.mod SDK version matches ${sdk_tag} — OK"

# Fail if go.mod has a replace directive for the SDK.
if grep -qE '^[[:space:]]*replace[[:space:]]+github[.]com/ai-openshell/sdk-go' "${go_mod}"; then
  echo "verify-pin: go.mod has a replace directive for the SDK — remove it" >&2
  exit 1
fi

# Legacy check: fail if old module path still referenced.
if grep -q "NVIDIA/OpenShell/sdk/go" "${go_mod}"; then
  echo "verify-pin: go.mod still references old SDK path github.com/NVIDIA/OpenShell/sdk/go" >&2
  exit 1
fi

# 2. When network is available, confirm the OpenShell tag still resolves to the pinned commit.
if [[ "${VERIFY_PIN_OFFLINE:-0}" != "1" ]]; then
  remote_commit="$(git ls-remote https://github.com/ai-openshell/openshell "refs/tags/${pin_tag}^{}" 2>/dev/null | awk '{print $1}' || true)"
  if [[ -z "${remote_commit}" ]]; then
    remote_commit="$(git ls-remote https://github.com/ai-openshell/openshell "refs/tags/${pin_tag}" 2>/dev/null | awk '{print $1}' || true)"
  fi
  if [[ -z "${remote_commit}" ]]; then
    echo "verify-pin: could not reach upstream to confirm the OpenShell tag (set VERIFY_PIN_OFFLINE=1 to skip)" >&2
    exit 1
  fi
  if [[ "${remote_commit}" != "${pin_commit}" ]]; then
    echo "verify-pin: tag ${pin_tag} now points at ${remote_commit}, not ${pin_commit}" >&2
    exit 1
  fi
  echo "verify-pin: upstream OpenShell tag ${pin_tag} still resolves to ${pin_commit} — OK"

  # 2b. Verify sdk-go tag resolves to the pinned commit.
  sdk_remote="$(git ls-remote https://github.com/ai-openshell/sdk-go "refs/tags/${sdk_tag}^{}" 2>/dev/null | awk '{print $1}' || true)"
  if [[ -z "${sdk_remote}" ]]; then
    sdk_remote="$(git ls-remote https://github.com/ai-openshell/sdk-go "refs/tags/${sdk_tag}" 2>/dev/null | awk '{print $1}' || true)"
  fi
  if [[ -z "${sdk_remote}" ]]; then
    echo "verify-pin: could not reach sdk-go to confirm tag (set VERIFY_PIN_OFFLINE=1 to skip)" >&2
    exit 1
  fi
  if [[ "${sdk_remote}" != "${sdk_commit}" ]]; then
    echo "verify-pin: sdk-go tag ${sdk_tag} now points at ${sdk_remote}, not ${sdk_commit}" >&2
    exit 1
  fi
  echo "verify-pin: sdk-go tag ${sdk_tag} still resolves to ${sdk_commit} — OK"
else
  echo "verify-pin: VERIFY_PIN_OFFLINE=1 set — skipping upstream tag checks"
  # Offline binding: verify go.sum records the pinned SDK version.
  go_sum="${repo_root}/go.sum"
  if [[ -f "${go_sum}" ]]; then
    escaped_sdk_tag="$(printf '%s' "${sdk_tag}" | sed 's/[.[\*^$()+?{|]/\\&/g')"
    if grep -q "github[.]com/ai-openshell/sdk-go ${escaped_sdk_tag}" "${go_sum}"; then
      echo "verify-pin: go.sum records sdk-go ${sdk_tag} — OK"
    else
      echo "verify-pin: go.sum does not record sdk-go ${sdk_tag} — run go mod tidy" >&2
      exit 1
    fi
  fi
fi

echo "verify-pin: OK"
