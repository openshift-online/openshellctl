package output

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	yamlv3 "go.yaml.in/yaml/v3"
)

func prov(name, typ string) *types.Provider {
	return &types.Provider{
		ID:              "id-" + name,
		Name:            name,
		Type:            typ,
		Workspace:       "default",
		CreatedAt:       time.UnixMilli(1700000000000),
		ResourceVersion: 1,
		Spec: types.ProviderSpec{
			Credentials: map[string]string{"TOKEN": "secret"},
			Config:      map[string]string{"org": "acme"},
		},
	}
}

func TestRenderProviders_EmptyTable(t *testing.T) {
	var b bytes.Buffer
	if err := RenderProviders(&b, nil, FormatTable); err != nil {
		t.Fatal(err)
	}
	if b.String() != "No providers found.\n" {
		t.Errorf("empty list = %q", b.String())
	}
}

func TestRenderProviders_Table(t *testing.T) {
	var b bytes.Buffer
	providers := []*types.Provider{prov("gh", "github"), prov("a-longer-name", "s3")}
	if err := RenderProviders(&b, providers, FormatTable); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.HasPrefix(out, "NAME") {
		t.Errorf("header = %q", out)
	}
	if !strings.Contains(out, "github") || !strings.Contains(out, "a-longer-name") {
		t.Errorf("table missing rows: %s", out)
	}
	if strings.Contains(out, "secret") {
		t.Errorf("table must never print credential values: %s", out)
	}
}

func TestRenderProviders_JSONEnvelopeNoSecrets(t *testing.T) {
	var b bytes.Buffer
	if err := RenderProviders(&b, []*types.Provider{prov("gh", "github")}, FormatJSON); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	var envelope map[string]any
	if err := json.Unmarshal([]byte(out), &envelope); err != nil {
		t.Fatalf("not JSON object: %v\n%s", err, out)
	}
	provSlice, ok := envelope["providers"].([]any)
	if !ok || len(provSlice) != 1 {
		t.Fatalf("expected providers array with 1 item, got %v", envelope["providers"])
	}
	m, ok := provSlice[0].(map[string]any)
	if !ok {
		t.Fatalf("provider item is not an object: %T", provSlice[0])
	}
	for _, k := range []string{"name", "type", "workspace", "credential_keys", "id"} {
		if _, ok := m[k]; !ok {
			t.Errorf("missing key %q in %+v", k, m)
		}
	}
	if strings.Contains(out, "secret") {
		t.Errorf("JSON must never print credential values: %s", out)
	}
	keys, _ := m["credential_keys"].([]any)
	if len(keys) != 1 || keys[0] != "TOKEN" {
		t.Errorf("credential_keys = %+v, want [TOKEN]", m["credential_keys"])
	}
}

func TestRenderProviders_YAML(t *testing.T) {
	var b bytes.Buffer
	if err := RenderProviders(&b, []*types.Provider{prov("gh", "github")}, FormatYAML); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, "name: gh") {
		t.Errorf("yaml = %s", out)
	}
	if !strings.Contains(out, "providers:") {
		t.Errorf("YAML must have providers envelope key, got %s", out)
	}
	if !strings.Contains(out, "next_page_token:") {
		t.Errorf("YAML must have next_page_token envelope key, got %s", out)
	}
}

func TestRenderProvider_Table(t *testing.T) {
	var b bytes.Buffer
	if err := RenderProvider(&b, prov("gh", "github"), FormatTable); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.HasPrefix(out, "Provider:\n") {
		t.Errorf("get table must start with Provider: header, got %q", out)
	}
	if !strings.Contains(out, "  Id: id-gh") {
		t.Errorf("get table missing Id line: %s", out)
	}
	if !strings.Contains(out, "  Name: gh") {
		t.Errorf("get table missing Name line: %s", out)
	}
	if strings.Contains(out, "secret") {
		t.Errorf("table must never print credential values: %s", out)
	}
}

