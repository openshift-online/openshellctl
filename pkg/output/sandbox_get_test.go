package output

import (
	"bytes"
	"strings"
	"testing"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
)

func int32P(v int32) *int32 { return &v }

// goldenGetTable is the corrected upstream v0.1.10 golden for sandbox get
// (fixture sandbox_get.json). Note the trailing space after "Labels:" on the
// Labels heading line — upstream run.rs:1774 prints "Labels: " then each label
// on its own line.
const goldenGetTable = "Sandbox:\n" +
	"\n" +
	"  Id: sb-abc123\n" +
	"  Name: dev-workspace\n" +
	"  Phase: Ready\n" +
	"  Resource version: 0\n" +
	"  Restart policy: never\n" +
	"  Main process instance: -\n" +
	"  Last exit code: -\n" +
	"  Restart count: 0\n" +
	"  Next restart: -\n" +
	"  Labels: \n" +
	"    env: development\n" +
	"  Policy source: sandbox\n"

func TestRenderSandboxGetTable_Golden(t *testing.T) {
	s := &types.Sandbox{
		ID:              "sb-abc123",
		Name:            "dev-workspace",
		ResourceVersion: 0,
		Labels:          map[string]string{"env": "development"},
		Status:          types.SandboxStatus{Phase: types.SandboxReady},
	}
	var buf bytes.Buffer
	if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
		t.Fatalf("RenderSandboxGetTable: %v", err)
	}
	if got := buf.String(); got != goldenGetTable {
		t.Errorf("output mismatch\n--- want ---\n%s\n--- got ---\n%s", goldenGetTable, got)
	}
}

func TestRenderSandboxGetTable_UnknownIDAndName(t *testing.T) {
	s := &types.Sandbox{
		Status: types.SandboxStatus{Phase: types.SandboxReady},
	}
	var buf bytes.Buffer
	if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
		t.Fatal(err)
	}
	got := buf.String()
	if !strings.Contains(got, "  Id: unknown\n") {
		t.Errorf("expected unknown id, got:\n%s", got)
	}
	if !strings.Contains(got, "  Name: unknown\n") {
		t.Errorf("expected unknown name, got:\n%s", got)
	}
}

func TestRenderSandboxGetTable_ExitCode(t *testing.T) {
	tests := []struct {
		name             string
		exitCode         *int32
		wantExitCodeLine bool
		wantLastExit     string
	}{
		{
			name:             "nil_exit_code",
			exitCode:         nil,
			wantExitCodeLine: false,
			wantLastExit:     "  Last exit code: -\n",
		},
		{
			name:             "exit_code_3",
			exitCode:         int32P(3),
			wantExitCodeLine: true,
			wantLastExit:     "  Last exit code: 3\n",
		},
		{
			name:             "exit_code_0",
			exitCode:         int32P(0),
			wantExitCodeLine: true,
			wantLastExit:     "  Last exit code: 0\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &types.Sandbox{
				ID:     "sb-1",
				Name:   "test",
				Status: types.SandboxStatus{Phase: types.SandboxReady, ExitCode: tt.exitCode},
			}
			var buf bytes.Buffer
			if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
				t.Fatal(err)
			}
			got := buf.String()
			hasExitLine := strings.Contains(got, "  Exit Code: ")
			if hasExitLine != tt.wantExitCodeLine {
				t.Errorf("Exit Code line present=%v, want %v\n%s", hasExitLine, tt.wantExitCodeLine, got)
			}
			if !strings.Contains(got, tt.wantLastExit) {
				t.Errorf("expected %q in output:\n%s", tt.wantLastExit, got)
			}
		})
	}
}

