package cli

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// flagEntry is one documented flag in the extensions JSON file. Only Long is
// used for presence-checking.
type flagEntry struct {
	Long string `json:"long"`
}

// actualFlagNames returns every flag registered directly on cmd (not
// inherited from a parent command, e.g. --gateway/--workspace), by long name.
func actualFlagNames(cmd *cobra.Command) map[string]bool {
	names := map[string]bool{}
	cmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
		names[f.Name] = true
	})
	return names
}

// documentedFlagNames returns the set of local (non-global) flag long-names
// documented for the given command path across upstream CLI JSON and
// extensions JSON.
func documentedFlagNames(t *testing.T, cmdPath string, subcommandKey string) map[string]bool {
	t.Helper()
	names := map[string]bool{}

	tree := loadUpstreamTree(t)
	upstream := findUpstreamLeaf(tree.Commands, cmdPath)
	if upstream != nil {
		for _, f := range upstream.Flags {
			if f.Long != "" && !f.Hidden {
				names[f.Long] = true
			}
		}
	}

	extDoc := loadExtensionSubcommands(t)
	for _, f := range extDoc[subcommandKey] {
		names[f.Long] = true
	}

	return names
}

// extensionSubcommands is the shape of the "subcommands" key in
// openshellctl_extensions.json.
type extensionSubcommands map[string][]flagEntry

type extensionSubcommandDoc struct {
	Subcommands extensionSubcommands `json:"subcommands"`
}

func loadExtensionSubcommands(t *testing.T) extensionSubcommands {
	t.Helper()
	data, err := os.ReadFile("../../hack/parity/openshellctl_extensions.json")
	if err != nil {
		t.Fatalf("reading openshellctl_extensions.json: %v", err)
	}
	var doc extensionSubcommandDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parsing openshellctl_extensions.json: %v", err)
	}
	return doc.Subcommands
}

// TestParity_CreateFlagsFullyDocumented verifies bidirectional flag coverage
// for sandbox create: every cobra flag must be documented (upstream or
// extension), and every documented flag must exist on cobra.
func TestParity_CreateFlagsFullyDocumented(t *testing.T) {
	if class := upstreamCommandClassifications["sandbox/create"]; class.Status != statusImplemented {
		t.Fatal("this test assumes sandbox/create is classified as implemented")
	}
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	create, ok := directChild(root, "sandbox", "create")
	if !ok {
		t.Fatal("sandbox create command missing")
	}

	documented := documentedFlagNames(t, "sandbox/create", "create")
	actual := actualFlagNames(create)

	for name := range actual {
		if !documented[name] {
			t.Errorf("flag --%s is registered on `sandbox create` but not documented in "+
				"upstream_cli_v0.1.10.json or openshellctl_extensions.json", name)
		}
	}
	for name := range documented {
		if !actual[name] {
			if _, ok := knownFlagGaps["sandbox/create"][name]; ok {
				continue
			}
			t.Errorf("documented flag --%s for create is not registered on cobra — stale entry?", name)
		}
	}
}
