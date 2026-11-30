package cli

import (
	"github.com/spf13/cobra"
)

func newServiceCommand() *cobra.Command {
	s := &cobra.Command{
		Use:   "service",
		Short: "Manage sandbox services",
	}
	s.AddCommand(
		newServiceExposeCommand(),
		newServiceListCommand(),
		newServiceGetCommand(),
		newServiceDeleteCommand(),
	)
	return s
}

func newServiceExposeCommand() *cobra.Command {
	var authorizationMode string
	c := &cobra.Command{
		Use:   "expose SANDBOX TARGET-PORT [SERVICE]",
		Short: "Expose a sandbox service",
		Args:  cobra.RangeArgs(2, 3),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "service expose"}
		},
	}
	c.Flags().StringVar(&authorizationMode, "authorization-mode", "", "authorization mode for the service")
	return c
}

func newServiceListCommand() *cobra.Command {
	var (
		pageSize      int
		pageToken     string
		allWorkspaces bool
		format        string
	)
	c := &cobra.Command{
		Use:   "list [SANDBOX]",
		Short: "List sandbox services",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "service list"}
		},
	}
	f := c.Flags()
	f.IntVar(&pageSize, "page-size", 100, "page size")
	f.StringVar(&pageToken, "page-token", "", "continuation token")
	f.BoolVar(&allWorkspaces, "all-workspaces", false, "list across all workspaces")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newServiceGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "get SANDBOX [SERVICE]",
		Short: "Get a sandbox service",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "service get"}
		},
	}
}

func newServiceDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete SANDBOX [SERVICE]",
		Short: "Delete a sandbox service",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "service delete"}
		},
	}
}
