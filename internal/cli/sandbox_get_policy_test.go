package cli

import (
	"strings"
	"testing"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	"github.com/spf13/viper"
	"go.uber.org/mock/gomock"

	"github.com/openshift-online/openshellctl/pkg/gateway/mock"
)

func TestSandboxGetPolicyOnly_FlagRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "get"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	f := cmd.Flags().Lookup("policy-only")
	if f == nil {
		t.Fatal("--policy-only flag not registered on sandbox get")
	}
}

func TestSandboxGetPolicyOnly_MutuallyExclusiveWithOutput(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	ctrl := gomock.NewController(t)
	gw := mock.NewMockGateway(ctrl)

	_, err := runCmdWithGateway(t, cliDeps{Gateway: gw},
		"sandbox", "get", "test-sb", "--policy-only", "-o", "json")
	if err == nil {
		t.Fatal("expected error when both --policy-only and -o are given")
	}
	if !strings.Contains(err.Error(), "mutually exclusive") {
		t.Errorf("error = %v, want 'mutually exclusive'", err)
	}
}

func TestSandboxGetPolicyOnly_NilPolicy(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	ctrl := gomock.NewController(t)
	gw := mock.NewMockGateway(ctrl)
	gw.EXPECT().GetSandbox(gomock.Any(), "default", "test-sb").Return(&types.Sandbox{
		Name: "test-sb",
		Spec: types.SandboxSpec{},
	}, nil)

	out, err := runCmdWithGateway(t, cliDeps{Gateway: gw},
		"sandbox", "get", "test-sb", "--policy-only")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "(no policy)") {
		t.Errorf("output = %q, want '(no policy)'", out)
	}
}

func TestSandboxGetPolicyOnly_WithPolicy(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	ctrl := gomock.NewController(t)
	gw := mock.NewMockGateway(ctrl)
	gw.EXPECT().GetSandbox(gomock.Any(), "default", "test-sb").Return(&types.Sandbox{
		Name: "test-sb",
		Spec: types.SandboxSpec{
			Policy: &types.SandboxPolicy{
				Version: 1,
			},
		},
	}, nil)

	out, err := runCmdWithGateway(t, cliDeps{Gateway: gw},
		"sandbox", "get", "test-sb", "--policy-only")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(out, "version:") {
		t.Errorf("output = %q, expected YAML with 'version:'", out)
	}
}