func TestRenderSandboxGetTable_RestartPolicy(t *testing.T) {
	tests := []struct {
		name   string
		policy types.SandboxRestartPolicy
		want   string
	}{
		{"never", types.SandboxRestartNever, "  Restart policy: never\n"},
		{"on_failure", types.SandboxRestartOnFailure, "  Restart policy: on-failure\n"},
		{"always", types.SandboxRestartAlways, "  Restart policy: always\n"},
		{"empty", "", "  Restart policy: never\n"},
		{"unrecognised", types.SandboxRestartPolicy("Bogus"), "  Restart policy: never\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &types.Sandbox{
				ID:     "sb-1",
				Name:   "test",
				Spec:   types.SandboxSpec{RestartPolicy: tt.policy},
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			}
			var buf bytes.Buffer
			if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(buf.String(), tt.want) {
				t.Errorf("expected %q in:\n%s", tt.want, buf.String())
			}
		})
	}
}

func TestRenderSandboxGetTable_NextRestart(t *testing.T) {
	s := &types.Sandbox{
		ID:   "sb-1",
		Name: "test",
		Status: types.SandboxStatus{
			Phase:           types.SandboxReady,
			NextRestartAtMs: 1700000000000,
		},
	}
	var buf bytes.Buffer
	if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "  Next restart: 2023-11-14 22:13:20\n") {
		t.Errorf("expected formatted next restart:\n%s", buf.String())
	}
}

func TestRenderSandboxGetTable_RestartCount(t *testing.T) {
	s := &types.Sandbox{
		ID:     "sb-1",
		Name:   "test",
		Status: types.SandboxStatus{Phase: types.SandboxReady, RestartCount: 4},
	}
	var buf bytes.Buffer
	if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "  Restart count: 4\n") {
		t.Errorf("expected restart count 4:\n%s", buf.String())
	}
}

func TestRenderSandboxGetTable_LabelsAndAnnotations(t *testing.T) {
	tests := []struct {
		name        string
		labels      map[string]string
		annotations map[string]string
		wantLabels  bool
		wantAnnos   bool
	}{
		{
			name:        "two_labels_two_annotations",
			labels:      map[string]string{"z-key": "z-val", "a-key": "a-val"},
			annotations: map[string]string{"note-b": "b", "note-a": "a"},
			wantLabels:  true,
			wantAnnos:   true,
		},
		{
			name:       "no_labels_no_annotations",
			wantLabels: false,
			wantAnnos:  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &types.Sandbox{
				ID:          "sb-1",
				Name:        "test",
				Labels:      tt.labels,
				Annotations: tt.annotations,
				Status:      types.SandboxStatus{Phase: types.SandboxReady},
			}
			var buf bytes.Buffer
			if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
				t.Fatal(err)
			}
			got := buf.String()

			if tt.wantLabels {
				// Heading with trailing space
				if !strings.Contains(got, "  Labels: \n") {
					t.Errorf("expected Labels heading with trailing space:\n%s", got)
				}
				// Sorted keys
				aIdx := strings.Index(got, "    a-key: a-val\n")
				zIdx := strings.Index(got, "    z-key: z-val\n")
				if aIdx < 0 || zIdx < 0 || aIdx > zIdx {
					t.Errorf("labels not sorted correctly:\n%s", got)
				}
			} else {
				if strings.Contains(got, "Labels:") {
					t.Errorf("should not have Labels heading:\n%s", got)
				}
			}

			if tt.wantAnnos {
				if !strings.Contains(got, "  Annotations: \n") {
					t.Errorf("expected Annotations heading with trailing space:\n%s", got)
				}
				aIdx := strings.Index(got, "    note-a: a\n")
				bIdx := strings.Index(got, "    note-b: b\n")
				if aIdx < 0 || bIdx < 0 || aIdx > bIdx {
					t.Errorf("annotations not sorted correctly:\n%s", got)
				}
			} else {
				if strings.Contains(got, "Annotations:") {
					t.Errorf("should not have Annotations heading:\n%s", got)
				}
			}
		})
	}
}

func TestRenderSandboxGetTable_WorkloadTemplate(t *testing.T) {
	s := &types.Sandbox{
		ID:   "sb-1",
		Name: "test",
		CreatedFromWorkloadTemplate: &types.SandboxWorkloadTemplateProvenance{
			Name:            "my-template",
			ResourceVersion: "5",
		},
		Status: types.SandboxStatus{Phase: types.SandboxReady},
	}
	var buf bytes.Buffer
	if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "  Workload template: my-template@5\n") {
		t.Errorf("expected workload template line:\n%s", buf.String())
	}
}

