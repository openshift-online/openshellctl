package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestSandboxCreate_TemplateFlagRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "create"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	f := cmd.Flags().Lookup("template")
	if f == nil {
		t.Fatal("sandbox create missing --template flag")
	}
	if f.DefValue != "" {
		t.Errorf("--template default = %q, want empty", f.DefValue)
	}
}

func TestSandboxCreate_AnnotationFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "create"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	f := cmd.Flags().Lookup("annotation")
	if f == nil {
		t.Fatal("sandbox create missing --annotation flag")
	}
	if f.Value.Type() != "stringArray" {
		t.Errorf("--annotation type = %q, want stringArray (not stringSlice) per D7", f.Value.Type())
	}
}

func TestSandboxCreate_EnvFromFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "create"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	f := cmd.Flags().Lookup("env-from")
	if f == nil {
		t.Fatal("sandbox create missing --env-from flag")
	}
	if f.Value.Type() != "stringArray" {
		t.Errorf("--env-from type = %q, want stringArray (not stringSlice) per D7", f.Value.Type())
	}
}

func TestSandboxCreate_TimeoutFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "create"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	f := cmd.Flags().Lookup("timeout")
	if f == nil {
		t.Fatal("sandbox create missing --timeout flag")
	}
	if f.DefValue != "0" {
		t.Errorf("--timeout default = %q, want 0", f.DefValue)
	}
}

func TestSandboxCreate_ApprovalModeDefault(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "create"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	f := cmd.Flags().Lookup("approval-mode")
	if f == nil {
		t.Fatal("sandbox create missing --approval-mode flag")
	}
	if f.DefValue != "manual" {
		t.Errorf("--approval-mode default = %q, want manual", f.DefValue)
	}
}

func TestSandboxCreate_AutoProviderFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "create"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	for _, flag := range []string{"auto-providers", "no-auto-providers"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("sandbox create missing --%s flag", flag)
		}
	}
}

func TestSandboxCreate_RestartPolicyFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "create"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if cmd.Flags().Lookup("restart-policy") == nil {
		t.Fatal("sandbox create missing --restart-policy flag")
	}
}
