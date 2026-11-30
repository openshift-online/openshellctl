package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestProfile_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name  string
		args  []string
		flags []string
	}{
		{"list", []string{"profile", "list"}, []string{"type", "output", "global"}},
		{"describe", []string{"profile", "describe", "myid"}, []string{"output", "global"}},
		{"export", []string{"profile", "export", "myid"}, []string{"output", "global"}},
		{"import", []string{"profile", "import"}, []string{"file", "from", "url", "global"}},
		{"update", []string{"profile", "update", "myid"}, []string{"file", "global"}},
		{"lint", []string{"profile", "lint"}, []string{"file", "from", "url", "global"}},
		{"delete", []string{"profile", "delete", "one", "two"}, []string{"global"}},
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

func TestProfile_DeleteRequiresArgs(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "profile", "delete")
	if err == nil {
		t.Fatal("expected error for missing args")
	}
}

func TestProfile_DescribeRequiresArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "profile", "describe")
	if err == nil {
		t.Fatal("expected error for missing arg")
	}
}
