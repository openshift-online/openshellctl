package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestSandboxProviderAttach_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "provider", "attach"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	for _, flag := range []string{"wait", "timeout", "output"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("sandbox provider attach missing --%s flag", flag)
		}
	}
	if f := cmd.Flags().Lookup("timeout"); f != nil && f.DefValue != "30" {
		t.Errorf("--timeout default = %q, want 30", f.DefValue)
	}
}

func TestSandboxProviderDetach_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "provider", "detach"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	for _, flag := range []string{"wait", "timeout", "output"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("sandbox provider detach missing --%s flag", flag)
		}
	}
}

func TestSandboxProviderList_OutputFlagRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "provider", "list"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if cmd.Flags().Lookup("output") == nil {
		t.Error("sandbox provider list missing -o/--output flag")
	}
}
