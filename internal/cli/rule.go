package cli

import (
	"github.com/spf13/cobra"
)

func newRuleCommand() *cobra.Command {
	r := &cobra.Command{
		Use:   "rule",
		Short: "Manage sandbox approval rules",
	}
	r.AddCommand(
		newRuleGetCommand(),
		newRuleApproveCommand(),
		newRuleRejectCommand(),
		newRuleApproveAllCommand(),
		newRuleClearCommand(),
		newRuleHistoryCommand(),
	)
	return r
}

func newRuleGetCommand() *cobra.Command {
	var status string
	c := &cobra.Command{
		Use:   "get [NAME]",
		Short: "Get pending rules",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "rule get"}
		},
	}
	c.Flags().StringVar(&status, "status", "", "filter by status")
	return c
}

func newRuleApproveCommand() *cobra.Command {
	var chunkID string
	c := &cobra.Command{
		Use:   "approve [NAME]",
		Short: "Approve a pending rule",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "rule approve"}
		},
	}
	c.Flags().StringVar(&chunkID, "chunk-id", "", "chunk ID to approve")
	return c
}

func newRuleRejectCommand() *cobra.Command {
	var (
		chunkID string
		reason  string
	)
	c := &cobra.Command{
		Use:   "reject [NAME]",
		Short: "Reject a pending rule",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "rule reject"}
		},
	}
	f := c.Flags()
	f.StringVar(&chunkID, "chunk-id", "", "chunk ID to reject")
	f.StringVar(&reason, "reason", "", "rejection reason")
	return c
}

func newRuleApproveAllCommand() *cobra.Command {
	var includeSecurityFlagged bool
	c := &cobra.Command{
		Use:   "approve-all [NAME]",
		Short: "Approve all pending rules",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "rule approve-all"}
		},
	}
	c.Flags().BoolVar(&includeSecurityFlagged, "include-security-flagged", false, "include security-flagged rules")
	return c
}

func newRuleClearCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "clear [NAME]",
		Short: "Clear rule history",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "rule clear"}
		},
	}
}

func newRuleHistoryCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "history [NAME]",
		Short: "Show rule history",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "rule history"}
		},
	}
}
