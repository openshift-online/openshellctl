package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// TestParityTree_ImplementedCommandFlagsExist verifies that every non-hidden
// upstream flag exists on the cobra command for implemented commands. Known
// gaps are tracked in knownFlagGaps with their card ID; unknown gaps fail.
func TestParityTree_ImplementedCommandFlagsExist(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	globalFlags := map[string]bool{}
	for _, gf := range tree.GlobalFlags {
		if gf.Long != "" {
			globalFlags[gf.Long] = true
		}
	}

	var known, unknown int
	for path, class := range upstreamCommandClassifications {
		if class.Status != statusImplemented {
			continue
		}
		cobraCmd, ok := cobraTree[path]
		if !ok {
			continue
		}
		upstream := findUpstreamLeaf(tree.Commands, path)
		if upstream == nil {
			continue
		}
		for _, uf := range upstream.Flags {
			if uf.Hidden || uf.Long == "help" || globalFlags[uf.Long] {
				continue
			}
			if uf.Long == "" {
				if uf.Short != "" {
					t.Logf("command %q: upstream short-only flag -%s (no long) — skipped from long-flag parity check", path, uf.Short)
				}
				continue
			}
			if cobraCmd.Flags().Lookup(uf.Long) == nil && cobraCmd.InheritedFlags().Lookup(uf.Long) == nil {
				if cardID, ok := knownFlagGaps[path][uf.Long]; ok {
					t.Logf("command %q: upstream flag --%s not yet implemented (tracked by %s)", path, uf.Long, cardID)
					known++
				} else {
					t.Errorf("command %q: upstream flag --%s not found — add to knownFlagGaps or implement it", path, uf.Long)
					unknown++
				}
			}
		}
	}
	t.Logf("Flag parity: %d known gaps (tracked), %d unknown gaps (failing)", known, unknown)
}

// TestParityTree_ImplementedFlagShorts checks that upstream short flags (-x)
// are registered on implemented cobra commands. Mismatches not in the
// allow-list fail the test.
func TestParityTree_ImplementedFlagShorts(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	globalFlags := map[string]bool{}
	for _, gf := range tree.GlobalFlags {
		if gf.Long != "" {
			globalFlags[gf.Long] = true
		}
	}

	var matched, known, unknown int
	for path, class := range upstreamCommandClassifications {
		if class.Status != statusImplemented {
			continue
		}
		cobraCmd, ok := cobraTree[path]
		if !ok {
			continue
		}
		upstream := findUpstreamLeaf(tree.Commands, path)
		if upstream == nil {
			continue
		}
		for _, uf := range upstream.Flags {
			if uf.Hidden || uf.Short == "" || globalFlags[uf.Long] {
				continue
			}
			f := cobraCmd.Flags().Lookup(uf.Long)
			if f == nil {
				f = cobraCmd.InheritedFlags().Lookup(uf.Long)
			}
			if f == nil {
				continue
			}
			if f.Shorthand == uf.Short {
				matched++
				continue
			}
			key := path + "/" + uf.Long
			if cardID, ok := knownShortFlagGaps[key]; ok {
				t.Logf("command %q flag --%s: upstream short -%s, cobra short -%s (tracked by %s)", path, uf.Long, uf.Short, f.Shorthand, cardID)
				known++
			} else {
				t.Errorf("command %q flag --%s: upstream short -%s, cobra short -%s — add to knownShortFlagGaps or fix it", path, uf.Long, uf.Short, f.Shorthand)
				unknown++
			}
		}
	}
	t.Logf("Short flag parity: %d match, %d known gaps, %d unknown gaps", matched, known, unknown)
}

