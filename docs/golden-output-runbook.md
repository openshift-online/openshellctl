# Golden-output capture runbook

The committed golden files (`internal/cli/testdata/golden/`) are generated
from openshellctl's own output and serve as regression guards — they catch
unintended output changes but do not verify upstream parity. Upstream-capture-based
golden tests require running the Rust CLI against a live gateway and are
tracked separately.

This runbook describes how to capture upstream CLI output at a specific tag
for use as golden-test reference fixtures once upstream captures are available.
The capture is human-gated — it requires a running integration gateway.

## Prerequisites

- Upstream `openshell` binary at the target tag (e.g. v0.1.10)
- An integration gateway with at least one sandbox and one provider
- Access to run commands against the gateway

## Capture procedure

### 1. Set up the target binary

```bash
# Build or download the upstream binary at the target tag
cargo install --git https://github.com/ai-openshell/openshell --tag v0.1.10 openshell-cli
```

### 2. Capture output for each implemented command

For each command with golden tests, capture table, JSON, and YAML output:

```bash
export GW="--gateway your-gateway-name"

# sandbox list
openshell $GW sandbox list              > sandbox_list.table
openshell $GW sandbox list -o json      > sandbox_list.json
openshell $GW sandbox list -o yaml      > sandbox_list.yaml

# sandbox get
openshell $GW sandbox get <name>        > sandbox_get.table
openshell $GW sandbox get <name> -o json > sandbox_get.json

# provider list (table only — no JSON golden test exists)
openshell $GW provider list             > provider_list.table
```

### 3. Extract proto response fixtures

The proto responses are what MockGateway serves in tests. To capture them,
use the upstream binary with `-vvv` (which may log the wire-format proto)
or use `grpcurl` against the gateway:

```bash
grpcurl -d '{"workspace":"default"}' gateway:443 openshell.v1.SandboxService/ListSandboxes
```

### 4. Add to test fixtures

1. Convert the proto responses to Go fixture functions in
   `internal/cli/golden_test.go` (see `goldenFixtureSandboxes`)
2. Place the captured upstream output in `internal/cli/testdata/golden/`
3. Run `go test ./internal/cli/ -run TestGolden` to verify byte-match
4. If output differs, update the openshellctl rendering to match upstream
   or document the difference in `docs/deliberate-differences.md`

## Extending the harness

To add a new command's golden test:

1. Add a fixture function returning the mock data
2. Add a `goldenCase` test function in `golden_test.go`
3. Register the golden file path in `TestGolden_NoOrphanedFiles`
4. Run with `-update-golden` to generate the initial file
5. Verify the output matches upstream (or document the difference)
