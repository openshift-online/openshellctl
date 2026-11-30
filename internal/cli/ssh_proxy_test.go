package cli

import (
	"strings"
	"testing"

	"github.com/openshift-online/openshellctl/pkg/gatewayconfig"
	"github.com/spf13/viper"
)

func TestSSHProxy_IsHidden(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"ssh-proxy"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if !cmd.Hidden {
		t.Error("ssh-proxy should be hidden")
	}
}

func TestSSHProxy_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"ssh-proxy"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	for _, flag := range []string{"server", "handoff", "gateway-name", "name", "known-hosts"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("ssh-proxy missing --%s flag", flag)
		}
	}
}

func TestSSHConfigBlock_ControlMasterDirectives(t *testing.T) {
	target := &gatewayconfig.Target{
		Name:     "mygw",
		Resolved: &gatewayconfig.Resolved{Name: "mygw"},
	}
	block := SSHConfigBlock("mysb", "default", target)

	for _, want := range []string{
		"ControlMaster no",
		"ControlPath none",
		"ControlPersist no",
	} {
		if !strings.Contains(block, want) {
			t.Errorf("SSHConfigBlock missing %q in:\n%s", want, block)
		}
	}
}
