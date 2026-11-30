package cli

import (
	"github.com/spf13/cobra"
)

func newSandboxTemplateCommand() *cobra.Command {
	t := &cobra.Command{
		Use:   "template",
		Short: "Manage sandbox templates",
	}
	t.AddCommand(
		newSandboxTemplateCreateCommand(),
		newSandboxTemplateGetCommand(),
		newSandboxTemplateListCommand(),
		newSandboxTemplateDeleteCommand(),
	)
	return t
}

func newSandboxTemplateCreateCommand() *cobra.Command {
	var (
		image              string
		cpu                string
		memory             string
		gpu                string
		driverConfigJSON   string
		readyWithin        string
		maxBurst           uint32
		labels             []string
		annotations        []string
		envVars            []string
		noCredentialWarns  bool
		format             string
	)
	c := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a sandbox template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "sandbox template create"}
		},
	}
	f := c.Flags()
	f.StringVar(&image, "image", "", "container image")
	f.StringVar(&cpu, "cpu", "", "CPU request (e.g. 2, 500m)")
	f.StringVar(&memory, "memory", "", "memory request (e.g. 4Gi)")
	f.StringVar(&gpu, "gpu", "", "GPU request")
	f.StringVar(&driverConfigJSON, "driver-config-json", "", "driver configuration JSON")
	f.StringVar(&readyWithin, "ready-within", "", "readiness deadline (e.g. 5m)")
	f.Uint32Var(&maxBurst, "max-burst", 0, "maximum burst count")
	f.StringArrayVar(&labels, "label", nil, "labels (key=value, repeatable)")
	f.StringArrayVar(&annotations, "annotation", nil, "annotations (key=value, repeatable)")
	f.StringArrayVar(&envVars, "env", nil, "environment variables (key=value, repeatable)")
	f.BoolVar(&noCredentialWarns, "no-credential-warnings", false, "suppress credential warnings")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSandboxTemplateGetCommand() *cobra.Command {
	var format string
	c := &cobra.Command{
		Use:   "get NAME",
		Short: "Get a sandbox template",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "sandbox template get"}
		},
	}
	c.Flags().StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

func newSandboxTemplateListCommand() *cobra.Command {
	var (
		pageSize      int
		pageToken     string
		labelSelector string
		names         bool
		format        string
		allWorkspaces bool
	)
	c := &cobra.Command{
		Use:   "list",
		Short: "List sandbox templates",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "sandbox template list"}
		},
	}
	f := c.Flags()
	f.IntVar(&pageSize, "page-size", 100, "page size")
	f.StringVar(&pageToken, "page-token", "", "continuation token for next page")
	f.StringVar(&labelSelector, "label-selector", "", "label selector filter")
	f.BoolVar(&names, "names", false, "print names only")
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	f.BoolVar(&allWorkspaces, "all-workspaces", false, "list across all workspaces")
	return c
}

func newSandboxTemplateDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete NAME [NAME...]",
		Short: "Delete sandbox templates",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "sandbox template delete"}
		},
	}
}
