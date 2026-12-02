package output

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	yamlv3 "go.yaml.in/yaml/v3"
	"sigs.k8s.io/yaml"

	"github.com/openshift-online/openshellctl/pkg/policyyaml"
)

func goldenFixtureSandbox() *types.Sandbox {
	return &types.Sandbox{
		ID:              "sb-abc123",
		Name:            "dev-workspace",
		Workspace:       "default",
		CreatedAt:       time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC),
		Labels:          map[string]string{"env": "development"},
		Annotations:     map[string]string{},
		ResourceVersion: 0,
		Status: types.SandboxStatus{
			Phase: types.SandboxReady,
		},
	}
}

func upstreamGoldenPath() string {
	_, thisFile, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(thisFile),
		"..", "..", "internal", "cli", "testdata", "golden", "upstream_sandbox_get.json")
}

func TestSandboxDetailMap(t *testing.T) {
	tests := []struct {
		name  string
		sb    *types.Sandbox
		cfg   *types.SandboxConfig
		pJSON any
		check func(t *testing.T, got map[string]any)
	}{
		{
			name:  "golden_fixture_nil_config_25_keys",
			sb:    goldenFixtureSandbox(),
			cfg:   nil,
			pJSON: nil,
			check: func(t *testing.T, got map[string]any) {
				if len(got) != 25 {
					t.Errorf("want 25 keys, got %d: %v", len(got), keys(got))
				}
				if got["restart_policy"] != "never" {
					t.Errorf("restart_policy = %v, want never", got["restart_policy"])
				}
				if got["main_process_instance_id"] != "" {
					t.Errorf("main_process_instance_id = %v, want empty string", got["main_process_instance_id"])
				}
				if got["restart_count"] != float64(0) {
					t.Errorf("restart_count = %v, want 0", got["restart_count"])
				}
				if got["next_restart_at_ms"] != float64(0) {
					t.Errorf("next_restart_at_ms = %v, want 0", got["next_restart_at_ms"])
				}
				if got["main_process_started_at_ms"] != float64(0) {
					t.Errorf("main_process_started_at_ms = %v, want 0", got["main_process_started_at_ms"])
				}
				if got["policy_source"] != "sandbox" {
					t.Errorf("policy_source = %v, want sandbox", got["policy_source"])
				}
				if got["revision"] != nil {
					t.Errorf("revision = %v, want nil", got["revision"])
				}
				if got["policy"] != nil {
					t.Errorf("policy = %v, want nil", got["policy"])
				}
			},
		},
		{
			name:  "golden_matches_upstream_file",
			sb:    goldenFixtureSandbox(),
			cfg:   nil,
			pJSON: nil,
			check: func(t *testing.T, got map[string]any) {
				data, err := os.ReadFile(upstreamGoldenPath())
				if err != nil {
					t.Fatalf("read upstream golden: %v", err)
				}
				var want map[string]any
				dec := json.NewDecoder(bytes.NewReader(data))
				dec.UseNumber()
				if err := dec.Decode(&want); err != nil {
					t.Fatalf("decode upstream golden: %v", err)
				}
				// Re-decode got with UseNumber for consistent comparison
				raw, err := json.Marshal(got)
				if err != nil {
					t.Fatalf("marshal got: %v", err)
				}
				var gotNum map[string]any
				dec2 := json.NewDecoder(bytes.NewReader(raw))
				dec2.UseNumber()
				if err := dec2.Decode(&gotNum); err != nil {
					t.Fatalf("decode got: %v", err)
				}
				if !reflect.DeepEqual(gotNum, want) {
					gotJSON, _ := json.MarshalIndent(gotNum, "", "  ")
					wantJSON, _ := json.MarshalIndent(want, "", "  ")
					t.Errorf("mapping differs from upstream golden\n--- got ---\n%s\n--- want ---\n%s", gotJSON, wantJSON)
				}
			},
		},
		{
			name: "restart_policy_on_failure",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Spec:   types.SandboxSpec{RestartPolicy: types.SandboxRestartOnFailure},
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any) {
				if got["restart_policy"] != "on-failure" {
					t.Errorf("restart_policy = %v, want on-failure", got["restart_policy"])
				}
			},
		},
		{
			name: "restart_policy_always",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Spec:   types.SandboxSpec{RestartPolicy: types.SandboxRestartAlways},
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any) {
				if got["restart_policy"] != "always" {
					t.Errorf("restart_policy = %v, want always", got["restart_policy"])
				}
			},
		},
		{
			name: "restart_policy_never_explicit",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Spec:   types.SandboxSpec{RestartPolicy: types.SandboxRestartNever},
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any) {
				if got["restart_policy"] != "never" {
					t.Errorf("restart_policy = %v, want never", got["restart_policy"])
				}
			},
		},
		{
			name: "restart_policy_empty_defaults_never",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any) {
				if got["restart_policy"] != "never" {
					t.Errorf("restart_policy = %v, want never", got["restart_policy"])
				}
			},
		},
		{
			name: "restart_count_and_times",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Status: types.SandboxStatus{
					Phase:                  types.SandboxReady,
					RestartCount:           42,
					NextRestartAtMs:        1700000000000,
					MainProcessStartedAtMs: 1600000000000,
				},
			},
			check: func(t *testing.T, got map[string]any) {
				if got["restart_count"] != float64(42) {
					t.Errorf("restart_count = %v, want 42", got["restart_count"])
				}
				if got["next_restart_at_ms"] != float64(1700000000000) {
					t.Errorf("next_restart_at_ms = %v, want 1700000000000", got["next_restart_at_ms"])
				}
				if got["main_process_started_at_ms"] != float64(1600000000000) {
					t.Errorf("main_process_started_at_ms = %v, want 1600000000000", got["main_process_started_at_ms"])
				}
			},
		},
		{
			name: "global_policy_source_revision_4",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			cfg: &types.SandboxConfig{
				PolicySource:        types.PolicySourceGlobal,
				GlobalPolicyVersion: 4,
			},
			check: func(t *testing.T, got map[string]any) {
				if got["policy_source"] != "global" {
					t.Errorf("policy_source = %v, want global", got["policy_source"])
				}
				if got["revision"] != float64(4) {
					t.Errorf("revision = %v, want 4", got["revision"])
				}
			},
		},
		{
			name: "global_gpv0_pv2_gives_revision_2",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			cfg: &types.SandboxConfig{
				PolicySource:        types.PolicySourceGlobal,
				GlobalPolicyVersion: 0,
				PolicyVersion:       2,
			},
			check: func(t *testing.T, got map[string]any) {
				if got["policy_source"] != "global" {
					t.Errorf("policy_source = %v, want global", got["policy_source"])
				}
				if got["revision"] != float64(2) {
					t.Errorf("revision = %v, want 2", got["revision"])
				}
			},
		},
		{
			name: "sandbox_source_revision_7",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			cfg: &types.SandboxConfig{
				PolicySource:  types.PolicySourceSandbox,
				PolicyVersion: 7,
			},
			check: func(t *testing.T, got map[string]any) {
				if got["policy_source"] != "sandbox" {
					t.Errorf("policy_source = %v, want sandbox", got["policy_source"])
				}
				if got["revision"] != float64(7) {
					t.Errorf("revision = %v, want 7", got["revision"])
				}
			},
		},
		{
			name: "policy_non_nil",
			sb: &types.Sandbox{
				ID: "sb-1", Name: "x", Workspace: "w",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			cfg: &types.SandboxConfig{},
			pJSON: policyyaml.ToJSONValue(&types.SandboxPolicy{
				Version: 1,
				NetworkPolicies: map[string]types.NetworkPolicyRule{
					"allow-gh": {
						Name: "allow-gh",
						Endpoints: []types.PolicyNetworkEndpoint{
							{Host: "github.com", Port: 443},
						},
					},
				},
			}),
			check: func(t *testing.T, got map[string]any) {
				p, ok := got["policy"].(map[string]any)
				if !ok {
					t.Fatalf("policy = %v (%T), want map", got["policy"], got["policy"])
				}
				want := policyyaml.ToJSONValue(&types.SandboxPolicy{
					Version: 1,
					NetworkPolicies: map[string]types.NetworkPolicyRule{
						"allow-gh": {
							Name: "allow-gh",
							Endpoints: []types.PolicyNetworkEndpoint{
								{Host: "github.com", Port: 443},
							},
						},
					},
				})
				wantRT := jsonRoundTrip(t, want)
				if !reflect.DeepEqual(p, wantRT) {
					t.Errorf("policy mismatch\ngot:  %v\nwant: %v", p, wantRT)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := sandboxDetailMap(tt.sb, tt.cfg, tt.pJSON)
			got := jsonRoundTrip(t, m)
			tt.check(t, got)
		})
	}
}