func TestRenderProvider_TableUpstreamLayout(t *testing.T) {
	tests := []struct {
		name     string
		provider *types.Provider
		want     string
	}{
		{
			name: "basic_no_labels",
			provider: &types.Provider{
				ID:              "prov-001",
				Name:            "my-openai",
				Type:            "openai",
				ResourceVersion: 5,
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"api_key": "sk-redacted"},
					Config:      map[string]string{"model": "gpt-4"},
				},
			},
			want: "Provider:\n\n" +
				"  Id: prov-001\n" +
				"  Name: my-openai\n" +
				"  Type: openai\n" +
				"  Resource version: 5\n" +
				"  Credential keys: api_key\n" +
				"  Config keys: model\n",
		},
		{
			name: "with_labels",
			provider: &types.Provider{
				ID:              "prov-001",
				Name:            "my-openai",
				Type:            "openai",
				Labels:          map[string]string{"team": "sre", "env": "dev"},
				ResourceVersion: 5,
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"api_key": "sk-redacted"},
					Config:      map[string]string{"model": "gpt-4"},
				},
			},
			want: "Provider:\n\n" +
				"  Id: prov-001\n" +
				"  Name: my-openai\n" +
				"  Type: openai\n" +
				"  Labels: env=dev, team=sre\n" +
				"  Resource version: 5\n" +
				"  Credential keys: api_key\n" +
				"  Config keys: model\n",
		},
		{
			name: "no_credentials_no_config",
			provider: &types.Provider{
				ID:              "prov-002",
				Name:            "empty",
				Type:            "custom",
				ResourceVersion: 1,
				Spec:            types.ProviderSpec{},
			},
			want: "Provider:\n\n" +
				"  Id: prov-002\n" +
				"  Name: empty\n" +
				"  Type: custom\n" +
				"  Resource version: 1\n" +
				"  Credential keys: <none>\n" +
				"  Config keys: <none>\n",
		},
		{
			name: "credential_handle_and_credential",
			provider: &types.Provider{
				ID:              "prov-003",
				Name:            "mixed",
				Type:            "azure",
				ResourceVersion: 10,
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"client_secret": "s"},
					CredentialHandles: map[string]types.CredentialHandle{
						"tenant_id": {Driver: "vault", Handle: "h1"},
					},
					Config: map[string]string{"region": "us-east"},
				},
			},
			want: "Provider:\n\n" +
				"  Id: prov-003\n" +
				"  Name: mixed\n" +
				"  Type: azure\n" +
				"  Resource version: 10\n" +
				"  Credential keys: client_secret, tenant_id\n" +
				"  Config keys: region\n",
		},
		{
			name: "duplicate_key_in_credentials_and_handles",
			provider: &types.Provider{
				ID:              "prov-004",
				Name:            "dedup",
				Type:            "github",
				ResourceVersion: 3,
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"token": "ghp_xxx"},
					CredentialHandles: map[string]types.CredentialHandle{
						"token": {Driver: "vault", Handle: "h2"},
					},
					Config: map[string]string{"org": "acme"},
				},
			},
			want: "Provider:\n\n" +
				"  Id: prov-004\n" +
				"  Name: dedup\n" +
				"  Type: github\n" +
				"  Resource version: 3\n" +
				"  Credential keys: token\n" +
				"  Config keys: org\n",
		},
		{
			name: "resource_version_zero",
			provider: &types.Provider{
				ID:              "prov-005",
				Name:            "fresh",
				Type:            "s3",
				ResourceVersion: 0,
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"access_key": "AK"},
					Config:      map[string]string{"bucket": "b"},
				},
			},
			want: "Provider:\n\n" +
				"  Id: prov-005\n" +
				"  Name: fresh\n" +
				"  Type: s3\n" +
				"  Resource version: 0\n" +
				"  Credential keys: access_key\n" +
				"  Config keys: bucket\n",
		},
		{
			name: "values_never_printed",
			provider: &types.Provider{
				ID:              "prov-006",
				Name:            "leaky",
				Type:            "openai",
				ResourceVersion: 1,
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"api_key": "SECRETVALUE"},
					Config:      map[string]string{"model": "CONFIGVALUE"},
				},
			},
			want: "Provider:\n\n" +
				"  Id: prov-006\n" +
				"  Name: leaky\n" +
				"  Type: openai\n" +
				"  Resource version: 1\n" +
				"  Credential keys: api_key\n" +
				"  Config keys: model\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := RenderProvider(&b, tt.provider, FormatTable); err != nil {
				t.Fatal(err)
			}
			got := b.String()
			if got != tt.want {
				t.Errorf("output mismatch\n--- want ---\n%s\n--- got ---\n%s", tt.want, got)
			}
			if tt.name == "values_never_printed" {
				if strings.Contains(got, "SECRETVALUE") {
					t.Errorf("credential value leaked into output: %s", got)
				}
				if strings.Contains(got, "CONFIGVALUE") {
					t.Errorf("config value leaked into output: %s", got)
				}
			}
		})
	}
}

