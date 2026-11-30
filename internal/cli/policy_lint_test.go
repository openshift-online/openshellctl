package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestPolicyLint_ValidPolicy(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	policyFile := filepath.Join(dir, "valid.yaml")
	if err := os.WriteFile(policyFile, []byte("version: 1\nprocess:\n  run_as_user: \"1000\"\n  run_as_group: \"1000\"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	root := NewRootCommand()
	var stdout bytes.Buffer
	root.SetOut(&stdout)
	root.SetArgs([]string{"policy", "lint", policyFile})
	if err := root.Execute(); err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	want := policyFile + ": policy is valid\n"
	if got := stdout.String(); got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
}

func TestPolicyLint_InvalidPolicy(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	policyFile := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(policyFile, []byte("version: 1\nprocess:\n  run_as_user: \"0\"\n"), 0644); err != nil {
		t.Fatal(err)
	}

	root := NewRootCommand()
	var stdout, stderr bytes.Buffer
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	root.SetArgs([]string{"policy", "lint", policyFile})
	err := root.Execute()
	if err == nil {
		t.Fatal("expected error for invalid policy")
	}

	stderrStr := stderr.String()
	if !strings.Contains(stderrStr, "error: ") {
		t.Errorf("stderr findings should use 'error:' prefix, got: %q", stderrStr)
	}
	if strings.Contains(stderrStr, "✗") || strings.Contains(stderrStr, "✓") {
		t.Error("output should not contain emoji markers")
	}
	if !strings.Contains(stderrStr, "run_as_user") {
		t.Errorf("stderr should contain uid finding, got: %q", stderrStr)
	}
}

func TestPolicyLint_ExitCodeAlignment(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	dir := t.TempDir()
	validFile := filepath.Join(dir, "ok.yaml")
	if err := os.WriteFile(validFile, []byte(`
process:
  run_as_user: sandbox
`), 0644); err != nil {
		t.Fatal(err)
	}

	root := NewRootCommand()
	root.SetOut(&bytes.Buffer{})
	root.SetArgs([]string{"policy", "lint", validFile})
	if err := root.Execute(); err != nil {
		t.Errorf("valid policy should exit 0, got error: %v", err)
	}

	invalidFile := filepath.Join(dir, "bad.yaml")
	if err := os.WriteFile(invalidFile, []byte(`
process:
  run_as_user: "0"
`), 0644); err != nil {
		t.Fatal(err)
	}

	viper.Reset()
	root2 := NewRootCommand()
	root2.SetOut(&bytes.Buffer{})
	root2.SetErr(&bytes.Buffer{})
	root2.SetArgs([]string{"policy", "lint", invalidFile})
	if err := root2.Execute(); err == nil {
		t.Error("invalid policy should exit non-zero (return error)")
	}
}

func TestPolicyLint_UsageShowsPOLICY(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"policy", "lint"})
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if !strings.Contains(cmd.Use, "POLICY") {
		t.Errorf("Use = %q, want to contain POLICY (upstream positional name)", cmd.Use)
	}
}
