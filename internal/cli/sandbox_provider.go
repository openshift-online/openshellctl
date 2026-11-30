package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/openshift-online/openshellctl/pkg/gateway"
	"github.com/openshift-online/openshellctl/pkg/gatewayconfig"
	"github.com/openshift-online/openshellctl/pkg/output"
)

func newSandboxProviderListCommand() *cobra.Command {
	var (
		file   string
		format string
	)
	c := &cobra.Command{
		Use:   "list [NAME]",
		Short: "List providers attached to a sandbox",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return withGatewayTarget(cmd, func(gw gateway.Gateway, target *gatewayconfig.Target) error {
				ws := workspace()
				sbName, err := resolveNameFromFileOrArgs(cmd, file, args, target, ws)
				if err != nil {
					return err
				}
				providers, err := gw.ListSandboxProviders(cmd.Context(), ws, sbName)
				if err != nil {
					return err
				}
				_ = format // TODO: implement json/yaml rendering for sandbox provider list
				return output.RenderProviderList(cmd.OutOrStdout(), sbName, providers)
			})
		},
	}
	f := c.Flags()
	f.StringVarP(&file, "file", "f", "", "manifest file to read sandbox name from (- for stdin)")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSandboxProviderAttachCommand() *cobra.Command {
	var (
		wait    bool
		timeout uint32
		format  string
	)
	c := &cobra.Command{
		Use:   "attach NAME PROVIDER",
		Short: "Attach a provider to a sandbox",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			sbName := args[0]
			provider := args[1]
			return withGatewayTarget(cmd, func(gw gateway.Gateway, target *gatewayconfig.Target) error {
				ws := workspace()
				sb, err := gw.GetSandbox(cmd.Context(), ws, sbName)
				if err != nil {
					return err
				}
				_, noop, err := gw.AttachProvider(cmd.Context(), ws, sbName, provider, sb.ResourceVersion)
				if err != nil {
					var conflict *gateway.ConflictError
					if errors.As(err, &conflict) {
						return fmt.Errorf("Failed to attach provider: sandbox was modified by another operation.\nPlease retry the command.") //nolint:staticcheck // upstream-verbatim (A.12)
					}
					return err
				}
				_ = wait    // TODO: implement wait-for-ready polling
				_ = timeout // TODO: implement timeout for wait
				_ = format  // TODO: implement -o json/yaml output with change IDs
				if noop {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Provider %s is already attached to sandbox %s.\n", provider, sbName)
				} else {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "✓ Attached provider %s to sandbox %s\n", provider, sbName)
				}
				return nil
			})
		},
	}
	f := c.Flags()
	f.BoolVar(&wait, "wait", false, "wait until the provider is fully attached")
	f.Uint32Var(&timeout, "timeout", 30, "timeout in seconds for --wait (range: 1-3600)")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSandboxProviderDetachCommand() *cobra.Command {
	var (
		wait    bool
		timeout uint32
		format  string
	)
	c := &cobra.Command{
		Use:   "detach NAME PROVIDER",
		Short: "Detach a provider from a sandbox",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			sbName := args[0]
			provider := args[1]
			return withGatewayTarget(cmd, func(gw gateway.Gateway, target *gatewayconfig.Target) error {
				ws := workspace()
				sb, err := gw.GetSandbox(cmd.Context(), ws, sbName)
				if err != nil {
					return err
				}
				_, noop, err := gw.DetachProvider(cmd.Context(), ws, sbName, provider, sb.ResourceVersion)
				if err != nil {
					var conflict *gateway.ConflictError
					if errors.As(err, &conflict) {
						return fmt.Errorf("Failed to detach provider: sandbox was modified by another operation.\nPlease retry the command.") //nolint:staticcheck // upstream-verbatim (A.12)
					}
					return err
				}
				_ = wait    // TODO: implement wait-for-detach polling
				_ = timeout // TODO: implement timeout for wait
				_ = format  // TODO: implement -o json/yaml output with change IDs
				if noop {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "Provider %s was not attached to sandbox %s.\n", provider, sbName)
				} else {
					_, _ = fmt.Fprintf(cmd.OutOrStdout(), "✓ Detached provider %s from sandbox %s\n", provider, sbName)
				}
				return nil
			})
		},
	}
	f := c.Flags()
	f.BoolVar(&wait, "wait", false, "wait until the provider is fully detached")
	f.Uint32Var(&timeout, "timeout", 30, "timeout in seconds for --wait (range: 1-3600)")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSandboxProviderStatusCommand() *cobra.Command {
	var (
		receipt string
		wait    bool
		timeout uint32
		format  string
	)
	c := &cobra.Command{
		Use:   "status NAME PROVIDER",
		Short: "Show the status of a provider operation on a sandbox",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			_ = receipt
			_ = wait
			_ = timeout
			_ = format
			return &NotImplementedError{Command: "sandbox provider status"}
		},
	}
	f := c.Flags()
	f.StringVar(&receipt, "receipt", "", "operation receipt ID to check")
	f.BoolVar(&wait, "wait", false, "wait until the operation completes")
	f.Uint32Var(&timeout, "timeout", 30, "timeout in seconds for --wait (range: 1-3600)")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}