func TestRenderSandboxDetailJSON_Format(t *testing.T) {
	sb := goldenFixtureSandbox()
	var buf bytes.Buffer
	if err := RenderSandboxDetailJSON(&buf, sb, nil, nil); err != nil {
		t.Fatalf("RenderSandboxDetailJSON: %v", err)
	}
	out := buf.Bytes()

	// Exactly one JSON value
	dec := json.NewDecoder(bytes.NewReader(out))
	var v json.RawMessage
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if dec.More() {
		t.Error("output contains more than one JSON value")
	}

	// Ends with exactly one newline
	if len(out) == 0 || out[len(out)-1] != '\n' {
		t.Error("output does not end with a newline")
	}
	if len(out) >= 2 && out[len(out)-2] == '\n' {
		t.Error("output ends with more than one trailing newline")
	}
}

func TestRenderSandboxDetailYAML_Format(t *testing.T) {
	sb := goldenFixtureSandbox()
	var buf bytes.Buffer
	if err := RenderSandboxDetailYAML(&buf, sb, nil, nil); err != nil {
		t.Fatalf("RenderSandboxDetailYAML: %v", err)
	}
	out := buf.Bytes()

	// Parses as one YAML document
	dec := yamlv3.NewDecoder(bytes.NewReader(out))
	var doc any
	if err := dec.Decode(&doc); err != nil {
		t.Fatalf("decode YAML: %v", err)
	}
	var extra any
	if dec.Decode(&extra) == nil {
		t.Error("output contains more than one YAML document")
	}

	// Decoded mapping has 25 keys
	var m map[string]any
	if err := yaml.Unmarshal(out, &m); err != nil {
		t.Fatalf("unmarshal YAML to map: %v", err)
	}
	if len(m) != 25 {
		t.Errorf("YAML mapping has %d keys, want 25", len(m))
	}
}

