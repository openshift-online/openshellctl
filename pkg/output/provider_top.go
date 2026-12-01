package output

import (
	"fmt"
	"io"
	"strings"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	"sigs.k8s.io/yaml"
)

// RenderProviders writes `provider list`'s table/json/yaml view. Empty ->
// "No providers found." Never prints credential values — only key names and
// counts, matching RenderProviderList's (sandbox-scoped) discipline.
func RenderProviders(w io.Writer, providers []*types.Provider, format Format) error {
	switch format {
	case FormatJSON:
		return renderProvidersJSON(w, providers)
	case FormatYAML:
		return renderProvidersYAML(w, providers)
	default:
		return renderProvidersTable(w, providers)
	}
}

// RenderProvider writes `provider get`'s single-item table/json/yaml view.
func RenderProvider(w io.Writer, p *types.Provider, format Format) error {
	switch format {
	case FormatJSON:
		data, err := marshalSortedJSON(providerMap(p))
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	case FormatYAML:
		data, err := yaml.Marshal(providerMap(p))
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	default:
		return renderProviderTable(w, p)
	}
}

// RenderProviderNames writes one provider name per line, for `provider list
// --names`.
func RenderProviderNames(w io.Writer, providers []*types.Provider) error {
	var b strings.Builder
	for _, p := range providers {
		fmt.Fprintf(&b, "%s\n", p.Name)
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func renderProvidersTable(w io.Writer, providers []*types.Provider) error {
	if len(providers) == 0 {
		_, err := fmt.Fprintln(w, "No providers found.")
		return err
	}

	names := make([]string, len(providers))
	ptypes := make([]string, len(providers))
	for i, p := range providers {
		names[i] = p.Name
		ptypes[i] = p.Type
	}
	nameWidth := maxLen(names, 4)
	typeWidth := maxLen(ptypes, 4)
	const credWidth = 16

	var b strings.Builder
	fmt.Fprintf(&b, "%s  %s  %s  %s\n",
		pad("NAME", nameWidth), pad("TYPE", typeWidth), pad("CREDENTIAL_KEYS", credWidth), "CONFIG_KEYS")
	for _, p := range providers {
		fmt.Fprintf(&b, "%s  %s  %s  %d\n",
			pad(p.Name, nameWidth), pad(p.Type, typeWidth), pad(fmt.Sprintf("%d", len(p.Spec.Credentials)), credWidth), len(p.Spec.Config))
	}
	_, err := io.WriteString(w, b.String())
	return err
}

func renderProviderTable(w io.Writer, p *types.Provider) error {
	var b strings.Builder
	b.WriteString("Provider:\n\n")
	fmt.Fprintf(&b, "  Id: %s\n", p.ID)
	fmt.Fprintf(&b, "  Name: %s\n", p.Name)
	fmt.Fprintf(&b, "  Type: %s\n", p.Type)
	if len(p.Labels) > 0 {
		labels := make([]string, 0, len(p.Labels))
		for _, k := range sortedStringKeys(p.Labels) {
			labels = append(labels, k+"="+p.Labels[k])
		}
		fmt.Fprintf(&b, "  Labels: %s\n", strings.Join(labels, ", "))
	}
	fmt.Fprintf(&b, "  Resource version: %d\n", p.ResourceVersion)
	fmt.Fprintf(&b, "  Credential keys: %s\n", joinOrNone(providerCredentialKeys(p)))
	fmt.Fprintf(&b, "  Config keys: %s\n", joinOrNone(sortedStringKeys(p.Spec.Config)))
	_, err := io.WriteString(w, b.String())
	return err
}

func joinOrNone(keys []string) string {
	if len(keys) == 0 {
		return "<none>"
	}
	return strings.Join(keys, ", ")
}

func renderProvidersJSON(w io.Writer, providers []*types.Provider) error {
	data, err := marshalSortedJSON(providerListEnvelope(providers))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func renderProvidersYAML(w io.Writer, providers []*types.Provider) error {
	data, err := yaml.Marshal(providerListEnvelope(providers))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func providerListEnvelope(providers []*types.Provider) map[string]any {
	items := make([]map[string]any, len(providers))
	for i, p := range providers {
		items[i] = providerListItem(p)
	}
	return map[string]any{
		"next_page_token": "",
		"providers":       items,
	}
}

func providerListItem(p *types.Provider) map[string]any {
	m := map[string]any{
		"credential_keys": providerCredentialKeys(p),
		"id":              p.ID,
		"name":            p.Name,
		"type":            p.Type,
		"workspace":       p.Workspace,
	}
	if len(p.Spec.Config) > 0 {
		m["config_keys"] = sortedStringKeys(p.Spec.Config)
	}
	if len(p.Labels) > 0 {
		m["labels"] = p.Labels
	}
	if p.ResourceVersion != 0 {
		m["resource_version"] = p.ResourceVersion
	}
	if !p.CreatedAt.IsZero() {
		m["created_at"] = formatCreatedAt(p.CreatedAt)
	}
	if len(p.Spec.CredentialExpiresAt) > 0 {
		expiryMs := make(map[string]int64, len(p.Spec.CredentialExpiresAt))
		for k, t := range p.Spec.CredentialExpiresAt {
			expiryMs[k] = t.UnixMilli()
		}
		m["credential_expires_at_ms"] = expiryMs
	}
	return m
}

// providerMap is the sorted-key map used for list/get JSON+YAML. Credential
// *values* are never included — only their key names, so scripting against
// this output can tell which credentials are set without ever seeing a
// secret.
func providerMap(p *types.Provider) map[string]any {
	return map[string]any{
		"config":           emptyMapIfNil(p.Spec.Config),
		"created_at":       formatCreatedAt(p.CreatedAt),
		"credential_keys":  sortedStringKeys(p.Spec.Credentials),
		"id":               p.ID,
		"name":             p.Name,
		"resource_version": p.ResourceVersion,
		"type":             p.Type,
		"workspace":        p.Workspace,
	}
}
