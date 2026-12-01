package cli

import (
	"strings"
	"testing"

	"github.com/spf13/viper"

	"github.com/openshift-online/openshellctl/internal/parity"
)

// TestParityTree_ImplementedFlagConflicts checks that upstream conflicts_with
// relationships on implemented commands are either enforced via cobra
// annotations or tracked in knownConflictGaps.
func TestParityTree_ImplementedFlagConflicts(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	var enforced, known, unknown int
	for path, class := range upstreamCommandClassifications {
		if class.Status != statusImplemented {
			continue
		}
		upstream := findUpstreamLeaf(tree.Commands, path)
		if upstream == nil {
			continue
		}
		for _, uf := range upstream.Flags {
			if uf.Hidden || len(uf.ConflictsWith) == 0 {
				continue
			}
			key := path + "/" + uf.Long
			status := classifyUpstreamDeclaration(
				path, uf.Long, uf.ConflictsWith,
				"cobra_annotation_mutually_exclusive",
				cobraTree, knownConflictGaps, enforcedConflicts, nil,
			)
			switch status {
			case "enforced":
				enforced++
			case "known_gap":
				cardID := knownConflictGaps[key]
				t.Logf("command %q flag --%s: upstream conflicts_with %v (tracked by %s)", path, uf.Long, uf.ConflictsWith, cardID)
				known++
			default:
				t.Errorf("command %q flag --%s: upstream conflicts_with %v — add to knownConflictGaps or enforce it", path, uf.Long, uf.ConflictsWith)
				unknown++
			}
		}
	}
	t.Logf("Conflict parity: %d enforced, %d known gaps, %d unknown gaps", enforced, known, unknown)
}

// TestParityTree_ImplementedFlagRequires checks that upstream requires
// relationships on implemented commands are either enforced via cobra
// annotations or tracked in knownRequiresGaps.
func TestParityTree_ImplementedFlagRequires(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	var enforced, known, unknown int
	for path, class := range upstreamCommandClassifications {
		if class.Status != statusImplemented {
			continue
		}
		upstream := findUpstreamLeaf(tree.Commands, path)
		if upstream == nil {
			continue
		}
		allReqs := map[string][]string{}
		for _, uf := range upstream.Flags {
			if len(uf.Requires) > 0 {
				allReqs[uf.Long] = uf.Requires
			}
		}
		for _, uf := range upstream.Flags {
			if uf.Hidden || len(uf.Requires) == 0 {
				continue
			}
			key := path + "/" + uf.Long
			status := classifyUpstreamDeclaration(
				path, uf.Long, uf.Requires,
				"cobra_annotation_required_if_others_set",
				cobraTree, knownRequiresGaps, enforcedRequires, allReqs,
			)
			switch status {
			case "enforced":
				enforced++
			case "known_gap":
				cardID := knownRequiresGaps[key]
				t.Logf("command %q flag --%s: upstream requires %v (tracked by %s)", path, uf.Long, uf.Requires, cardID)
				known++
			default:
				t.Errorf("command %q flag --%s: upstream requires %v — add to knownRequiresGaps or enforce it", path, uf.Long, uf.Requires)
				unknown++
			}
		}
	}
	t.Logf("Requires parity: %d enforced, %d known gaps, %d unknown gaps", enforced, known, unknown)
}

// TestParityTree_ImplementedCommandPositionals checks that upstream positional
// arguments are present on implemented cobra commands.
func TestParityTree_ImplementedCommandPositionals(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	var matched, known, unknown int
	for path, class := range upstreamCommandClassifications {
		if class.Status != statusImplemented {
			continue
		}
		upstream := findUpstreamLeaf(tree.Commands, path)
		if upstream == nil || len(upstream.Positionals) == 0 {
			continue
		}
		cobraCmd, ok := cobraTree[path]
		if !ok {
			continue
		}
		reason := checkArgsValidator(cobraCmd, upstream.Positionals)
		if reason == "" {
			matched++
			continue
		}
		if cardID, ok := knownPositionalGaps[path]; ok {
			t.Logf("command %q: %s (tracked by %s)", path, reason, cardID)
			known++
		} else {
			t.Errorf("command %q: %s — add to knownPositionalGaps or implement it", path, reason)
			unknown++
		}
	}
	t.Logf("Positional parity: %d validated, %d known gaps, %d unknown gaps", matched, known, unknown)
}

