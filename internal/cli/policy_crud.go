package cli

import (
	"github.com/spf13/cobra"
)

func newPolicyGetCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "get [NAME]",
		Short: "Get a sandbox policy",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "policy get"}
		},
	}
}

func newPolicyListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List sandbox policies",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "policy list"}
		},
	}
}

func newPolicySetCommand() *cobra.Command {
	var (
		policy  string
		global  bool
		yes     bool
		wait    bool
		timeout uint32
	)
	c := &cobra.Command{
		Use:   "set [NAME]",
		Short: "Set the sandbox policy",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "policy set"}
		},
	}
	f := c.Flags()
	f.StringVar(&policy, "policy", "", "policy file path")
	f.BoolVar(&global, "global", false, "set as global policy")
	f.BoolVar(&yes, "yes", false, "skip confirmation")
	f.BoolVar(&wait, "wait", false, "wait for policy to take effect")
	f.Uint32Var(&timeout, "timeout", 60, "wait timeout in seconds")
	return c
}

func newPolicyDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete [NAME]",
		Short: "Delete a sandbox policy",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "policy delete"}
		},
	}
}

func newPolicyUpdateCommand() *cobra.Command {
	var (
		addEndpoint    []string
		removeEndpoint []string
		addAllow       []string
		addDeny        []string
		removeRule     []string
		binary         []string
		ruleName       string
		anyBinary      bool
		endpointPath   string
		dryRun         bool
		wait           bool
		timeout        uint32
	)
	c := &cobra.Command{
		Use:   "update [NAME]",
		Short: "Update a sandbox policy",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "policy update"}
		},
	}
	f := c.Flags()
	f.StringArrayVar(&addEndpoint, "add-endpoint", nil, "add endpoint (repeatable)")
	f.StringArrayVar(&removeEndpoint, "remove-endpoint", nil, "remove endpoint (repeatable)")
	f.StringArrayVar(&addAllow, "add-allow", nil, "add allow rule (repeatable)")
	f.StringArrayVar(&addDeny, "add-deny", nil, "add deny rule (repeatable)")
	f.StringArrayVar(&removeRule, "remove-rule", nil, "remove rule (repeatable)")
	f.StringArrayVar(&binary, "binary", nil, "binary path (repeatable)")
	f.StringVar(&ruleName, "rule-name", "", "rule name")
	f.BoolVar(&anyBinary, "any-binary", false, "match any binary")
	f.StringVar(&endpointPath, "endpoint-path", "", "endpoint path")
	f.BoolVar(&dryRun, "dry-run", false, "show changes without applying")
	f.BoolVar(&wait, "wait", false, "wait for update to take effect")
	f.Uint32Var(&timeout, "timeout", 60, "wait timeout in seconds")
	return c
}
