package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestSecret_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name string
		args []string
	}{
		{"create", []string{"secret", "create", "mysecret"}},
		{"update", []string{"secret", "update", "mysecret"}},
		{"get", []string{"secret", "get", "mysecret"}},
		{"list", []string{"secret", "list"}},
		{"delete", []string{"secret", "delete", "mysecret"}},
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

func TestSecret_CreateRequiresArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "secret", "create")
	if err == nil {
		t.Fatal("expected error for missing arg")
	}
}

func TestSecretCreate_HasFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"secret", "create"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"value-env", "value-file", "allowed-endpoint", "description", "label", "output"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}
