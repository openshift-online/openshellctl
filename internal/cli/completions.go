package cli

import (
	"github.com/spf13/cobra"
)

func newCompletionsCommand() *cobra.Command {
	var shell string
	c := &cobra.Command{
		Use:   "completions",
		Short: "Generate shell completions",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "completions"}
		},
	}
	c.Flags().StringVar(&shell, "shell", "", "shell type (bash, zsh, fish, powershell)")
	return c
}
