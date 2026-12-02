# Golden file provenance

Derived golden files represent what the upstream openshell CLI at v0.1.10
(commit 152c59d3178039e3fbb4a5595f9fff7216a6be92) would print for the
fixture data under fixtures/. They were derived by reading the Rust
rendering source, not by running the binary.

## Upstream source locations

| Golden file | Upstream file | Lines | Fixture | Assumptions |
|---|---|---|---|---|
| upstream_sandbox_list.table | run.rs | 2874-3022 | sandbox_list.json | None |
| upstream_sandbox_list.json | run.rs, output.rs | 3034-3149, 44-63, 71-106 | sandbox_list.json | serde_json::to_string_pretty, 2-space indent; key order not asserted (see Key ordering note) |
| upstream_sandbox_list.yaml | run.rs, output.rs, noyalib ser.rs | 3034-3149, 71-106, 646-656, 688-821, 1388-1476, 1564-1610 | sandbox_list.json | noyalib defaults: 2-space indent, block style, auto scalar, compact_list_indent=false; openshell_core::yaml::to_string post-processing quotes timestamp-like strings |
| upstream_sandbox_get.table | run.rs | 1627-1876 | sandbox_get.json | None. With a default GetSandboxConfigResponse (policy_source=UNSPECIFIED=0≠GLOBAL=2), prints "Policy source: sandbox". Trailing space after Labels: (run.rs:1774) and Annotations: (run.rs:1785). |
| upstream_sandbox_get.json | run.rs | 3034-3149, 3326-3393 | sandbox_get.json | sandbox_detail_to_json adds 8 keys to the 17 from sandbox_to_json: restart_policy, main_process_instance_id, restart_count, next_restart_at_ms, main_process_started_at_ms, policy_source, revision, policy |
| upstream_provider_list.table | commands/provider.rs | 1496-1619 | provider_list.json | None |
| upstream_provider_list.json | commands/provider.rs, output.rs | 1418-1481, 44-63, 71-106 | provider_list.json | serde_json conditional field insertion; fields with zero/empty values are omitted (resource_version=0, empty labels, no created_time) |
| upstream_provider_list.yaml | commands/provider.rs, output.rs, noyalib ser.rs | 1418-1481, 71-106, 646-656 | provider_list.json | Same noyalib defaults as sandbox_list.yaml |
| upstream_provider_get.table | commands/provider.rs | 1346-1416 | provider_get.json | None |
| upstream_sandbox_provider_list.table | commands/provider.rs | 314-368 | sandbox_provider_list.json | None |
| upstream_whoami.table | run.rs | 192-207 | whoami.json | None |
| upstream_sandbox_list_ids.table | run.rs | 2924-2930 | sandbox_list.json | None |
| upstream_sandbox_list_names.table | run.rs | 2931-2940 | sandbox_list.json | None |
| upstream_provider_list_names.table | commands/provider.rs | 1544-1553 | provider_list.json | None |

## Comparison rule

Table goldens (.table) are compared byte-exact; JSON (.json) and YAML (.yaml) goldens are compared structurally, so mapping key order, insignificant whitespace, quoting style, and a trailing newline are not asserted.

## Key ordering note

Whether upstream emits keys in insertion order depends on whether
serde_json `preserve_order` is active in the particular build
(Cargo.lock shows an `indexmap` dependency, suggesting it is active in
the builds examined, but this is a build configuration detail, not a
guaranteed contract). Key order in the JSON and YAML goldens is
therefore not asserted — the golden test harness compares these formats
structurally.

## YAML serialisation evidence (noyalib 0.0.53)

Source: third-party/noyalib-0.0.53/src/ser.rs

- **Mapping type** (value/mapping.rs:45): `IndexMap<String, Value>` — insertion-order iteration.
- **Default config** (ser.rs:106-124): indent=2, block style, auto scalar, compact_list_indent=false, prefer_single_quotes=false.
- **Empty string** (ser.rs:996-1003): `""` (double-quoted; prefer_single_quotes=false).
- **Empty map** (ser.rs:1572-1575): `{}`.
- **Empty sequence** (ser.rs:1396-1399): `[]`.
- **Null** (ser.rs:700): `null`.
- **Sequence indentation** (ser.rs:1405-1408): dash at `indent * config.indent` spaces; with compact_list_indent=false, sequence under a mapping key is at parent indent+1 (ser.rs:1591-1606).
- **Timestamp-like strings**: noyalib's auto quoting catches strings that look like YAML 1.1 timestamps via `looks_like_number` → `resolves_as_non_string` (ser.rs:826-886). The `yaml` wrapper in `openshell-policy-schema/src/yaml.rs` re-emits strings needing legacy quotes with `quote_all`, which writes single quotes.
- **Trailing newline**: noyalib `value_to_string` (ser.rs:646-656) does NOT append a trailing newline. Upstream output.rs uses `print!` (not `println!`) for YAML, so no trailing newline is appended.

## Color

All goldens assume color disabled (not a TTY). Upstream resolves color
via `color::init` (color.rs:95-141) which checks (highest precedence
first): `--color always|never` flag, `NO_COLOR` env, `FORCE_COLOR` env,
then `isatty(stream) && terminal_supports_ansi`. With color disabled,
`.bold()`, `.cyan()`, `.dimmed()` produce plain text (color.rs:200-209).

## Assumptions

### serde_json::to_string_pretty (all JSON goldens)
Documented behaviour: 2-space indent. Key order depends on whether
`preserve_order` is active in the upstream build — not asserted in the
goldens. Source: serde_json 1.x documentation.

### noyalib / openshell_core::yaml::to_string (all YAML goldens)
Block style output, 2-space indent, double-quoted empty strings and
single-quoted timestamp-like strings, no trailing newline. Key order
depends on the upstream build configuration and is not asserted.
Source: noyalib 0.0.53 ser.rs (lines cited above) and
openshell-policy-schema/src/yaml.rs:81-122.

### format_epoch_ms (all timestamp fields)
Derived from commands/common.rs:76-101. Howard Hinnant civil_from_days
algorithm. Format: "YYYY-MM-DD HH:MM:SS" UTC.

### phase_name (sandbox phase fields)
Derived from commands/common.rs:58-73. Title-case phase names matching
the Go SandboxPhase constants.
