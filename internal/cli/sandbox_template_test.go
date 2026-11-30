package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestSandboxTemplateCreate_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "template", "create"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	for _, flag := range []string{
		"image", "cpu", "memory", "gpu", "driver-config-json",
		"ready-within", "max-burst", "label", "annotation", "env",
		"no-credential-warnings", "output",
	} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("sandbox template create missing --%s flag", flag)
		}
	}
	if err := cmd.ValidateArgs([]string{"mytemplate"}); err != nil {
		t.Errorf("should accept one arg: %v", err)
	}
}

func TestSandboxTemplateGet_OutputFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "template", "get"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if cmd.Flags().Lookup("output") == nil {
		t.Error("sandbox template get missing --output flag")
	}
	if err := cmd.ValidateArgs([]string{"mytemplate"}); err != nil {
		t.Errorf("should accept one arg: %v", err)
	}
}

func TestSandboxTemplateList_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "template", "list"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	for _, flag := range []string{
		"page-size", "page-token", "label-selector", "names", "output", "all-workspaces",
	} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("sandbox template list missing --%s flag", flag)
		}
	}
	if f := cmd.Flags().Lookup("page-size"); f != nil && f.DefValue != "100" {
		t.Errorf("--page-size default = %q, want 100", f.DefValue)
	}
}

func TestSandboxTemplateDelete_RequiresArgs(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "template", "delete"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs(nil); err == nil {
		t.Error("sandbox template delete should require at least one arg")
	}
	if err := cmd.ValidateArgs([]string{"t1", "t2"}); err != nil {
		t.Errorf("should accept multiple args: %v", err)
	}
}