func TestRenderProvider_YAML(t *testing.T) {
	var b bytes.Buffer
	if err := RenderProvider(&b, prov("gh", "github"), FormatYAML); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.Contains(out, "name: gh") {
		t.Errorf("yaml = %s", out)
	}
	if strings.Contains(out, "secret") {
		t.Errorf("yaml must never print credential values: %s", out)
	}
}

func TestRenderProvider_JSON(t *testing.T) {
	var b bytes.Buffer
	if err := RenderProvider(&b, prov("gh", "github"), FormatJSON); err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b.Bytes(), &m); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, b.String())
	}
	if m["name"] != "gh" {
		t.Errorf("name = %v, want gh", m["name"])
	}
}

func jsonRoundTripAny(t *testing.T, v any) any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("jsonRoundTripAny marshal: %v", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var out any
	if err := dec.Decode(&out); err != nil {
		t.Fatalf("jsonRoundTripAny decode: %v", err)
	}
	return out
}

// decodeProviderGet decodes the output of RenderProvider into a map[string]any
// using either JSON or YAML, then normalises through a JSON round-trip so both
// formats produce identical Go values for DeepEqual.
func decodeProviderGet(t *testing.T, raw string, format Format) map[string]any {
	t.Helper()
	var m map[string]any
	switch format {
	case FormatJSON:
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.UseNumber()
		if err := dec.Decode(&m); err != nil {
			t.Fatalf("JSON decode: %v\n%s", err, raw)
		}
	case FormatYAML:
		if err := yamlv3.Unmarshal([]byte(raw), &m); err != nil {
			t.Fatalf("YAML decode: %v\n%s", err, raw)
		}
	default:
		t.Fatalf("unsupported format %q", format)
	}
	return jsonRoundTrip(t, m)
}

