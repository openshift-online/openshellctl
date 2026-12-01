package output

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
)

func jsonRoundTrip(t *testing.T, m map[string]any) map[string]any {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	return out
}

func uint32Ptr(v uint32) *uint32 { return &v }
func int32Ptr(v int32) *int32    { return &v }

func TestSandboxMap(t *testing.T) {
	allKeys := []string{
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
		name    string
		sandbox *types.Sandbox
		check   func(t *testing.T, got map[string]any, raw []byte)
	}{
		{
			name: "minimal",
			sandbox: &types.Sandbox{
				ID:        "sb-1",
				Name:      "dev",
				Workspace: "default",
				Status:    types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any, raw []byte) {
				if len(got) != 17 {
					t.Errorf("want 17 keys, got %d: %v", len(got), keys(got))
				}
				for _, k := range allKeys {
					if _, ok := got[k]; !ok {
						t.Errorf("missing key %q", k)
					}
				}
				if got["id"] != "sb-1" {
					t.Errorf("id = %v", got["id"])
				}
				if got["name"] != "dev" {
					t.Errorf("name = %v", got["name"])
				}
				if got["workspace"] != "default" {
					t.Errorf("workspace = %v", got["workspace"])
				}
				if got["phase"] != "Ready" {
					t.Errorf("phase = %v", got["phase"])
				}
				if got["host_key_fingerprint"] != "" {
					t.Errorf("host_key_fingerprint = %v, want empty", got["host_key_fingerprint"])
				}
				wantEmpty := map[string]any{}
				if !reflect.DeepEqual(got["labels"], wantEmpty) {
					t.Errorf("labels = %v, want empty map", got["labels"])
				}
				if !reflect.DeepEqual(got["annotations"], wantEmpty) {
					t.Errorf("annotations = %v, want empty map", got["annotations"])
				}
				wantEmptySeq := []any{}
				if !reflect.DeepEqual(got["conditions"], wantEmptySeq) {
					t.Errorf("conditions = %v (%T), want empty slice", got["conditions"], got["conditions"])
				}
				if !reflect.DeepEqual(got["endpoint_statuses"], wantEmptySeq) {
					t.Errorf("endpoint_statuses = %v (%T), want empty slice", got["endpoint_statuses"], got["endpoint_statuses"])
				}
				if got["exit_code"] != nil {
					t.Errorf("exit_code = %v, want nil", got["exit_code"])
				}
				if got["last_token_grant_failure"] != nil {
					t.Errorf("last_token_grant_failure = %v, want nil", got["last_token_grant_failure"])
				}
				if got["configuration_admission"] != nil {
					t.Errorf("configuration_admission = %v, want nil", got["configuration_admission"])
				}
				if got["provisioning"] != nil {
					t.Errorf("provisioning = %v, want nil", got["provisioning"])
				}
				if got["created_from_workload_template"] != nil {
					t.Errorf("created_from_workload_template = %v, want nil", got["created_from_workload_template"])
				}
				if got["current_policy_version"] != float64(0) {
					t.Errorf("current_policy_version = %v", got["current_policy_version"])
				}
				if got["resource_version"] != float64(0) {
					t.Errorf("resource_version = %v", got["resource_version"])
				}
			},
		},
		{
			name: "exit_code_3",
			sandbox: &types.Sandbox{
				ID:        "sb-2",
				Name:      "x",
				Workspace: "w",
				Status: types.SandboxStatus{
					Phase:    types.SandboxStopped,
					ExitCode: int32Ptr(3),
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				if got["exit_code"] != float64(3) {
					t.Errorf("exit_code = %v, want 3", got["exit_code"])
				}
			},
		},
		{
			name: "exit_code_0",
			sandbox: &types.Sandbox{
				ID:        "sb-3",
				Name:      "y",
				Workspace: "w",
				Status: types.SandboxStatus{
					Phase:    types.SandboxCompleted,
					ExitCode: int32Ptr(0),
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				if got["exit_code"] != float64(0) {
					t.Errorf("exit_code = %v, want 0 (not null)", got["exit_code"])
				}
			},
		},
		{
			name: "one_condition",
			sandbox: &types.Sandbox{
				ID: "sb-4", Name: "c", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					Conditions: []types.SandboxCondition{{
						Type:               "Ready",
						Status:             "True",
						Reason:             "PodReady",
						Message:            "all containers started",
						LastTransitionTime: "2024-01-15T10:30:00Z",
					}},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				conds, ok := got["conditions"].([]any)
				if !ok || len(conds) != 1 {
					t.Fatalf("conditions = %v", got["conditions"])
				}
				c := conds[0].(map[string]any)
				want := map[string]any{
					"type":                 "Ready",
					"status":               "True",
					"reason":               "PodReady",
					"message":              "all containers started",
					"last_transition_time": "2024-01-15T10:30:00Z",
				}
				if !reflect.DeepEqual(c, want) {
					t.Errorf("condition = %v, want %v", c, want)
				}
			},
		},
		{
			name: "endpoint_status_no_failure",
			sandbox: &types.Sandbox{
				ID: "sb-5", Name: "e1", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					EndpointStatuses: []types.EndpointStatus{{
						EndpointID:     "ep-1",
						Host:           "api.example.com",
						Ports:          []uint32{443, 8443},
						Path:           "/v1",
						LastResult:     types.EndpointNoObservedExchange,
						LastReportedAt: "2024-01-15T10:30:00Z",
					}},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				eps, ok := got["endpoint_statuses"].([]any)
				if !ok || len(eps) != 1 {
					t.Fatalf("endpoint_statuses = %v", got["endpoint_statuses"])
				}
				ep := eps[0].(map[string]any)
				if ep["endpoint_id"] != "ep-1" {
					t.Errorf("endpoint_id = %v", ep["endpoint_id"])
				}
				if ep["host"] != "api.example.com" {
					t.Errorf("host = %v", ep["host"])
				}
				ports := ep["ports"].([]any)
				if len(ports) != 2 || ports[0] != float64(443) || ports[1] != float64(8443) {
					t.Errorf("ports = %v", ep["ports"])
				}
				if ep["path"] != "/v1" {
					t.Errorf("path = %v", ep["path"])
				}
				if ep["last_result"] != "NoObservedExchange" {
					t.Errorf("last_result = %v", ep["last_result"])
				}
				if ep["last_reported_at"] != "2024-01-15T10:30:00Z" {
					t.Errorf("last_reported_at = %v", ep["last_reported_at"])
				}
				if ep["last_failure"] != nil {
					t.Errorf("last_failure = %v, want nil", ep["last_failure"])
				}
			},
		},
		{
			name: "endpoint_status_with_failure",
			sandbox: &types.Sandbox{
				ID: "sb-6", Name: "e2", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					EndpointStatuses: []types.EndpointStatus{
						{
							EndpointID: "ep-2",
							Host:       "fail.example.com",
							Ports:      []uint32{443},
							Path:       "/",
							LastResult: types.EndpointCredentialUnavailable,
							LastFailure: &types.EndpointFailure{
								Domain:             types.EndpointFailureDomainTokenGrant,
								Code:               "provider_authorization_required",
								RecoveryAction:     types.RefreshRecoveryActionReauthorize,
								Provider:           "github",
								CredentialKey:      "api_token",
								Stage:              "gateway_rpc",
								UpstreamHTTPStatus: uint32Ptr(401),
								RequestID:          "req-abc",
							},
						},
						{
							EndpointID: "ep-3",
							Host:       "other.example.com",
							Ports:      []uint32{80},
							Path:       "/health",
							LastResult: types.EndpointTransportFailed,
							LastFailure: &types.EndpointFailure{
								Domain:         types.EndpointFailureDomainUnspecified,
								Code:           "connection_refused",
								RecoveryAction: types.RefreshRecoveryActionUnspecified,
								Stage:          "transport",
								RequestID:      "req-def",
							},
						},
					},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				epsRaw, ok := got["endpoint_statuses"].([]any)
				if !ok || len(epsRaw) != 2 {
					t.Fatalf("endpoint_statuses = %v", got["endpoint_statuses"])
				}

				ep0 := epsRaw[0].(map[string]any)
				f0, ok := ep0["last_failure"].(map[string]any)
				if !ok {
					t.Fatalf("last_failure[0] = %v", ep0["last_failure"])
				}
				if f0["domain"] != "token_grant" {
					t.Errorf("failure domain = %v, want token_grant", f0["domain"])
				}
				if f0["recovery_action"] != "reauthorize" {
					t.Errorf("recovery_action = %v", f0["recovery_action"])
				}
				if f0["upstream_http_status"] != float64(401) {
					t.Errorf("upstream_http_status = %v, want 401", f0["upstream_http_status"])
				}

				ep1 := epsRaw[1].(map[string]any)
				f1, ok := ep1["last_failure"].(map[string]any)
				if !ok {
					t.Fatalf("last_failure[1] = %v", ep1["last_failure"])
				}
				if f1["domain"] != "unknown" {
					t.Errorf("non-token-grant domain = %v, want unknown", f1["domain"])
				}
				if f1["recovery_action"] != "unspecified" {
					t.Errorf("recovery_action = %v, want unspecified", f1["recovery_action"])
				}
				if f1["upstream_http_status"] != nil {
					t.Errorf("upstream_http_status = %v, want nil", f1["upstream_http_status"])
				}
			},
		},
		{
			name: "token_grant_failure_with_nested",
			sandbox: &types.Sandbox{
				ID: "sb-7", Name: "tg1", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					LastTokenGrantFailure: &types.TokenGrantFailureObservation{
						DestinationHost: "api.github.com",
						DestinationPort: 443,
						Failure: &types.EndpointFailure{
							Domain:             types.EndpointFailureDomainTokenGrant,
							Code:               "provider_authorization_required",
							RecoveryAction:     types.RefreshRecoveryActionReauthorize,
							Provider:           "github",
							CredentialKey:      "api_token",
							Stage:              "gateway_rpc",
							UpstreamHTTPStatus: uint32Ptr(403),
							RequestID:          "req-tg1",
						},
					},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				tgf, ok := got["last_token_grant_failure"].(map[string]any)
				if !ok {
					t.Fatalf("last_token_grant_failure = %v", got["last_token_grant_failure"])
				}
				if tgf["destination_host"] != "api.github.com" {
					t.Errorf("destination_host = %v", tgf["destination_host"])
				}
				if tgf["destination_port"] != float64(443) {
					t.Errorf("destination_port = %v", tgf["destination_port"])
				}
				f, ok := tgf["failure"].(map[string]any)
				if !ok {
					t.Fatalf("failure = %v", tgf["failure"])
				}
				if f["domain"] != "token_grant" {
					t.Errorf("failure domain = %v", f["domain"])
				}
				if f["upstream_http_status"] != float64(403) {
					t.Errorf("upstream_http_status = %v", f["upstream_http_status"])
				}
			},
		},
		{
			name: "token_grant_failure_without_nested",
			sandbox: &types.Sandbox{
				ID: "sb-8", Name: "tg2", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					LastTokenGrantFailure: &types.TokenGrantFailureObservation{
						DestinationHost: "example.com",
						DestinationPort: 80,
					},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				tgf, ok := got["last_token_grant_failure"].(map[string]any)
				if !ok {
					t.Fatalf("last_token_grant_failure = %v", got["last_token_grant_failure"])
				}
				if tgf["failure"] != nil {
					t.Errorf("failure = %v, want nil", tgf["failure"])
				}
			},
		},
		{
			name: "configuration_admission_pending",
			sandbox: &types.Sandbox{
				ID: "sb-ca1", Name: "ca1", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					ConfigurationAdmission: &types.SandboxConfigurationAdmission{
						State:               types.ConfigurationAdmissionPending,
						Error:               "",
						PolicyVersion:       2,
						PolicyHash:          "abc123",
						ConfigRevision:      5,
						ProviderEnvRevision: 3,
					},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				ca, ok := got["configuration_admission"].(map[string]any)
				if !ok {
					t.Fatalf("configuration_admission = %v", got["configuration_admission"])
				}
				if ca["state"] != "pending" {
					t.Errorf("state = %v", ca["state"])
				}
				if ca["policy_version"] != float64(2) {
					t.Errorf("policy_version = %v", ca["policy_version"])
				}
				if ca["policy_hash"] != "abc123" {
					t.Errorf("policy_hash = %v", ca["policy_hash"])
				}
				if ca["config_revision"] != float64(5) {
					t.Errorf("config_revision = %v", ca["config_revision"])
				}
				if ca["provider_env_revision"] != float64(3) {
					t.Errorf("provider_env_revision = %v", ca["provider_env_revision"])
				}
			},
		},
		{
			name: "configuration_admission_accepted",
			sandbox: &types.Sandbox{
				ID: "sb-ca2", Name: "ca2", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					ConfigurationAdmission: &types.SandboxConfigurationAdmission{
						State: types.ConfigurationAdmissionAccepted,
					},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				ca, ok := got["configuration_admission"].(map[string]any)
				if !ok {
					t.Fatalf("configuration_admission = %v", got["configuration_admission"])
				}
				if ca["state"] != "accepted" {
					t.Errorf("state = %v", ca["state"])
				}
			},
		},
		{
			name: "configuration_admission_rejected",
			sandbox: &types.Sandbox{
				ID: "sb-ca3", Name: "ca3", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					ConfigurationAdmission: &types.SandboxConfigurationAdmission{
						State: types.ConfigurationAdmissionRejected,
						Error: "bad policy",
					},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				ca, ok := got["configuration_admission"].(map[string]any)
				if !ok {
					t.Fatalf("configuration_admission = %v", got["configuration_admission"])
				}
				if ca["state"] != "rejected" {
					t.Errorf("state = %v", ca["state"])
				}
				if ca["error"] != "bad policy" {
					t.Errorf("error = %v", ca["error"])
				}
			},
		},
		{
			name: "configuration_admission_unknown_explicit",
			sandbox: &types.Sandbox{
				ID: "sb-ca4", Name: "ca4", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					ConfigurationAdmission: &types.SandboxConfigurationAdmission{
						State: types.ConfigurationAdmissionUnknown,
					},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				ca, ok := got["configuration_admission"].(map[string]any)
				if !ok {
					t.Fatalf("configuration_admission = %v", got["configuration_admission"])
				}
				if ca["state"] != "unknown" {
					t.Errorf("state = %v", ca["state"])
				}
			},
		},
		{
			name: "configuration_admission_unrecognised",
			sandbox: &types.Sandbox{
				ID: "sb-ca5", Name: "ca5", Workspace: "w",
				Status: types.SandboxStatus{
					Phase: types.SandboxReady,
					ConfigurationAdmission: &types.SandboxConfigurationAdmission{
						State: "SomeFutureState",
					},
				},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				ca, ok := got["configuration_admission"].(map[string]any)
				if !ok {
					t.Fatalf("configuration_admission = %v", got["configuration_admission"])
				}
				if ca["state"] != "unknown" {
					t.Errorf("unrecognised state = %v, want unknown", ca["state"])
				}
			},
		},
		{
			name: "workload_template_provenance",
			sandbox: &types.Sandbox{
				ID: "sb-wt", Name: "wt", Workspace: "w",
				CreatedFromWorkloadTemplate: &types.SandboxWorkloadTemplateProvenance{
					Name:            "my-template",
					ResourceVersion: "42",
				},
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				wt, ok := got["created_from_workload_template"].(map[string]any)
				if !ok {
					t.Fatalf("created_from_workload_template = %v", got["created_from_workload_template"])
				}
				if wt["name"] != "my-template" {
					t.Errorf("name = %v", wt["name"])
				}
				if wt["resource_version"] != "42" {
					t.Errorf("resource_version = %v (%T), want string 42", wt["resource_version"], wt["resource_version"])
				}
			},
		},
		{
			name: "workload_template_provenance_non_numeric",
			sandbox: &types.Sandbox{
				ID: "sb-wt2", Name: "wt2", Workspace: "w",
				CreatedFromWorkloadTemplate: &types.SandboxWorkloadTemplateProvenance{
					Name:            "tmpl-abc",
					ResourceVersion: "abc",
				},
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				wt, ok := got["created_from_workload_template"].(map[string]any)
				if !ok {
					t.Fatalf("created_from_workload_template = %v", got["created_from_workload_template"])
				}
				if wt["resource_version"] != "abc" {
					t.Errorf("resource_version = %v (%T), want string abc", wt["resource_version"], wt["resource_version"])
				}
			},
		},
		{
			name: "workload_template_provenance_empty",
			sandbox: &types.Sandbox{
				ID: "sb-wt3", Name: "wt3", Workspace: "w",
				CreatedFromWorkloadTemplate: &types.SandboxWorkloadTemplateProvenance{
					Name:            "tmpl-empty",
					ResourceVersion: "",
				},
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				wt, ok := got["created_from_workload_template"].(map[string]any)
				if !ok {
					t.Fatalf("created_from_workload_template = %v", got["created_from_workload_template"])
				}
				if wt["resource_version"] != "" {
					t.Errorf("resource_version = %v (%T), want empty string", wt["resource_version"], wt["resource_version"])
				}
			},
		},
		{
			name: "host_key_fingerprint",
			sandbox: &types.Sandbox{
				ID: "sb-hkf", Name: "hkf", Workspace: "w",
				HostKeyFingerprint: "SHA256:abc123",
				Status:             types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, got map[string]any, _ []byte) {
				if got["host_key_fingerprint"] != "SHA256:abc123" {
					t.Errorf("host_key_fingerprint = %v", got["host_key_fingerprint"])
				}
			},
		},
		{
			name: "empty_collections_not_null_in_json",
			sandbox: &types.Sandbox{
				ID:        "sb-null",
				Name:      "nullcheck",
				Workspace: "w",
				Status:    types.SandboxStatus{Phase: types.SandboxReady},
			},
			check: func(t *testing.T, _ map[string]any, raw []byte) {
				s := string(raw)
				for _, field := range []string{"conditions", "endpoint_statuses"} {
					if !strings.Contains(s, `"`+field+`":[]`) {
						t.Errorf("expected empty JSON array for %q, got:\n%s", field, s)
					}
				}
				for _, field := range []string{"labels", "annotations"} {
					if !strings.Contains(s, `"`+field+`":{}`) {
						t.Errorf("expected empty JSON object for %q, got:\n%s", field, s)
					}
				}
				for _, field := range []string{"conditions", "endpoint_statuses", "labels", "annotations"} {
					if strings.Contains(s, `"`+field+`":null`) {
						t.Errorf("found null for %q which must never be null:\n%s", field, s)
					}
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := sandboxMap(tt.sandbox)
			raw, err := json.Marshal(m)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			got := jsonRoundTrip(t, m)
			tt.check(t, got, raw)
		})
	}
}

func keys(m map[string]any) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	return ks
}
