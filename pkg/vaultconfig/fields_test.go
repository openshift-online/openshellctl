package vaultconfig

import (
	"errors"
	"reflect"
	"testing"
)

func TestNormalizePrefix(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		want   string
	}{
		{"empty stays empty", "", ""},
		{"no trailing dash unchanged", "hypershell", "hypershell"},
		{"single trailing dash stripped", "hypershell-", "hypershell"},
		{"multiple trailing dashes all stripped", "hypershell---", "hypershell"},
		{"only dashes becomes empty", "---", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NormalizePrefix(tt.prefix); got != tt.want {
				t.Errorf("NormalizePrefix(%q) = %q, want %q", tt.prefix, got, tt.want)
			}
		})
	}
}

func TestSecretFieldName(t *testing.T) {
	tests := []struct {
		name   string
		prefix string
		suffix string
		want   string
	}{
		{"no prefix", "", "gateway", "gateway"},
		{"with prefix", "hypershell", "oidc-client-id", "hypershell-oidc-client-id"},
		{"prefix with trailing dash normalized", "hypershell-", "oidc-client-id", "hypershell-oidc-client-id"},
		{"prefix with multiple trailing dashes normalized", "hypershell--", "oidc-issuer", "hypershell-oidc-issuer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SecretFieldName(tt.prefix, tt.suffix); got != tt.want {
				t.Errorf("SecretFieldName(%q, %q) = %q, want %q", tt.prefix, tt.suffix, got, tt.want)
			}
		})
	}
}

func TestViperKey(t *testing.T) {
	tests := []struct {
		suffix string
		want   string
	}{
		{"gateway", "gateway"},
		{"gateway-endpoint", "gateway-endpoint"},
		{"oidc-issuer", "oidc-issuer"},
		{"oidc-client-id", "oidc-client-id"},
		{"oidc-client-secret", "oidc.client_secret"},
		{"oidc-audience", "oidc-audience"},
		{"oidc-scopes", "oidc-scopes"},
	}
	for _, tt := range tests {
		t.Run(tt.suffix, func(t *testing.T) {
			if got := ViperKey(tt.suffix); got != tt.want {
				t.Errorf("ViperKey(%q) = %q, want %q", tt.suffix, got, tt.want)
			}
		})
	}
}

