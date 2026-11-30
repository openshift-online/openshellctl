package cli

import (
	"io"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"

	"github.com/openshift-online/openshellctl/pkg/gateway"
)

func newSSHProxyCommand() *cobra.Command {
	var (
		server      string
		handoff     bool
		gatewayName string
		name        string
		knownHosts  string
	)
	c := &cobra.Command{
		Use:    "ssh-proxy",
		Short:  "SSH ProxyCommand helper (internal)",
		Hidden: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if gatewayName != "" {
				viper.Set("gateway", gatewayName)
			}
			if server != "" {
				viper.Set("gateway-endpoint", server)
			}
			_ = handoff
			_ = knownHosts
			return withGateway(cmd, func(gw gateway.Gateway) error {
				ws := workspace()
				tunnel, err := gw.SSHTunnel(cmd.Context(), ws, name)
				if err != nil {
					return err
				}
				defer tunnel.Close()
				return relayStdio(tunnel)
			})
		},
	}
	f := c.Flags()
	f.StringVar(&server, "server", "", "gateway server address")
	f.BoolVar(&handoff, "handoff", false, "handoff mode (stdin/stdout relay)")
	f.StringVar(&gatewayName, "gateway-name", "", "gateway config name")
	f.StringVar(&name, "name", "", "sandbox name")
	f.StringVar(&knownHosts, "known-hosts", "", "known hosts entry for host key verification")
	c.RegisterFlagCompletionFunc("name", cobra.NoFileCompletions) //nolint:errcheck
	c.Flags().SetAnnotation("name", cobra.BashCompOneRequiredFlag, []string{"true"})
	return c
}

func relayStdio(tunnel io.ReadWriteCloser) error {
	errc := make(chan error, 2)
	go func() {
		_, err := io.Copy(tunnel, os.Stdin)
		errc <- err
	}()
	go func() {
		_, err := io.Copy(os.Stdout, tunnel)
		errc <- err
	}()
	return <-errc
}
