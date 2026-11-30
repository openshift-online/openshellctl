package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestPolicyAlias_PolWorks(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	root.SetArgs([]string{"pol", "lint"})
	// pol is an alias for policy — finding the command means it's registered
	cmd, _, err := root.Find([]string{"pol", "lint"})
	if err != nil {
		t.Fatalf("pol lint not found: %v", err)
	}
	if cmd.Name() != "lint" {
		t.Errorf("resolved command = %q, want 'lint'", cmd.Name())
	}
}

func TestGlobalVersion_FlagRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	f := root.PersistentFlags().Lookup("version")
	if f == nil {
		t.Fatal("--version flag not registered on root")
	}
	if f.Shorthand != "V" {
		t.Errorf("--version shorthand = %q, want 'V'", f.Shorthand)
	}
}

func TestGlobalColor_FlagRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	f := root.PersistentFlags().Lookup("color")
	if f == nil {
		t.Fatal("--color flag not registered on root")
	}
	if f.DefValue != "auto" {
		t.Errorf("--color default = %q, want 'auto'", f.DefValue)
	}
}

func TestGlobalColor_ValidValues(t *testing.T) {
	for _, val := range []string{"auto", "always", "never"} {
		viper.Reset()
		root := NewRootCommand()
		f := root.PersistentFlags().Lookup("color")
		if err := f.Value.Set(val); err != nil {
			t.Errorf("--color %q rejected: %v", val, err)
		}
	}
	viper.Reset()
}