func TestRenderSandboxGetTable_ConfigurationCondition(t *testing.T) {
	tests := []struct {
		name       string
		conditions []types.SandboxCondition
		wantConfig bool
		wantText   string
	}{
		{
			name: "ConfigurationReady_false",
			conditions: []types.SandboxCondition{
				{Type: "ConfigurationReady", Status: "False", Reason: "InvalidPolicy", Message: "policy version mismatch"},
			},
			wantConfig: true,
			wantText:   "  Configuration: InvalidPolicy: policy version mismatch\n",
		},
		{
			name: "ConfigurationReady_true_no_print",
			conditions: []types.SandboxCondition{
				{Type: "ConfigurationReady", Status: "True", Reason: "Valid", Message: "ok"},
			},
			wantConfig: false,
		},
		{
			name: "other_type_false_no_print",
			conditions: []types.SandboxCondition{
				{Type: "SomeOtherCondition", Status: "False", Reason: "Bad", Message: "wrong"},
			},
			wantConfig: false,
		},
		{
			name: "DesiredConfigurationReady_false",
			conditions: []types.SandboxCondition{
				{Type: "DesiredConfigurationReady", Status: "false", Reason: "Pending", Message: "waiting for admission"},
			},
			wantConfig: true,
			wantText:   "  Configuration: Pending: waiting for admission\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &types.Sandbox{
				ID:     "sb-1",
				Name:   "test",
				Status: types.SandboxStatus{Phase: types.SandboxReady, Conditions: tt.conditions},
			}
			var buf bytes.Buffer
			if err := RenderSandboxGetTable(&buf, s, nil); err != nil {
				t.Fatal(err)
			}
			got := buf.String()
			hasConfig := strings.Contains(got, "  Configuration: ")
			if hasConfig != tt.wantConfig {
				t.Errorf("Configuration line present=%v, want %v\n%s", hasConfig, tt.wantConfig, got)
			}
			if tt.wantConfig && !strings.Contains(got, tt.wantText) {
				t.Errorf("expected %q in:\n%s", tt.wantText, got)
			}
		})
	}
}

func TestRenderSandboxGetTable_PolicySourceAndRevision(t *testing.T) {
	tests := []struct {
		name         string
		cfg          *types.SandboxConfig
		wantSource   string
		wantRevision string
	}{
		{
			name: "global_with_GlobalPolicyVersion_4",
			cfg: &types.SandboxConfig{
				PolicySource:        types.PolicySourceGlobal,
				GlobalPolicyVersion: 4,
			},
			wantSource:   "  Policy source: global\n",
			wantRevision: "  Revision: 4\n",
		},
		{
			name: "global_GlobalPolicyVersion_0_PolicyVersion_2",
			cfg: &types.SandboxConfig{
				PolicySource:        types.PolicySourceGlobal,
				GlobalPolicyVersion: 0,
				PolicyVersion:       2,
			},
			wantSource:   "  Policy source: global\n",
			wantRevision: "  Revision: 2\n",
		},
		{
			name: "sandbox_with_PolicyVersion_7",
			cfg: &types.SandboxConfig{
				PolicySource:  types.PolicySourceSandbox,
				PolicyVersion: 7,
			},
			wantSource:   "  Policy source: sandbox\n",
			wantRevision: "  Revision: 7\n",
		},
		{
			name: "sandbox_with_PolicyVersion_0_no_revision",
			cfg: &types.SandboxConfig{
				PolicySource:  types.PolicySourceSandbox,
				PolicyVersion: 0,
			},
			wantSource:   "  Policy source: sandbox\n",
			wantRevision: "",
		},
		{
			name:         "nil_config_defaults_to_sandbox_no_revision",
			cfg:          nil,
			wantSource:   "  Policy source: sandbox\n",
			wantRevision: "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &types.Sandbox{
				ID:     "sb-1",
				Name:   "test",
				Status: types.SandboxStatus{Phase: types.SandboxReady},
			}
			var buf bytes.Buffer
			if err := RenderSandboxGetTable(&buf, s, tt.cfg); err != nil {
				t.Fatal(err)
			}
			got := buf.String()
			if !strings.Contains(got, tt.wantSource) {
				t.Errorf("expected policy source %q in:\n%s", tt.wantSource, got)
			}
			if tt.wantRevision != "" {
				if !strings.Contains(got, tt.wantRevision) {
					t.Errorf("expected revision %q in:\n%s", tt.wantRevision, got)
				}
			} else {
				if strings.Contains(got, "  Revision:") {
					t.Errorf("should not have Revision line:\n%s", got)
				}
			}
		})
	}
}

