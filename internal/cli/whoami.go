package cli

import (
	"encoding/json"
	"io"
	"strings"

	"github.com/spf13/cobra"
	"sigs.k8s.io/yaml"
)

func newWhoamiCommand() *cobra.Command {
	var format string
	c := &cobra.Command{
		Use:   "whoami",
		Short: "Show the current authenticated identity",
		Long:  "Print the current user's identity as seen by the gateway. Use -v for full token details (same as `token show`).",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			src, target, err := resolveAuth(cmd)
			if err != nil {
				return err
			}

			v, _ := cmd.Flags().GetCount("verbose")
			if v > 0 {
				tok, terr := src.Token(cmd.Context())
				if terr != nil {
					return terr
				}
				if err := writeToken(cmd.OutOrStdout(), tok, src.Describe(), "text"); err != nil {
					return err
				}
				reportCurrentUser(cmd, target, src, "text")
				return nil
			}

			gw, conn, err := dialOrInjected(cmd, target, src)
			if err != nil {
				return err
			}
			defer func() { _ = conn.Close() }()

			user, err := gw.CurrentUser(cmd.Context())
			if err != nil {
				return err
			}

			return renderWhoami(cmd.OutOrStdout(), whoamiView{
				Subject:  user.Subject,
				Name:     user.DisplayName,
				Provider: user.IdentityProvider,
				Roles:    user.Roles,
				Scopes:   user.Scopes,
			}, format)
		},
	}
	c.Flags().StringVarP(&format, "output", "o", "table", "output format: table|json|yaml")
	return c
}

type whoamiView struct {
	Subject  string   `json:"subject"`
	Name     string   `json:"name,omitempty"`
	Provider string   `json:"provider"`
	Roles    []string `json:"roles"`
	Scopes   []string `json:"scopes"`
}

func renderWhoami(w io.Writer, v whoamiView, format string) error {
	switch format {
	case "json":
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(v)
	case "yaml":
		data, err := yaml.Marshal(v)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	default:
		sb := &strings.Builder{}
		sb.WriteString("Current User\n\n")
		sb.WriteString("  Subject: " + v.Subject + "\n")
		if v.Name != "" {
			sb.WriteString("  Name: " + v.Name + "\n")
		}
		sb.WriteString("  Provider: " + v.Provider + "\n")
		sb.WriteString("  Roles: " + strings.Join(v.Roles, ", ") + "\n")
		sb.WriteString("  Scopes: " + strings.Join(v.Scopes, ", ") + "\n")
		_, err := io.WriteString(w, sb.String())
		return err
	}
}
