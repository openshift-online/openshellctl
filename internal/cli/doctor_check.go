package cli

import (
	"github.com/spf13/cobra"
)

func newDoctorCheckCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Run a specific doctor check",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "doctor check"}
		},
	}
}
