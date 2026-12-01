# Golden file provenance

Derived golden files represent what the upstream openshell CLI at v0.1.10
(commit 152c59d3178039e3fbb4a5595f9fff7216a6be92) would print for the
fixture data under fixtures/. They were derived by reading the Rust
rendering source, not by running the binary.

## Upstream source locations

| Golden file | Upstream file | Lines | Fixture | Assumptions |
|---|---|---|---|---|
| upstream_sandbox_list.table | run.rs | 2874-3022 | sandbox_list.json | None |
| upstream_sandbox_list.json | run.rs, output.rs | 2874-3022, 71-106 | sandbox_list.json | serde_json::to_string_pretty: 2-space indent, insertion-order keys (assumption-bearing) |
| upstream_sandbox_list.yaml | run.rs, output.rs | 2874-3022, 71-106 | sandbox_list.json | serde_yml: block style, sorted keys (assumption-bearing) |
| upstream_sandbox_get.table | run.rs | 1627-1792 | sandbox_get.json | None |
| upstream_sandbox_get.json | run.rs | 3326-3410 | sandbox_get.json | serde_json::to_string_pretty (assumption-bearing) |
| upstream_provider_list.table | commands/provider.rs | 1496-1619 | provider_list.json | None |
| upstream_provider_list.json | commands/provider.rs, output.rs | 1418-1481, 71-106 | provider_list.json | serde_json conditional field insertion (assumption-bearing) |
| upstream_provider_list.yaml | commands/provider.rs, output.rs | 1418-1481, 71-106 | provider_list.json | serde_yml (assumption-bearing) |
| upstream_provider_get.table | commands/provider.rs | 1346-1416 | provider_get.json | None |
| upstream_sandbox_provider_list.table | commands/provider.rs | 314-368 | sandbox_provider_list.json | None |

## Assumptions

### serde_json::to_string_pretty (all JSON goldens)
Documented behaviour: 2-space indent, keys in Map insertion order.
Source: serde_json 1.x documentation. Relied on for key ordering in JSON output.

### serde_yml / openshell_core::yaml::to_string (all YAML goldens)
Documented behaviour: YAML block style output with trailing newline.
Source: serde_yml documentation. Keys in sorted order (YAML mapping default).
The exact whitespace and quoting style of serde_yml output is an assumption.

### format_epoch_ms (all timestamp fields)
Derived from commands/common.rs:76-101. Howard Hinnant civil_from_days
algorithm. Format: "YYYY-MM-DD HH:MM:SS" UTC.

### phase_name (sandbox phase fields)
Derived from commands/common.rs:58-73. Title-case phase names matching
the Go SandboxPhase constants.

## Color

All goldens assume color disabled (not a TTY). Upstream decides color based
on isatty(stdout) && NO_COLOR env unset. With color disabled, .bold(),
.cyan(), .dimmed() are no-ops and produce plain text.
