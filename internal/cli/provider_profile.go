package cli

import (
	"github.com/spf13/cobra"
)

func newProviderProfileCommand() *cobra.Command {
	p := &cobra.Command{
		Use:   "profile",
		Short: "Manage provider profiles",
	}
	p.AddCommand(
		newProfileListCommand(),
		newProfileDescribeCommand(),
		newProfileExportCommand(),
		newProfileImportCommand(),
		newProfileUpdateCommand(),
		newProfileLintCommand(),
		newProfileDeleteCommand(),
	)
	return p
}
