package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/openshift-online/openshellctl/pkg/gatewayconfig"
	"github.com/openshift-online/openshellctl/pkg/transfer"
)

func newSandboxSSHConfigCommand() *cobra.Command {
	var file string
	c := &cobra.Command{
		Use:   "ssh-config [NAME]",
		Short: "Print an ssh config block for a sandbox",
		Long:  "Print an SSH configuration block for use with the upstream openshell binary.\nThis is informational only — it requires the upstream `openshell` binary to use.",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkFileArgConflict(file, args); err != nil {
				return err
			}
			if err := applyVaultAuthSource(cmd.Context()); err != nil {
				return err
			}

			env, err := gatewayconfig.NewOSEnv()
			if err != nil {
				return err
			}
			gwName := viper.GetString("gateway")
			endpoint := viper.GetString("gateway-endpoint")
			target, resolveErr := gatewayconfig.Resolve(env, gatewayconfig.ResolveInput{Endpoint: endpoint, Name: gwName})
			if resolveErr != nil && !errors.Is(resolveErr, gatewayconfig.ErrNoActiveGateway) && !errors.Is(resolveErr, gatewayconfig.ErrUnknownGateway) {
				return resolveErr
			}

			ws := workspace()
			sbName, err := resolveNameFromFileOrArgs(cmd, file, args, target, ws)
			if err != nil {
				return err
			}

			block := SSHConfigBlock(sbName, ws, target)
			_, err = fmt.Fprint(cmd.OutOrStdout(), block)
			return err
		},
	}
	c.Flags().StringVarP(&file, "file", "f", "", "manifest file to read sandbox name from (- for stdin)")
	return c
}

// SSHConfigBlock builds the ssh_config(5) block matching upstream v0.1.10
// (ssh.rs render_ssh_config). shellEscape is applied to ProxyCommand arguments.
// The gateway name comes from the resolved target's directory slug; if
// unavailable, falls back to "default". Pure.
func SSHConfigBlock(name, workspace string, target *gatewayconfig.Target) string {
	gwName := "default"
	if slug, ok := target.DirName(); ok {
		gwName = slug
	}

	exe, err := os.Executable()
	if err != nil {
		exe = "openshell"
	}

	return fmt.Sprintf(`Host openshell-%s.%s
  User sandbox
  StrictHostKeyChecking no
  UserKnownHostsFile /dev/null
  GlobalKnownHostsFile /dev/null
  LogLevel ERROR
  ServerAliveInterval 15
  ServerAliveCountMax 3
  ControlMaster no
  ControlPath none
  ControlPersist no
  ProxyCommand %s ssh-proxy --gateway-name %s --name %s
`,
		name, workspace,
		transfer.ShellEscape(exe),
		transfer.ShellEscape(gwName),
		transfer.ShellEscape(name),
	)
}