// TestParityTree_ImplementedFlagDefaults checks that upstream default values
// match cobra defaults on implemented commands. Mismatches not in the
// allow-list fail the test.
func TestParityTree_ImplementedFlagDefaults(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	globalFlags := map[string]bool{}
	for _, gf := range tree.GlobalFlags {
		if gf.Long != "" {
			globalFlags[gf.Long] = true
		}
	}

	var matched, known, unknown int
	for path, class := range upstreamCommandClassifications {
		if class.Status != statusImplemented {
			continue
		}
		cobraCmd, ok := cobraTree[path]
		if !ok {
			continue
		}
		upstream := findUpstreamLeaf(tree.Commands, path)
		if upstream == nil {
			continue
		}
		for _, uf := range upstream.Flags {
			if uf.Hidden || uf.Default == "" || globalFlags[uf.Long] {
				continue
			}
			f := cobraCmd.Flags().Lookup(uf.Long)
			if f == nil {
				f = cobraCmd.InheritedFlags().Lookup(uf.Long)
			}
			if f == nil {
				continue
			}
			if defaultsEquivalent(uf.Default, f.DefValue) {
				matched++
				continue
			}
			key := path + "/" + uf.Long
			if cardID, ok := knownDefaultGaps[key]; ok {
				t.Logf("command %q flag --%s: upstream default %q, cobra default %q (tracked by %s)", path, uf.Long, uf.Default, f.DefValue, cardID)
				known++
			} else {
				t.Errorf("command %q flag --%s: upstream default %q, cobra default %q — add to knownDefaultGaps or fix it", path, uf.Long, uf.Default, f.DefValue)
				unknown++
			}
		}
	}
	t.Logf("Default parity: %d match, %d known gaps, %d unknown gaps", matched, known, unknown)
}

// TestParityTree_EveryGlobalFlagClassified ensures every upstream global flag
// has a classification entry.
func TestParityTree_EveryGlobalFlagClassified(t *testing.T) {
	tree := loadUpstreamTree(t)
	for _, gf := range tree.GlobalFlags {
		if _, ok := upstreamGlobalFlagClassifications[gf.Long]; !ok {
			t.Errorf("upstream global flag --%s has no classification — add it to upstreamGlobalFlagClassifications", gf.Long)
		}
	}
	for name := range upstreamGlobalFlagClassifications {
		found := false
		for _, gf := range tree.GlobalFlags {
			if gf.Long == name {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("classification for global flag --%s but no upstream global flag exists — stale entry?", name)
		}
	}
}

// TestParityTree_ImplementedGlobalFlagsExist verifies that every global flag
// classified as "implemented" is registered as a persistent flag on the cobra
// root command and matches upstream's short flag and env var.
func TestParityTree_ImplementedGlobalFlagsExist(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()

	for _, gf := range tree.GlobalFlags {
		class, ok := upstreamGlobalFlagClassifications[gf.Long]
		if !ok || class.Status != statusImplemented {
			continue
		}
		f := root.PersistentFlags().Lookup(gf.Long)
		if f == nil {
			t.Errorf("global flag --%s classified as implemented but missing from cobra PersistentFlags", gf.Long)
			continue
		}
		if gf.Short != "" && f.Shorthand != gf.Short {
			t.Errorf("global flag --%s: upstream short -%s, cobra short -%s", gf.Long, gf.Short, f.Shorthand)
		}
		if gf.Default != "" && !defaultsEquivalent(gf.Default, f.DefValue) {
			t.Errorf("global flag --%s: upstream default %q, cobra default %q", gf.Long, gf.Default, f.DefValue)
		}
	}
}

// TestParityTree_CobraFlagsAreDocumented verifies the reverse direction:
// every non-help local flag on an implemented cobra command must appear in
// the upstream JSON or in the extensions JSON.
func TestParityTree_CobraFlagsAreDocumented(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	extensionFlags := loadExtensionFlagsByCommand(t)
	persistentOnly := extensionFlags["__persistent__"]

	upstreamFlagsByCmd := map[string]map[string]bool{}
	var indexUpstream func(cmds []upstreamTreeCmd)
	indexUpstream = func(cmds []upstreamTreeCmd) {
		for _, cmd := range cmds {
			path := strings.Join(cmd.Path, "/")
			m := map[string]bool{}
			for _, f := range cmd.Flags {
				if f.Long != "" {
					m[f.Long] = true
				}
			}
			upstreamFlagsByCmd[path] = m
			indexUpstream(cmd.Children)
		}
	}
	indexUpstream(tree.Commands)

	globalFlags := map[string]bool{}
	for _, gf := range tree.GlobalFlags {
		if gf.Long != "" {
			globalFlags[gf.Long] = true
		}
	}

	var documented, undocumented int
	for path, class := range upstreamCommandClassifications {
		if class.Status != statusImplemented {
			continue
		}
		cobraCmd, ok := cobraTree[path]
		if !ok {
			continue
		}

		upFlags := upstreamFlagsByCmd[path]

		segments := strings.Split(path, "/")
		extFlags := map[string]bool{}
		keysToTry := []string{
			segments[len(segments)-1],
			strings.Join(segments, " "),
			path,
		}
		if len(segments) > 2 {
			keysToTry = append(keysToTry, strings.Join(segments[len(segments)-2:], " "))
		}
		for _, tryKey := range keysToTry {
			for k, v := range extensionFlags[tryKey] {
				extFlags[k] = v
			}
		}

		cobraCmd.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if f.Name == "help" {
				return
			}
			if globalFlags[f.Name] || persistentOnly[f.Name] {
				documented++
				return
			}
			if upFlags[f.Name] {
				documented++
				return
			}
			if extFlags[f.Name] {
				documented++
				return
			}
			t.Errorf("command %q: cobra flag --%s not found in upstream JSON or extensions — add to openshellctl_extensions.json or remove it", path, f.Name)
			undocumented++
		})
	}
	t.Logf("Reverse flag parity: %d documented, %d undocumented", documented, undocumented)
}