func TestResolveNestedEnv(t *testing.T) {
	tests := []struct {
		name       string
		data       map[string]any
		prefix     string
		wantEnv    map[string]any
		wantTopKey string
		wantEnvKey string
		wantOK     bool
	}{
		{
			name:   "empty prefix returns not-ok",
			data:   map[string]any{"gateway": "rosa"},
			prefix: "",
			wantOK: false,
		},
		{
			name: "bare prefix defaults to production",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{"gateway": "rosa"},
				},
			},
			prefix:     "hypershell",
			wantEnv:    map[string]any{"gateway": "rosa"},
			wantTopKey: "hypershell",
			wantEnvKey: "production",
			wantOK:     true,
		},
		{
			name: "prefix with trailing dash normalized before lookup",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{"gateway": "rosa"},
				},
			},
			prefix:     "hypershell-",
			wantEnv:    map[string]any{"gateway": "rosa"},
			wantTopKey: "hypershell",
			wantEnvKey: "production",
			wantOK:     true,
		},
		{
			name: "prefix-staging resolves to staging environment",
			data: map[string]any{
				"hypershell": map[string]any{
					"staging": map[string]any{"gateway": "staging-gw"},
				},
			},
			prefix:     "hypershell-staging",
			wantEnv:    map[string]any{"gateway": "staging-gw"},
			wantTopKey: "hypershell",
			wantEnvKey: "staging",
			wantOK:     true,
		},
		{
			name: "prefix-integration resolves to integration environment",
			data: map[string]any{
				"hypershell": map[string]any{
					"integration": map[string]any{"gateway": "int-gw"},
				},
			},
			prefix:     "hypershell-integration",
			wantEnv:    map[string]any{"gateway": "int-gw"},
			wantTopKey: "hypershell",
			wantEnvKey: "integration",
			wantOK:     true,
		},
		{
			name: "prefix-production is explicit and resolves to production",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{"gateway": "prod-gw"},
				},
			},
			prefix:     "hypershell-production",
			wantEnv:    map[string]any{"gateway": "prod-gw"},
			wantTopKey: "hypershell",
			wantEnvKey: "production",
			wantOK:     true,
		},
		{
			name: "top-level key not found returns not-ok",
			data: map[string]any{
				"other": map[string]any{"production": map[string]any{"gateway": "x"}},
			},
			prefix: "hypershell",
			wantOK: false,
		},
		{
			name: "top-level key is a string, not a map, returns not-ok",
			data: map[string]any{
				"hypershell": "just-a-string",
			},
			prefix: "hypershell",
			wantOK: false,
		},
		{
			name: "environment key not found in nested map returns not-ok",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{"gateway": "prod-gw"},
				},
			},
			prefix: "hypershell-nonexistent",
			wantOK: false,
		},
		{
			name: "environment value is a string, not a map, returns not-ok",
			data: map[string]any{
				"hypershell": map[string]any{
					"staging": "not-a-map",
				},
			},
			prefix: "hypershell-staging",
			wantOK: false,
		},
		{
			name: "multi-dash prefix splits on last dash to find environment",
			data: map[string]any{
				"my-app": map[string]any{
					"staging": map[string]any{"gateway": "s"},
				},
			},
			prefix:     "my-app-staging",
			wantEnv:    map[string]any{"gateway": "s"},
			wantTopKey: "my-app",
			wantEnvKey: "staging",
			wantOK:     true,
		},
		{
			name: "multi-dash prefix where leftmost key exists but env does not — still finds correct split",
			data: map[string]any{
				"my": map[string]any{
					"something": map[string]any{"gateway": "wrong"},
				},
				"my-app": map[string]any{
					"staging": map[string]any{"gateway": "right"},
				},
			},
			prefix:     "my-app-staging",
			wantEnv:    map[string]any{"gateway": "right"},
			wantTopKey: "my-app",
			wantEnvKey: "staging",
			wantOK:     true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotEnv, gotTopKey, gotEnvKey, gotOK := resolveNestedEnv(tt.data, tt.prefix)
			if gotOK != tt.wantOK {
				t.Fatalf("resolveNestedEnv() ok = %v, want %v", gotOK, tt.wantOK)
			}
			if !gotOK {
				return
			}
			if !reflect.DeepEqual(gotEnv, tt.wantEnv) {
				t.Errorf("resolveNestedEnv() env = %#v, want %#v", gotEnv, tt.wantEnv)
			}
			if gotTopKey != tt.wantTopKey {
				t.Errorf("resolveNestedEnv() topKey = %q, want %q", gotTopKey, tt.wantTopKey)
			}
			if gotEnvKey != tt.wantEnvKey {
				t.Errorf("resolveNestedEnv() envKey = %q, want %q", gotEnvKey, tt.wantEnvKey)
			}
		})
	}
}

