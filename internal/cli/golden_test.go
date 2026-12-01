package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	"go.uber.org/mock/gomock"
	"go.yaml.in/yaml/v3"

	"github.com/openshift-online/openshellctl/pkg/gateway/mock"
)

var updateGolden = flag.Bool("update-golden", false, "overwrite golden files with actual output (never overwrites derived goldens)")

// --- Fixture loading from JSON files ---

type fixtureSpec struct {
	Template *fixtureTemplate `json:"template,omitempty"`
	Command  []string         `json:"command,omitempty"`
}

type fixtureTemplate struct {
	Image string `json:"image"`
}

type fixtureStatus struct {
	Phase                string `json:"phase"`
	CurrentPolicyVersion uint32 `json:"current_policy_version"`
}

type fixtureSandbox struct {
	ID              string            `json:"id"`
	Name            string            `json:"name"`
	Workspace       string            `json:"workspace"`
	CreatedAt       time.Time         `json:"created_at"`
	Labels          map[string]string `json:"labels"`
	Annotations     map[string]string `json:"annotations"`
	ResourceVersion uint64            `json:"resource_version"`
	Status          fixtureStatus     `json:"status"`
	Spec            fixtureSpec       `json:"spec"`
}

type fixtureProviderSpec struct {
	Credentials       map[string]string          `json:"credentials"`
	Config            map[string]string          `json:"config"`
	CredentialHandles map[string]json.RawMessage `json:"credential_handles"`
}

type fixtureProvider struct {
	ID              string              `json:"id"`
	Name            string              `json:"name"`
	Workspace       string              `json:"workspace"`
	Type            string              `json:"type"`
	CreatedAt       time.Time           `json:"created_at"`
	ResourceVersion uint64              `json:"resource_version"`
	Spec            fixtureProviderSpec `json:"spec"`
}

type fixtureCurrentUser struct {
	Subject          string   `json:"subject"`
	DisplayName      string   `json:"display_name"`
	IdentityProvider string   `json:"identity_provider"`
	Roles            []string `json:"roles"`
	Scopes           []string `json:"scopes"`
}

