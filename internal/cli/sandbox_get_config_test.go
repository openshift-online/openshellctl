package cli

import (
	"errors"
	"strings"
	"testing"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	"go.uber.org/mock/gomock"

	"github.com/openshift-online/openshellctl/pkg/gateway/mock"
)

func TestSandboxGet_ConfigErrorReturnsError(t *testing.T) {
	ctrl := gomock.NewController(t)
	gw := mock.NewMockGateway(ctrl)
	sb := &types.Sandbox{ID: "sb-1", Name: "my-sb", Status: types.SandboxStatus{Phase: types.SandboxReady}}
	gw.EXPECT().GetSandbox(gomock.Any(), "default", "my-sb").Return(sb, nil)
	gw.EXPECT().GetSandboxConfig(gomock.Any(), "default", "my-sb").Return(nil, errors.New("config fetch failed"))

	_, err := runCmdWithGateway(t, cliDeps{Gateway: gw}, "sandbox", "get", "my-sb")
	if err == nil {
		t.Fatal("expected error from GetSandboxConfig failure")
	}
	if !strings.Contains(err.Error(), "config fetch failed") {
		t.Errorf("expected config error in message, got: %v", err)
	}
}

func TestSandboxGet_ConfigErrorWithAdmissionErrorPrintsTable(t *testing.T) {
	ctrl := gomock.NewController(t)
	gw := mock.NewMockGateway(ctrl)
	sb := &types.Sandbox{
		ID:   "sb-1",
		Name: "my-sb",
		Status: types.SandboxStatus{
			Phase: types.SandboxReady,
			ConfigurationAdmission: &types.SandboxConfigurationAdmission{
				Error: "policy rejected",
			},
		},
	}
	gw.EXPECT().GetSandbox(gomock.Any(), "default", "my-sb").Return(sb, nil)
	gw.EXPECT().GetSandboxConfig(gomock.Any(), "default", "my-sb").Return(nil, errors.New("config fetch failed"))

	out, err := runCmdWithGateway(t, cliDeps{Gateway: gw}, "sandbox", "get", "my-sb")
	if err != nil {
		t.Fatalf("expected success when ConfigurationAdmission.Error is set, got: %v", err)
	}
	if !strings.Contains(out, "Sandbox:") {
		t.Errorf("expected table output, got:\n%s", out)
	}
	if !strings.Contains(out, "Policy source: sandbox") {
		t.Errorf("expected default policy source, got:\n%s", out)
	}
}
