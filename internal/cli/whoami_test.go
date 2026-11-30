package cli

import (
	"encoding/json"
	"strings"
	"testing"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	"go.uber.org/mock/gomock"

	"github.com/openshift-online/openshellctl/pkg/gateway/mock"
)

func setupWhoamiMock(t *testing.T) *mock.MockGateway {
	t.Helper()
	ctrl := gomock.NewController(t)
	gw := mock.NewMockGateway(ctrl)
	gw.EXPECT().CurrentUser(gomock.Any()).Return(&types.CurrentUser{
		Subject:          "user@example.com",
		DisplayName:      "Test User",
		IdentityProvider: "test-idp",
		Roles:            []string{"admin", "user"},
		Scopes:           []string{"read", "write"},
	}, nil)
	return gw
}

func TestWhoami_Table(t *testing.T) {
	gw := setupWhoamiMock(t)
	out, err := runCmdWithGateway(t, cliDeps{Gateway: gw}, "whoami")
	if err != nil {
		t.Fatalf("whoami: %v", err)
	}
	for _, want := range []string{"Subject: user@example.com", "Name: Test User", "Provider: test-idp", "Roles: admin, user", "Scopes: read, write"} {
		if !strings.Contains(out, want) {
			t.Errorf("output missing %q:\n%s", want, out)
		}
	}
}

func TestWhoami_JSON(t *testing.T) {
	gw := setupWhoamiMock(t)
	out, err := runCmdWithGateway(t, cliDeps{Gateway: gw}, "whoami", "-o", "json")
	if err != nil {
		t.Fatalf("whoami -o json: %v", err)
	}
	var v whoamiView
	if err := json.Unmarshal([]byte(out), &v); err != nil {
		t.Fatalf("invalid JSON: %v\noutput:\n%s", err, out)
	}
	if v.Subject != "user@example.com" {
		t.Errorf("subject = %q, want %q", v.Subject, "user@example.com")
	}
	if v.Provider != "test-idp" {
		t.Errorf("provider = %q, want %q", v.Provider, "test-idp")
	}
}

func TestWhoami_YAML(t *testing.T) {
	gw := setupWhoamiMock(t)
	out, err := runCmdWithGateway(t, cliDeps{Gateway: gw}, "whoami", "-o", "yaml")
	if err != nil {
		t.Fatalf("whoami -o yaml: %v", err)
	}
	for _, want := range []string{"subject: user@example.com", "provider: test-idp"} {
		if !strings.Contains(out, want) {
			t.Errorf("YAML output missing %q:\n%s", want, out)
		}
	}
}
