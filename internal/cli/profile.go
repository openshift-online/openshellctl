package cli

import (
	"github.com/spf13/cobra"
)

func newProfileCommand() *cobra.Command {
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

func newProfileListCommand() *cobra.Command {
	var (
		typeName string
		format   string
		global   bool
	)
	c := &cobra.Command{
		Use:   "list",
		Short: "List provider profiles",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "profile list"}
		},
	}
	f := c.Flags()
	f.StringVar(&typeName, "type", "", "filter by provider type")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	f.BoolVar(&global, "global", false, "use platform-scoped (global) profiles")
	return c
}

func newProfileDescribeCommand() *cobra.Command {
	var (
		format string
		global bool
	)
	c := &cobra.Command{
		Use:   "describe ID",
		Short: "Describe a provider profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "profile describe"}
		},
	}
	f := c.Flags()
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	f.BoolVar(&global, "global", false, "use platform-scoped (global) profiles")
	return c
}

func newProfileExportCommand() *cobra.Command {
	var (
		format string
		global bool
	)
	c := &cobra.Command{
		Use:   "export ID",
		Short: "Export a provider profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "profile export"}
		},
	}
	f := c.Flags()
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	f.BoolVar(&global, "global", false, "use platform-scoped (global) profiles")
	return c
}

func newProfileImportCommand() *cobra.Command {
	var (
		file   string
		from   string
		url    string
		global bool
	)
	c := &cobra.Command{
		Use:   "import",
		Short: "Import a provider profile",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "profile import"}
		},
	}
	f := c.Flags()
	f.StringVar(&file, "file", "", "profile file path")
	f.StringVar(&from, "from", "", "source profile reference")
	f.StringVar(&url, "url", "", "URL to import from")
	f.BoolVar(&global, "global", false, "use platform-scoped (global) profiles")
	return c
}

func newProfileUpdateCommand() *cobra.Command {
	var (
		file   string
		global bool
	)
	c := &cobra.Command{
		Use:   "update ID",
		Short: "Update a provider profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "profile update"}
		},
	}
	f := c.Flags()
	f.StringVar(&file, "file", "", "profile file path")
	f.BoolVar(&global, "global", false, "use platform-scoped (global) profiles")
	return c
}

func newProfileLintCommand() *cobra.Command {
	var (
		file   string
		from   string
		url    string
		global bool
	)
	c := &cobra.Command{
		Use:   "lint",
		Short: "Lint a provider profile",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "profile lint"}
		},
	}
	f := c.Flags()
	f.StringVar(&file, "file", "", "profile file path")
	f.StringVar(&from, "from", "", "source profile reference")
	f.StringVar(&url, "url", "", "URL to lint")
	f.BoolVar(&global, "global", false, "use platform-scoped (global) profiles")
	return c
}

func newProfileDeleteCommand() *cobra.Command {
	var global bool
	c := &cobra.Command{
		Use:   "delete ID [ID...]",
		Short: "Delete provider profiles",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "profile delete"}
		},
	}
	c.Flags().BoolVar(&global, "global", false, "use platform-scoped (global) profiles")
	return c
}
