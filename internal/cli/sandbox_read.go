package cli

import (
	"fmt"

	types "github.com/ai-openshell/sdk-go/openshell/v1/types"
	"github.com/spf13/cobra"

	"github.com/openshift-online/openshellctl/pkg/gateway"
	"github.com/openshift-online/openshellctl/pkg/gatewayconfig"
	"github.com/openshift-online/openshellctl/pkg/output"
	"github.com/openshift-online/openshellctl/pkg/policyyaml"
)

func newSandboxGetCommand() *cobra.Command {
	var (
		format     string
		file       string
		policyOnly bool
	)
	c := &cobra.Command{
		Use:   "get [NAME]",
		Short: "Get a sandbox",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if policyOnly && cmd.Flags().Changed("output") {
				return &UsageError{Err: fmt.Errorf("--policy-only and -o are mutually exclusive")}
			}
			if file == "" && len(args) == 0 {
				return &UsageError{Err: fmt.Errorf("a sandbox name is required")}
			}
			if err := checkFileArgConflict(file, args); err != nil {
				return err
			}
			return withGatewayTarget(cmd, func(gw gateway.Gateway, target *gatewayconfig.Target) error {
				ws := workspace()
				sbName, err := resolveNameFromFileOrArgs(cmd, file, args, target, ws)
				if err != nil {
					return err
				}
				sb, err := gw.GetSandbox(cmd.Context(), ws, sbName)
				if err != nil {
					return err
				}
				if policyOnly {
					return renderPolicyOnly(cmd, sb)
				}
				return renderSandbox(cmd, sb, format)
			})
		},
	}
	c.Flags().StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	c.Flags().BoolVar(&policyOnly, "policy-only", false, "print only the active policy (mutually exclusive with -o)")
	c.Flags().StringVarP(&file, "file", "f", "", "manifest file to read sandbox name from (- for stdin)")
	return c
}

func renderPolicyOnly(cmd *cobra.Command, sb *types.Sandbox) error {
	if sb.Spec.Policy == nil {
		cmd.Println("(no policy)")
		return nil
	}
	data, err := policyyaml.Serialize(sb.Spec.Policy)
	if err != nil {
		return err
	}
	_, err = cmd.OutOrStdout().Write(data)
	return err
}

func newSandboxListCommand() *cobra.Command {
	var (
		format        string
		limit         int
		pageSize      int
		pageToken     string
		allPages      bool
		ids           bool
		names         bool
		selector      string
		allWorkspaces bool
	)
	c := &cobra.Command{
		Use:   "list",
		Short: "List sandboxes",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if ids && names {
				return &UsageError{Err: fmt.Errorf("--ids and --names are mutually exclusive")}
			}
			return withGateway(cmd, func(gw gateway.Gateway) error {
				effectiveSize := limit
				if cmd.Flags().Changed("page-size") {
					effectiveSize = pageSize
				}
				_ = pageToken // TODO: pass to ListOptions when SDK supports it
				_ = allPages  // TODO: implement all-pages follow loop
				opts := types.ListOptions{
					PageSize:      effectiveSize,
					LabelSelector: selector,
					AllWorkspaces: allWorkspaces,
				}
				sandboxes, err := gw.ListSandboxes(cmd.Context(), workspace(), opts)
				if err != nil {
					return err
				}
				out := cmd.OutOrStdout()
				switch {
				case ids:
					return output.RenderSandboxIDs(out, sandboxes)
				case names:
					return output.RenderSandboxNames(out, sandboxes, allWorkspaces)
				case format == "json":
					return renderSandboxSliceJSON(cmd, sandboxes)
				case format == "yaml":
					return renderSandboxSliceYAML(cmd, sandboxes)
				default:
					return output.RenderSandboxList(out, sandboxes, output.ListOptions{AllWorkspaces: allWorkspaces})
				}
			})
		},
	}
	f := c.Flags()
	f.StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	f.IntVar(&limit, "limit", 100, "page size for sandbox listing")
	f.IntVar(&pageSize, "page-size", 0, "page size (overrides --limit)")
	f.StringVar(&pageToken, "page-token", "", "continuation token for next page")
	f.BoolVar(&allPages, "all-pages", false, "follow all pages (old default behavior)")
	f.BoolVar(&ids, "ids", false, "print ids only")
	f.BoolVar(&names, "names", false, "print names only")
	f.StringVar(&selector, "selector", "", "label selector")
	f.BoolVar(&allWorkspaces, "all-workspaces", false, "list across all workspaces")
	return c
}

// renderSandbox renders one sandbox in the requested format.
func renderSandbox(cmd *cobra.Command, sb *types.Sandbox, format string) error {
	out := cmd.OutOrStdout()
	switch format {
	case "json":
		return output.RenderSandboxJSON(out, sb)
	case "yaml":
		return output.RenderSandboxYAML(out, sb)
	default:
		return output.RenderSandboxGetTable(out, sb)
	}
}

func renderSandboxSliceJSON(cmd *cobra.Command, sandboxes []*types.Sandbox) error {
	out := cmd.OutOrStdout()
	for _, s := range sandboxes {
		if err := output.RenderSandboxJSON(out, s); err != nil {
			return err
		}
	}
	return nil
}

func renderSandboxSliceYAML(cmd *cobra.Command, sandboxes []*types.Sandbox) error {
	out := cmd.OutOrStdout()
	for _, s := range sandboxes {
		if err := output.RenderSandboxYAML(out, s); err != nil {
			return err
		}
	}
	return nil
}
