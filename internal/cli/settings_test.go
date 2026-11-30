package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestSettings_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name string
		args []string
	}{
		{"get", []string{"settings", "get"}},
		{"get-with-name", []string{"settings", "get", "mykey"}},
		{"set", []string{"settings", "set"}},
		{"delete", []string{"settings", "delete"}},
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

func TestSettingsSet_HasFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"settings", "set"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"key", "value", "global", "yes"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}
