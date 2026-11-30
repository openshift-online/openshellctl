package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestRule_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name string
		args []string
	}{
		{"get", []string{"rule", "get"}},
		{"approve", []string{"rule", "approve"}},
		{"reject", []string{"rule", "reject"}},
		{"approve-all", []string{"rule", "approve-all"}},
		{"clear", []string{"rule", "clear"}},
		{"history", []string{"rule", "history"}},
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

func TestRuleApprove_HasChunkIDFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"rule", "approve"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Flags().Lookup("chunk-id") == nil {
		t.Error("missing flag --chunk-id")
	}
}

func TestRuleReject_HasReasonFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"rule", "reject"})
	if err != nil {
		t.Fatal(err)
	}
	for _, flag := range []string{"chunk-id", "reason"} {
		if cmd.Flags().Lookup(flag) == nil {
			t.Errorf("missing flag --%s", flag)
		}
	}
}

func TestRuleApproveAll_HasSecurityFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"rule", "approve-all"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Flags().Lookup("include-security-flagged") == nil {
		t.Error("missing flag --include-security-flagged")
	}
}
