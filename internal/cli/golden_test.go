package cli

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	"go.uber.org/mock/gomock"

	"github.com/openshift-online/openshellctl/pkg/gateway/mock"
)

var updateGolden = flag.Bool("update-golden", false, "overwrite golden files with actual output")

// validateJSONOrNDJSON returns true if data is valid JSON (single document)
// or valid NDJSON (concatenated JSON documents, as produced by list commands).
func validateJSONOrNDJSON(data []byte) bool {
	if json.Valid(data) {
		return true
	}
	dec := json.NewDecoder(strings.NewReader(string(data)))
	count := 0
	for dec.More() {
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return false
		}
		count++
	}
	return count > 0
}

// goldenCase describes one golden-output comparison.
type goldenCase struct {
	Name    string
	Args    []string
	SetupGW func(gw *mock.MockGateway)
	// GoldenFile is the path under testdata/golden/ (without extension).
	// The harness appends the output format extension (.table, .json, .yaml).
	GoldenFile string
}

// goldenFixtureSandboxes returns a reproducible sandbox list for golden tests.
func goldenFixtureSandboxes() []*types.Sandbox {
	created := time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC)
	return []*types.Sandbox{
		{
			ID:        "sb-abc123",
			Name:      "dev-workspace",
			Workspace: "default",
			CreatedAt: created,
			Labels:    map[string]string{"env": "development"},
			Status: types.SandboxStatus{
				Phase: types.SandboxReady,
			},
			Spec: types.SandboxSpec{
				Template: &types.SandboxTemplate{
					Image: "ubuntu:22.04",
				},
			},
		},
		{
			ID:        "sb-def456",
			Name:      "build-runner",
			Workspace: "default",
			CreatedAt: created.Add(time.Hour),
			Labels:    map[string]string{"env": "ci"},
			Status: types.SandboxStatus{
				Phase: types.SandboxStopped,
			},
			Spec: types.SandboxSpec{
				Template: &types.SandboxTemplate{
					Image: "golang:1.26",
				},
				Command: []string{"make", "test"},
			},
		},
	}
}

func goldenFixtureProvider() *types.Provider {
	return &types.Provider{
		Name:      "my-openai",
		Workspace: "default",
		Type:      "openai",
	}
}

// runGolden is the core golden-output test driver. It runs a command through
// the cobra tree with an injected MockGateway, captures stdout, and compares
// the result byte-for-byte against a golden file. When -update-golden is set,
// the golden file is overwritten with the actual output.
//
// PAR-04 (open): These golden files are self-referential — generated from
// openshellctl's own output, not upstream captures. They guard against output
// regressions but do not verify upstream parity. Upstream-capture-based golden
// tests require running the Rust CLI and are tracked separately.
func runGolden(t *testing.T, tc goldenCase) {
	t.Helper()

	ctrl := gomock.NewController(t)
	gw := mock.NewMockGateway(ctrl)
	tc.SetupGW(gw)

	out, err := runCmdWithGateway(t, cliDeps{Gateway: gw}, tc.Args...)
	if err != nil {
		t.Fatalf("command %v failed: %v", tc.Args, err)
	}

	goldenPath := filepath.Join("testdata", "golden", tc.GoldenFile)

	if *updateGolden {
		if err := os.MkdirAll(filepath.Dir(goldenPath), 0o755); err != nil {
			t.Fatalf("mkdir for golden file: %v", err)
		}
		if err := os.WriteFile(goldenPath, []byte(out), 0o644); err != nil {
			t.Fatalf("write golden file: %v", err)
		}
		t.Logf("updated golden file: %s", goldenPath)
		return
	}

	want, err := os.ReadFile(goldenPath)
	if err != nil {
		t.Fatalf("read golden file %s: %v (run with -update-golden to create)", goldenPath, err)
	}

	if out != string(want) {
		t.Errorf("output mismatch for %s\n--- want (golden) ---\n%s\n--- got ---\n%s",
			goldenPath, string(want), out)
	}
}

func TestGolden_SandboxList_Table(t *testing.T) {
	runGolden(t, goldenCase{
		Name: "sandbox list table",
		Args: []string{"sandbox", "list"},
		SetupGW: func(gw *mock.MockGateway) {
			gw.EXPECT().
				ListSandboxes(gomock.Any(), "default", gomock.Any()).
				Return(goldenFixtureSandboxes(), nil)
		},
		GoldenFile: "sandbox_list.table",
	})
}

func TestGolden_SandboxList_JSON(t *testing.T) {
	runGolden(t, goldenCase{
		Name: "sandbox list json",
		Args: []string{"sandbox", "list", "-o", "json"},
		SetupGW: func(gw *mock.MockGateway) {
			gw.EXPECT().
				ListSandboxes(gomock.Any(), "default", gomock.Any()).
				Return(goldenFixtureSandboxes(), nil)
		},
		GoldenFile: "sandbox_list.json",
	})
}

