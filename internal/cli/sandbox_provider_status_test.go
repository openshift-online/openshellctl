package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestSandboxProviderStatus_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "provider", "status"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	for _, flag := range []string{"receipt", "wait", "timeout", "output"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("sandbox provider status missing --%s flag", flag)
		}
	}
	if f := cmd.Flags().Lookup("timeout"); f != nil && f.DefValue != "30" {
		t.Errorf("--timeout default = %q, want 30", f.DefValue)
	}
}

func TestSandboxProviderStatus_RequiresExactArgs(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "provider", "status"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"sb1"}); err == nil {
		t.Error("sandbox provider status should reject one arg (needs two)")
	}
	if err := cmd.ValidateArgs([]string{"sb1", "prov1"}); err != nil {
		t.Errorf("sandbox provider status should accept two args: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"sb1", "prov1", "extra"}); err == nil {
		t.Error("sandbox provider status should reject three args")
	}
}
