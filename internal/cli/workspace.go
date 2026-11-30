package cli

import (
	"github.com/spf13/cobra"
)

func newWorkspaceCommand() *cobra.Command {
	w := &cobra.Command{
		Use:   "workspace",
		Short: "Manage workspaces",
	}
	w.AddCommand(
		newWorkspaceCreateCommand(),
		newWorkspaceGetCommand(),
		newWorkspaceListCommand(),
		newWorkspaceDeleteCommand(),
		newWorkspaceMemberCommand(),
	)
	return w
}

func newWorkspaceCreateCommand() *cobra.Command {
	var (
		name   string
		labels []string
		format string
	)
	c := &cobra.Command{
		Use:   "create",
		Short: "Create a workspace",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "workspace create"}
		},
	}
	f := c.Flags()
	f.StringVar(&name, "name", "", "workspace name")
	f.StringArrayVar(&labels, "label", nil, "labels (key=value, repeatable)")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newWorkspaceGetCommand() *cobra.Command {
	var format string
	c := &cobra.Command{
		Use:   "get NAME",
		Short: "Get a workspace",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "workspace get"}
		},
	}
	c.Flags().StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newWorkspaceListCommand() *cobra.Command {
	var (
		pageSize      int
		pageToken     string
		labelSelector string
		format        string
	)
	c := &cobra.Command{
		Use:   "list",
		Short: "List workspaces",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "workspace list"}
		},
	}
	f := c.Flags()
	f.IntVar(&pageSize, "page-size", 100, "page size")
	f.StringVar(&pageToken, "page-token", "", "continuation token")
	f.StringVar(&labelSelector, "label-selector", "", "filter by label selector")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newWorkspaceDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete NAME [NAME...]",
		Short: "Delete workspaces",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "workspace delete"}
		},
	}
}

func newWorkspaceMemberCommand() *cobra.Command {
	m := &cobra.Command{
		Use:   "member",
		Short: "Manage workspace members",
	}
	m.AddCommand(
		newWorkspaceMemberAddCommand(),
		newWorkspaceMemberRemoveCommand(),
		newWorkspaceMemberListCommand(),
	)
	return m
}

func newWorkspaceMemberAddCommand() *cobra.Command {
	var (
		ws      string
		subject string
		role    string
	)
	c := &cobra.Command{
		Use:   "add",
		Short: "Add a workspace member",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "workspace member add"}
		},
	}
	f := c.Flags()
	f.StringVar(&ws, "workspace", "", "workspace name")
	f.StringVar(&subject, "subject", "", "member subject")
	f.StringVar(&role, "role", "", "member role")
	return c
}

func newWorkspaceMemberRemoveCommand() *cobra.Command {
	var (
		ws      string
		subject string
	)
	c := &cobra.Command{
		Use:   "remove",
		Short: "Remove a workspace member",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "workspace member remove"}
		},
	}
	f := c.Flags()
	f.StringVar(&ws, "workspace", "", "workspace name")
	f.StringVar(&subject, "subject", "", "member subject")
	return c
}

func newWorkspaceMemberListCommand() *cobra.Command {
	var (
		ws        string
		pageSize  int
		pageToken string
		format    string
	)
	c := &cobra.Command{
		Use:   "list",
		Short: "List workspace members",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "workspace member list"}
		},
	}
	f := c.Flags()
	f.StringVar(&ws, "workspace", "", "workspace name")
	f.IntVar(&pageSize, "page-size", 100, "page size")
	f.StringVar(&pageToken, "page-token", "", "continuation token")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}
