# Golden-output runbook

The golden-output harness (`internal/cli/golden_test.go`) compares CLI
output against reference files under `internal/cli/testdata/golden/`.
Table goldens (`.table`) are compared byte-for-byte; JSON (`.json`) and
YAML (`.yaml`) goldens are compared structurally (key order, whitespace,
quoting style, and trailing newlines are ignored).

## Golden file types

| Prefix | Source | Purpose | `-update-golden` |
|--------|--------|---------|-------------------|
| `upstream_` | Derived from upstream Rust source | Parity verification | **Blocked** |
| _(none)_ | openshellctl's own output | Regression guard for commands without an upstream golden | Allowed |

Most commands now use upstream-derived goldens only. Self-generated
goldens remain for commands or formats without an upstream golden:
`provider_get.json` (`provider get -o json`, no upstream golden for
this format) and `whoami.table` (`whoami`, regression guard alongside
the upstream-derived `upstream_whoami.table`).

**Derived goldens are never updated from openshellctl output.** If
openshellctl output diverges from a derived golden, either fix the
rendering code or add an entry to `knownGoldenGaps` keyed by the Jira
card that tracks the fix.

## Comparison rule

Table goldens (.table) are compared byte-exact; JSON (.json) and YAML (.yaml) goldens are compared structurally, so mapping key order, insignificant whitespace, quoting style, and a trailing newline are not asserted.

## Fixture files

Test data lives in `testdata/golden/fixtures/*.json`. Each fixture is
a JSON document matching the upstream API shape. Fixture types in
`golden_test.go` unmarshal these into Go SDK types that MockGateway
returns.

Adding a new fixture:

1. Create `testdata/golden/fixtures/<name>.json` matching the upstream
   API response shape.
2. Add a loader function (`loadFixture<Type>`) if the shape is new.
3. Use the loader in test cases.

## Adding a new command's golden test

1. Add (or reuse) a fixture in `testdata/golden/fixtures/`.
2. Derive the upstream golden from the Rust rendering source and add
   it to `testdata/golden/` with the `upstream_` prefix.
3. Add a `goldenCase` in `TestGolden_UpstreamParity`.
4. Register the file path in `TestGolden_NoOrphanedFiles`.
5. Document the derivation in `testdata/golden/PROVENANCE.md`.
6. If the command cannot yet match upstream, add an entry to
   `knownGoldenGaps` with the Jira card that owns the fix.
7. Only add a self-generated golden (`TestGolden_OutputFormats`) if
   there is no upstream golden for the command/format.

## Deriving upstream goldens

Upstream goldens are derived by reading the Rust rendering source at
the pinned tag, not by running the binary. See
`testdata/golden/PROVENANCE.md` for source locations and assumptions.

When deriving a new golden:

1. Identify the rendering function in the upstream source for the
   command and format.
2. Trace the data flow from proto response through any transformations
   (e.g. `format_epoch_ms`, `phase_name`) to the final output.
3. Apply the fixture data through that code path by hand.
4. Record the source location and any assumptions (e.g. serde_json key
   ordering) in `PROVENANCE.md`.

## Known gaps

The `knownGoldenGaps` allow-list in `golden_test.go` is empty: all 14
upstream-derived goldens match.

Commands with upstream-derived goldens:

- `sandbox list` — table, json, yaml, `--names`, `--ids`
- `sandbox get` — table, json
- `provider list` — table, json, yaml, `--names`
- `provider get` — table
- `sandbox provider list` — table
- `whoami` — table

The other implemented commands (`sandbox create`, `sandbox delete`,
`sandbox stop`, `sandbox start`, `sandbox exec`, `sandbox connect`,
`sandbox upload`, `sandbox download`, `sandbox ssh-config`, `provider
create`, `provider update`, `provider delete`, `gateway add`,
`gateway list`, `gateway select`, `gateway remove`, `gateway login`,
`gateway logout`, `token show`, `token refresh`, `token inspect`,
`doctor`, `policy lint`, `logs`, `version`, `completion`, `update`)
do not have upstream-derived goldens yet.

Scenarios not exercised by fixtures: zero items (empty list), the
`--all-workspaces` flag, a non-empty sandbox configuration or policy,
providers with credential handles or labels, and stdout versus stderr
destination.

## Regenerating openshellctl goldens

```bash
go test ./internal/cli/ -run TestGolden_OutputFormats -update-golden
```

This overwrites the non-derived golden files with current openshellctl
output. It refuses to touch `upstream_*` files.
