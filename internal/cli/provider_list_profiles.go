package cli

import (
	"github.com/spf13/cobra"
)

func newProviderListProfilesCommand() *cobra.Command {
	var (
		format string
		global bool
	)
	c := &cobra.Command{
		Use:   "list-profiles",
		Short: "List provider profiles",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "provider list-profiles"}
		},
	}
	f := c.Flags()
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	f.BoolVar(&global, "global", false, "use platform-scoped (global) profiles")
	return c
}
