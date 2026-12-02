package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	yamlv3 "go.yaml.in/yaml/v3"
)

func TestRenderSandboxList_JSONAndYAML(t *testing.T) {
	sb1 := &types.Sandbox{
		ID:        "sb-aaa",
		Name:      "first",
		Workspace: "default",
		Status:    types.SandboxStatus{Phase: types.SandboxReady},
	}
	sb2 := &types.Sandbox{
		ID:        "sb-bbb",
		Name:      "second",
		Workspace: "default",
		Status:    types.SandboxStatus{Phase: types.SandboxStopped},
	}

	type envelope struct {
		Sandboxes     []map[string]any `json:"sandboxes"      yaml:"sandboxes"`
		NextPageToken string           `json:"next_page_token" yaml:"next_page_token"`
	}

	allSandboxMapKeys := []string{
		"annotations",
		"conditions",
		"configuration_admission",
		"created_at",
		"created_from_workload_template",
		"current_policy_version",
		"endpoint_statuses",
		"exit_code",
		"host_key_fingerprint",
		"id",
		"labels",
		"last_token_grant_failure",
		"name",
		"phase",
		"provisioning",
		"resource_version",
		"workspace",
	}

	tests := []struct {
		name      string
		sandboxes []*types.Sandbox
		check     func(t *testing.T, env envelope, raw string)
	}{
		{
			name:      "two_sandboxes_envelope_and_order",
			sandboxes: []*types.Sandbox{sb1, sb2},
			check: func(t *testing.T, env envelope, _ string) {
				t.Helper()
				if env.NextPageToken != "" {
					t.Errorf("next_page_token = %q, want empty string", env.NextPageToken)
				}
				if len(env.Sandboxes) != 2 {
					t.Fatalf("expected 2 sandboxes, got %d", len(env.Sandboxes))
				}
				if env.Sandboxes[0]["id"] != "sb-aaa" {
					t.Errorf("first sandbox id = %v, want sb-aaa", env.Sandboxes[0]["id"])
				}
				if env.Sandboxes[1]["id"] != "sb-bbb" {
					t.Errorf("second sandbox id = %v, want sb-bbb", env.Sandboxes[1]["id"])
				}
				first := env.Sandboxes[0]
				if len(first) != 17 {
					t.Errorf("first sandbox has %d keys, want 17: %v", len(first), mapKeys(first))
				}
				for _, k := range allSandboxMapKeys {
					if _, ok := first[k]; !ok {
						t.Errorf("first sandbox missing key %q", k)
					}
				}
			},
		},
		{
			name:      "zero_sandboxes_empty_sequence",
			sandboxes: nil,
			check: func(t *testing.T, env envelope, raw string) {
				t.Helper()
				if env.Sandboxes == nil {
					t.Fatal("sandboxes must be an empty sequence, not null")
				}
				if len(env.Sandboxes) != 0 {
					t.Errorf("sandboxes length = %d, want 0", len(env.Sandboxes))
				}
				if env.NextPageToken != "" {
					t.Errorf("next_page_token = %q, want empty string", env.NextPageToken)
				}
			},
		},
		{
			name:      "single_document",
			sandboxes: []*types.Sandbox{sb1},
			check:     nil, // checked by format-specific decode below
		},
		{
			name:      "json_trailing_newline",
			sandboxes: []*types.Sandbox{sb1},
			check:     nil, // checked in JSON-specific block below
		},
	}

	for _, format := range []Format{FormatJSON, FormatYAML} {
		for _, tt := range tests {
			t.Run(string(format)+"/"+tt.name, func(t *testing.T) {
				var b bytes.Buffer
				var err error
				switch format {
				case FormatJSON:
					err = RenderSandboxListJSON(&b, tt.sandboxes)
				case FormatYAML:
					err = RenderSandboxListYAML(&b, tt.sandboxes)
				}
				if err != nil {
					t.Fatalf("render: %v", err)
				}
				raw := b.String()

				var env envelope
				switch format {
				case FormatJSON:
					dec := json.NewDecoder(strings.NewReader(raw))
					if err := dec.Decode(&env); err != nil {
						t.Fatalf("JSON decode: %v\n%s", err, raw)
					}
					if tt.name == "single_document" {
						var extra json.RawMessage
						if dec.Decode(&extra) == nil {
							t.Errorf("JSON output contains more than one top-level value")
						}
					}
					if tt.name == "json_trailing_newline" {
						if !strings.HasSuffix(raw, "\n") {
							t.Errorf("JSON output must end with a newline")
						}
						trimmed := strings.TrimRight(raw, "\n")
						if len(raw)-len(trimmed) != 1 {
							t.Errorf("JSON output must end with exactly one newline, found %d", len(raw)-len(trimmed))
						}
					}
					if tt.name == "zero_sandboxes_empty_sequence" {
						if !strings.Contains(raw, `"sandboxes": []`) {
							t.Errorf("JSON must contain empty array literal for sandboxes, got:\n%s", raw)
						}
					}
					if env.Sandboxes == nil {
						env.Sandboxes = []map[string]any{}
					}
				case FormatYAML:
					dec := yamlv3.NewDecoder(strings.NewReader(raw))
					var node yamlv3.Node
					if err := dec.Decode(&node); err != nil {
						t.Fatalf("YAML decode: %v\n%s", err, raw)
					}
					if tt.name == "single_document" {
						var extra yamlv3.Node
						if dec.Decode(&extra) == nil {
							t.Errorf("YAML output contains more than one document")
						}
					}
					if err := yamlv3.Unmarshal([]byte(raw), &env); err != nil {
						t.Fatalf("YAML unmarshal envelope: %v\n%s", err, raw)
					}
					if env.Sandboxes == nil {
						env.Sandboxes = []map[string]any{}
					}
				}

				// Verify exactly two top-level keys: sandboxes and next_page_token
				var topKeys map[string]json.RawMessage
				switch format {
				case FormatJSON:
					if err := json.Unmarshal([]byte(raw), &topKeys); err == nil {
						if len(topKeys) != 2 {
							t.Errorf("expected exactly 2 top-level keys, got %d: %v", len(topKeys), jsonMapKeys(topKeys))
						}
						if _, ok := topKeys["sandboxes"]; !ok {
							t.Errorf("missing top-level key 'sandboxes'")
						}
						if _, ok := topKeys["next_page_token"]; !ok {
							t.Errorf("missing top-level key 'next_page_token'")
						}
					}
				case FormatYAML:
					var yamlTop map[string]any
					if err := yamlv3.Unmarshal([]byte(raw), &yamlTop); err != nil {
						t.Fatalf("YAML unmarshal to map: %v", err)
					}
					if len(yamlTop) != 2 {
						t.Errorf("expected exactly 2 top-level keys, got %d: %v", len(yamlTop), mapKeys(yamlTop))
					}
					if _, ok := yamlTop["sandboxes"]; !ok {
						t.Errorf("missing top-level key 'sandboxes'")
					}
					if _, ok := yamlTop["next_page_token"]; !ok {
						t.Errorf("missing top-level key 'next_page_token'")
					}
				}

				if tt.check != nil {
					tt.check(t, env, raw)
				}
			})
		}
	}
}

func mapKeys(m map[string]any) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}

func jsonMapKeys(m map[string]json.RawMessage) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}
