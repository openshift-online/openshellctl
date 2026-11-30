package cli

import (
	"testing"

	"github.com/spf13/viper"
)

func TestGatewaySelect_AcceptsZeroArgs(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"gateway", "select"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs(nil); err != nil {
		t.Errorf("gateway select should accept zero args: %v", err)
	}
}

func TestGatewaySelect_AcceptsOneArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"gateway", "select"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"mygw"}); err != nil {
		t.Errorf("gateway select should accept one arg: %v", err)
	}
}

func TestGatewayRemove_AcceptsZeroArgs(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"gateway", "remove"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs(nil); err != nil {
		t.Errorf("gateway remove should accept zero args: %v", err)
	}
}

func TestGatewayLogin_AcceptsOneArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"gateway", "login"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"mygw"}); err != nil {
		t.Errorf("gateway login should accept one arg: %v", err)
	}
}

func TestGatewayLogout_AcceptsOneArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"gateway", "logout"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"mygw"}); err != nil {
		t.Errorf("gateway logout should accept one arg: %v", err)
	}
}

func TestGatewayRemove_RejectsTwoArgs(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"gateway", "remove"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if err := cmd.ValidateArgs([]string{"a", "b"}); err == nil {
		t.Error("gateway remove should reject two args")
	}
}
