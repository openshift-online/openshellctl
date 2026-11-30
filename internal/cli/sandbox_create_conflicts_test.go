package cli

import (
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestSandboxCreate_OutputDefaultIsTable(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	root := NewRootCommand()
	cmd, _, err := root.Find([]string{"sandbox", "create"})
	if err != nil {
		t.Fatal(err)
	}
	f := cmd.Flags().Lookup("output")
	if f == nil {
		t.Fatal("--output flag not found on sandbox create")
	}
	if f.DefValue != "table" {
		t.Errorf("-o default = %q, want %q", f.DefValue, "table")
	}
}

func TestSandboxCreate_Conflict_NoGitIgnoreRequiresUpload(t *testing.T) {
	_, err := runCmd(t, "sandbox", "create", "--name", "test", "--from", "ubuntu",
		"--no-git-ignore", "--detach")
	if err == nil {
		t.Fatal("expected error when --no-git-ignore is used without --upload")
	}
	if !strings.Contains(err.Error(), "--no-git-ignore requires --upload") {
		t.Errorf("error = %v, want '--no-git-ignore requires --upload'", err)
	}
	if exitCodeFor(err) != ExitUsage {
		t.Errorf("exit = %d, want ExitUsage (2)", exitCodeFor(err))
	}
}

func TestSandboxCreate_Conflict_NoKeepAndForward(t *testing.T) {
	_, err := runCmd(t, "sandbox", "create", "--name", "test", "--from", "ubuntu",
		"--no-keep", "--forward", "8080", "--detach")
	if err == nil {
		t.Fatal("expected error when --no-keep and --forward are both set")
	}
	if !strings.Contains(err.Error(), "mutually exclusive") {
		t.Errorf("error = %v, want 'mutually exclusive'", err)
	}
}

func TestSandboxCreate_Conflict_OutputAndNoKeep(t *testing.T) {
	_, err := runCmd(t, "sandbox", "create", "--name", "test", "--from", "ubuntu",
		"-o", "json", "--no-keep", "--detach")
	if err == nil {
		t.Fatal("expected error when -o and --no-keep are both set")
	}
	if !strings.Contains(err.Error(), "mutually exclusive") {
		t.Errorf("error = %v, want 'mutually exclusive'", err)
	}
}
