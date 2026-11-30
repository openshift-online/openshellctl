package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestForward_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name string
		args []string
	}{
		{"service", []string{"forward", "service"}},
		{"start", []string{"forward", "start", "8080"}},
		{"list", []string{"forward", "list"}},
		{"stop", []string{"forward", "stop", "8080"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := runCmd(t, tc.args...)
			var nie *NotImplementedError
			if !errors.As(err, &nie) {
				t.Fatalf("expected NotImplementedError, got %v", err)
			}
		})
	}
}

func TestForward_StartRequiresArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "forward", "start")
	if err == nil {
		t.Fatal("expected error for missing port arg")
	}
}

func TestForwardService_HasFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"forward", "service"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"target-port", "target-host", "local"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}

func TestForwardStart_HasBackgroundFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"forward", "start"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Flags().Lookup("background") == nil {
		t.Error("missing flag --background")
	}
}
