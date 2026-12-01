// Package output renders sandboxes/providers/logs in table/json/yaml formats
// matched to the upstream CLI v0.1.10 (spec §5.8, Appendix A.1-A.2). JSON/YAML
// sandbox keys follow sandbox_to_json (run.rs:3034-3149); tables use the exact
// headers/widths/separators.
package output

import (
	"sort"
	"strconv"
	"strings"
	"time"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
)

// Format is the output format.
type Format string

// Output formats.
const (
	FormatTable Format = "table"
	FormatJSON  Format = "json"
	FormatYAML  Format = "yaml"
)

// FormatEpochMs renders a millisecond epoch as "YYYY-MM-DD HH:MM:SS" UTC.
// Negative → "-"; 0 → the Unix epoch (common.rs:72-98). This is the list/get
// JSON variant (0 renders as the epoch, not "-").
func FormatEpochMs(ms int64) string {
	if ms < 0 {
		return "-"
	}
	t := time.UnixMilli(ms).UTC()
	return t.Format("2006-01-02 15:04:05")
}

// formatCreatedAt renders a time.Time as the CLI created_at string.
func formatCreatedAt(t time.Time) string {
	if t.IsZero() {
		return FormatEpochMs(0)
	}
	return FormatEpochMs(t.UnixMilli())
}

// sandboxMap builds the sorted-key map used for list/create JSON+YAML
// (sandbox_to_json, upstream v0.1.10, run.rs:3034-3149).
func sandboxMap(s *types.Sandbox) map[string]any {
	return map[string]any{
		"annotations":                    emptyMapIfNil(s.Annotations),
		"conditions":                     conditionSeq(s.Status.Conditions),
		"configuration_admission":        configAdmissionMap(s.Status.ConfigurationAdmission),
		"created_at":                     formatCreatedAt(s.CreatedAt),
		"created_from_workload_template": workloadTemplateMap(s.CreatedFromWorkloadTemplate),
		"current_policy_version":         s.Status.CurrentPolicyVersion,
		"endpoint_statuses":              endpointStatusSeq(s.Status.EndpointStatuses),
		"exit_code":                      nilableInt32(s.Status.ExitCode),
		"host_key_fingerprint":           s.HostKeyFingerprint,
		"id":                             s.ID,
		"labels":                         emptyMapIfNil(s.Labels),
		"last_token_grant_failure":       tokenGrantFailureMap(s.Status.LastTokenGrantFailure),
		"name":                           s.Name,
		"phase":                          string(s.Status.Phase),
		// The Go SDK does not expose provisioning.
		"provisioning":     nil,
		"resource_version": s.ResourceVersion,
		"workspace":        s.Workspace,
	}
}

func nilableInt32(p *int32) any {
	if p == nil {
		return nil
	}
	return *p
}

func conditionMap(c types.SandboxCondition) map[string]any {
	return map[string]any{
		"last_transition_time": c.LastTransitionTime,
		"message":              c.Message,
		"reason":               c.Reason,
		"status":               c.Status,
		"type":                 c.Type,
	}
}

func conditionSeq(cs []types.SandboxCondition) []map[string]any {
	out := make([]map[string]any, len(cs))
	for i, c := range cs {
		out[i] = conditionMap(c)
	}
	return out
}

func endpointFailureMap(f *types.EndpointFailure) any {
	if f == nil {
		return nil
	}
	var domain string
	switch f.Domain {
	case types.EndpointFailureDomainTokenGrant:
		domain = "token_grant"
	default:
		domain = "unknown"
	}
	ra := f.RecoveryAction.String()
	if ra == "" {
		ra = "unspecified"
	}
	return map[string]any{
		"code":                 f.Code,
		"credential_key":       f.CredentialKey,
		"domain":               domain,
		"provider":             f.Provider,
		"recovery_action":      ra,
		"request_id":           f.RequestID,
		"stage":                f.Stage,
		"upstream_http_status": nilableUint32(f.UpstreamHTTPStatus),
	}
}

func nilableUint32(p *uint32) any {
	if p == nil {
		return nil
	}
	return *p
}

func endpointStatusMap(es types.EndpointStatus) map[string]any {
	ports := make([]uint32, len(es.Ports))
	copy(ports, es.Ports)
	if ports == nil {
		ports = []uint32{}
	}
	return map[string]any{
		"endpoint_id":      es.EndpointID,
		"host":             es.Host,
		"last_failure":     endpointFailureMap(es.LastFailure),
		"last_reported_at": es.LastReportedAt,
		"last_result":      string(es.LastResult),
		"path":             es.Path,
		"ports":            ports,
	}
}

func endpointStatusSeq(ess []types.EndpointStatus) []map[string]any {
	out := make([]map[string]any, len(ess))
	for i, es := range ess {
		out[i] = endpointStatusMap(es)
	}
	return out
}

func tokenGrantFailureMap(tgf *types.TokenGrantFailureObservation) any {
	if tgf == nil {
		return nil
	}
	return map[string]any{
		"destination_host": tgf.DestinationHost,
		"destination_port": tgf.DestinationPort,
		"failure":          endpointFailureMap(tgf.Failure),
	}
}

func configAdmissionMap(ca *types.SandboxConfigurationAdmission) any {
	if ca == nil {
		return nil
	}
	var state string
	switch ca.State {
	case types.ConfigurationAdmissionPending:
		state = "pending"
	case types.ConfigurationAdmissionAccepted:
		state = "accepted"
	case types.ConfigurationAdmissionRejected:
		state = "rejected"
	case types.ConfigurationAdmissionUnknown:
		state = "unknown"
	default:
		state = "unknown"
	}
	return map[string]any{
		"config_revision":       ca.ConfigRevision,
		"error":                 ca.Error,
		"policy_hash":           ca.PolicyHash,
		"policy_version":        ca.PolicyVersion,
		"provider_env_revision": ca.ProviderEnvRevision,
		"state":                 state,
	}
}

func workloadTemplateMap(p *types.SandboxWorkloadTemplateProvenance) any {
	if p == nil {
		return nil
	}
	rv, _ := strconv.ParseUint(p.ResourceVersion, 10, 64)
	return map[string]any{
		"name":             p.Name,
		"resource_version": rv,
	}
}

func emptyMapIfNil(m map[string]string) map[string]string {
	if m == nil {
		return map[string]string{}
	}
	return m
}

// sortedStringKeys returns map keys sorted.
func sortedStringKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// pad left-aligns s to width.
func pad(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

// maxLen returns the max length across values and a floor.
func maxLen(values []string, floor int) int {
	w := floor
	for _, v := range values {
		if len(v) > w {
			w = len(v)
		}
	}
	return w
}
