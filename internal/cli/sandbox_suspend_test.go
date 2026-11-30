package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestSandboxSuspend_FlagRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "suspend"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if cmd.Flags().Lookup("file") == nil {
		t.Error("sandbox suspend missing -f/--file flag")
	}
}

func TestSandboxResume_FlagRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "resume"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if cmd.Flags().Lookup("file") == nil {
		t.Error("sandbox resume missing -f/--file flag")
	}
}

func TestSandboxSuspend_AcceptsPositionalName(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "suspend"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"mysb"}); err != nil {
		t.Errorf("sandbox suspend should accept one arg: %v", err)
	}
	if err := cmd.ValidateArgs(nil); err != nil {
		t.Errorf("sandbox suspend should accept zero args: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"a", "b"}); err == nil {
		t.Error("sandbox suspend should reject two args")
	}
}

func TestSandboxResume_AcceptsPositionalName(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "resume"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"mysb"}); err != nil {
		t.Errorf("sandbox resume should accept one arg: %v", err)
	}
	if err := cmd.ValidateArgs(nil); err != nil {
		t.Errorf("sandbox resume should accept zero args: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"a", "b"}); err == nil {
		t.Error("sandbox resume should reject two args")
	}
}
