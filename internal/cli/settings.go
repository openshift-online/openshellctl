package cli

import (
	"github.com/spf13/cobra"
)

func newSettingsCommand() *cobra.Command {
	s := &cobra.Command{
		Use:   "settings",
		Short: "Manage sandbox settings",
	}
	s.AddCommand(
		newSettingsGetCommand(),
		newSettingsSetCommand(),
		newSettingsDeleteCommand(),
	)
	return s
}

func newSettingsGetCommand() *cobra.Command {
	var (
		global     bool
		jsonOutput bool
	)
	c := &cobra.Command{
		Use:   "get [NAME]",
		Short: "Get settings",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "settings get"}
		},
	}
	f := c.Flags()
	f.BoolVar(&global, "global", false, "use global settings")
	f.BoolVar(&jsonOutput, "json", false, "output as JSON")
	return c
}

func newSettingsSetCommand() *cobra.Command {
	var (
		key    string
		value  string
		global bool
		yes    bool
	)
	c := &cobra.Command{
		Use:   "set [NAME]",
		Short: "Set a setting value",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "settings set"}
		},
	}
	f := c.Flags()
	f.StringVar(&key, "key", "", "setting key")
	f.StringVar(&value, "value", "", "setting value")
	f.BoolVar(&global, "global", false, "use global settings")
	f.BoolVar(&yes, "yes", false, "skip confirmation")
	return c
}

func newSettingsDeleteCommand() *cobra.Command {
	var (
		key    string
		global bool
		yes    bool
	)
	c := &cobra.Command{
		Use:   "delete [NAME]",
		Short: "Delete a setting",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "settings delete"}
		},
	}
	f := c.Flags()
	f.StringVar(&key, "key", "", "setting key")
	f.BoolVar(&global, "global", false, "use global settings")
	f.BoolVar(&yes, "yes", false, "skip confirmation")
	return c
}
