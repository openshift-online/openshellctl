package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestWorkspace_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name string
		args []string
	}{
		{"create", []string{"workspace", "create"}},
		{"get", []string{"workspace", "get", "myws"}},
		{"list", []string{"workspace", "list"}},
		{"delete", []string{"workspace", "delete", "myws"}},
		{"member-add", []string{"workspace", "member", "add"}},
		{"member-remove", []string{"workspace", "member", "remove"}},
		{"member-list", []string{"workspace", "member", "list"}},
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

func TestWorkspace_GetRequiresArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "workspace", "get")
	if err == nil {
		t.Fatal("expected error for missing arg")
	}
}

func TestWorkspace_DeleteRequiresArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "workspace", "delete")
	if err == nil {
		t.Fatal("expected error for missing arg")
	}
}

func TestWorkspaceCreate_HasFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"workspace", "create"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"name", "label", "output"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}

func TestWorkspaceMemberAdd_HasFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"workspace", "member", "add"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"workspace", "subject", "role"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}
