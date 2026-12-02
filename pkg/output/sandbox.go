package output

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	"sigs.k8s.io/yaml"
)

// marshalSortedJSON emits 2-space-indented JSON with keys in sorted order plus a
// trailing newline (serde_json::to_string_pretty of a BTreeMap). HTML escaping
// is disabled to match serde.
func marshalSortedJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil // Encoder already appends a newline
}

// RenderSandboxJSON writes the list/create JSON view of one sandbox.
func RenderSandboxJSON(w io.Writer, s *types.Sandbox) error {
	data, err := marshalSortedJSON(sandboxMap(s))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// RenderSandboxYAML writes the YAML view (no "---", sorted keys).
func RenderSandboxYAML(w io.Writer, s *types.Sandbox) error {
	data, err := yaml.Marshal(sandboxMap(s))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// sandboxCreateMap builds the 18-key map for sandbox create JSON+YAML: the 17
// keys from sandboxMap plus service_urls.
func sandboxCreateMap(s *types.Sandbox) map[string]any {
	m := sandboxMap(s)
	m["service_urls"] = emptyMapIfNil(s.ServiceURLs)
	return m
}

// RenderSandboxCreateJSON writes the sandbox create JSON view (sandboxMap + service_urls).
func RenderSandboxCreateJSON(w io.Writer, s *types.Sandbox) error {
	data, err := marshalSortedJSON(sandboxCreateMap(s))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// RenderSandboxCreateYAML writes the sandbox create YAML view (sandboxMap + service_urls).
func RenderSandboxCreateYAML(w io.Writer, s *types.Sandbox) error {
	data, err := yaml.Marshal(sandboxCreateMap(s))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// RenderSandboxListJSON writes the sandbox list as a single JSON document with
// an envelope matching the upstream openshell CLI v0.1.10 shape: a mapping with
// keys "sandboxes" (sequence) and "next_page_token" (empty string).
func RenderSandboxListJSON(w io.Writer, sandboxes []*types.Sandbox) error {
	data, err := marshalSortedJSON(sandboxListEnvelope(sandboxes))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// RenderSandboxListYAML writes the sandbox list as a single YAML document with
// the same envelope shape as the JSON variant.
func RenderSandboxListYAML(w io.Writer, sandboxes []*types.Sandbox) error {
	data, err := yaml.Marshal(sandboxListEnvelope(sandboxes))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func sandboxListEnvelope(sandboxes []*types.Sandbox) map[string]any {
	items := make([]map[string]any, len(sandboxes))
	for i, s := range sandboxes {
		items[i] = sandboxMap(s)
	}
	return map[string]any{
		"next_page_token": "",
		"sandboxes":       items,
	}
}

// ListOptions controls list-table rendering.
type ListOptions struct {
	AllWorkspaces bool
	Color         bool
}

// RenderSandboxList writes the `sandbox list` table (run.rs:2021-2085). Empty →
// "No sandboxes found.".
func RenderSandboxList(w io.Writer, sandboxes []*types.Sandbox, opts ListOptions) error {
	if len(sandboxes) == 0 {
		_, err := fmt.Fprintln(w, "No sandboxes found.")
		return err
	}

	names := make([]string, len(sandboxes))
	workspaces := make([]string, len(sandboxes))
	for i, s := range sandboxes {
		names[i] = s.Name
		workspaces[i] = s.Workspace
	}
	nameWidth := maxLen(names, 4)
	const createdWidth = 19
	wsWidth := maxLen(workspaces, 9)

	var b strings.Builder
	if opts.AllWorkspaces {
		fmt.Fprintf(&b, "%s  %s  %s  %s\n", pad("WORKSPACE", wsWidth), pad("NAME", nameWidth), pad("CREATED", createdWidth), "PHASE")
	} else {
		fmt.Fprintf(&b, "%s  %s  %s\n", pad("NAME", nameWidth), pad("CREATED", createdWidth), "PHASE")
	}
	for _, s := range sandboxes {
		created := formatCreatedAt(s.CreatedAt)
		phase := string(s.Status.Phase)
		if opts.AllWorkspaces {
			fmt.Fprintf(&b, "%s  %s  %s  %s\n", pad(s.Workspace, wsWidth), pad(s.Name, nameWidth), pad(created, createdWidth), phase)
		} else {
			fmt.Fprintf(&b, "%s  %s  %s\n", pad(s.Name, nameWidth), pad(created, createdWidth), phase)
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// RenderSandboxIDs prints ids one per line.
func RenderSandboxIDs(w io.Writer, sandboxes []*types.Sandbox) error {
	var b strings.Builder
	for _, s := range sandboxes {
		b.WriteString(s.ID)
		b.WriteByte('\n')
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// RenderSandboxNames prints names (or <workspace>/<name> with allWorkspaces).
func RenderSandboxNames(w io.Writer, sandboxes []*types.Sandbox, allWorkspaces bool) error {
	var b strings.Builder
	for _, s := range sandboxes {
		if allWorkspaces {
			fmt.Fprintf(&b, "%s/%s\n", s.Workspace, s.Name)
		} else {
			b.WriteString(s.Name)
			b.WriteByte('\n')
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// RestartPolicyName returns the lowercase display name for a restart policy
// (run.rs:1800-1808).
func RestartPolicyName(p types.SandboxRestartPolicy) string {
	switch p {
	case types.SandboxRestartNever:
		return "never"
	case types.SandboxRestartOnFailure:
		return "on-failure"
	case types.SandboxRestartAlways:
		return "always"
	default:
		return "never"
	}
}

// ConfigRevision computes the revision to display from a SandboxConfig.
// When the policy source is global, it prefers GlobalPolicyVersion, falling
// back to PolicyVersion. Otherwise it uses PolicyVersion. Returns (0, false)
// when no revision is available.
func ConfigRevision(cfg *types.SandboxConfig) (uint32, bool) {
	if cfg == nil {
		return 0, false
	}
	switch cfg.PolicySource {
	case types.PolicySourceGlobal:
		if cfg.GlobalPolicyVersion > 0 {
			return cfg.GlobalPolicyVersion, true
		}
		if cfg.PolicyVersion > 0 {
			return cfg.PolicyVersion, true
		}
		return 0, false
	default:
		if cfg.PolicyVersion > 0 {
			return cfg.PolicyVersion, true
		}
		return 0, false
	}
}

// ShouldContinueOnConfigError returns true when a GetSandboxConfig failure
// should be tolerated: the sandbox already has a ConfigurationAdmission with
// a non-empty Error, so the config is known-bad and the table can still be
// rendered with an empty config.
func ShouldContinueOnConfigError(sb *types.Sandbox) bool {
	ca := sb.Status.ConfigurationAdmission
	return ca != nil && ca.Error != ""
}

// RenderSandboxGetTable writes the `sandbox get` detail table
// (run.rs:1627-1876). A nil cfg is treated as an empty config (policy source
// sandbox, no revision).
func RenderSandboxGetTable(w io.Writer, s *types.Sandbox, cfg *types.SandboxConfig) error {
	var b strings.Builder
	b.WriteString("Sandbox:\n\n")
	fmt.Fprintf(&b, "  Id: %s\n", orUnknown(s.ID))
	fmt.Fprintf(&b, "  Name: %s\n", orUnknown(s.Name))
	fmt.Fprintf(&b, "  Phase: %s\n", string(s.Status.Phase))

	for _, c := range s.Status.Conditions {
		if (c.Type == "ConfigurationReady" || c.Type == "DesiredConfigurationReady") &&
			strings.EqualFold(c.Status, "false") {
			fmt.Fprintf(&b, "  Configuration: %s: %s\n", c.Reason, c.Message)
		}
	}

	if s.Status.ExitCode != nil {
		fmt.Fprintf(&b, "  Exit Code: %d\n", *s.Status.ExitCode)
	}

	fmt.Fprintf(&b, "  Resource version: %d\n", s.ResourceVersion)
	fmt.Fprintf(&b, "  Restart policy: %s\n", RestartPolicyName(s.Spec.RestartPolicy))
	// The Go SDK does not expose the main process instance id.
	b.WriteString("  Main process instance: -\n")

	if s.Status.ExitCode != nil {
		fmt.Fprintf(&b, "  Last exit code: %d\n", *s.Status.ExitCode)
	} else {
		b.WriteString("  Last exit code: -\n")
	}

	fmt.Fprintf(&b, "  Restart count: %d\n", s.Status.RestartCount)

	if s.Status.NextRestartAtMs == 0 {
		b.WriteString("  Next restart: -\n")
	} else {
		fmt.Fprintf(&b, "  Next restart: %s\n", FormatEpochMs(s.Status.NextRestartAtMs))
	}

	if len(s.Labels) > 0 {
		b.WriteString("  Labels: \n")
		for _, k := range sortedStringKeys(s.Labels) {
			fmt.Fprintf(&b, "    %s: %s\n", k, s.Labels[k])
		}
	}
	if len(s.Annotations) > 0 {
		b.WriteString("  Annotations: \n")
		for _, k := range sortedStringKeys(s.Annotations) {
			fmt.Fprintf(&b, "    %s: %s\n", k, s.Annotations[k])
		}
	}

	if s.CreatedFromWorkloadTemplate != nil {
		fmt.Fprintf(&b, "  Workload template: %s@%s\n",
			s.CreatedFromWorkloadTemplate.Name,
			s.CreatedFromWorkloadTemplate.ResourceVersion)
	}

	policySource := "sandbox"
	if cfg != nil && cfg.PolicySource == types.PolicySourceGlobal {
		policySource = "global"
	}
	fmt.Fprintf(&b, "  Policy source: %s\n", policySource)

	if rev, ok := ConfigRevision(cfg); ok {
		fmt.Fprintf(&b, "  Revision: %d\n", rev)
	}

	_, err := io.WriteString(w, b.String())
	return err
}

// sandboxDetailMap builds the full 25-key map for sandbox get json/yaml
// (sandbox_detail_to_json, upstream v0.1.10, run.rs:3367-3390). It includes
// everything sandboxMap returns plus 8 detail keys.
func sandboxDetailMap(s *types.Sandbox, cfg *types.SandboxConfig, policyJSON any) map[string]any {
	m := sandboxMap(s)
	m["restart_policy"] = RestartPolicyName(s.Spec.RestartPolicy)
	// The Go SDK does not expose the main process instance id.
	m["main_process_instance_id"] = ""
	m["restart_count"] = s.Status.RestartCount
	m["next_restart_at_ms"] = s.Status.NextRestartAtMs
	m["main_process_started_at_ms"] = s.Status.MainProcessStartedAtMs

	policySource := "sandbox"
	if cfg != nil && cfg.PolicySource == types.PolicySourceGlobal {
		policySource = "global"
	}
	m["policy_source"] = policySource

	if rev, ok := ConfigRevision(cfg); ok {
		m["revision"] = rev
	} else {
		m["revision"] = nil
	}

	m["policy"] = policyJSON
	return m
}

// RenderSandboxDetailJSON writes the sandbox get JSON view (sandbox_detail_to_json).
// A nil cfg is treated as an empty config. policyJSON is the JSON-compatible
// policy value from policyyaml.ToJSONValue (nil when no policy is set).
func RenderSandboxDetailJSON(w io.Writer, s *types.Sandbox, cfg *types.SandboxConfig, policyJSON any) error {
	data, err := marshalSortedJSON(sandboxDetailMap(s, cfg, policyJSON))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// RenderSandboxDetailYAML writes the sandbox get YAML view.
func RenderSandboxDetailYAML(w io.Writer, s *types.Sandbox, cfg *types.SandboxConfig, policyJSON any) error {
	data, err := yaml.Marshal(sandboxDetailMap(s, cfg, policyJSON))
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

func orUnknown(s string) string {
	if s == "" {
		return "unknown"
	}
	return s
}