func loadFixtureSandboxes(t *testing.T, path string) []*types.Sandbox {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", "fixtures", path))
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	var doc struct {
		Sandboxes []fixtureSandbox `json:"sandboxes"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
	out := make([]*types.Sandbox, len(doc.Sandboxes))
	for i, fs := range doc.Sandboxes {
		out[i] = fixtureSandboxToType(&fs)
	}
	return out
}

func loadFixtureSandbox(t *testing.T, path string) *types.Sandbox {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", "fixtures", path))
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	var fs fixtureSandbox
	if err := json.Unmarshal(data, &fs); err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
	return fixtureSandboxToType(&fs)
}

func loadFixtureProviders(t *testing.T, path string) []*types.Provider {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", "fixtures", path))
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	var doc struct {
		Providers []fixtureProvider `json:"providers"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
	out := make([]*types.Provider, len(doc.Providers))
	for i, fp := range doc.Providers {
		out[i] = fixtureProviderToType(&fp)
	}
	return out
}

func loadFixtureSandboxProviders(t *testing.T, path string) (string, []*types.Provider) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", "fixtures", path))
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	var doc struct {
		Sandbox   string            `json:"sandbox"`
		Providers []fixtureProvider `json:"providers"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
	out := make([]*types.Provider, len(doc.Providers))
	for i, fp := range doc.Providers {
		out[i] = fixtureProviderToType(&fp)
	}
	return doc.Sandbox, out
}

func loadFixtureProvider(t *testing.T, path string) *types.Provider {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", "fixtures", path))
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	var fp fixtureProvider
	if err := json.Unmarshal(data, &fp); err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
	return fixtureProviderToType(&fp)
}

func loadFixtureCurrentUser(t *testing.T, path string) *types.CurrentUser {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "golden", "fixtures", path))
	if err != nil {
		t.Fatalf("read fixture %s: %v", path, err)
	}
	var fu fixtureCurrentUser
	if err := json.Unmarshal(data, &fu); err != nil {
		t.Fatalf("parse fixture %s: %v", path, err)
	}
	return &types.CurrentUser{
		Subject:          fu.Subject,
		DisplayName:      fu.DisplayName,
		IdentityProvider: fu.IdentityProvider,
		Roles:            fu.Roles,
		Scopes:           fu.Scopes,
	}
}

func fixtureSandboxToType(fs *fixtureSandbox) *types.Sandbox {
	sb := &types.Sandbox{
		ID:              fs.ID,
		Name:            fs.Name,
		Workspace:       fs.Workspace,
		CreatedAt:       fs.CreatedAt,
		Labels:          fs.Labels,
		Annotations:     fs.Annotations,
		ResourceVersion: fs.ResourceVersion,
		Status: types.SandboxStatus{
			Phase:                types.SandboxPhase(fs.Status.Phase),
			CurrentPolicyVersion: fs.Status.CurrentPolicyVersion,
		},
	}
	if fs.Spec.Template != nil {
		sb.Spec.Template = &types.SandboxTemplate{
			Image: fs.Spec.Template.Image,
		}
	}
	if len(fs.Spec.Command) > 0 {
		sb.Spec.Command = fs.Spec.Command
	}
	return sb
}

func fixtureProviderToType(fp *fixtureProvider) *types.Provider {
	return &types.Provider{
		ID:              fp.ID,
		Name:            fp.Name,
		Workspace:       fp.Workspace,
		Type:            fp.Type,
		CreatedAt:       fp.CreatedAt,
		ResourceVersion: fp.ResourceVersion,
		Spec: types.ProviderSpec{
			Credentials: fp.Spec.Credentials,
			Config:      fp.Spec.Config,
		},
	}
}

// --- Known golden gaps ---

// knownGoldenGaps maps derived golden file names to the Jira card that owns
// the fix. The test allows the mismatch only while the gap persists and fails
// when it no longer differs (so the entry can be removed).
var knownGoldenGaps = map[string]string{
	// sandbox list: JSON/YAML key set and ordering differ (Go map vs insertion-order).
	"upstream_sandbox_list.json": "MCS-1631",
	"upstream_sandbox_list.yaml": "MCS-1631",

	// sandbox get table: missing restart_policy, exit_code, restart_count,
	// next_restart, main_process_instance (needs SDK field), policy_source
	// (needs GetSandboxConfig RPC).
	"upstream_sandbox_get.table": "MCS-1631",

	// sandbox get json: missing 19 keys from sandbox_to_json +
	// sandbox_detail_to_json; policy_source/revision/policy need
	// GetSandboxConfig RPC not yet wired.
	"upstream_sandbox_get.json": "MCS-1631",

	// provider list: JSON/YAML key set and ordering differ.
	"upstream_provider_list.json": "MCS-1631",
	"upstream_provider_list.yaml": "MCS-1631",

	// provider get table: layout differs (upstream uses "Provider:\n\n  Id:"
	// block; openshellctl uses "Name:      ..." flat layout) and upstream
	// omits credential/config values, showing only key names.
	"upstream_provider_get.table": "MCS-1631",
}

// --- Golden test driver ---

// goldenCase describes one golden-output comparison.
type goldenCase struct {
	Name    string
	Args    []string
	SetupGW func(gw *mock.MockGateway)
	// GoldenFile is the path under testdata/golden/.
	GoldenFile string
}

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

// goldenOutputsEqual compares got and want using the comparison mode implied by
// the golden file extension. Table goldens (.table) and unknown extensions use
// byte-exact comparison. JSON goldens (.json) are decoded with UseNumber and
// compared structurally (key order and whitespace are ignored). YAML goldens
// (.yaml) are decoded into generic values and compared structurally (key order,
// quoting style, and trailing newlines are ignored). A decode error on got
// returns (false, err).
func goldenOutputsEqual(goldenFile string, got, want []byte) (bool, error) {
	switch filepath.Ext(goldenFile) {
	case ".json":
		return jsonEqual(got, want)
	case ".yaml":
		return yamlEqual(got, want)
	default:
		return bytes.Equal(got, want), nil
	}
}

func jsonEqual(got, want []byte) (bool, error) {
	gotVals, err := decodeAllJSON(got)
	if err != nil {
		return false, fmt.Errorf("decoding got: %w", err)
	}
	wantVals, err := decodeAllJSON(want)
	if err != nil {
		return false, fmt.Errorf("decoding want: %w", err)
	}
	return reflect.DeepEqual(gotVals, wantVals), nil
}

func decodeAllJSON(data []byte) ([]any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var vals []any
	for dec.More() {
		var v any
		if err := dec.Decode(&v); err != nil {
			return nil, err
		}
		vals = append(vals, v)
	}
	if len(vals) == 0 {
		return nil, fmt.Errorf("no JSON values")
	}
	return vals, nil
}

func yamlEqual(got, want []byte) (bool, error) {
	gotDocs, err := decodeAllYAML(got)
	if err != nil {
		return false, fmt.Errorf("decoding got: %w", err)
	}
	wantDocs, err := decodeAllYAML(want)
	if err != nil {
		return false, fmt.Errorf("decoding want: %w", err)
	}
	return reflect.DeepEqual(gotDocs, wantDocs), nil
}

func decodeAllYAML(data []byte) ([]any, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	var docs []any
	for {
		var v any
		if err := dec.Decode(&v); err != nil {
			if err.Error() == "EOF" {
				break
			}
			return nil, err
		}
		docs = append(docs, v)
	}
	if len(docs) == 0 {
		return nil, fmt.Errorf("no YAML documents")
	}
	return docs, nil
}

// runGolden runs a command through the cobra tree with an injected MockGateway,
// captures stdout, and compares against a golden file. Table goldens (.table)
// are compared byte-for-byte; JSON (.json) and YAML (.yaml) goldens are
// compared structurally so that key order, insignificant whitespace, quoting
// style, and trailing newlines do not cause false failures.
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
	isDerived := strings.HasPrefix(tc.GoldenFile, "upstream_")

	if *updateGolden {
		if isDerived {
			t.Fatalf("-update-golden cannot overwrite derived golden %s", goldenPath)
		}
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

	equal, cmpErr := goldenOutputsEqual(tc.GoldenFile, []byte(out), want)
	if cmpErr != nil {
		gapCard, isGap := knownGoldenGaps[tc.GoldenFile]
		if isDerived && isGap {
			t.Logf("known gap %s (%s): output differs from upstream-derived golden (comparison error: %v)", tc.GoldenFile, gapCard, cmpErr)
			return
		}
		t.Errorf("output mismatch for %s (comparison error: %v)\n--- want (golden) ---\n%s\n--- got ---\n%s",
			goldenPath, cmpErr, string(want), out)
	} else if !equal {
		gapCard, isGap := knownGoldenGaps[tc.GoldenFile]
		if isDerived && isGap {
			t.Logf("known gap %s (%s): output differs from upstream-derived golden", tc.GoldenFile, gapCard)
			return
		}
		t.Errorf("output mismatch for %s\n--- want (golden) ---\n%s\n--- got ---\n%s",
			goldenPath, string(want), out)
	} else if isDerived {
		if gapCard, isGap := knownGoldenGaps[tc.GoldenFile]; isGap {
			t.Errorf("gap %s (%s) is listed in knownGoldenGaps but output now matches — remove it", tc.GoldenFile, gapCard)
		}
	}
}

func TestGolden_OutputFormats(t *testing.T) {
	providerSingle := loadFixtureProvider(t, "provider_get.json")
	user := loadFixtureCurrentUser(t, "whoami.json")

	cases := []goldenCase{
		{
			Name: "provider_get_json",
			Args: []string{"provider", "get", "my-openai", "-o", "json"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().GetProvider(gomock.Any(), "default", "my-openai").Return(providerSingle, nil)
			},
			GoldenFile: "provider_get.json",
		},
		{
			Name: "whoami",
			Args: []string{"whoami"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().CurrentUser(gomock.Any()).Return(user, nil)
			},
			GoldenFile: "whoami.table",
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			runGolden(t, tc)
		})
	}
}

// TestGolden_UpstreamParity runs the same commands against derived upstream
// goldens and checks for parity. Known gaps are allowed; unknown differences
// and stale gap entries both fail.
func TestGolden_UpstreamParity(t *testing.T) {
	sandboxes := loadFixtureSandboxes(t, "sandbox_list.json")
	sb := loadFixtureSandbox(t, "sandbox_get.json")
	providers := loadFixtureProviders(t, "provider_list.json")
	providerSingle := loadFixtureProvider(t, "provider_get.json")
	sbName, sbProviders := loadFixtureSandboxProviders(t, "sandbox_provider_list.json")
	user := loadFixtureCurrentUser(t, "whoami.json")

	cases := []goldenCase{
		{
			Name: "upstream_sandbox_list_table",
			Args: []string{"sandbox", "list"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).Return(sandboxes, nil)
			},
			GoldenFile: "upstream_sandbox_list.table",
		},
		{
			Name: "upstream_sandbox_list_json",
			Args: []string{"sandbox", "list", "-o", "json"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).Return(sandboxes, nil)
			},
			GoldenFile: "upstream_sandbox_list.json",
		},
		{
			Name: "upstream_sandbox_list_yaml",
			Args: []string{"sandbox", "list", "-o", "yaml"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).Return(sandboxes, nil)
			},
			GoldenFile: "upstream_sandbox_list.yaml",
		},
		{
			Name: "upstream_sandbox_get_table",
			Args: []string{"sandbox", "get", "dev-workspace"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().GetSandbox(gomock.Any(), "default", "dev-workspace").Return(sb, nil)
			},
			GoldenFile: "upstream_sandbox_get.table",
		},
		{
			Name: "upstream_sandbox_get_json",
			Args: []string{"sandbox", "get", "dev-workspace", "-o", "json"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().GetSandbox(gomock.Any(), "default", "dev-workspace").Return(sb, nil)
			},
			GoldenFile: "upstream_sandbox_get.json",
		},
		{
			Name: "upstream_provider_list_table",
			Args: []string{"provider", "list"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListProviders(gomock.Any(), "default", gomock.Any()).Return(providers, nil)
			},
			GoldenFile: "upstream_provider_list.table",
		},
		{
			Name: "upstream_provider_list_json",
			Args: []string{"provider", "list", "-o", "json"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListProviders(gomock.Any(), "default", gomock.Any()).Return(providers, nil)
			},
			GoldenFile: "upstream_provider_list.json",
		},
		{
			Name: "upstream_provider_list_yaml",
			Args: []string{"provider", "list", "-o", "yaml"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListProviders(gomock.Any(), "default", gomock.Any()).Return(providers, nil)
			},
			GoldenFile: "upstream_provider_list.yaml",
		},
		{
			Name: "upstream_provider_get_table",
			Args: []string{"provider", "get", "my-openai"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().GetProvider(gomock.Any(), "default", "my-openai").Return(providerSingle, nil)
			},
			GoldenFile: "upstream_provider_get.table",
		},
		{
			Name: "upstream_sandbox_provider_list_table",
			Args: []string{"sandbox", "provider", "list", sbName},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxProviders(gomock.Any(), "default", sbName).Return(sbProviders, nil)
			},
			GoldenFile: "upstream_sandbox_provider_list.table",
		},
		{
			Name: "upstream_whoami_table",
			Args: []string{"whoami"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().CurrentUser(gomock.Any()).Return(user, nil)
			},
			GoldenFile: "upstream_whoami.table",
		},
		{
			Name: "upstream_sandbox_list_names",
			Args: []string{"sandbox", "list", "--names"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).Return(sandboxes, nil)
			},
			GoldenFile: "upstream_sandbox_list_names.table",
		},
		{
			Name: "upstream_sandbox_list_ids",
			Args: []string{"sandbox", "list", "--ids"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).Return(sandboxes, nil)
			},
			GoldenFile: "upstream_sandbox_list_ids.table",
		},
		{
			Name: "upstream_provider_list_names",
			Args: []string{"provider", "list", "--names"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListProviders(gomock.Any(), "default", gomock.Any()).Return(providers, nil)
			},
			GoldenFile: "upstream_provider_list_names.table",
		},
	}

	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			runGolden(t, tc)
		})
	}
}

// TestGolden_FixturesAreReproducible guards against fixture drift.
func TestGolden_FixturesAreReproducible(t *testing.T) {
	a, err := json.Marshal(loadFixtureSandboxes(t, "sandbox_list.json"))
	if err != nil {
		t.Fatalf("first marshal: %v", err)
	}
	b, err := json.Marshal(loadFixtureSandboxes(t, "sandbox_list.json"))
	if err != nil {
		t.Fatalf("second marshal: %v", err)
	}
	if string(a) != string(b) {
		t.Fatal("golden fixtures are not reproducible across calls")
	}
}

// TestGolden_UpdateFlagIsOff guards against accidentally committing with
// -update-golden enabled.
func TestGolden_UpdateFlagIsOff(t *testing.T) {
	if *updateGolden {
		t.Fatal("-update-golden must not be set in committed test runs; use it locally only")
	}
}

// goldenFiles returns all .table/.json/.yaml/.md golden files, excluding
// the fixtures/ subdirectory.
func goldenFiles(t *testing.T) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir("testdata/golden", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "fixtures" {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			files = append(files, path)
		}
		return nil
	})
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("walk testdata/golden: %v", err)
	}
	return files
}

// TestGolden_NoOrphanedFiles ensures every golden file has a corresponding test.
func TestGolden_NoOrphanedFiles(t *testing.T) {
	registered := map[string]bool{
		"testdata/golden/provider_get.json":                    true,
		"testdata/golden/whoami.table":                         true,
		"testdata/golden/upstream_sandbox_list.table":          true,
		"testdata/golden/upstream_sandbox_list.json":           true,
		"testdata/golden/upstream_sandbox_list.yaml":           true,
		"testdata/golden/upstream_sandbox_list_names.table":    true,
		"testdata/golden/upstream_sandbox_list_ids.table":      true,
		"testdata/golden/upstream_sandbox_get.table":           true,
		"testdata/golden/upstream_sandbox_get.json":            true,
		"testdata/golden/upstream_provider_list.table":         true,
		"testdata/golden/upstream_provider_list.json":          true,
		"testdata/golden/upstream_provider_list.yaml":          true,
		"testdata/golden/upstream_provider_list_names.table":   true,
		"testdata/golden/upstream_provider_get.table":          true,
		"testdata/golden/upstream_sandbox_provider_list.table": true,
		"testdata/golden/upstream_whoami.table":                true,
		"testdata/golden/PROVENANCE.md":                        true,
	}
	for _, f := range goldenFiles(t) {
		if !registered[f] {
			t.Errorf("orphaned golden file %s has no test", f)
		}
	}
}

// TestGolden_UpstreamDerivationIntegrity validates that derived upstream golden
// files match what the upstream Rust source (run.rs, output.rs) would actually
// produce. Each check is derived from reading the Rust source directly.
func TestGolden_UpstreamDerivationIntegrity(t *testing.T) {
	t.Run("sandbox_get_table_has_policy_source", func(t *testing.T) {
		data, err := os.ReadFile("testdata/golden/upstream_sandbox_get.table")
		if err != nil {
			t.Fatalf("read golden: %v", err)
		}
		if !strings.Contains(string(data), "  Policy source:") {
			t.Error("upstream_sandbox_get.table must contain 'Policy source:' line (run.rs:1843-1852)")
		}
	})

	t.Run("sandbox_get_json_has_trailing_keys", func(t *testing.T) {
		data, err := os.ReadFile("testdata/golden/upstream_sandbox_get.json")
		if err != nil {
			t.Fatalf("read golden: %v", err)
		}
		var obj map[string]json.RawMessage
		if err := json.Unmarshal(data, &obj); err != nil {
			t.Fatalf("parse golden JSON: %v", err)
		}
		for _, key := range []string{"policy_source", "revision", "policy"} {
			if _, ok := obj[key]; !ok {
				t.Errorf("upstream_sandbox_get.json missing key %q (sandbox_detail_to_json, run.rs:3367-3390)", key)
			}
		}
	})

	t.Run("yaml_no_trailing_newline", func(t *testing.T) {
		for _, name := range []string{
			"upstream_sandbox_list.yaml",
			"upstream_provider_list.yaml",
		} {
			t.Run(name, func(t *testing.T) {
				data, err := os.ReadFile(filepath.Join("testdata", "golden", name))
				if err != nil {
					t.Fatalf("read golden: %v", err)
				}
				if len(data) > 0 && data[len(data)-1] == '\n' {
					t.Errorf("%s must not end with a newline byte (noyalib value_to_string appends none; upstream uses print not println)", name)
				}
			})
		}
	})

	t.Run("yaml_single_quoted_timestamps", func(t *testing.T) {
		data, err := os.ReadFile(filepath.Join("testdata", "golden", "upstream_sandbox_list.yaml"))
		if err != nil {
			t.Fatalf("read golden: %v", err)
		}
		content := string(data)
		if !strings.Contains(content, "created_at: '2026-11-15 10:30:00'") {
			t.Errorf("upstream_sandbox_list.yaml must contain single-quoted created_at: '2026-11-15 10:30:00' (yaml.rs quote_all emits single quotes)")
		}
		if !strings.Contains(content, "created_at: '2026-11-15 11:30:00'") {
			t.Errorf("upstream_sandbox_list.yaml must contain single-quoted created_at: '2026-11-15 11:30:00' (yaml.rs quote_all emits single quotes)")
		}
		if strings.Contains(content, `created_at: "`) {
			t.Errorf("upstream_sandbox_list.yaml must not contain double-quoted created_at (upstream yaml.rs uses single quotes for timestamp-like strings)")
		}
	})

	t.Run("yaml_key_order_matches_json", func(t *testing.T) {
		jsonData, err := os.ReadFile("testdata/golden/upstream_sandbox_list.json")
		if err != nil {
			t.Fatalf("read JSON golden: %v", err)
		}
		yamlData, err := os.ReadFile("testdata/golden/upstream_sandbox_list.yaml")
		if err != nil {
			t.Fatalf("read YAML golden: %v", err)
		}
		var jsonDoc map[string]json.RawMessage
		if err := json.Unmarshal(jsonData, &jsonDoc); err != nil {
			t.Fatalf("parse JSON: %v", err)
		}
		jsonKeys := jsonKeyOrder(jsonData)
		yamlStr := string(yamlData)
		if len(jsonKeys) >= 2 {
			firstJSON := jsonKeys[0]
			secondJSON := jsonKeys[1]
			firstYAMLPos := strings.Index(yamlStr, firstJSON+":")
			secondYAMLPos := strings.Index(yamlStr, secondJSON+":")
			if firstYAMLPos >= 0 && secondYAMLPos >= 0 && firstYAMLPos > secondYAMLPos {
				t.Errorf("YAML key order differs from JSON insertion order: %q appears after %q in YAML but before it in JSON (preserve_order active, Cargo.lock shows serde_json depends on indexmap)", firstJSON, secondJSON)
			}
		}
	})
}

