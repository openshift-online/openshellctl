package cli

import (
	"github.com/spf13/cobra"
)

func newSecretCommand() *cobra.Command {
	s := &cobra.Command{
		Use:   "secret",
		Short: "Manage secrets",
	}
	s.AddCommand(
		newSecretCreateCommand(),
		newSecretUpdateCommand(),
		newSecretGetCommand(),
		newSecretListCommand(),
		newSecretDeleteCommand(),
	)
	return s
}

func newSecretCreateCommand() *cobra.Command {
	var (
		valueEnv        string
		valueFile       string
		allowedEndpoint []string
		description     string
		labels          []string
		format          string
	)
	c := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a secret",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "secret create"}
		},
	}
	f := c.Flags()
	f.StringVar(&valueEnv, "value-env", "", "env var containing the secret value")
	f.StringVar(&valueFile, "value-file", "", "file containing the secret value")
	f.StringArrayVar(&allowedEndpoint, "allowed-endpoint", nil, "allowed endpoint (repeatable)")
	f.StringVar(&description, "description", "", "secret description")
	f.StringArrayVar(&labels, "label", nil, "labels (key=value, repeatable)")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSecretUpdateCommand() *cobra.Command {
	var (
		valueEnv    string
		valueFile   string
		description string
		labels      []string
		format      string
	)
	c := &cobra.Command{
		Use:   "update NAME",
		Short: "Update a secret",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "secret update"}
		},
	}
	f := c.Flags()
	f.StringVar(&valueEnv, "value-env", "", "env var containing the secret value")
	f.StringVar(&valueFile, "value-file", "", "file containing the secret value")
	f.StringVar(&description, "description", "", "secret description")
	f.StringArrayVar(&labels, "label", nil, "labels (key=value, repeatable)")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSecretGetCommand() *cobra.Command {
	var format string
	c := &cobra.Command{
		Use:   "get NAME",
		Short: "Get a secret",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "secret get"}
		},
	}
	c.Flags().StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSecretListCommand() *cobra.Command {
	var (
		pageSize      int
		pageToken     string
		labelSelector string
		format        string
	)
	c := &cobra.Command{
		Use:   "list",
		Short: "List secrets",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "secret list"}
		},
	}
	f := c.Flags()
	f.IntVar(&pageSize, "page-size", 100, "page size")
	f.StringVar(&pageToken, "page-token", "", "continuation token")
	f.StringVar(&labelSelector, "label-selector", "", "filter by label selector")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSecretDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete NAME [NAME...]",
		Short: "Delete secrets",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "secret delete"}
		},
	}
}
