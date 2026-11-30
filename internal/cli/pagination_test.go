package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestSandboxList_PaginationFlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "list"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	for _, flag := range []string{"page-size", "page-token", "all-pages", "limit"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("sandbox list missing --%s flag", flag)
		}
	}
}

func TestSandboxProviderList_PaginationFlagsRegistered(t *testing.T) {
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
