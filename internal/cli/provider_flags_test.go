package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestProviderFlags_CreateHasLabel(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"provider", "create"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"label", "from-oidc-token"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("provider create missing --%s flag", flag)
		}
	}
}

func TestProviderFlags_UpdateHasWaitAndTimeout(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"provider", "update"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"from-oidc-token", "wait", "timeout"} {
		f := cmd.Flags().Lookup(flag)
		if f == nil {
			t.Errorf("provider update missing --%s flag", flag)
			continue
		}
		if flag == "timeout" && f.DefValue != "30" {
			t.Errorf("provider update --timeout default = %q, want 30", f.DefValue)
		}
	}
}

func TestProviderFlags_ListHasPagination(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"provider", "list"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"page-size", "page-token", "label-selector"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("provider list missing --%s flag", flag)
		}
	}
}

func TestProviderFlags_CreateLabelIsStringArray(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"provider", "create"})
	if err != nil {
		t.Fatal(err)
	}
	f := cmd.Flags().Lookup("label")
	if f == nil {
		t.Fatal("provider create missing --label")
	}
	// StringArray: Set("a,b") produces `["a,b"]`; StringSlice would produce `[a,b]`
	if err := f.Value.Set("key=a,b"); err != nil {
		t.Fatalf("set: %v", err)
	}
	got := f.Value.String()
	if got != `["key=a,b"]` {
		t.Errorf("--label = %s, want [\"key=a,b\"] (must be StringArray, not StringSlice)", got)
	}
}