func TestExtractFieldsFromEnv(t *testing.T) {
	tests := []struct {
		name       string
		env        map[string]any
		prefix     string
		want       map[string]string
		wantErr    error
		wantMapErr *ErrFieldNotMap
	}{
		{
			name: "empty env yields empty fields",
			env:  map[string]any{},
			want: map[string]string{},
		},
		{
			name: "gateway and gateway-endpoint are direct children",
			env: map[string]any{
				"gateway":          "rosa",
				"gateway-endpoint": "https://gw.example.com",
			},
			want: map[string]string{
				"gateway":          "rosa",
				"gateway-endpoint": "https://gw.example.com",
			},
		},
		{
			name: "oidc fields come from nested oidc sub-map",
			env: map[string]any{
				"oidc": map[string]any{
					"issuer":        "https://issuer",
					"client-id":     "abc",
					"client-secret": "shh",
					"audience":      "openshell-cli",
					"scopes":        "openid profile",
				},
			},
			want: map[string]string{
				"oidc-issuer":        "https://issuer",
				"oidc-client-id":     "abc",
				"oidc-client-secret": "shh",
				"oidc-audience":      "openshell-cli",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name: "all fields present",
			env: map[string]any{
				"gateway":          "rosa",
				"gateway-endpoint": "https://gw.example.com",
				"oidc": map[string]any{
					"issuer":        "https://issuer",
					"client-id":     "abc",
					"client-secret": "shh",
					"audience":      "openshell-cli",
					"scopes":        "openid profile",
				},
			},
			want: map[string]string{
				"gateway":            "rosa",
				"gateway-endpoint":   "https://gw.example.com",
				"oidc-issuer":        "https://issuer",
				"oidc-client-id":     "abc",
				"oidc-client-secret": "shh",
				"oidc-audience":      "openshell-cli",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name: "missing oidc sub-map means oidc fields are skipped",
			env: map[string]any{
				"gateway": "rosa",
			},
			want: map[string]string{"gateway": "rosa"},
		},
		{
			name: "partial oidc sub-map only returns present fields",
			env: map[string]any{
				"oidc": map[string]any{
					"client-id":     "abc",
					"client-secret": "shh",
				},
			},
			want: map[string]string{
				"oidc-client-id":     "abc",
				"oidc-client-secret": "shh",
			},
		},
		{
			name: "unrecognized keys in env and oidc sub-map are ignored",
			env: map[string]any{
				"random":  "value",
				"gateway": "rosa",
				"oidc": map[string]any{
					"client-id":  "abc",
					"sa-subject": "should-be-ignored",
				},
			},
			want: map[string]string{
				"gateway":        "rosa",
				"oidc-client-id": "abc",
			},
		},
		{
			name:    "non-string gateway value is an error",
			env:     map[string]any{"gateway": 123},
			prefix:  "hypershell",
			wantErr: &ErrFieldNotString{Field: "hypershell.production.gateway"},
		},
		{
			name: "non-string oidc field is an error",
			env: map[string]any{
				"oidc": map[string]any{
					"client-id": []string{"nope"},
				},
			},
			prefix:  "hypershell",
			wantErr: &ErrFieldNotString{Field: "hypershell.production.oidc.client-id"},
		},
		{
			name: "oidc value is not a map — error",
			env: map[string]any{
				"gateway": "rosa",
				"oidc":    "not-a-map",
			},
			prefix:     "hypershell",
			wantMapErr: &ErrFieldNotMap{Field: "hypershell.production.oidc"},
		},
		{
			name: "empty string values are preserved",
			env: map[string]any{
				"oidc": map[string]any{
					"scopes": "",
				},
			},
			want: map[string]string{"oidc-scopes": ""},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prefix := tt.prefix
			if prefix == "" {
				prefix = "test"
			}
			got, err := extractFieldsFromEnv(tt.env, prefix, "production")
			if tt.wantMapErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantMapErr)
				}
				var mapErr *ErrFieldNotMap
				if !errors.As(err, &mapErr) {
					t.Fatalf("expected *ErrFieldNotMap, got %T: %v", err, err)
				}
				if mapErr.Field != tt.wantMapErr.Field {
					t.Errorf("ErrFieldNotMap.Field = %q, want %q", mapErr.Field, tt.wantMapErr.Field)
				}
				return
			}
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				var fieldErr *ErrFieldNotString
				if !errors.As(err, &fieldErr) {
					t.Fatalf("expected *ErrFieldNotString, got %T: %v", err, err)
				}
				wantField := tt.wantErr.(*ErrFieldNotString).Field
				if fieldErr.Field != wantField {
					t.Errorf("ErrFieldNotString.Field = %q, want %q", fieldErr.Field, wantField)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("extractFieldsFromEnv() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestExtractFields(t *testing.T) {
	tests := []struct {
		name             string
		data             map[string]any
		prefix           string
		want             map[string]string
		wantFlatFallback bool
		wantErr          error
		wantMapErr       *ErrFieldNotMap
	}{
		{
			name:   "empty prefix reads flat top-level keys",
			data:   map[string]any{"gateway": "rosa", "oidc-client-id": "abc"},
			prefix: "",
			want:   map[string]string{"gateway": "rosa", "oidc-client-id": "abc"},
		},
		{
			name: "nested production via bare prefix",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{
						"gateway":          "rosa",
						"gateway-endpoint": "https://gw.example.com",
						"oidc": map[string]any{
							"issuer":        "https://issuer",
							"client-id":     "abc",
							"client-secret": "shh",
							"audience":      "openshell-cli",
							"scopes":        "openid profile",
						},
					},
				},
			},
			prefix: "hypershell",
			want: map[string]string{
				"gateway":            "rosa",
				"gateway-endpoint":   "https://gw.example.com",
				"oidc-issuer":        "https://issuer",
				"oidc-client-id":     "abc",
				"oidc-client-secret": "shh",
				"oidc-audience":      "openshell-cli",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name: "nested staging via prefix-staging",
			data: map[string]any{
				"hypershell": map[string]any{
					"staging": map[string]any{
						"gateway":          "staging-gw",
						"gateway-endpoint": "https://staging.example.com",
						"oidc": map[string]any{
							"issuer":        "https://staging-issuer",
							"client-id":     "staging-client",
							"client-secret": "staging-secret",
							"audience":      "staging-aud",
						},
					},
				},
			},
			prefix: "hypershell-staging",
			want: map[string]string{
				"gateway":            "staging-gw",
				"gateway-endpoint":   "https://staging.example.com",
				"oidc-issuer":        "https://staging-issuer",
				"oidc-client-id":     "staging-client",
				"oidc-client-secret": "staging-secret",
				"oidc-audience":      "staging-aud",
			},
		},
		{
			name: "nested integration via prefix-integration",
			data: map[string]any{
				"hypershell": map[string]any{
					"integration": map[string]any{
						"gateway": "int-gw",
						"oidc": map[string]any{
							"client-id": "int-client",
						},
					},
				},
			},
			prefix: "hypershell-integration",
			want: map[string]string{
				"gateway":        "int-gw",
				"oidc-client-id": "int-client",
			},
		},
		{
			name: "trailing dash on prefix normalized before nested lookup",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{"gateway": "rosa"},
				},
			},
			prefix: "hypershell-",
			want:   map[string]string{"gateway": "rosa"},
		},
		{
			name: "nested miss falls back to flat prefixed keys",
			data: map[string]any{
				"myapp-oidc-client-id":     "abc",
				"myapp-oidc-client-secret": "shh",
			},
			prefix:           "myapp",
			want:             map[string]string{"oidc-client-id": "abc", "oidc-client-secret": "shh"},
			wantFlatFallback: true,
		},
		{
			name: "nested miss with no flat keys yields empty fields without fallback flag",
			data: map[string]any{
				"other": map[string]any{
					"production": map[string]any{"gateway": "x"},
				},
			},
			prefix:           "hypershell",
			want:             map[string]string{},
			wantFlatFallback: false,
		},
		{
			name:   "empty secret yields empty fields",
			data:   map[string]any{},
			prefix: "",
			want:   map[string]string{},
		},
		{
			name: "non-string oidc field in nested structure is an error",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{
						"oidc": map[string]any{
							"client-id": 123,
						},
					},
				},
			},
			prefix:  "hypershell",
			wantErr: &ErrFieldNotString{Field: "hypershell.production.oidc.client-id"},
		},
		{
			name: "non-string gateway in nested structure is an error",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{
						"gateway": []string{"nope"},
					},
				},
			},
			prefix:  "hypershell",
			wantErr: &ErrFieldNotString{Field: "hypershell.production.gateway"},
		},
		{
			name: "unrecognized keys in nested oidc sub-map are ignored",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{
						"oidc": map[string]any{
							"client-id":  "abc",
							"sa-subject": "should-be-ignored",
						},
					},
				},
			},
			prefix: "hypershell",
			want:   map[string]string{"oidc-client-id": "abc"},
		},
		{
			name:    "non-string flat field is an error",
			data:    map[string]any{"oidc-client-id": 123},
			prefix:  "",
			wantErr: &ErrFieldNotString{Field: "oidc-client-id"},
		},
		{
			name:   "empty string value is preserved, not treated as missing",
			data:   map[string]any{"oidc-scopes": ""},
			prefix: "",
			want:   map[string]string{"oidc-scopes": ""},
		},
		{
			name: "oidc not a map in nested structure is an error",
			data: map[string]any{
				"hypershell": map[string]any{
					"production": map[string]any{
						"gateway": "rosa",
						"oidc":    "not-a-map",
					},
				},
			},
			prefix:     "hypershell",
			wantMapErr: &ErrFieldNotMap{Field: "hypershell.production.oidc"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, flatFallback, err := ExtractFields(tt.data, tt.prefix)
			if tt.wantMapErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantMapErr)
				}
				var mapErr *ErrFieldNotMap
				if !errors.As(err, &mapErr) {
					t.Fatalf("expected *ErrFieldNotMap, got %T: %v", err, err)
				}
				if mapErr.Field != tt.wantMapErr.Field {
					t.Errorf("ErrFieldNotMap.Field = %q, want %q", mapErr.Field, tt.wantMapErr.Field)
				}
				return
			}
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				var fieldErr *ErrFieldNotString
				if !errors.As(err, &fieldErr) {
					t.Fatalf("expected *ErrFieldNotString, got %T: %v", err, err)
				}
				wantField := tt.wantErr.(*ErrFieldNotString).Field
				if fieldErr.Field != wantField {
					t.Errorf("ErrFieldNotString.Field = %q, want %q", fieldErr.Field, wantField)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractFields() = %#v, want %#v", got, tt.want)
			}
			if flatFallback != tt.wantFlatFallback {
				t.Errorf("ExtractFields() flatFallback = %v, want %v", flatFallback, tt.wantFlatFallback)
			}
		})
	}
}

