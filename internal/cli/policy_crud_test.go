package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestPolicyCRUD_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name string
		args []string
	}{
		{"get", []string{"policy", "get"}},
		{"get-with-name", []string{"policy", "get", "mypol"}},
		{"list", []string{"policy", "list"}},
		{"set", []string{"policy", "set"}},
		{"delete", []string{"policy", "delete"}},
		{"update", []string{"policy", "update"}},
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

func TestPolicySet_HasFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"policy", "set"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"policy", "global", "yes", "wait", "timeout"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}

func TestPolicyUpdate_HasFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"policy", "update"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"add-endpoint", "remove-endpoint", "add-allow", "add-deny", "remove-rule", "binary", "rule-name", "any-binary", "endpoint-path", "dry-run", "wait", "timeout"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}
