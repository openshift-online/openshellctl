package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"sync"
	"testing"
)

// runCmdWithGateway is runCmd (sandbox_cmd_test.go), but injects deps into
// the root command's context before executing, so commands that call
// withGatewayTarget/withGateway (or the resolveAuth/dialOrInjected wrappers
// in authwiring.go) use the injected gateway/target/token source instead of
// dialing for real. This is the seam this story adds.
func runCmdWithGateway(t *testing.T, deps cliDeps, args ...string) (string, error) {
	t.Helper()
	return runCmdCtx(t, withDeps(context.Background(), deps), args...)
}

// runCmdSplit is like runCmdWithGateway but captures stdout and stderr in
// separate buffers. It does NOT call SetOut/SetErr on the root command, so
// cobra's cmd.Print (which uses OutOrStderr → getOut(os.Stderr)) falls
// through to real os.Stderr, while cmd.OutOrStdout() falls through to real
// os.Stdout. Both file descriptors are temporarily replaced with os.Pipe so
// the two streams can be read independently.
func runCmdSplit(t *testing.T, deps cliDeps, args ...string) (stdout, stderr string, err error) {
	t.Helper()
	root := prepareCmd(t, withDeps(context.Background(), deps), args...)

	origOut, origErr := os.Stdout, os.Stderr
	rOut, wOut, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("stdout pipe: %v", pipeErr)
	}
	rErr, wErr, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("stderr pipe: %v", pipeErr)
	}
	os.Stdout, os.Stderr = wOut, wErr

	var outBuf, errBuf bytes.Buffer
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&outBuf, rOut)
	}()
	go func() {
		defer wg.Done()
		_, _ = io.Copy(&errBuf, rErr)
	}()

	execErr := root.Execute()

	os.Stdout, os.Stderr = origOut, origErr
	_ = wOut.Close()
	_ = wErr.Close()
	wg.Wait()
	_ = rOut.Close()
	_ = rErr.Close()

	return outBuf.String(), errBuf.String(), execErr
}