func TestToViperDefaults(t *testing.T) {
	allFields := map[string]string{
		"gateway":            "rosa",
		"gateway-endpoint":   "https://gw.example.com",
		"oidc-issuer":        "https://issuer",
		"oidc-client-id":     "abc",
		"oidc-client-secret": "shh",
		"oidc-audience":      "openshell-cli",
		"oidc-scopes":        "openid profile",
	}

	tests := []struct {
		name   string
		fields map[string]string
		ov     Overrides
		want   map[string]string
	}{
		{
			name:   "no overrides maps every field to its viper key",
			fields: allFields,
			ov:     Overrides{},
			want: map[string]string{
				"gateway":            "rosa",
				"gateway-endpoint":   "https://gw.example.com",
				"oidc-issuer":        "https://issuer",
				"oidc-client-id":     "abc",
				"oidc.client_secret": "shh",
				"oidc-audience":      "openshell-cli",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name:   "empty-string field values are skipped",
			fields: map[string]string{"oidc-issuer": "", "oidc-audience": "openshell-cli"},
			ov:     Overrides{},
			want:   map[string]string{"oidc-audience": "openshell-cli"},
		},
		{
			name:   "gateway override excludes both gateway and gateway-endpoint",
			fields: allFields,
			ov:     Overrides{Gateway: true},
			want: map[string]string{
				"oidc-issuer":        "https://issuer",
				"oidc-client-id":     "abc",
				"oidc.client_secret": "shh",
				"oidc-audience":      "openshell-cli",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name:   "gateway-endpoint override also excludes both halves of the pair",
			fields: allFields,
			ov:     Overrides{GatewayEndpoint: true},
			want: map[string]string{
				"oidc-issuer":        "https://issuer",
				"oidc-client-id":     "abc",
				"oidc.client_secret": "shh",
				"oidc-audience":      "openshell-cli",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name:   "oidc client id override excludes all cluster fields including scopes",
			fields: allFields,
			ov:     Overrides{OIDCClientID: true},
			want: map[string]string{
				"gateway":          "rosa",
				"gateway-endpoint": "https://gw.example.com",
			},
		},
		{
			name:   "client secret source override excludes all cluster fields including scopes",
			fields: allFields,
			ov:     Overrides{ClientSecretSource: true},
			want: map[string]string{
				"gateway":          "rosa",
				"gateway-endpoint": "https://gw.example.com",
			},
		},
		{
			name:   "both pairs overridden leaves nothing (all cluster fields blocked, gateway pair blocked)",
			fields: allFields,
			ov:     Overrides{Gateway: true, OIDCClientID: true},
			want:   map[string]string{},
		},
		{
			name:   "client pair override also excludes oidc-issuer, oidc-audience, and oidc-scopes",
			fields: allFields,
			ov:     Overrides{OIDCClientID: true},
			want: map[string]string{
				"gateway":          "rosa",
				"gateway-endpoint": "https://gw.example.com",
			},
		},
		{
			name:   "client secret source override also excludes oidc-issuer, oidc-audience, and oidc-scopes",
			fields: allFields,
			ov:     Overrides{ClientSecretSource: true},
			want: map[string]string{
				"gateway":          "rosa",
				"gateway-endpoint": "https://gw.example.com",
			},
		},
		{
			name:   "explicit oidc-issuer override prevents vault from setting oidc-issuer",
			fields: allFields,
			ov:     Overrides{OIDCIssuer: true},
			want: map[string]string{
				"gateway":            "rosa",
				"gateway-endpoint":   "https://gw.example.com",
				"oidc-client-id":     "abc",
				"oidc.client_secret": "shh",
				"oidc-audience":      "openshell-cli",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name:   "explicit oidc-audience override prevents vault from setting oidc-audience",
			fields: allFields,
			ov:     Overrides{OIDCAudience: true},
			want: map[string]string{
				"gateway":            "rosa",
				"gateway-endpoint":   "https://gw.example.com",
				"oidc-issuer":        "https://issuer",
				"oidc-client-id":     "abc",
				"oidc.client_secret": "shh",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name:   "gateway override alone does not exclude oidc-issuer or oidc-audience",
			fields: allFields,
			ov:     Overrides{Gateway: true},
			want: map[string]string{
				"oidc-issuer":        "https://issuer",
				"oidc-client-id":     "abc",
				"oidc.client_secret": "shh",
				"oidc-audience":      "openshell-cli",
				"oidc-scopes":        "openid profile",
			},
		},
		{
			name:   "partial secret with no overrides passes through untouched",
			fields: map[string]string{"oidc-client-id": "abc", "oidc-client-secret": "shh"},
			ov:     Overrides{},
			want:   map[string]string{"oidc-client-id": "abc", "oidc.client_secret": "shh"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ToViperDefaults(tt.fields, tt.ov)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToViperDefaults() = %#v, want %#v", got, tt.want)
			}
		})
	}
}
