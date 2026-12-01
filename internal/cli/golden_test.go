package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"io/fs"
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

// --- Golden test driver ---

// goldenCase describes one golden-output comparison.
type goldenCase struct {
	Name       string
	Args       []string
	SetupGW    func(gw *mock.MockGateway)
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

func TestGolden_OutputFormats(t *testing.T) {
	sandboxes := loadFixtureSandboxes(t, "sandbox_list.json")
	sb := loadFixtureSandbox(t, "sandbox_get.json")
	providers := loadFixtureProviders(t, "provider_list.json")
	providerSingle := loadFixtureProvider(t, "provider_get.json")
	sbName, sbProviders := loadFixtureSandboxProviders(t, "sandbox_provider_list.json")
	user := loadFixtureCurrentUser(t, "whoami.json")

	cases := []goldenCase{
		{
			Name: "sandbox_list_table",
			Args: []string{"sandbox", "list"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).Return(sandboxes, nil)
			},
			GoldenFile: "sandbox_list.table",
		},
		{
			Name: "sandbox_list_json",
			Args: []string{"sandbox", "list", "-o", "json"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).Return(sandboxes, nil)
			},
			GoldenFile: "sandbox_list.json",
		},
		{
			Name: "sandbox_list_yaml",
			Args: []string{"sandbox", "list", "-o", "yaml"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxes(gomock.Any(), "default", gomock.Any()).Return(sandboxes, nil)
			},
			GoldenFile: "sandbox_list.yaml",
		},
		{
			Name: "sandbox_get_table",
			Args: []string{"sandbox", "get", "dev-workspace"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().GetSandbox(gomock.Any(), "default", "dev-workspace").Return(sb, nil)
			},
			GoldenFile: "sandbox_get.table",
		},
		{
			Name: "sandbox_get_json",
			Args: []string{"sandbox", "get", "dev-workspace", "-o", "json"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().GetSandbox(gomock.Any(), "default", "dev-workspace").Return(sb, nil)
			},
			GoldenFile: "sandbox_get.json",
		},
		{
			Name: "provider_list_table",
			Args: []string{"provider", "list"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListProviders(gomock.Any(), "default", gomock.Any()).Return(providers, nil)
			},
			GoldenFile: "provider_list.table",
		},
		{
			Name: "provider_get_table",
			Args: []string{"provider", "get", "my-openai"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().GetProvider(gomock.Any(), "default", "my-openai").Return(providerSingle, nil)
			},
			GoldenFile: "provider_get.table",
		},
		{
			Name: "provider_get_json",
			Args: []string{"provider", "get", "my-openai", "-o", "json"},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().GetProvider(gomock.Any(), "default", "my-openai").Return(providerSingle, nil)
			},
			GoldenFile: "provider_get.json",
		},
		{
			Name: "sandbox_provider_list_table",
			Args: []string{"sandbox", "provider", "list", sbName},
			SetupGW: func(gw *mock.MockGateway) {
				gw.EXPECT().ListSandboxProviders(gomock.Any(), "default", sbName).Return(sbProviders, nil)
			},
			GoldenFile: "sandbox_provider_list.table",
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

func TestGolden_UpdateFlagIsOff(t *testing.T) {
	if *updateGolden {
		t.Fatal("-update-golden must not be set in committed test runs; use it locally only")
	}
}

// goldenFiles returns all golden files, excluding the fixtures/ subdirectory.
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

func TestGolden_NoOrphanedFiles(t *testing.T) {
	registered := map[string]bool{
		"testdata/golden/sandbox_list.table":          true,
		"testdata/golden/sandbox_list.json":           true,
		"testdata/golden/sandbox_list.yaml":           true,
		"testdata/golden/sandbox_get.table":           true,
		"testdata/golden/sandbox_get.json":            true,
		"testdata/golden/provider_list.table":         true,
		"testdata/golden/provider_get.table":          true,
		"testdata/golden/provider_get.json":           true,
		"testdata/golden/sandbox_provider_list.table": true,
		"testdata/golden/whoami.table":                true,
	}
	for _, f := range goldenFiles(t) {
		if !registered[f] {
			t.Errorf("orphaned golden file %s has no test", f)
		}
	}
}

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