func TestRestartPolicyName(t *testing.T) {
	tests := []struct {
		policy types.SandboxRestartPolicy
		want   string
	}{
		{types.SandboxRestartNever, "never"},
		{types.SandboxRestartOnFailure, "on-failure"},
		{types.SandboxRestartAlways, "always"},
		{"", "never"},
		{"Unknown", "never"},
	}
	for _, tt := range tests {
		t.Run(string(tt.policy), func(t *testing.T) {
			if got := RestartPolicyName(tt.policy); got != tt.want {
				t.Errorf("RestartPolicyName(%q) = %q, want %q", tt.policy, got, tt.want)
			}
		})
	}
}

func TestConfigRevision(t *testing.T) {
	tests := []struct {
		name string
		cfg  *types.SandboxConfig
		want uint32
		ok   bool
	}{
		{
			name: "global_GlobalPolicyVersion_4",
			cfg:  &types.SandboxConfig{PolicySource: types.PolicySourceGlobal, GlobalPolicyVersion: 4},
			want: 4,
			ok:   true,
		},
		{
			name: "global_GlobalPolicyVersion_0_PolicyVersion_2",
			cfg:  &types.SandboxConfig{PolicySource: types.PolicySourceGlobal, PolicyVersion: 2},
			want: 2,
			ok:   true,
		},
		{
			name: "global_both_zero",
			cfg:  &types.SandboxConfig{PolicySource: types.PolicySourceGlobal},
			want: 0,
			ok:   false,
		},
		{
			name: "sandbox_PolicyVersion_7",
			cfg:  &types.SandboxConfig{PolicySource: types.PolicySourceSandbox, PolicyVersion: 7},
			want: 7,
			ok:   true,
		},
		{
			name: "sandbox_PolicyVersion_0",
			cfg:  &types.SandboxConfig{PolicySource: types.PolicySourceSandbox},
			want: 0,
			ok:   false,
		},
		{
			name: "nil_config",
			cfg:  nil,
			want: 0,
			ok:   false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := ConfigRevision(tt.cfg)
			if got != tt.want || ok != tt.ok {
				t.Errorf("ConfigRevision() = (%d, %v), want (%d, %v)", got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestShouldContinueOnConfigError(t *testing.T) {
	tests := []struct {
		name string
		sb   *types.Sandbox
		want bool
	}{
		{
			name: "no_config_admission_error",
			sb:   &types.Sandbox{},
			want: false,
		},
		{
			name: "config_admission_with_error",
			sb: &types.Sandbox{
				Status: types.SandboxStatus{
					ConfigurationAdmission: &types.SandboxConfigurationAdmission{
						Error: "policy rejected",
					},
				},
			},
			want: true,
		},
		{
			name: "config_admission_empty_error",
			sb: &types.Sandbox{
				Status: types.SandboxStatus{
					ConfigurationAdmission: &types.SandboxConfigurationAdmission{
						Error: "",
					},
				},
			},
			want: false,
		},
		{
			name: "nil_config_admission",
			sb: &types.Sandbox{
				Status: types.SandboxStatus{
					ConfigurationAdmission: nil,
				},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ShouldContinueOnConfigError(tt.sb); got != tt.want {
				t.Errorf("ShouldContinueOnConfigError() = %v, want %v", got, tt.want)
			}
		})
	}
}