// TestExtensionKeys_ValidPaths verifies that every key in the "subcommands"
// section of openshellctl_extensions.json is a slash-separated path that
// corresponds to a real cobra command.
func TestExtensionKeys_ValidPaths(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	data, err := os.ReadFile("../../hack/parity/openshellctl_extensions.json")
	if err != nil {
		t.Fatalf("reading openshellctl_extensions.json: %v", err)
	}
	var raw struct {
		Subcommands map[string]json.RawMessage `json:"subcommands"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("parsing openshellctl_extensions.json: %v", err)
	}

	for key := range raw.Subcommands {
		if strings.Contains(key, " ") {
			t.Errorf("subcommands key %q contains a space — use slash-separated paths", key)
		}
		if _, ok := cobraTree[key]; !ok {
			t.Errorf("subcommands key %q is not a valid cobra command path", key)
		}
	}
}

// TestParityTree_NoStaleKnownFlagGaps ensures every knownFlagGaps entry is
// still a real gap. Flags that have been implemented, removed upstream, or
// whose command is no longer classified as implemented must be cleaned up.
func TestParityTree_NoStaleKnownFlagGaps(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	globalFlags := map[string]bool{}
	for _, gf := range tree.GlobalFlags {
		if gf.Long != "" {
			globalFlags[gf.Long] = true
		}
	}

	for cmdPath, flags := range knownFlagGaps {
		for flagLong, cardID := range flags {
			reason := staleFlagGapReason(cmdPath, flagLong, upstreamCommandClassifications, tree.Commands, cobraTree, globalFlags)
			if reason != "" {
				t.Errorf("knownFlagGaps[%q][%q] (card %s) is stale: %s — remove it", cmdPath, flagLong, cardID, reason)
			}
		}
	}
}

// TestParityTree_NoStaleKnownDefaultGaps ensures every knownDefaultGaps entry
// still corresponds to a real upstream default mismatch on an implemented
// command.
func TestParityTree_NoStaleKnownDefaultGaps(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	globalFlags := map[string]bool{}
	for _, gf := range tree.GlobalFlags {
		if gf.Long != "" {
			globalFlags[gf.Long] = true
		}
	}

	for key, cardID := range knownDefaultGaps {
		parts := strings.Split(key, "/")
		flagLong := parts[len(parts)-1]
		cmdPath := strings.Join(parts[:len(parts)-1], "/")

		class, ok := upstreamCommandClassifications[cmdPath]
		if !ok {
			t.Errorf("knownDefaultGaps[%q] (card %s): command path not classified — stale entry", key, cardID)
			continue
		}
		if class.Status != statusImplemented {
			t.Errorf("knownDefaultGaps[%q] (card %s): command not classified as implemented — stale entry", key, cardID)
			continue
		}

		upstream := findUpstreamLeaf(tree.Commands, cmdPath)
		if upstream == nil {
			t.Errorf("knownDefaultGaps[%q] (card %s): command not found in upstream tree — stale entry", key, cardID)
			continue
		}

		var upstreamDefault string
		found := false
		for _, uf := range upstream.Flags {
			if uf.Long == flagLong {
				found = true
				upstreamDefault = uf.Default
				break
			}
		}
		if !found {
			t.Errorf("knownDefaultGaps[%q] (card %s): flag not found in upstream command — stale entry", key, cardID)
			continue
		}

		cobraCmd, ok := cobraTree[cmdPath]
		if !ok {
			t.Errorf("knownDefaultGaps[%q] (card %s): command not in cobra tree — stale entry", key, cardID)
			continue
		}
		f := cobraCmd.Flags().Lookup(flagLong)
		if f == nil {
			continue
		}
		if defaultsEquivalent(upstreamDefault, f.DefValue) {
			t.Errorf("knownDefaultGaps[%q] (card %s): defaults now match (upstream=%q, cobra=%q) — remove from gap map", key, cardID, upstreamDefault, f.DefValue)
		}
	}
}

// TestParityTree_NoStaleKnownShortFlagGaps ensures every knownShortFlagGaps
// entry still corresponds to a real upstream short-flag mismatch on an
// implemented command.
func TestParityTree_NoStaleKnownShortFlagGaps(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	globalFlags := map[string]bool{}
	for _, gf := range tree.GlobalFlags {
		if gf.Long != "" {
			globalFlags[gf.Long] = true
		}
	}

	for key, cardID := range knownShortFlagGaps {
		parts := strings.Split(key, "/")
		flagLong := parts[len(parts)-1]
		cmdPath := strings.Join(parts[:len(parts)-1], "/")

		class, ok := upstreamCommandClassifications[cmdPath]
		if !ok {
			t.Errorf("knownShortFlagGaps[%q] (card %s): command path not classified — stale entry", key, cardID)
			continue
		}
		if class.Status != statusImplemented {
			t.Errorf("knownShortFlagGaps[%q] (card %s): command not classified as implemented — stale entry", key, cardID)
			continue
		}

		upstream := findUpstreamLeaf(tree.Commands, cmdPath)
		if upstream == nil {
			t.Errorf("knownShortFlagGaps[%q] (card %s): command not found in upstream tree — stale entry", key, cardID)
			continue
		}

		var upstreamShort string
		found := false
		for _, uf := range upstream.Flags {
			if uf.Long == flagLong {
				found = true
				upstreamShort = uf.Short
				break
			}
		}
		if !found {
			t.Errorf("knownShortFlagGaps[%q] (card %s): flag not found in upstream command — stale entry", key, cardID)
			continue
		}

		cobraCmd, ok := cobraTree[cmdPath]
		if !ok {
			t.Errorf("knownShortFlagGaps[%q] (card %s): command not in cobra tree — stale entry", key, cardID)
			continue
		}
		f := cobraCmd.Flags().Lookup(flagLong)
		if f == nil {
			continue
		}
		if f.Shorthand == upstreamShort {
			t.Errorf("knownShortFlagGaps[%q] (card %s): shorts now match (%q) — remove from gap map", key, cardID, upstreamShort)
		}
	}
}