var detailOnlyKeys = []string{
	"restart_policy",
	"main_process_instance_id",
	"restart_count",
	"next_restart_at_ms",
	"main_process_started_at_ms",
	"policy_source",
	"revision",
	"policy",
}

func TestRenderSandboxCreateJSON(t *testing.T) {
	tests := []struct {
		name  string
		sb    *types.Sandbox
		check func(t *testing.T, got map[string]any, raw []byte)
	}{
		{
			name: "no_service_urls_18_keys",
			sb: &types.Sandbox{
				ID: "sb-c1", Name: "created", Workspace: "default",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				if len(got) != 18 {
					t.Errorf("want 18 keys, got %d: %v", len(got), keys(got))
				}
				su, ok := got["service_urls"]
				if !ok {
					t.Fatal("missing key service_urls")
				}
				suMap, ok := su.(map[string]any)
				if !ok {
					t.Fatalf("service_urls = %v (%T), want empty map", su, su)
				}
				if len(suMap) != 0 {
					t.Errorf("service_urls = %v, want empty map", suMap)
				}
				for _, k := range detailOnlyKeys {
					if _, present := got[k]; present {
						t.Errorf("detail-only key %q must not be in create output", k)
					}
				}
			},
		},
		{
			name: "two_service_urls_one_empty_key",
			sb: &types.Sandbox{
				ID: "sb-c2", Name: "with-svc", Workspace: "default",
				ServiceURLs: map[string]string{
					"":    "https://default.example.com",
					"web": "https://web.example.com",
				},
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				if len(got) != 18 {
					t.Errorf("want 18 keys, got %d: %v", len(got), keys(got))
				}
				su := got["service_urls"].(map[string]any)
				if su[""] != "https://default.example.com" {
					t.Errorf("service_urls[\"\"] = %v", su[""])
				}
				if su["web"] != "https://web.example.com" {
					t.Errorf("service_urls[\"web\"] = %v", su["web"])
				}
			},
		},
		{
			name: "json_one_value_one_newline",
			sb: &types.Sandbox{
				ID: "sb-c3", Name: "fmt", Workspace: "default",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, _ map[string]any, raw []byte) {
				dec := json.NewDecoder(bytes.NewReader(raw))
				var v json.RawMessage
				if err := dec.Decode(&v); err != nil {
					t.Fatalf("decode JSON: %v", err)
				}
				if dec.More() {
					t.Error("output contains more than one JSON value")
				}
				if len(raw) == 0 || raw[len(raw)-1] != '\n' {
					t.Error("output does not end with a newline")
				}
				if len(raw) >= 2 && raw[len(raw)-2] == '\n' {
					t.Error("output ends with more than one trailing newline")
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := RenderSandboxCreateJSON(&buf, tt.sb); err != nil {
				t.Fatalf("RenderSandboxCreateJSON: %v", err)
			}
			raw := buf.Bytes()
			var got map[string]any
			if err := json.Unmarshal(raw, &got); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			tt.check(t, got, raw)
		})
	}
}

func TestRenderSandboxCreateYAML(t *testing.T) {
	tests := []struct {
		name  string
		sb    *types.Sandbox
		check func(t *testing.T, m map[string]any)
	}{
		{
			name: "18_keys_no_detail_keys",
			sb: &types.Sandbox{
				ID: "sb-y1", Name: "yaml-test", Workspace: "default",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, m map[string]any) {
				if len(m) != 18 {
					t.Errorf("want 18 keys, got %d: %v", len(m), keys(m))
				}
				for _, k := range detailOnlyKeys {
					if _, present := m[k]; present {
						t.Errorf("detail-only key %q must not be in create YAML output", k)
					}
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := RenderSandboxCreateYAML(&buf, tt.sb); err != nil {
				t.Fatalf("RenderSandboxCreateYAML: %v", err)
			}
			var m map[string]any
			if err := yaml.Unmarshal(buf.Bytes(), &m); err != nil {
				t.Fatalf("unmarshal YAML: %v", err)
			}
			tt.check(t, m)
		})
	}
}