// TestParityTree_ImplementedArgGroups checks that upstream arg groups on
// implemented commands are either enforced via cobra annotations or tracked
// in knownArgGroupGaps.
func TestParityTree_ImplementedArgGroups(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	var enforced, known, unknown int
	var checkGroups func(cmds []upstreamTreeCmd)
	checkGroups = func(cmds []upstreamTreeCmd) {
		for _, cmd := range cmds {
			path := strings.Join(cmd.Path, "/")
			class, ok := upstreamCommandClassifications[path]
			if !ok || class.Status != statusImplemented {
				checkGroups(cmd.Children)
				continue
			}
			for _, ag := range cmd.ArgGroups {
				status := classifyArgGroup(path, ag, cobraTree, knownArgGroupGaps)
				switch status {
				case "enforced":
					enforced++
				case "known_gap":
					cardID := knownArgGroupGaps[path+"/"+ag.Name]
					t.Logf("command %q arg_group %q: not yet enforced (tracked by %s)", path, ag.Name, cardID)
					known++
				default:
					t.Errorf("command %q arg_group %q: not enforced — add to knownArgGroupGaps or enforce it", path, ag.Name)
					unknown++
				}
			}
			checkGroups(cmd.Children)
		}
	}
	checkGroups(tree.Commands)
	t.Logf("ArgGroup parity: %d enforced, %d known gaps, %d unknown gaps", enforced, known, unknown)
}

// TestParityTree_NoStaleKnownConflictGaps ensures every knownConflictGaps
// entry still corresponds to a real upstream conflicts_with declaration on
// an implemented command and has not been enforced.
func TestParityTree_NoStaleKnownConflictGaps(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	for key, cardID := range knownConflictGaps {
		parts := strings.Split(key, "/")
		flagLong := parts[len(parts)-1]
		cmdPath := strings.Join(parts[:len(parts)-1], "/")

		class, ok := upstreamCommandClassifications[cmdPath]
		if !ok {
			t.Errorf("knownConflictGaps[%q] (card %s): command path not classified — stale entry", key, cardID)
			continue
		}
		if class.Status != statusImplemented {
			t.Errorf("knownConflictGaps[%q] (card %s): command not classified as implemented — stale entry", key, cardID)
			continue
		}

		upstream := findUpstreamLeaf(tree.Commands, cmdPath)
		if upstream == nil {
			t.Errorf("knownConflictGaps[%q] (card %s): command not found in upstream tree — stale entry", key, cardID)
			continue
		}

		var conflictsWith []string
		found := false
		for _, uf := range upstream.Flags {
			if uf.Long == flagLong {
				found = true
				conflictsWith = uf.ConflictsWith
				break
			}
		}
		if !found {
			t.Errorf("knownConflictGaps[%q] (card %s): flag not found in upstream command — stale entry", key, cardID)
			continue
		}
		if len(conflictsWith) == 0 {
			t.Errorf("knownConflictGaps[%q] (card %s): upstream flag no longer declares conflicts_with — stale entry", key, cardID)
			continue
		}

		status := classifyUpstreamDeclaration(
			cmdPath, flagLong, conflictsWith,
			"cobra_annotation_mutually_exclusive",
			cobraTree, nil, enforcedConflicts, nil,
		)
		if status == "enforced" {
			t.Errorf("knownConflictGaps[%q] (card %s): conflict now enforced — remove from gap map", key, cardID)
		}
	}
}

// TestParityTree_NoStaleKnownRequiresGaps ensures every knownRequiresGaps
// entry still corresponds to a real upstream requires declaration on an
// implemented command and has not been enforced.
func TestParityTree_NoStaleKnownRequiresGaps(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	for key, cardID := range knownRequiresGaps {
		parts := strings.Split(key, "/")
		flagLong := parts[len(parts)-1]
		cmdPath := strings.Join(parts[:len(parts)-1], "/")

		class, ok := upstreamCommandClassifications[cmdPath]
		if !ok {
			t.Errorf("knownRequiresGaps[%q] (card %s): command path not classified — stale entry", key, cardID)
			continue
		}
		if class.Status != statusImplemented {
			t.Errorf("knownRequiresGaps[%q] (card %s): command not classified as implemented — stale entry", key, cardID)
			continue
		}

		upstream := findUpstreamLeaf(tree.Commands, cmdPath)
		if upstream == nil {
			t.Errorf("knownRequiresGaps[%q] (card %s): command not found in upstream tree — stale entry", key, cardID)
			continue
		}

		var requires []string
		found := false
		for _, uf := range upstream.Flags {
			if uf.Long == flagLong {
				found = true
				requires = uf.Requires
				break
			}
		}
		if !found {
			t.Errorf("knownRequiresGaps[%q] (card %s): flag not found in upstream command — stale entry", key, cardID)
			continue
		}
		if len(requires) == 0 {
			t.Errorf("knownRequiresGaps[%q] (card %s): upstream flag no longer declares requires — stale entry", key, cardID)
			continue
		}

		allReqs := map[string][]string{}
		for _, uf := range upstream.Flags {
			if len(uf.Requires) > 0 {
				allReqs[uf.Long] = uf.Requires
			}
		}
		status := classifyUpstreamDeclaration(
			cmdPath, flagLong, requires,
			"cobra_annotation_required_if_others_set",
			cobraTree, nil, enforcedRequires, allReqs,
		)
		if status == "enforced" {
			t.Errorf("knownRequiresGaps[%q] (card %s): requires now enforced — remove from gap map", key, cardID)
		}
	}
}

