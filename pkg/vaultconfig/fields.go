package vaultconfig

import "strings"

// fieldSuffixes are the auth-relevant openshellctl config fields Vault is
// allowed to fill, in a fixed order for deterministic iteration. The static
// bearer token (--token/OPENSHELL_TOKEN) is deliberately excluded: auth.Resolve
// checks it before the client-credentials path, so a Vault-sourced token would
// silently override an explicitly-configured client secret, and tokens are
// short-lived JWTs that don't belong cached in Vault.
var fieldSuffixes = []string{
	"gateway",
	"gateway-endpoint",
	"oidc-issuer",
	"oidc-client-id",
	"oidc-client-secret",
	"oidc-audience",
	"oidc-scopes",
}

// NormalizePrefix strips all trailing "-" characters from prefix, so
// "hypershell-" and "hypershell" build identical field names (SecretFieldName
// always joins with exactly one "-").
func NormalizePrefix(prefix string) string {
	return strings.TrimRight(prefix, "-")
}

// SecretFieldName returns the Vault secret field name for a given field
// suffix under prefix (e.g. SecretFieldName("hypershell", "oidc-client-id")
// -> "hypershell-oidc-client-id"; SecretFieldName("", "gateway") -> "gateway").
func SecretFieldName(prefix, suffix string) string {
	prefix = NormalizePrefix(prefix)
	if prefix == "" {
		return suffix
	}
	return prefix + "-" + suffix
}

// ViperKey maps a field suffix to the viper key it should be written to. Every
// suffix maps to itself except "oidc-client-secret", which maps to the dotted
// "oidc.client_secret" — matching the existing asymmetry in
// internal/cli/authwiring.go's clientSecretProvider, which reads that key
// directly rather than through a bound flag.
func ViperKey(suffix string) string {
	if suffix == "oidc-client-secret" {
		return "oidc.client_secret"
	}
	return suffix
}

// Overrides records which of the paired auth fields are already set by an
// explicit flag or OPENSHELL_* env var, as seen by the caller before any
// Vault defaults are applied. ToViperDefaults uses this to keep each pair
// atomic (see the package doc and docs/plans/0003 §3.1) rather than letting
// Vault silently fill one half of a pair while the other half comes from
// somewhere else.
//
// The gateway pair (Gateway+GatewayEndpoint) is fully atomic: either member
// blocks Vault from filling both. The client-credentials cluster
// (OIDCClientID+ClientSecretSource) triggers a wider block: when either is set,
// Vault is prevented from filling oidc-issuer, oidc-audience, and oidc-scopes
// as well — Vault must not supply credentials from a different environment into
// an explicitly configured auth session (MCS-357). OIDCIssuer and OIDCAudience
// each independently block only their own field from Vault.
type Overrides struct {
	// Gateway is true when --gateway/OPENSHELL_GATEWAY is set.
	Gateway bool
	// GatewayEndpoint is true when --gateway-endpoint/OPENSHELL_GATEWAY_ENDPOINT is set.
	GatewayEndpoint bool
	// OIDCClientID is true when --oidc-client-id/OPENSHELL_OIDC_CLIENT_ID is set.
	OIDCClientID bool
	// ClientSecretSource is true when OPENSHELL_OIDC_CLIENT_SECRET or
	// --client-secret-file is set.
	ClientSecretSource bool
	// OIDCIssuer is true when --oidc-issuer/OPENSHELL_OIDC_ISSUER is set.
	OIDCIssuer bool
	// OIDCAudience is true when --oidc-audience/OPENSHELL_OIDC_AUDIENCE is set.
	OIDCAudience bool
}

