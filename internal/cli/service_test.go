package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestService_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name string
		args []string
	}{
		{"expose", []string{"service", "expose", "mysandbox", "8080"}},
		{"list", []string{"service", "list"}},
		{"get", []string{"service", "get", "mysandbox"}},
		{"delete", []string{"service", "delete", "mysandbox"}},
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

func TestService_ExposeRequiresMinArgs(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "service", "expose", "mysandbox")
	if err == nil {
		t.Fatal("expected error for missing target-port arg")
	}
}

func TestServiceExpose_HasAuthorizationModeFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"service", "expose"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Flags().Lookup("authorization-mode") == nil {
		t.Error("missing flag --authorization-mode")
	}
}

func TestServiceList_HasFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"service", "list"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"page-size", "page-token", "all-workspaces", "output"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}
