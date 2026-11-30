package cli

import (
	"github.com/spf13/cobra"
)

func newProviderRefreshCommand() *cobra.Command {
	r := &cobra.Command{
		Use:   "refresh",
		Short: "Manage provider credential refresh",
	}
	r.AddCommand(
		newProviderRefreshStatusCommand(),
		newProviderRefreshConfigureCommand(),
		newProviderRefreshRotateCommand(),
		newProviderRefreshDeleteCommand(),
		newProviderRefreshInlineSecretsCommand(),
	)
	return r
}

func newProviderRefreshStatusCommand() *cobra.Command {
	var credentialKey string
	c := &cobra.Command{
		Use:   "status NAME",
		Short: "Show credential refresh status",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "provider refresh status"}
		},
	}
	c.Flags().StringVar(&credentialKey, "credential-key", "", "credential key to check")
	return c
}

func newProviderRefreshConfigureCommand() *cobra.Command {
	var (
		credentialKey     string
		strategy          string
		material          string
		secretMaterialEnv string
		secretMaterialKey string
		materialSecret    string
		credentialExpires string
	)
	c := &cobra.Command{
		Use:   "configure NAME",
		Short: "Configure credential refresh strategy",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "provider refresh configure"}
		},
	}
	f := c.Flags()
	f.StringVar(&credentialKey, "credential-key", "", "credential key")
	f.StringVar(&strategy, "strategy", "", "refresh strategy")
	f.StringVar(&material, "material", "", "refresh material")
	f.StringVar(&secretMaterialEnv, "secret-material-env", "", "env var for secret material")
	f.StringVar(&secretMaterialKey, "secret-material-key", "", "key for secret material")
	f.StringVar(&materialSecret, "material-secret", "", "secret name for material")
	f.StringVar(&credentialExpires, "credential-expires-at", "", "credential expiry timestamp")
	return c
}

func newProviderRefreshRotateCommand() *cobra.Command {
	var credentialKey string
	c := &cobra.Command{
		Use:   "rotate NAME",
		Short: "Rotate provider credentials",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "provider refresh rotate"}
		},
	}
	c.Flags().StringVar(&credentialKey, "credential-key", "", "credential key to rotate")
	return c
}

func newProviderRefreshDeleteCommand() *cobra.Command {
	var credentialKey string
	c := &cobra.Command{
		Use:   "delete NAME",
		Short: "Delete credential refresh configuration",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "provider refresh delete"}
		},
	}
	c.Flags().StringVar(&credentialKey, "credential-key", "", "credential key")
	return c
}

func newProviderRefreshInlineSecretsCommand() *cobra.Command {
	var credentialKey string
	c := &cobra.Command{
		Use:   "inline-secrets NAME",
		Short: "Inline refresh secrets into provider config",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return &NotImplementedError{Command: "provider refresh inline-secrets"}
		},
	}
	c.Flags().StringVar(&credentialKey, "credential-key", "", "credential key")
	return c
}