// TestParityTree_NoStaleKnownArgGroupGaps ensures every knownArgGroupGaps
// entry is still a real gap.
func TestParityTree_NoStaleKnownArgGroupGaps(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	for key, cardID := range knownArgGroupGaps {
		parts := strings.Split(key, "/")
		groupName := parts[len(parts)-1]
		cmdPath := strings.Join(parts[:len(parts)-1], "/")

		class, ok := upstreamCommandClassifications[cmdPath]
		if !ok {
			t.Errorf("knownArgGroupGaps[%q] (card %s): command path not classified — stale entry", key, cardID)
			continue
		}
		if class.Status != statusImplemented {
			t.Errorf("knownArgGroupGaps[%q] (card %s): command not classified as implemented — stale entry", key, cardID)
			continue
		}

		upstream := findUpstreamLeaf(tree.Commands, cmdPath)
		if upstream == nil {
			t.Errorf("knownArgGroupGaps[%q] (card %s): command not found in upstream — stale entry", key, cardID)
			continue
		}

		var ag *parity.ArgGroup
		for i := range upstream.ArgGroups {
			if upstream.ArgGroups[i].Name == groupName {
				ag = &upstream.ArgGroups[i]
				break
			}
		}
		if ag == nil {
			t.Errorf("knownArgGroupGaps[%q] (card %s): group not found in upstream — stale entry", key, cardID)
			continue
		}

		status := classifyArgGroup(cmdPath, *ag, cobraTree, nil)
		if status == "enforced" {
			t.Errorf("knownArgGroupGaps[%q] (card %s): group now enforced — remove from gap map", key, cardID)
		}
	}
}

// TestParityTree_NoStaleKnownPositionalGaps ensures every knownPositionalGaps
// entry still corresponds to a command whose upstream positionals are not
// validated by cobra.
func TestParityTree_NoStaleKnownPositionalGaps(t *testing.T) {
	tree := loadUpstreamTree(t)
	viper.Reset()
	t.Cleanup(viper.Reset)
	root := NewRootCommand()
	cobraTree := collectCobraTree(root)

	for cmdPath, cardID := range knownPositionalGaps {
		class, ok := upstreamCommandClassifications[cmdPath]
		if !ok {
			t.Errorf("knownPositionalGaps[%q] (card %s): command path not classified — stale entry", cmdPath, cardID)
			continue
		}
		if class.Status != statusImplemented {
			t.Errorf("knownPositionalGaps[%q] (card %s): command not classified as implemented — stale entry", cmdPath, cardID)
			continue
		}

		upstream := findUpstreamLeaf(tree.Commands, cmdPath)
		if upstream == nil {
			t.Errorf("knownPositionalGaps[%q] (card %s): command not found in upstream tree — stale entry", cmdPath, cardID)
			continue
		}
		if len(upstream.Positionals) == 0 {
			t.Errorf("knownPositionalGaps[%q] (card %s): upstream command has no positionals — stale entry", cmdPath, cardID)
			continue
		}

		cobraCmd, ok := cobraTree[cmdPath]
		if !ok {
			t.Errorf("knownPositionalGaps[%q] (card %s): command not in cobra tree — stale entry", cmdPath, cardID)
			continue
		}
		if reason := checkArgsValidator(cobraCmd, upstream.Positionals); reason == "" {
			t.Errorf("knownPositionalGaps[%q] (card %s): positionals now correctly validated — remove from gap map", cmdPath, cardID)
		}
	}
}