// jsonKeyOrder returns the top-level keys of a JSON object in the order they
// appear in the raw bytes (insertion order when serde_json preserve_order is
// active).
func jsonKeyOrder(data []byte) []string {
	dec := json.NewDecoder(strings.NewReader(string(data)))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil
	}
	var keys []string
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		if key, ok := tok.(string); ok {
			keys = append(keys, key)
			var skip json.RawMessage
			if err := dec.Decode(&skip); err != nil {
				break
			}
		}
	}
	return keys
}

// TestGoldenOutputsEqual exercises goldenOutputsEqual, the comparison function
// that selects byte-exact or structural comparison based on the golden file
// extension.
func TestGoldenOutputsEqual(t *testing.T) {
	tests := []struct {
		name       string
		goldenFile string
		got        string
		want       string
		wantEqual  bool
		wantErr    bool
	}{
		// .table — byte-exact
		{
			name:       "table_identical",
			goldenFile: "foo.table",
			got:        "NAME  AGE\nalice 30\n",
			want:       "NAME  AGE\nalice 30\n",
			wantEqual:  true,
		},
		{
			name:       "table_trailing_space_differs",
			goldenFile: "foo.table",
			got:        "NAME  AGE\nalice 30 \n",
			want:       "NAME  AGE\nalice 30\n",
			wantEqual:  false,
		},
		{
			name:       "table_trailing_newline_differs",
			goldenFile: "foo.table",
			got:        "NAME  AGE\nalice 30\n",
			want:       "NAME  AGE\nalice 30",
			wantEqual:  false,
		},

		// .json — structural
		{
			name:       "json_keys_different_order_equal",
			goldenFile: "out.json",
			got:        `{"b":2,"a":1}`,
			want:       `{"a":1,"b":2}`,
			wantEqual:  true,
		},
		{
			name:       "json_different_value_not_equal",
			goldenFile: "out.json",
			got:        `{"a":1,"b":2}`,
			want:       `{"a":1,"b":3}`,
			wantEqual:  false,
		},
		{
			name:       "json_missing_key_not_equal",
			goldenFile: "out.json",
			got:        `{"a":1}`,
			want:       `{"a":1,"b":2}`,
			wantEqual:  false,
		},
		{
			name:       "json_array_different_order_not_equal",
			goldenFile: "out.json",
			got:        `[1,2,3]`,
			want:       `[3,2,1]`,
			wantEqual:  false,
		},
		{
			name:       "json_indentation_and_trailing_newline_equal",
			goldenFile: "out.json",
			got:        `{"a":1}`,
			want:       "{\n  \"a\": 1\n}\n",
			wantEqual:  true,
		},
		{
			name:       "json_two_toplevel_objects_vs_one_array_not_equal",
			goldenFile: "out.json",
			got:        "{\"a\":1}\n{\"b\":2}",
			want:       `{"items":[1,2]}`,
			wantEqual:  false,
			wantErr:    false,
		},
		{
			name:       "json_invalid_got_returns_error",
			goldenFile: "out.json",
			got:        `{not json`,
			want:       `{"a":1}`,
			wantEqual:  false,
			wantErr:    true,
		},
		{
			name:       "json_number_vs_string_not_equal",
			goldenFile: "out.json",
			got:        `{"v":0}`,
			want:       `{"v":"0"}`,
			wantEqual:  false,
		},
		{
			name:       "json_null_vs_missing_key_not_equal",
			goldenFile: "out.json",
			got:        `{"a":null}`,
			want:       `{}`,
			wantEqual:  false,
		},

		// .yaml — structural
		{
			name:       "yaml_keys_different_order_equal",
			goldenFile: "out.yaml",
			got:        "b: 2\na: 1\n",
			want:       "a: 1\nb: 2\n",
			wantEqual:  true,
		},
		{
			name:       "yaml_quoting_style_equal",
			goldenFile: "out.yaml",
			got:        "name: 'hello'\n",
			want:       "name: \"hello\"\n",
			wantEqual:  true,
		},
		{
			name:       "yaml_trailing_newline_equal",
			goldenFile: "out.yaml",
			got:        "a: 1\n",
			want:       "a: 1",
			wantEqual:  true,
		},
		{
			name:       "yaml_sequence_different_order_not_equal",
			goldenFile: "out.yaml",
			got:        "items:\n- 1\n- 2\n",
			want:       "items:\n- 2\n- 1\n",
			wantEqual:  false,
		},
		{
			name:       "yaml_different_value_not_equal",
			goldenFile: "out.yaml",
			got:        "a: 1\n",
			want:       "a: 2\n",
			wantEqual:  false,
		},
		{
			name:       "yaml_invalid_got_returns_error",
			goldenFile: "out.yaml",
			got:        "a: 1\na: 2\n",
			want:       "a: 1\n",
			wantEqual:  false,
			wantErr:    true,
		},

		// unknown extension — byte-exact fallback
		{
			name:       "unknown_extension_byte_exact",
			goldenFile: "out.txt",
			got:        "hello",
			want:       "hello",
			wantEqual:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			equal, err := goldenOutputsEqual(tt.goldenFile, []byte(tt.got), []byte(tt.want))
			if (err != nil) != tt.wantErr {
				t.Errorf("goldenOutputsEqual() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if equal != tt.wantEqual {
				t.Errorf("goldenOutputsEqual() = %v, want %v", equal, tt.wantEqual)
			}
		})
	}
}

// TestGolden_AllFormatsMatchExtension ensures golden file extensions are consistent.
func TestGolden_AllFormatsMatchExtension(t *testing.T) {
	for _, f := range goldenFiles(t) {
		ext := filepath.Ext(f)
		switch ext {
		case ".table", ".json", ".yaml", ".md":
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
