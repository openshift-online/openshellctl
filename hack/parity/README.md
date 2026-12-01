# Upstream CLI parity tracking

This directory holds the extracted upstream CLI structure and extensions
manifest used by the parity tests in `internal/cli/`.

## Files

- **`upstream_cli_v0.1.10.json`** — Structured JSON representation of the
  upstream Rust CLI tree at `v0.1.10`. Extracted by `hack/parity/extract/`
  from `hack/parity/extract/testdata/main_v0.1.10.rs`.
- **`openshellctl_extensions.json`** — Commands and flags that exist only
  in openshellctl (no upstream equivalent). Read by parity tests.
- **`extract/`** — Go program that parses Rust clap derive definitions and
  emits the JSON above. See `extract/main.go`.
- **`extract/testdata/main_v0.1.10.rs`** — Vendored upstream `main.rs` from
  [`ai-openshell/openshell`](https://github.com/ai-openshell/openshell) at
  tag `v0.1.10` (commit `152c59d3178039e3fbb4a5595f9fff7216a6be92`).
- **`extract/testdata/main_v0.1.5.rs`** — Same, at tag `v0.1.5`.

## The two-line `hack/openshell-pin` format

```
v0.1.10 152c59d3178039e3fbb4a5595f9fff7216a6be92
sdk-go v0.1.10 0d1cc50eb65984855d3e7ed9bfdd0fb77112b056
```

- **Line 1**: `<upstream-tag> <commit-sha>` — the pinned upstream
  `openshell` release.
- **Line 2**: `sdk-go <sdk-tag> <sdk-commit>` — the pinned Go SDK version.

The Makefile reads line 1 field 1 (`awk 'NR==1{print $1}'`) for the
`-X main.openshellPin` ldflag. `hack/verify-pin.sh` validates both lines
against `go.mod`, `internal/version/version.go`, and (when online) the
upstream git tags.

## Regenerating the JSON

```bash
go run ./hack/parity/extract/ --tag v0.1.10 \
  hack/parity/extract/testdata/main_v0.1.10.rs \
  > hack/parity/upstream_cli_v0.1.10.json
```

`make verify-parity` runs this command and diffs the output against the
committed JSON. If the diff is non-empty, the JSON is stale.

## Bumping to a new upstream tag

1. Obtain the new `main.rs` from the upstream repository at the new tag.
2. Place it in `hack/parity/extract/testdata/main_<new-tag>.rs`.
3. Update line 1 of `hack/openshell-pin` with the new tag and commit SHA.
4. Update line 2 if the SDK tag also changes.
5. Update `internal/version/version.go` `defaultOpenShellPin` constant.
6. Update the `upstreamPinTag` constant in `internal/cli/parity_classifications_test.go`.
7. Regenerate: `go run ./hack/parity/extract/ --tag <new-tag> hack/parity/extract/testdata/main_<new-tag>.rs > hack/parity/upstream_cli_<new-tag>.json`
8. Run `make verify` to confirm everything is consistent.

## Environment variables

- **`VERIFY_PIN_ALLOW_TAG_DIVERGENCE=1`** — allow the OpenShell tag and
  sdk-go tag in `hack/openshell-pin` to differ (for deliberate divergence).
- **`VERIFY_PIN_OFFLINE=1`** — skip `git ls-remote` checks against the
  upstream repositories (for offline/sandboxed environments).

## Golden-output parity

In addition to structural CLI parity (command/flag coverage), the golden-output
harness (`internal/cli/golden_test.go`) verifies byte-for-byte output parity
against upstream-derived golden files. See `docs/golden-output-runbook.md` for
the full workflow and `internal/cli/testdata/golden/PROVENANCE.md` for the
derivation of each upstream golden file.

## Running parity checks

```bash
make verify-parity     # checks JSON is current
make test              # includes parity + golden-output tests in internal/cli/
```