// nestedFieldLayout maps each recognized suffix to its location inside a
// nested environment map. Fields with group "" are direct children of the
// environment map; fields with a non-empty group live under a sub-map keyed
// by that group, with the suffix portion as the leaf key.
var nestedFieldLayout = []struct {
	suffix string
	group  string
	leaf   string
}{
	{"gateway", "", "gateway"},
	{"gateway-endpoint", "", "gateway-endpoint"},
	{"oidc-issuer", "oidc", "issuer"},
	{"oidc-client-id", "oidc", "client-id"},
	{"oidc-client-secret", "oidc", "client-secret"},
	{"oidc-audience", "oidc", "audience"},
	{"oidc-scopes", "oidc", "scopes"},
}

// resolveNestedEnv navigates from the raw Vault secret data into the
// environment-specific sub-map described by prefix. A bare prefix (e.g.
// "hypershell") defaults to the "production" environment; a suffixed prefix
// (e.g. "hypershell-staging") splits on the last dash to determine the
// environment (environment names never contain dashes).
//
// Returns the environment sub-map, the resolved top-level key and
// environment key (for error messages), and true when found. Returns nil,
// empty strings, and false when any step fails.
func resolveNestedEnv(data map[string]any, prefix string) (env map[string]any, topKey, envKey string, ok bool) {
	prefix = NormalizePrefix(prefix)
	if prefix == "" {
		return nil, "", "", false
	}

	// Try the full prefix as the top-level key (bare prefix → production).
	if topMap, mapOK := asMap(data[prefix]); mapOK {
		envMap, envOK := asMap(topMap["production"])
		if envOK {
			return envMap, prefix, "production", true
		}
		return nil, "", "", false
	}

	// Split on the last dash: environment names (production, staging,
	// integration) never contain dashes, so the last dash always separates
	// the top-level key from the environment key. This correctly handles
	// multi-dash top-level keys like "my-app" (prefix "my-app-staging"
	// splits into topKey="my-app", envKey="staging").
	lastDash := strings.LastIndex(prefix, "-")
	if lastDash < 0 {
		return nil, "", "", false
	}
	top := prefix[:lastDash]
	candidate := prefix[lastDash+1:]
	if top == "" || candidate == "" {
		return nil, "", "", false
	}
	topMap, topOK := asMap(data[top])
	if !topOK {
		return nil, "", "", false
	}
	envMap, envOK := asMap(topMap[candidate])
	if !envOK {
		return nil, "", "", false
	}
	return envMap, top, candidate, true
}

func asMap(v any) (map[string]any, bool) {
	m, ok := v.(map[string]any)
	return m, ok
}

// extractFieldsFromEnv reads the known field suffixes from a nested
// environment map (the sub-map under e.g. data["hypershell"]["production"]).
// topKey and envKey are used only for error messages.
func extractFieldsFromEnv(env map[string]any, topKey, envKey string) (map[string]string, error) {
	out := make(map[string]string, len(nestedFieldLayout))

	var oidcMap map[string]any
	if raw, ok := env["oidc"]; ok {
		oidcMap, _ = asMap(raw)
		if oidcMap == nil {
			return nil, &ErrFieldNotMap{Field: topKey + "." + envKey + ".oidc"}
		}
	}

	for _, f := range nestedFieldLayout {
		var raw any
		var present bool

		if f.group == "" {
			raw, present = env[f.leaf]
		} else {
			if oidcMap == nil {
				continue
			}
			raw, present = oidcMap[f.leaf]
		}
		if !present {
			continue
		}

		s, ok := raw.(string)
		if !ok {
			field := topKey + "." + envKey + "."
			if f.group != "" {
				field += f.group + "." + f.leaf
			} else {
				field += f.leaf
			}
			return nil, &ErrFieldNotString{Field: field}
		}
		out[f.suffix] = s
	}
	return out, nil
}

// extractFieldsFlat is the legacy flat-key extraction used only when no
// prefix is set (bare top-level fields like "gateway", "oidc-client-id").
func extractFieldsFlat(data map[string]any) (map[string]string, error) {
	out := make(map[string]string, len(fieldSuffixes))
	for _, suffix := range fieldSuffixes {
		raw, ok := data[suffix]
		if !ok {
			continue
		}
		s, ok := raw.(string)
		if !ok {
			return nil, &ErrFieldNotString{Field: suffix}
		}
		out[suffix] = s
	}
	return out, nil
}