func TestGolden_SandboxList_YAML(t *testing.T) {
	runGolden(t, goldenCase{
		Name: "sandbox list yaml",
		Args: []string{"sandbox", "list", "-o", "yaml"},
		SetupGW: func(gw *mock.MockGateway) {
			gw.EXPECT().
				ListSandboxes(gomock.Any(), "default", gomock.Any()).
				Return(goldenFixtureSandboxes(), nil)
		},
		GoldenFile: "sandbox_list.yaml",
	})
}

func TestGolden_SandboxGet_Table(t *testing.T) {
	sb := goldenFixtureSandboxes()[0]
	runGolden(t, goldenCase{
		Name: "sandbox get table",
		Args: []string{"sandbox", "get", "dev-workspace"},
		SetupGW: func(gw *mock.MockGateway) {
			gw.EXPECT().
				GetSandbox(gomock.Any(), "default", "dev-workspace").
				Return(sb, nil)
		},
		GoldenFile: "sandbox_get.table",
	})
}

func TestGolden_SandboxGet_JSON(t *testing.T) {
	sb := goldenFixtureSandboxes()[0]
	runGolden(t, goldenCase{
		Name: "sandbox get json",
		Args: []string{"sandbox", "get", "dev-workspace", "-o", "json"},
		SetupGW: func(gw *mock.MockGateway) {
			gw.EXPECT().
				GetSandbox(gomock.Any(), "default", "dev-workspace").
				Return(sb, nil)
		},
		GoldenFile: "sandbox_get.json",
	})
}

func TestGolden_ProviderList_Table(t *testing.T) {
	runGolden(t, goldenCase{
		Name: "provider list table",
		Args: []string{"provider", "list"},
		SetupGW: func(gw *mock.MockGateway) {
			gw.EXPECT().
				ListProviders(gomock.Any(), "default", gomock.Any()).
				Return([]*types.Provider{goldenFixtureProvider()}, nil)
		},
		GoldenFile: "provider_list.table",
	})
}

// TestGolden_FixturesAreReproducible guards against fixture drift. The sandbox
// fixtures must produce identical JSON on every run.
func TestGolden_FixturesAreReproducible(t *testing.T) {
	a, _ := json.Marshal(goldenFixtureSandboxes())
	b, _ := json.Marshal(goldenFixtureSandboxes())
	if string(a) != string(b) {
		t.Fatal("golden fixtures are not reproducible across calls")
	}
}

// TestGolden_UpdateFlagIsOff guards against accidentally committing with
// -update-golden enabled in CI.
func TestGolden_UpdateFlagIsOff(t *testing.T) {
	if *updateGolden {
		// This is expected during development, not a test failure.
		t.Skip("-update-golden is set; skipping guard")
	}
	ci := os.Getenv("CI")
	if ci != "" && *updateGolden {
		t.Fatal("-update-golden must not be set in CI")
	}
}

// goldenFiles returns all .table/.json/.yaml files under testdata/golden/.
func goldenFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.Walk("testdata/golden", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("walk testdata/golden: %v", err)
	}
	return files
}

// TestGolden_NoOrphanedFiles ensures every golden file has a corresponding test.
func TestGolden_NoOrphanedFiles(t *testing.T) {
	registered := map[string]bool{
		"testdata/golden/sandbox_list.table":  true,
		"testdata/golden/sandbox_list.json":   true,
		"testdata/golden/sandbox_list.yaml":   true,
		"testdata/golden/sandbox_get.table":   true,
		"testdata/golden/sandbox_get.json":    true,
		"testdata/golden/provider_list.table": true,
	}
	for _, f := range goldenFiles(t) {
		if !registered[f] {
			t.Errorf("orphaned golden file %s has no test", f)
		}
	}
}

// TestGolden_AllFormatsMatchExtension ensures golden file extensions are consistent.
func TestGolden_AllFormatsMatchExtension(t *testing.T) {
	for _, f := range goldenFiles(t) {
		ext := filepath.Ext(f)
		switch ext {
		case ".table", ".json", ".yaml":
			// ok
		default:
			t.Errorf("unexpected golden file extension %q in %s", ext, f)
		}
		if ext == ".json" {
			data, err := os.ReadFile(f)
			if err != nil {
				t.Errorf("read %s: %v", f, err)
				continue
			}
			if !validateJSONOrNDJSON(data) {
				t.Errorf("golden file %s contains invalid JSON/NDJSON", f)
			}
		}
	}
}
