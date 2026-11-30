package cli

import (
	"github.com/spf13/cobra"
)

func newForwardCommand() *cobra.Command {
	f := &cobra.Command{
		Use:   "forward",
		Short: "Manage port forwards",
	}
	f.AddCommand(
		newForwardServiceCommand(),
		newForwardStartCommand(),
		newForwardListCommand(),
		newForwardStopCommand(),
	)
	return f
}

func newForwardServiceCommand() *cobra.Command {
	var (
		targetPort uint16
		targetHost string
		local      string
	)
	c := &cobra.Command{
		Use:   "service [NAME]",
		Short: "Forward a service port",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "forward service"}
		},
	}
	fl := c.Flags()
	fl.Uint16Var(&targetPort, "target-port", 0, "target port")
	fl.StringVar(&targetHost, "target-host", "", "target host")
	fl.StringVar(&local, "local", "", "local bind address")
	return c
}

func newForwardStartCommand() *cobra.Command {
	var background bool
	c := &cobra.Command{
		Use:   "start PORT [NAME]",
		Short: "Start port forwarding",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "forward start"}
		},
	}
	c.Flags().BoolVar(&background, "background", false, "run in background")
	return c
}

func newForwardListCommand() *cobra.Command {
	var format string
	c := &cobra.Command{
		Use:   "list",
		Short: "List active port forwards",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "forward list"}
		},
	}
	c.Flags().StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newForwardStopCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "stop PORT [NAME]",
		Short: "Stop port forwarding",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "forward stop"}
		},
	}
}