// ExtractFields reads the known field suffixes out of a raw Vault secret's
// data (as returned by the KV v2 API), applying prefix. When prefix is set,
// it first tries the nested structure: data[topKey][environment].{gateway,
// gateway-endpoint, oidc.{issuer, client-id, ...}}. A bare prefix (e.g.
// "hypershell") defaults to the "production" environment; a suffixed prefix
// (e.g. "hypershell-staging") selects that environment.
//
// If the nested structure is not found and prefix is set, it falls back to
// flat prefixed keys (e.g. "hypershell-oidc-client-id") and sets
// usedFlatFallback to true so the caller can emit a deprecation warning.
//
// When prefix is empty, fields are read as flat top-level keys (no fallback
// flag, since this is the expected unprefixed path).
func ExtractFields(data map[string]any, prefix string) (fields map[string]string, usedFlatFallback bool, err error) {
	if NormalizePrefix(prefix) == "" {
		f, e := extractFieldsFlat(data)
		return f, false, e
	}

	env, topKey, envKey, ok := resolveNestedEnv(data, prefix)
	if ok {
		f, e := extractFieldsFromEnv(env, topKey, envKey)
		return f, false, e
	}

	// Nested path not found — fall back to flat prefixed keys.
	f, e := extractFieldsPrefixedFlat(data, prefix)
	return f, e == nil && len(f) > 0, e
}

// extractFieldsPrefixedFlat reads fields using the legacy flat-key layout
// with a prefix (e.g. "hypershell-oidc-client-id").
func extractFieldsPrefixedFlat(data map[string]any, prefix string) (map[string]string, error) {
	out := make(map[string]string, len(fieldSuffixes))
	for _, suffix := range fieldSuffixes {
		key := SecretFieldName(prefix, suffix)
		raw, ok := data[key]
		if !ok {
			continue
		}
		s, ok := raw.(string)
		if !ok {
			return nil, &ErrFieldNotString{Field: key}
		}
		out[suffix] = s
	}
	return out, nil
}

// ToViperDefaults converts the extracted field suffix -> value map into the
// final viper key -> value map ready for viper.SetDefault, applying:
//   - precedence: a field with an empty value is skipped (never defaults an
//     "unset" key to another kind of "unset");
//   - pairing: the gateway pair (gateway/gateway-endpoint) is atomic — if
//     either is overridden, both are excluded from Vault defaults;
//   - clustering: when the client-credentials cluster (oidc-client-id or
//     oidc-client-secret) is explicitly set, oidc-issuer, oidc-audience,
//     and oidc-scopes are also excluded — Vault must not supply any of these
//     for a non-production client identity that targets a different provider
//     (MCS-357);
//   - individual: an explicit oidc-issuer or oidc-audience override blocks
//     only that specific field from Vault.
func ToViperDefaults(fields map[string]string, ov Overrides) map[string]string {
	gatewayPairOverridden := ov.Gateway || ov.GatewayEndpoint
	clientPairOverridden := ov.OIDCClientID || ov.ClientSecretSource

	out := make(map[string]string, len(fields))
	for suffix, val := range fields {
		if val == "" {
			continue
		}
		switch suffix {
		case "gateway", "gateway-endpoint":
			if gatewayPairOverridden {
				continue
			}
		case "oidc-client-id", "oidc-client-secret":
			if clientPairOverridden {
				continue
			}
		case "oidc-issuer":
			if clientPairOverridden || ov.OIDCIssuer {
				continue
			}
		case "oidc-audience":
			if clientPairOverridden || ov.OIDCAudience {
				continue
			}
		case "oidc-scopes":
			if clientPairOverridden {
				continue
			}
		}
		out[ViperKey(suffix)] = val
	}
	return out
}
