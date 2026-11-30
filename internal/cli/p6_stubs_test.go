package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestGatewayInfo_ReturnsNotImplemented(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "gateway", "info")
	var nie *NotImplementedError
	if !errors.As(err, &nie) {
		t.Fatalf("expected NotImplementedError, got %v", err)
	}
}

func TestStatus_ReturnsNotImplemented(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "status")
	var nie *NotImplementedError
	if !errors.As(err, &nie) {
		t.Fatalf("expected NotImplementedError, got %v", err)
	}
}

func TestDoctorCheck_ReturnsNotImplemented(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "doctor", "check")
	var nie *NotImplementedError
	if !errors.As(err, &nie) {
		t.Fatalf("expected NotImplementedError, got %v", err)
	}
}

func TestCompletions_ReturnsNotImplemented(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "completions")
	var nie *NotImplementedError
	if !errors.As(err, &nie) {
		t.Fatalf("expected NotImplementedError, got %v", err)
	}
}

func TestCompletions_HasShellFlag(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"completions"})
	if err != nil {
		t.Fatal(err)
	}
	if cmd.Flags().Lookup("shell") == nil {
		t.Error("missing flag --shell")
	}
}