func TestRenderProvider_KeyNamesOnly(t *testing.T) {
	tests := []struct {
		name     string
		provider *types.Provider
		check    func(t *testing.T, m map[string]any, raw string)
	}{
		{
			name: "config_keys_not_values",
			provider: &types.Provider{
				ID:              "prov-cfg",
				Name:            "cfg-test",
				Workspace:       "default",
				Type:            "openai",
				ResourceVersion: 1,
				CreatedAt:       time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC),
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"api_key": "SECRETVALUE"},
					Config:      map[string]string{"model": "CONFIGVALUE"},
				},
			},
			check: func(t *testing.T, m map[string]any, raw string) {
				t.Helper()
				credKeys, ok := m["credential_keys"].([]any)
				if !ok {
					t.Fatalf("credential_keys is %T, want []any", m["credential_keys"])
				}
				if !reflect.DeepEqual(credKeys, []any{"api_key"}) {
					t.Errorf("credential_keys = %v, want [api_key]", credKeys)
				}
				cfgKeys, ok := m["config_keys"].([]any)
				if !ok {
					t.Fatalf("config_keys missing or wrong type %T", m["config_keys"])
				}
				if !reflect.DeepEqual(cfgKeys, []any{"model"}) {
					t.Errorf("config_keys = %v, want [model]", cfgKeys)
				}
				if _, hasConfig := m["config"]; hasConfig {
					t.Errorf("key %q must not be present (use config_keys instead)", "config")
				}
				if strings.Contains(raw, "CONFIGVALUE") {
					t.Errorf("config value leaked into output")
				}
				if strings.Contains(raw, "SECRETVALUE") {
					t.Errorf("credential value leaked into output")
				}
			},
		},
		{
			name: "credential_keys_from_handles",
			provider: &types.Provider{
				ID:              "prov-handles",
				Name:            "handles-test",
				Workspace:       "default",
				Type:            "azure",
				ResourceVersion: 2,
				CreatedAt:       time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC),
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"client_secret": "s"},
					CredentialHandles: map[string]types.CredentialHandle{
						"tenant_id": {Driver: "vault", Handle: "h1"},
					},
				},
			},
			check: func(t *testing.T, m map[string]any, _ string) {
				t.Helper()
				credKeys, ok := m["credential_keys"].([]any)
				if !ok {
					t.Fatalf("credential_keys is %T, want []any", m["credential_keys"])
				}
				if !reflect.DeepEqual(credKeys, []any{"client_secret", "tenant_id"}) {
					t.Errorf("credential_keys = %v, want [client_secret tenant_id]", credKeys)
				}
			},
		},
		{
			name: "minimal_exactly_five_keys",
			provider: &types.Provider{
				ID:        "prov-min",
				Name:      "minimal",
				Workspace: "default",
				Type:      "custom",
				Spec:      types.ProviderSpec{},
			},
			check: func(t *testing.T, m map[string]any, _ string) {
				t.Helper()
				wantKeys := map[string]bool{
					"id": true, "name": true, "workspace": true,
					"type": true, "credential_keys": true,
				}
				if len(m) != len(wantKeys) {
					t.Errorf("got %d keys %v, want exactly %d: %v", len(m), mapKeys(m), len(wantKeys), wantKeys)
				}
				for k := range wantKeys {
					if _, ok := m[k]; !ok {
						t.Errorf("missing required key %q", k)
					}
				}
				for k := range m {
					if !wantKeys[k] {
						t.Errorf("unexpected key %q in minimal provider", k)
					}
				}
				credKeys, ok := m["credential_keys"].([]any)
				if !ok {
					t.Fatalf("credential_keys is %T, want []any", m["credential_keys"])
				}
				if credKeys == nil || len(credKeys) != 0 {
					t.Errorf("credential_keys = %v (nil=%v), want non-nil empty slice", credKeys, credKeys == nil)
				}
			},
		},
		{
			name: "fully_populated",
			provider: &types.Provider{
				ID:              "prov-full",
				Name:            "full-provider",
				Workspace:       "prod",
				Type:            "azure",
				Labels:          map[string]string{"env": "prod", "team": "sre"},
				CreatedAt:       time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC),
				ResourceVersion: 7,
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"api_key": "sk-secret"},
					CredentialHandles: map[string]types.CredentialHandle{
						"z_handle": {Driver: "vault", Handle: "h1"},
					},
					Config:              map[string]string{"model": "gpt-4", "region": "us-east"},
					CredentialExpiresAt: map[string]time.Time{"api_key": time.UnixMilli(1700000000000)},
				},
			},
			check: func(t *testing.T, m map[string]any, _ string) {
				t.Helper()
				for _, k := range []string{
					"id", "name", "workspace", "type", "credential_keys",
					"config_keys", "labels", "resource_version", "created_at",
					"credential_expires_at_ms",
				} {
					if _, ok := m[k]; !ok {
						t.Errorf("missing key %q in fully populated provider", k)
					}
				}
				if _, hasConfig := m["config"]; hasConfig {
					t.Errorf("key %q must not be present", "config")
				}
			},
		},
		{
			name: "get_equals_list_element",
			provider: &types.Provider{
				ID:              "prov-eq",
				Name:            "eq-test",
				Workspace:       "default",
				Type:            "openai",
				Labels:          map[string]string{"env": "dev"},
				CreatedAt:       time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC),
				ResourceVersion: 3,
				Spec: types.ProviderSpec{
					Credentials: map[string]string{"api_key": "sk-xxx"},
					Config:      map[string]string{"model": "gpt-4"},
				},
			},
			check: nil, // checked by the get-vs-list comparison below
		},
	}

	for _, format := range []Format{FormatJSON, FormatYAML} {
		for _, tt := range tests {
			t.Run(string(format)+"/"+tt.name, func(t *testing.T) {
				var getB bytes.Buffer
				if err := RenderProvider(&getB, tt.provider, format); err != nil {
					t.Fatal(err)
				}
				raw := getB.String()
				m := decodeProviderGet(t, raw, format)

				if tt.check != nil {
					tt.check(t, m, raw)
				}

				if tt.name == "get_equals_list_element" {
					var listB bytes.Buffer
					if err := RenderProviders(&listB, []*types.Provider{tt.provider}, format); err != nil {
						t.Fatal(err)
					}
					listRaw := listB.String()
					var listEnv map[string]any
					switch format {
					case FormatJSON:
						dec := json.NewDecoder(strings.NewReader(listRaw))
						dec.UseNumber()
						if err := dec.Decode(&listEnv); err != nil {
							t.Fatalf("list JSON decode: %v", err)
						}
					case FormatYAML:
						if err := yamlv3.Unmarshal([]byte(listRaw), &listEnv); err != nil {
							t.Fatalf("list YAML decode: %v", err)
						}
					}
					listEnv = jsonRoundTrip(t, listEnv)
					providers, ok := listEnv["providers"].([]any)
					if !ok || len(providers) != 1 {
						t.Fatalf("providers = %v (%T), want 1-element sequence", listEnv["providers"], listEnv["providers"])
					}
					listItem := jsonRoundTripAny(t, providers[0])
					getItem := jsonRoundTripAny(t, m)
					if !reflect.DeepEqual(getItem, listItem) {
						t.Errorf("provider get != provider list element\nget:  %v\nlist: %v", getItem, listItem)
					}
				}
			})
		}
	}
}

