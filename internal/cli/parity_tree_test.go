package cli

import (
	"os"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

// TestParityTree_EveryUpstreamLeafClassified ensures every leaf command in
// the upstream JSON has a classification in upstreamCommandClassifications.
func TestParityTree_EveryUpstreamLeafClassified(t *testing.T) {
	tree := loadUpstreamTree(t)
	leaves := flattenLeaves(tree.Commands)

	for _, leaf := range leaves {
		path := strings.Join(leaf.Path, "/")
		if _, ok := upstreamCommandClassifications[path]; !ok {
			t.Errorf("upstream leaf %q has no classification — add it to upstreamCommandClassifications", path)
		}
	}
}

// TestParityTree_NoStaleClassifications ensures every classification maps to
// a real upstream leaf command.
func TestParityTree_NoStaleClassifications(t *testing.T) {
	tree := loadUpstreamTree(t)
	leaves := flattenLeaves(tree.Commands)

	leafPaths := map[string]bool{}
	for _, leaf := range leaves {
		leafPaths[strings.Join(leaf.Path, "/")] = true
	}

	for path := range upstreamCommandClassifications {
		if !leafPaths[path] {
			t.Errorf("classification for %q but no upstream leaf command exists — stale entry?", path)
		}
	}
}

// TestParityTree_ImplementedCommandsExist ensures every command classified as
// "implemented" actually exists in the openshellctl cobra tree.
func TestParityTree_ImplementedCommandsExist(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	for path, class := range upstreamCommandClassifications {
		if class.Status != statusImplemented {
			continue
		}
		if _, ok := cobraTree[path]; !ok {
			t.Errorf("command %q classified as implemented but missing from cobra tree", path)
		}
	}
}

// TestParityTree_UnimplementedHaveCardIDs ensures unimplemented entries have a
// tracking card.
func TestParityTree_UnimplementedHaveCardIDs(t *testing.T) {
	for path, class := range upstreamCommandClassifications {
		if class.Status == statusUnimplemented && class.CardID == "" {
			t.Errorf("unimplemented command %q has no CardID", path)
		}
	}
}

// TestParityTree_ExcludedHaveDecisionIDs ensures excluded entries have a
// decision reference.
func TestParityTree_ExcludedHaveDecisionIDs(t *testing.T) {
	for path, class := range upstreamCommandClassifications {
		if class.Status == statusExcluded && class.DecisionID == "" {
			t.Errorf("excluded command %q has no DecisionID", path)
		}
	}
}

// TestParityTree_OpenshellctlOnlyCommandsRegistered ensures every command in
// the openshellctl tree is either an upstream command or a known extension.
func TestParityTree_OpenshellctlOnlyCommandsRegistered(t *testing.T) {
	tree := loadUpstreamTree(t)

	upstreamPaths := map[string]bool{}
	var collectPaths func(cmds []upstreamTreeCmd)
	collectPaths = func(cmds []upstreamTreeCmd) {
		for _, cmd := range cmds {
			path := strings.Join(cmd.Path, "/")
			upstreamPaths[path] = true
			collectPaths(cmd.Children)
		}
	}
	collectPaths(tree.Commands)

	extensionCommands := loadExtensionCommands(t)

	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	for path := range cobraTree {
		if upstreamPaths[path] {
			continue
		}
		if extensionCommands[path] {
			continue
		}
		t.Errorf("openshellctl command %q is not upstream and not in extension list — add to openshellctl_extensions.json", path)
	}
}

// TestParityTree_JSONTagMatchesPin verifies the upstream JSON tag equals the
// pinned upstream tag in hack/openshell-pin line 1.
func TestParityTree_JSONTagMatchesPin(t *testing.T) {
	tree := loadUpstreamTree(t)
	if tree.Tag != upstreamPinTag {
		t.Errorf("upstream JSON tag = %q, want %q (from upstreamPinTag constant)", tree.Tag, upstreamPinTag)
	}

	pinData, err := os.ReadFile("../../hack/openshell-pin")
	if err != nil {
		t.Fatalf("reading hack/openshell-pin: %v", err)
	}
	pinLine1 := strings.SplitN(string(pinData), "\n", 2)[0]
	pinTag := strings.Fields(pinLine1)[0]
	if upstreamPinTag != pinTag {
		t.Errorf("upstreamPinTag constant = %q, hack/openshell-pin line 1 tag = %q — they must match", upstreamPinTag, pinTag)
	}
}

// TestParityTree_LeafCount validates the expected number of upstream leaf commands.
func TestParityTree_LeafCount(t *testing.T) {
	tree := loadUpstreamTree(t)
	leaves := flattenLeaves(tree.Commands)
	if len(leaves) != 95 {
		t.Errorf("expected exactly 95 upstream leaf commands, got %d", len(leaves))
	}
}

// TestParityTree_Summary provides an informational count of parity status.
func TestParityTree_Summary(t *testing.T) {
	var implemented, unimplemented, excluded int
	for _, class := range upstreamCommandClassifications {
		switch class.Status {
		case statusImplemented:
			implemented++
		case statusUnimplemented:
			unimplemented++
		case statusExcluded:
			excluded++
		}
	}
	t.Logf("Parity tree: %d implemented, %d unimplemented, %d excluded (total %d)",
		implemented, unimplemented, excluded, implemented+unimplemented+excluded)
}

// TestParityTree_ImplementedCommandAliases checks that upstream command aliases
// are registered on implemented cobra commands.
func TestParityTree_ImplementedCommandAliases(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	var checked int
	var checkAliases func(cmds []upstreamTreeCmd)
	checkAliases = func(cmds []upstreamTreeCmd) {
		for _, cmd := range cmds {
			path := strings.Join(cmd.Path, "/")
			class, ok := upstreamCommandClassifications[path]
			if !ok || class.Status != statusImplemented {
				checkAliases(cmd.Children)
				continue
			}
			cobraCmd, ok := cobraTree[path]
			if !ok {
				checkAliases(cmd.Children)
				continue
			}
			for _, want := range cmd.Aliases {
				found := false
				for _, got := range cobraCmd.Aliases {
					if got == want {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("command %q: upstream alias %q missing from cobra Aliases %v", path, want, cobraCmd.Aliases)
				}
			}
			checked++
			checkAliases(cmd.Children)
		}
	}
	checkAliases(tree.Commands)
	t.Logf("Alias parity: checked %d implemented commands", checked)
}

// TestParityTree_ImplementedCommandHidden checks that upstream hidden status
// matches cobra for implemented commands.
func TestParityTree_ImplementedCommandHidden(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	var checked int
	var checkHidden func(cmds []upstreamTreeCmd)
	checkHidden = func(cmds []upstreamTreeCmd) {
		for _, cmd := range cmds {
			path := strings.Join(cmd.Path, "/")
			class, ok := upstreamCommandClassifications[path]
			if !ok || class.Status != statusImplemented {
				checkHidden(cmd.Children)
				continue
			}
			cobraCmd, ok := cobraTree[path]
			if !ok {
				checkHidden(cmd.Children)
				continue
			}
			if cmd.Hidden != cobraCmd.Hidden {
				t.Errorf("command %q: upstream hidden=%v, cobra hidden=%v", path, cmd.Hidden, cobraCmd.Hidden)
			}
			checked++
			checkHidden(cmd.Children)
		}
	}
	checkHidden(tree.Commands)
	t.Logf("Hidden parity: checked %d implemented commands", checked)
}
