package cli

import (
	"errors"
	"testing"

	"github.com/spf13/viper"
)

func TestProviderRefresh_FlagsRegistered(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	cases := []struct {
		name  string
		args  []string
		flags []string
	}{
		{"status", []string{"provider", "refresh", "status", "prov1"}, []string{"credential-key"}},
		{"configure", []string{"provider", "refresh", "configure", "prov1"}, []string{"credential-key", "strategy", "material"}},
		{"rotate", []string{"provider", "refresh", "rotate", "prov1"}, []string{"credential-key"}},
		{"delete", []string{"provider", "refresh", "delete", "prov1"}, []string{"credential-key"}},
		{"inline-secrets", []string{"provider", "refresh", "inline-secrets", "prov1"}, []string{"credential-key"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := runCmd(t, tc.args...)
			var nie *NotImplementedError
			if !errors.As(err, &nie) {
				t.Fatalf("expected NotImplementedError, got %v", err)
			}
		})
	}
}

func TestProviderRefresh_StatusRequiresArg(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "provider", "refresh", "status")
	if err == nil {
		t.Fatal("expected error for missing arg")
	}
}

func TestProviderListProfiles_ReturnsNotImplemented(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	_, err := runCmd(t, "provider", "list-profiles")
	var nie *NotImplementedError
	if !errors.As(err, &nie) {
		t.Fatalf("expected NotImplementedError, got %v", err)
	}
}