func TestRenderProviderNames(t *testing.T) {
	var b bytes.Buffer
	providers := []*types.Provider{prov("gh", "github"), prov("s3", "s3")}
	if err := RenderProviderNames(&b, providers); err != nil {
		t.Fatal(err)
	}
	if b.String() != "gh\ns3\n" {
		t.Errorf("names = %q", b.String())
	}
}

func TestRenderProviders_UpstreamEnvelope(t *testing.T) {
	minimalProvider := &types.Provider{
		ID:        "",
		Name:      "my-openai",
		Workspace: "default",
		Type:      "openai",
		Spec:      types.ProviderSpec{},
	}

	fullProvider := &types.Provider{
		ID:              "prov-full",
		Name:            "full-provider",
		Workspace:       "prod",
		Type:            "azure",
		Labels:          map[string]string{"env": "prod", "team": "sre"},
		CreatedAt:       time.Date(2026, 11, 15, 10, 30, 0, 0, time.UTC),
		ResourceVersion: 7,
		Spec: types.ProviderSpec{
			Credentials: map[string]string{"api_key": "sk-secret"},
			CredentialHandles: map[string]types.CredentialHandle{
				"z_handle": {Driver: "vault", Handle: "h1"},
			},
			Config:              map[string]string{"model": "gpt-4", "region": "us-east"},
			CredentialExpiresAt: map[string]time.Time{"api_key": time.UnixMilli(1700000000000)},
		},
	}

	secretProvider := &types.Provider{
		ID:        "prov-secret",
		Name:      "leaky",
		Workspace: "default",
		Type:      "openai",
		Spec: types.ProviderSpec{
			Credentials: map[string]string{"api_key": "SECRETVALUE"},
			Config:      map[string]string{"model": "CONFIGVALUE"},
		},
	}

	type envelope struct {
		Providers     []map[string]any `json:"providers"     yaml:"providers"`
		NextPageToken string           `json:"next_page_token" yaml:"next_page_token"`
	}

	tests := []struct {
		name      string
		providers []*types.Provider
		check     func(t *testing.T, env envelope, raw string)
	}{
		{
			name:      "minimal_provider_always_keys_only",
			providers: []*types.Provider{minimalProvider},
			check: func(t *testing.T, env envelope, _ string) {
				t.Helper()
				if len(env.Providers) != 1 {
					t.Fatalf("expected 1 provider, got %d", len(env.Providers))
				}
				if env.NextPageToken != "" {
					t.Errorf("next_page_token = %q, want empty", env.NextPageToken)
				}
				m := env.Providers[0]
				wantKeys := map[string]bool{"id": true, "name": true, "workspace": true, "type": true, "credential_keys": true}
				for k := range m {
					if !wantKeys[k] {
						t.Errorf("unexpected key %q in minimal provider", k)
					}
				}
				for k := range wantKeys {
					if _, ok := m[k]; !ok {
						t.Errorf("missing required key %q", k)
					}
				}
				credKeys, ok := m["credential_keys"].([]any)
				if !ok {
					t.Fatalf("credential_keys is %T, want []any", m["credential_keys"])
				}
				if len(credKeys) != 0 {
					t.Errorf("credential_keys = %v, want empty", credKeys)
				}
			},
		},
		{
			name:      "full_provider_all_optional_keys",
			providers: []*types.Provider{fullProvider},
			check: func(t *testing.T, env envelope, _ string) {
				t.Helper()
				if len(env.Providers) != 1 {
					t.Fatalf("expected 1 provider, got %d", len(env.Providers))
				}
				m := env.Providers[0]
				for _, k := range []string{
					"id", "name", "workspace", "type", "credential_keys",
					"config_keys", "labels", "resource_version", "created_at", "credential_expires_at_ms",
				} {
					if _, ok := m[k]; !ok {
						t.Errorf("missing key %q", k)
					}
				}
				credKeys, _ := m["credential_keys"].([]any)
				if !reflect.DeepEqual(credKeys, []any{"api_key", "z_handle"}) {
					t.Errorf("credential_keys = %v, want [api_key z_handle]", credKeys)
				}
				cfgKeys, _ := m["config_keys"].([]any)
				if !reflect.DeepEqual(cfgKeys, []any{"model", "region"}) {
					t.Errorf("config_keys = %v, want [model region]", cfgKeys)
				}
			},
		},
		{
			name:      "zero_providers_empty_sequence",
			providers: nil,
			check: func(t *testing.T, env envelope, _ string) {
				t.Helper()
				if env.Providers == nil {
					t.Fatal("providers must be an empty sequence, not null")
				}
				if len(env.Providers) != 0 {
					t.Errorf("providers = %v, want empty", env.Providers)
				}
				if env.NextPageToken != "" {
					t.Errorf("next_page_token = %q, want empty", env.NextPageToken)
				}
			},
		},
		{
			name:      "two_providers_input_order",
			providers: []*types.Provider{minimalProvider, fullProvider},
			check: func(t *testing.T, env envelope, _ string) {
				t.Helper()
				if len(env.Providers) != 2 {
					t.Fatalf("expected 2 providers, got %d", len(env.Providers))
				}
				if env.Providers[0]["name"] != "my-openai" {
					t.Errorf("first provider name = %v, want my-openai", env.Providers[0]["name"])
				}
				if env.Providers[1]["name"] != "full-provider" {
					t.Errorf("second provider name = %v, want full-provider", env.Providers[1]["name"])
				}
			},
		},
		{
			name:      "secrets_never_in_output",
			providers: []*types.Provider{secretProvider},
			check: func(t *testing.T, _ envelope, raw string) {
				t.Helper()
				if strings.Contains(raw, "SECRETVALUE") {
					t.Errorf("credential value leaked into output")
				}
				if strings.Contains(raw, "CONFIGVALUE") {
					t.Errorf("config value leaked into output")
				}
			},
		},
		{
			name:      "single_document",
			providers: []*types.Provider{minimalProvider},
			check:     nil, // checked by the format-specific decode below
		},
	}

	for _, format := range []Format{FormatJSON, FormatYAML} {
		for _, tt := range tests {
			t.Run(string(format)+"/"+tt.name, func(t *testing.T) {
				var b bytes.Buffer
				if err := RenderProviders(&b, tt.providers, format); err != nil {
					t.Fatal(err)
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
					if env.Providers == nil {
						env.Providers = []map[string]any{}
					}
				case FormatYAML:
					dec := yamlv3.NewDecoder(strings.NewReader(raw))
					if err := dec.Decode(&env); err != nil {
						t.Fatalf("YAML decode: %v\n%s", err, raw)
					}
					if tt.name == "single_document" {
						var extra any
						if dec.Decode(&extra) == nil {
							t.Errorf("YAML output contains more than one document")
						}
					}
					if env.Providers == nil {
						env.Providers = []map[string]any{}
					}
				}

				if tt.check != nil {
					tt.check(t, env, raw)
				}
			})
		}
	}
}
