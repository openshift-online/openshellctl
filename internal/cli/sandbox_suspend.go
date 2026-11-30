package cli

import (
	"github.com/spf13/cobra"

	"github.com/openshift-online/openshellctl/pkg/gateway"
	"github.com/openshift-online/openshellctl/pkg/gatewayconfig"
	"github.com/openshift-online/openshellctl/pkg/sandbox"
)

func newSandboxSuspendCommand() *cobra.Command {
	var file string
	c := &cobra.Command{
		Use:   "suspend [NAME]",
		Short: "Suspend a sandbox",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkFileArgConflict(file, args); err != nil {
				return err
			}
			return withGatewayTarget(cmd, func(gw gateway.Gateway, target *gatewayconfig.Target) error {
				ws := workspace()
				sbName, err := resolveNameFromFileOrArgs(cmd, file, args, target, ws)
				if err != nil {
					return err
				}
				if _, err := sandbox.Stop(cmd.Context(), gw, ws, sbName, lifecycleTimeout()); err != nil {
					return err
				}
				cmd.Printf("Suspended sandbox %s\n", sbName)
				return nil
			})
		},
	}
	c.Flags().StringVarP(&file, "file", "f", "", "manifest file to read sandbox name from (- for stdin)")
	return c
}
