package cli

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	pflag "github.com/spf13/pflag"

	"github.com/openshift-online/openshellctl/internal/parity"
)

func loadUpstreamTree(t *testing.T) upstreamCLITree {
	t.Helper()
	data, err := os.ReadFile("../../hack/parity/upstream_cli_v0.1.10.json")
	if err != nil {
		t.Fatalf("upstream CLI JSON not found (run: go run ./hack/parity/extract/ --tag v0.1.10 /path/to/main.rs > hack/parity/upstream_cli_v0.1.10.json): %v", err)
	}
	var tree upstreamCLITree
	if err := json.Unmarshal(data, &tree); err != nil {
		t.Fatalf("parsing upstream CLI JSON: %v", err)
	}
	return tree
}

// flattenLeaves recursively collects all leaf commands (commands with no children).
func flattenLeaves(cmds []upstreamTreeCmd) []upstreamTreeCmd {
	var leaves []upstreamTreeCmd
	for _, cmd := range cmds {
		if len(cmd.Children) > 0 {
			leaves = append(leaves, flattenLeaves(cmd.Children)...)
		} else {
			leaves = append(leaves, cmd)
		}
	}
	return leaves
}

// collectCobraTree walks the cobra command tree and returns a map of
// "parent/child/leaf" path -> *cobra.Command for all commands.
func collectCobraTree(root *cobra.Command) map[string]*cobra.Command {
	tree := map[string]*cobra.Command{}
	var walk func(cmd *cobra.Command, path string)
	walk = func(cmd *cobra.Command, path string) {
		for _, child := range cmd.Commands() {
			childPath := child.Name()
			if path != "" {
				childPath = path + "/" + child.Name()
			}
			tree[childPath] = child
			walk(child, childPath)
		}
	}
	walk(root, "")
	return tree
}

// findUpstreamLeaf returns the upstream command at the given path, or nil.
func findUpstreamLeaf(cmds []upstreamTreeCmd, target string) *upstreamTreeCmd {
	for i, cmd := range cmds {
		if strings.Join(cmd.Path, "/") == target {
			return &cmds[i]
		}
		if found := findUpstreamLeaf(cmd.Children, target); found != nil {
			return found
		}
	}
	return nil
}

func loadExtensionCommands(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile("../../hack/parity/openshellctl_extensions.json")
	if err != nil {
		t.Fatalf("reading openshellctl_extensions.json: %v", err)
	}
	var doc extensionsDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatalf("parsing openshellctl_extensions.json: %v", err)
	}
	m := make(map[string]bool, len(doc.ExtensionCommands))
	for _, p := range doc.ExtensionCommands {
		m[p] = true
	}
	if len(m) == 0 {
		t.Fatal("openshellctl_extensions.json has empty extension_commands list")
	}
	return m
}

// extensionFlagsFor returns the extension flag set for exactly the given
// command path. No bare-segment fallback, no space-separated form.
func extensionFlagsFor(path string, byCommand map[string]map[string]bool) map[string]bool {
	return byCommand[path]
}

// parseExtensionSubcommands parses the "subcommands" section of the
// extensions JSON and returns a map of command-path → set of extension flag
// long names. A malformed entry causes an error naming the offending key.
func parseExtensionSubcommands(data []byte) (map[string]map[string]bool, error) {
	var raw struct {
		Subcommands map[string]json.RawMessage `json:"subcommands"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing document: %w", err)
	}
	result := make(map[string]map[string]bool, len(raw.Subcommands))
	for cmd, flagsJSON := range raw.Subcommands {
		var entries []struct {
			Long string `json:"long"`
		}
		if err := json.Unmarshal(flagsJSON, &entries); err != nil {
			return nil, fmt.Errorf("subcommands key %q: %w", cmd, err)
		}
		m := make(map[string]bool, len(entries))
		for _, e := range entries {
			m[e.Long] = true
		}
		result[cmd] = m
	}
	return result, nil
}

// loadExtensionFlagsByCommand returns a map of "command-path" → set of
// extension flag long names from the openshellctl_extensions.json
// "subcommands" and "persistent_flags" sections.
func loadExtensionFlagsByCommand(t *testing.T) map[string]map[string]bool {
	t.Helper()
	data, err := os.ReadFile("../../hack/parity/openshellctl_extensions.json")
	if err != nil {
		t.Fatalf("reading openshellctl_extensions.json: %v", err)
	}
	var raw struct {
		PersistentFlags struct {
			OpenshellctlOnly []struct {
				Long string `json:"long"`
			} `json:"openshellctl_only"`
		} `json:"persistent_flags"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("parsing openshellctl_extensions.json: %v", err)
	}

	result, err := parseExtensionSubcommands(data)
	if err != nil {
		t.Fatalf("parsing extension subcommands: %v", err)
	}

	persistentOnly := make(map[string]bool, len(raw.PersistentFlags.OpenshellctlOnly))
	for _, pf := range raw.PersistentFlags.OpenshellctlOnly {
		persistentOnly[pf.Long] = true
	}
	result["__persistent__"] = persistentOnly

	return result
}

// staleFlagGapReason returns a non-empty reason if a knownFlagGaps entry is
// stale: the command is not classified as implemented, the flag does not exist
// upstream, or cobra now registers the flag. Pure function for table-testing.
func staleFlagGapReason(
	cmdPath, flagLong string,
	classifications map[string]commandClassification,
	upstreamCmds []upstreamTreeCmd,
	cobraTree map[string]*cobra.Command,
	globalFlags map[string]bool,
) string {
	class, ok := classifications[cmdPath]
	if !ok {
		return "command path not classified"
	}
	if class.Status != statusImplemented {
		return "command not classified as implemented"
	}

	if globalFlags[flagLong] {
		return "flag is an upstream global flag"
	}

	upstream := findUpstreamLeaf(upstreamCmds, cmdPath)
	if upstream == nil {
		return "command not found in upstream tree"
	}

	found := false
	hidden := false
	for _, uf := range upstream.Flags {
		if uf.Long == flagLong {
			found = true
			hidden = uf.Hidden
			break
		}
	}
	if !found {
		return "flag not found in upstream command"
	}
	if hidden {
		return "flag is hidden upstream (parity tests skip hidden flags)"
	}

	cobraCmd, ok := cobraTree[cmdPath]
	if !ok {
		return "command not in cobra tree"
	}
	if cobraCmd.Flags().Lookup(flagLong) != nil || cobraCmd.InheritedFlags().Lookup(flagLong) != nil {
		return "flag now registered in cobra (gap closed)"
	}

	return ""
}

// defaultsEquivalent returns true if the upstream and cobra defaults are
// semantically equal. It handles the case where a cobra slice flag default
// is "[x]" and the upstream default is "x".
func defaultsEquivalent(upstream, cobraDefault string) bool {
	if upstream == cobraDefault {
		return true
	}
	if len(cobraDefault) >= 3 && cobraDefault[0] == '[' && cobraDefault[len(cobraDefault)-1] == ']' {
		inner := cobraDefault[1 : len(cobraDefault)-1]
		if inner == upstream {
			return true
		}
	}
	return false
}

// checkArgsValidator tests a cobra Args validator against upstream positional
// expectations. It returns "" if the validator correctly accepts/rejects
// the expected argument counts, or a mismatch reason.
func checkArgsValidator(cmd *cobra.Command, positionals []parity.Positional) string {
	if cmd.Args == nil && cmd.ValidArgsFunction == nil {
		return "no Args validator"
	}
	if cmd.Args == nil {
		return ""
	}

	requiredCount := 0
	variadic := false
	for _, p := range positionals {
		if p.Required {
			requiredCount++
		}
		if p.Last || p.NumArgs != "" || strings.Contains(p.Type, "Vec<") {
			variadic = true
		}
	}
	totalCount := len(positionals)

	testCmd := &cobra.Command{Use: cmd.Use}

	tooFew := requiredCount - 1
	if tooFew < 0 {
		tooFew = 0
	}
	exact := totalCount
	if exact < 1 {
		exact = 1
	}
	tooMany := totalCount + 2

	if requiredCount > 0 && tooFew < requiredCount {
		args := make([]string, tooFew)
		for i := range args {
			args[i] = "arg"
		}
		if err := cmd.Args(testCmd, args); err == nil {
			return fmt.Sprintf("accepted %d args (too few, need %d required)", tooFew, requiredCount)
		}
	}

	exactArgs := make([]string, exact)
	for i := range exactArgs {
		exactArgs[i] = "arg"
	}
	if err := cmd.Args(testCmd, exactArgs); err != nil {
		return fmt.Sprintf("rejected %d args (expected acceptance): %v", exact, err)
	}

	if !variadic {
		manyArgs := make([]string, tooMany)
		for i := range manyArgs {
			manyArgs[i] = "arg"
		}
		if err := cmd.Args(testCmd, manyArgs); err == nil {
			return fmt.Sprintf("accepted %d args (too many, non-variadic with %d positionals)", tooMany, totalCount)
		}
	}

	return ""
}

// classifyUpstreamDeclaration decides whether a single upstream
// conflicts_with or requires declaration is enforced, a known gap, or
// unknown. It is a pure function for table-testing.
//
// relatedFlags uses upstream (clap) naming: underscores for multi-word
// flags. The function converts to cobra-style hyphens when checking
// annotations.
//
// allUpstreamRequires (optional) maps flag long names to their requires
// lists for the same command. When annotationKey is the required-together
// key, a one-directional upstream requires (A→B but no B→A) must not
// count as enforced by cobra's bidirectional annotation.
func classifyUpstreamDeclaration(
	cmdPath, flagLong string,
	relatedFlags []string,
	annotationKey string,
	cobraTree map[string]*cobra.Command,
	knownGaps map[string]string,
	enforcedMap map[string]string,
	allUpstreamRequires map[string][]string,
) string {
	key := cmdPath + "/" + flagLong

	if _, ok := enforcedMap[key]; ok {
		return "enforced"
	}

	if cobraCmd, ok := cobraTree[cmdPath]; ok {
		f := cobraCmd.Flags().Lookup(flagLong)
		if f == nil {
			if inh := cobraCmd.InheritedFlags(); inh != nil {
				f = inh.Lookup(flagLong)
			}
		}
		if f != nil {
			if groups, ok := f.Annotations[annotationKey]; ok && len(groups) > 0 {
				isBidirectional := annotationKey == "cobra_annotation_required_if_others_set"
				if isBidirectional && allUpstreamRequires != nil {
					for _, rel := range relatedFlags {
						relKebab := strings.ReplaceAll(rel, "_", "-")
						reverseReqs := allUpstreamRequires[relKebab]
						hasReverse := false
						for _, rr := range reverseReqs {
							if strings.ReplaceAll(rr, "_", "-") == flagLong {
								hasReverse = true
								break
							}
						}
						if !hasReverse {
							if _, ok := knownGaps[key]; ok {
								return "known_gap"
							}
							return "unknown"
						}
					}
				}

				allCovered := true
				for _, rel := range relatedFlags {
					cobraRel := strings.ReplaceAll(rel, "_", "-")
					covered := false
					for _, group := range groups {
						for _, name := range strings.Split(group, " ") {
							if name == cobraRel {
								covered = true
								break
							}
						}
						if covered {
							break
						}
					}
					if !covered {
						allCovered = false
						break
					}
				}
				if allCovered {
					return "enforced"
				}
			}
		}
	}

	if _, ok := knownGaps[key]; ok {
		return "known_gap"
	}

	return "unknown"
}

// argGroupMemberFlag looks up the cobra flag for an upstream member name,
// converting underscores to hyphens. Returns nil if the flag does not exist.
func argGroupMemberFlag(cmd *cobra.Command, upstreamName string) *pflag.Flag {
	return cmd.Flags().Lookup(strings.ReplaceAll(upstreamName, "_", "-"))
}

// argGroupCoveredBy reports whether a single cobra annotation key contains a
// group string that includes every member of the upstream arg group. Each
// member flag must exist on the command and carry an annotation entry whose
// space-separated names are a superset of the upstream members (in
// hyphen-case).
func argGroupCoveredBy(cmd *cobra.Command, members []string, annotationKey string) bool {
	kebabMembers := make([]string, len(members))
	for i, m := range members {
		kebabMembers[i] = strings.ReplaceAll(m, "_", "-")
	}

	for _, km := range kebabMembers {
		f := cmd.Flags().Lookup(km)
		if f == nil {
			return false
		}
		groups, ok := f.Annotations[annotationKey]
		if !ok {
			return false
		}
		found := false
		for _, g := range groups {
			names := strings.Split(g, " ")
			if slices.Contains(names, km) && containsAll(names, kebabMembers) {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func containsAll(haystack, needles []string) bool {
	for _, n := range needles {
		if !slices.Contains(haystack, n) {
			return false
		}
	}
	return true
}

// classifyArgGroup decides whether a single upstream arg group is enforced,
// a known gap, or unknown. Pure function for table-testing.
func classifyArgGroup(
	cmdPath string,
	ag parity.ArgGroup,
	cobraTree map[string]*cobra.Command,
	knownGaps map[string]string,
) string {
	key := cmdPath + "/" + ag.Name
	cobraCmd, ok := cobraTree[cmdPath]
	if !ok {
		if _, ok := knownGaps[key]; ok {
			return "known_gap"
		}
		return "unknown"
	}

	for _, member := range ag.Args {
		if argGroupMemberFlag(cobraCmd, member) == nil {
			if _, ok := knownGaps[key]; ok {
				return "known_gap"
			}
			return "unknown"
		}
	}

	enforced := false
	switch {
	case ag.Required && !ag.Multiple:
		enforced = argGroupCoveredBy(cobraCmd, ag.Args, "cobra_annotation_one_required") &&
			argGroupCoveredBy(cobraCmd, ag.Args, "cobra_annotation_mutually_exclusive")
	case ag.Required && ag.Multiple:
		enforced = argGroupCoveredBy(cobraCmd, ag.Args, "cobra_annotation_one_required")
	case !ag.Required && !ag.Multiple:
		enforced = argGroupCoveredBy(cobraCmd, ag.Args, "cobra_annotation_mutually_exclusive")
	default:
		enforced = true
	}

	if enforced {
		return "enforced"
	}
	if _, ok := knownGaps[key]; ok {
		return "known_gap"
	}
	return "unknown"
}

// --- Unit tests for pure helpers ---

// TestStaleFlagGapReason_Unit exercises the pure staleFlagGapReason function
// with synthetic inputs.
func TestStaleFlagGapReason_Unit(t *testing.T) {
	classifications := map[string]commandClassification{
		"sandbox/create":  {Status: statusImplemented},
		"sandbox/delete":  {Status: statusImplemented},
		"sandbox/resume":  {Status: statusUnimplemented, CardID: "MCS-1638"},
		"sandbox/orphan":  {Status: statusImplemented},
		"sandbox/nocobra": {Status: statusImplemented},
	}

	upstreamCmds := []upstreamTreeCmd{
		{
			Path: []string{"sandbox", "create"},
			Name: "create",
			Flags: []upstreamTreeFlag{
				{Long: "name"},
				{Long: "template"},
				{Long: "verbose"},
				{Long: "keep", Hidden: true},
			},
		},
		{
			Path: []string{"sandbox", "delete"},
			Name: "delete",
			Flags: []upstreamTreeFlag{
				{Long: "force"},
			},
		},
		{
			Path: []string{"sandbox", "nocobra"},
			Name: "nocobra",
			Flags: []upstreamTreeFlag{
				{Long: "flag"},
			},
		},
	}

	deleteCmd := &cobra.Command{Use: "delete"}
	deleteCmd.Flags().Bool("force", false, "")

	cobraTree := map[string]*cobra.Command{
		"sandbox/create": {Use: "create"},
		"sandbox/delete": deleteCmd,
	}

	globalFlags := map[string]bool{
		"verbose": true,
	}

	tests := []struct {
		name     string
		cmdPath  string
		flagLong string
		wantMsg  string
	}{
		{
			name:     "valid gap",
			cmdPath:  "sandbox/create",
			flagLong: "template",
			wantMsg:  "",
		},
		{
			name:     "command not classified",
			cmdPath:  "sandbox/unknown",
			flagLong: "foo",
			wantMsg:  "command path not classified",
		},
		{
			name:     "command not implemented",
			cmdPath:  "sandbox/resume",
			flagLong: "foo",
			wantMsg:  "command not classified as implemented",
		},
		{
			name:     "flag not in upstream",
			cmdPath:  "sandbox/create",
			flagLong: "nonexistent-flag",
			wantMsg:  "flag not found in upstream command",
		},
		{
			name:     "flag now registered (gap closed)",
			cmdPath:  "sandbox/delete",
			flagLong: "force",
			wantMsg:  "flag now registered in cobra (gap closed)",
		},
		{
			name:     "flag is upstream global",
			cmdPath:  "sandbox/create",
			flagLong: "verbose",
			wantMsg:  "flag is an upstream global flag",
		},
		{
			name:     "command not found in upstream tree",
			cmdPath:  "sandbox/orphan",
			flagLong: "foo",
			wantMsg:  "command not found in upstream tree",
		},
		{
			name:     "command not in cobra tree",
			cmdPath:  "sandbox/nocobra",
			flagLong: "flag",
			wantMsg:  "command not in cobra tree",
		},
		{
			name:     "flag is hidden upstream",
			cmdPath:  "sandbox/create",
			flagLong: "keep",
			wantMsg:  "flag is hidden upstream (parity tests skip hidden flags)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := staleFlagGapReason(tt.cmdPath, tt.flagLong, classifications, upstreamCmds, cobraTree, globalFlags)
			if got != tt.wantMsg {
				t.Errorf("staleFlagGapReason(%q, %q) = %q, want %q", tt.cmdPath, tt.flagLong, got, tt.wantMsg)
			}
		})
	}
}

func TestDefaultsEquivalent(t *testing.T) {
	tests := []struct {
		upstream, cobra string
		want            bool
	}{
		{"table", "table", true},
		{"all", "[all]", true},
		{"all", "[all,none]", false},
		{"table", "", false},
		{"x", "[x]", true},
		{"", "", true},
	}
	for _, tt := range tests {
		got := defaultsEquivalent(tt.upstream, tt.cobra)
		if got != tt.want {
			t.Errorf("defaultsEquivalent(%q, %q) = %v, want %v", tt.upstream, tt.cobra, got, tt.want)
		}
	}
}

// TestCheckArgsValidator_Unit exercises the pure checkArgsValidator function.
func TestCheckArgsValidator_Unit(t *testing.T) {
	tests := []struct {
		name        string
		args        cobra.PositionalArgs
		positionals []parity.Positional
		wantOK      bool
	}{
		{
			name:        "NoArgs with upstream positionals → mismatch",
			args:        cobra.NoArgs,
			positionals: []parity.Positional{{Name: "name", Required: true}},
			wantOK:      false,
		},
		{
			name:        "ExactArgs(1) with 1 required → match",
			args:        cobra.ExactArgs(1),
			positionals: []parity.Positional{{Name: "name", Required: true}},
			wantOK:      true,
		},
		{
			name:        "MinimumNArgs(1) with variadic → match",
			args:        cobra.MinimumNArgs(1),
			positionals: []parity.Positional{{Name: "files", Required: true, Type: "Vec<String>"}},
			wantOK:      true,
		},
		{
			name:        "nil args → mismatch (no validator)",
			args:        nil,
			positionals: []parity.Positional{{Name: "name"}},
			wantOK:      false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := &cobra.Command{Use: "test", Args: tt.args}
			result := checkArgsValidator(cmd, tt.positionals)
			if tt.wantOK && result != "" {
				t.Errorf("expected match, got mismatch: %s", result)
			}
			if !tt.wantOK && result == "" {
				t.Error("expected mismatch, got match")
			}
		})
	}
}

// TestClassifyUpstreamDeclaration_Unit exercises the pure function with
// synthetic cobra commands and maps.
func TestClassifyUpstreamDeclaration_Unit(t *testing.T) {
	mutexCmd := &cobra.Command{Use: "list"}
	mutexCmd.Flags().Bool("ids", false, "")
	mutexCmd.Flags().Bool("names", false, "")
	mutexCmd.Flags().Bool("output", false, "")
	mutexCmd.MarkFlagsMutuallyExclusive("ids", "names", "output")

	reqCmd := &cobra.Command{Use: "add"}
	reqCmd.Flags().String("oidc-client-id", "", "")
	reqCmd.Flags().String("oidc-issuer", "", "")
	reqCmd.MarkFlagsRequiredTogether("oidc-client-id", "oidc-issuer")

	plainCmd := &cobra.Command{Use: "create"}
	plainCmd.Flags().String("template", "", "")

	cobraTree := map[string]*cobra.Command{
		"sandbox/list":   mutexCmd,
		"gateway/add":    reqCmd,
		"sandbox/create": plainCmd,
	}

	knownGaps := map[string]string{
		"sandbox/create/template": "MCS-1629",
	}

	enforcedMap := map[string]string{
		"sandbox/delete/force": "TestSandboxDeleteForce",
	}

	tests := []struct {
		name                string
		cmdPath             string
		flagLong            string
		relatedFlags        []string
		annotationKey       string
		allUpstreamRequires map[string][]string
		want                string
	}{
		{
			name:          "enforced via cobra mutually-exclusive annotation",
			cmdPath:       "sandbox/list",
			flagLong:      "ids",
			relatedFlags:  []string{"names", "output"},
			annotationKey: "cobra_annotation_mutually_exclusive",
			want:          "enforced",
		},
		{
			name:          "enforced via cobra required-together annotation",
			cmdPath:       "gateway/add",
			flagLong:      "oidc-client-id",
			relatedFlags:  []string{"oidc_issuer"},
			annotationKey: "cobra_annotation_required_if_others_set",
			want:          "enforced",
		},
		{
			name:          "enforced via explicit map",
			cmdPath:       "sandbox/delete",
			flagLong:      "force",
			relatedFlags:  []string{"name"},
			annotationKey: "cobra_annotation_mutually_exclusive",
			want:          "enforced",
		},
		{
			name:          "known gap",
			cmdPath:       "sandbox/create",
			flagLong:      "template",
			relatedFlags:  []string{"from"},
			annotationKey: "cobra_annotation_mutually_exclusive",
			want:          "known_gap",
		},
		{
			name:          "unknown declaration",
			cmdPath:       "sandbox/create",
			flagLong:      "upload",
			relatedFlags:  []string{"command"},
			annotationKey: "cobra_annotation_mutually_exclusive",
			want:          "unknown",
		},
		{
			name:          "flag not on cobra command",
			cmdPath:       "sandbox/list",
			flagLong:      "nonexistent",
			relatedFlags:  []string{"other"},
			annotationKey: "cobra_annotation_mutually_exclusive",
			want:          "unknown",
		},
		{
			name:          "command not in cobra tree",
			cmdPath:       "sandbox/nonexistent",
			flagLong:      "flag",
			relatedFlags:  []string{"other"},
			annotationKey: "cobra_annotation_mutually_exclusive",
			want:          "unknown",
		},
		{
			name:          "annotation present but related flag not covered",
			cmdPath:       "sandbox/list",
			flagLong:      "ids",
			relatedFlags:  []string{"names", "unknown-flag"},
			annotationKey: "cobra_annotation_mutually_exclusive",
			want:          "unknown",
		},
		{
			name:          "one-directional requires not enforced by bidirectional cobra",
			cmdPath:       "gateway/add",
			flagLong:      "oidc-client-id",
			relatedFlags:  []string{"oidc_issuer"},
			annotationKey: "cobra_annotation_required_if_others_set",
			allUpstreamRequires: map[string][]string{
				"oidc-client-id": {"oidc_issuer"},
			},
			want: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyUpstreamDeclaration(
				tt.cmdPath, tt.flagLong, tt.relatedFlags, tt.annotationKey,
				cobraTree, knownGaps, enforcedMap, tt.allUpstreamRequires,
			)
			if got != tt.want {
				t.Errorf("classifyUpstreamDeclaration(%q, %q) = %q, want %q",
					tt.cmdPath, tt.flagLong, got, tt.want)
			}
		})
	}
}

// TestEnforcedMaps_TestFunctionsExist verifies that every test function name
// referenced in enforcedConflicts and enforcedRequires actually exists in the
// internal/cli package test files.
func TestEnforcedMaps_TestFunctionsExist(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("reading directory: %v", err)
	}

	testFuncs := map[string]bool{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, entry.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", entry.Name(), err)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if strings.HasPrefix(fn.Name.Name, "Test") {
				testFuncs[fn.Name.Name] = true
			}
		}
	}

	for key, testName := range enforcedConflicts {
		if !testFuncs[testName] {
			t.Errorf("enforcedConflicts[%q] references test %q which does not exist in internal/cli", key, testName)
		}
	}
	for key, testName := range enforcedRequires {
		if !testFuncs[testName] {
			t.Errorf("enforcedRequires[%q] references test %q which does not exist in internal/cli", key, testName)
		}
	}
}

// TestExtensionFlagsFor exercises the pure extensionFlagsFor function: exact
// path match only, no bare-segment fallback, no space-separated keys.
func TestExtensionFlagsFor(t *testing.T) {
	byCommand := map[string]map[string]bool{
		"sandbox/create": {"file": true, "replace": true},
		"provider list":  {"limit": true},
	}

	tests := []struct {
		name string
		path string
		want map[string]bool
	}{
		{
			name: "exact path returns its flags",
			path: "sandbox/create",
			want: map[string]bool{"file": true, "replace": true},
		},
		{
			name: "different command same last segment returns nothing",
			path: "provider/create",
		},
		{
			name: "space-separated key not matched by slash path",
			path: "provider/list",
		},
		{
			name: "unknown path returns nil",
			path: "sandbox/unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extensionFlagsFor(tt.path, byCommand)
			if tt.want == nil {
				if len(got) > 0 {
					t.Errorf("extensionFlagsFor(%q) = %v, want nil/empty", tt.path, got)
				}
				return
			}
			if len(got) != len(tt.want) {
				t.Errorf("extensionFlagsFor(%q) has %d entries, want %d", tt.path, len(got), len(tt.want))
				return
			}
			for k := range tt.want {
				if !got[k] {
					t.Errorf("extensionFlagsFor(%q) missing key %q", tt.path, k)
				}
			}
		})
	}
}

// TestParseExtensionSubcommands exercises the pure parseExtensionSubcommands
// function: well-formed input returns a map, malformed entries return an error
// naming the offending key.
func TestParseExtensionSubcommands(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
		errKey  string
	}{
		{
			name:  "well-formed document",
			input: `{"subcommands": {"sandbox/create": [{"long": "file"}]}}`,
		},
		{
			name:    "malformed entry returns error naming the key",
			input:   `{"subcommands": {"sandbox/create": {"not": "a list"}}}`,
			wantErr: true,
			errKey:  "sandbox/create",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseExtensionSubcommands([]byte(tt.input))
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if !strings.Contains(err.Error(), tt.errKey) {
					t.Errorf("error %q does not name key %q", err, tt.errKey)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result == nil {
				t.Fatal("expected non-nil result")
			}
		})
	}
}

// TestClassifyArgGroup_Unit exercises classifyArgGroup with synthetic inputs.
func TestClassifyArgGroup_Unit(t *testing.T) {
	mutexCmd := &cobra.Command{Use: "create"}
	mutexCmd.Flags().Bool("from-gcloud-adc", false, "")
	mutexCmd.Flags().Bool("credential", false, "")
	mutexCmd.MarkFlagsMutuallyExclusive("from-gcloud-adc", "credential")

	// (a) required+exclusive with both annotations over all three members → enforced
	bothCmd := &cobra.Command{Use: "both"}
	bothCmd.Flags().Bool("alpha", false, "")
	bothCmd.Flags().Bool("beta", false, "")
	bothCmd.Flags().Bool("gamma", false, "")
	bothCmd.MarkFlagsOneRequired("alpha", "beta", "gamma")
	bothCmd.MarkFlagsMutuallyExclusive("alpha", "beta", "gamma")

	// (b) same group with only the one-required annotation → NOT enforced
	oneReqOnlyCmd := &cobra.Command{Use: "onereq"}
	oneReqOnlyCmd.Flags().Bool("alpha", false, "")
	oneReqOnlyCmd.Flags().Bool("beta", false, "")
	oneReqOnlyCmd.Flags().Bool("gamma", false, "")
	oneReqOnlyCmd.MarkFlagsOneRequired("alpha", "beta", "gamma")

	// (c) same group with only the mutually-exclusive annotation → NOT enforced
	mutexOnlyCmd := &cobra.Command{Use: "mutex"}
	mutexOnlyCmd.Flags().Bool("alpha", false, "")
	mutexOnlyCmd.Flags().Bool("beta", false, "")
	mutexOnlyCmd.Flags().Bool("gamma", false, "")
	mutexOnlyCmd.MarkFlagsMutuallyExclusive("alpha", "beta", "gamma")

	// (d) required, multiple with one-required over all members → enforced
	reqMultiCmd := &cobra.Command{Use: "reqmulti"}
	reqMultiCmd.Flags().Bool("alpha", false, "")
	reqMultiCmd.Flags().Bool("beta", false, "")
	reqMultiCmd.Flags().Bool("gamma", false, "")
	reqMultiCmd.MarkFlagsOneRequired("alpha", "beta", "gamma")

	// (e) required, multiple where one-required covers only two of three → NOT enforced
	reqMultiPartialCmd := &cobra.Command{Use: "reqmultipartial"}
	reqMultiPartialCmd.Flags().Bool("alpha", false, "")
	reqMultiPartialCmd.Flags().Bool("beta", false, "")
	reqMultiPartialCmd.Flags().Bool("gamma", false, "")
	reqMultiPartialCmd.MarkFlagsOneRequired("alpha", "beta")

	// (f) optional exclusive with mutually-exclusive over all members → enforced
	optExclCmd := &cobra.Command{Use: "optexcl"}
	optExclCmd.Flags().Bool("alpha", false, "")
	optExclCmd.Flags().Bool("beta", false, "")
	optExclCmd.Flags().Bool("gamma", false, "")
	optExclCmd.MarkFlagsMutuallyExclusive("alpha", "beta", "gamma")

	// (g) optional exclusive where members split across two separate groups → NOT enforced
	splitGroupCmd := &cobra.Command{Use: "splitgroup"}
	splitGroupCmd.Flags().Bool("alpha", false, "")
	splitGroupCmd.Flags().Bool("beta", false, "")
	splitGroupCmd.Flags().Bool("gamma", false, "")
	splitGroupCmd.MarkFlagsMutuallyExclusive("alpha", "beta")
	splitGroupCmd.MarkFlagsMutuallyExclusive("beta", "gamma")

	// (h) optional, multiple with all member flags present → enforced
	optMultiCmd := &cobra.Command{Use: "optmulti"}
	optMultiCmd.Flags().Bool("alpha", false, "")
	optMultiCmd.Flags().Bool("beta", false, "")
	optMultiCmd.Flags().Bool("gamma", false, "")

	// (i) optional, multiple with one member flag missing → NOT enforced
	optMultiMissingCmd := &cobra.Command{Use: "optmultimissing"}
	optMultiMissingCmd.Flags().Bool("alpha", false, "")
	optMultiMissingCmd.Flags().Bool("beta", false, "")

	// (j) underscore-to-hyphen matching
	underscoreCmd := &cobra.Command{Use: "underscore"}
	underscoreCmd.Flags().Bool("my-flag", false, "")
	underscoreCmd.Flags().Bool("your-flag", false, "")
	underscoreCmd.MarkFlagsMutuallyExclusive("my-flag", "your-flag")

	cobraTree := map[string]*cobra.Command{
		"provider/create":   mutexCmd,
		"test/both":         bothCmd,
		"test/onereq":       oneReqOnlyCmd,
		"test/mutex":        mutexOnlyCmd,
		"test/reqmulti":     reqMultiCmd,
		"test/reqmultipart": reqMultiPartialCmd,
		"test/optexcl":      optExclCmd,
		"test/splitgroup":   splitGroupCmd,
		"test/optmulti":     optMultiCmd,
		"test/optmultimiss": optMultiMissingCmd,
		"test/underscore":   underscoreCmd,
	}

	localGaps := map[string]string{
		"provider/create/cred_source": "MCS-1663",
		"test/gapped/grp":             "MCS-9999",
	}

	tests := []struct {
		name    string
		cmdPath string
		ag      parity.ArgGroup
		want    string
	}{
		{
			name:    "mutual-exclusive group enforced by cobra",
			cmdPath: "provider/create",
			ag: parity.ArgGroup{
				Name:     "cred_source",
				Args:     []string{"from-gcloud-adc", "credential"},
				Multiple: false,
			},
			want: "enforced",
		},
		{
			name:    "known gap",
			cmdPath: "provider/create",
			ag: parity.ArgGroup{
				Name:     "cred_source",
				Args:     []string{"from-gcloud-adc", "credential", "missing-flag"},
				Multiple: false,
			},
			want: "known_gap",
		},
		{
			name:    "unknown — command not in cobra tree",
			cmdPath: "sandbox/unknown",
			ag: parity.ArgGroup{
				Name: "test",
				Args: []string{"a", "b"},
			},
			want: "unknown",
		},
		// --- New subtests (a)–(l) ---
		{
			name:    "(a) required+exclusive with both annotations: enforced",
			cmdPath: "test/both",
			ag: parity.ArgGroup{
				Name:     "choice",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: true,
				Multiple: false,
			},
			want: "enforced",
		},
		{
			name:    "(b) required+exclusive with only one-required: NOT enforced",
			cmdPath: "test/onereq",
			ag: parity.ArgGroup{
				Name:     "choice",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: true,
				Multiple: false,
			},
			want: "unknown",
		},
		{
			name:    "(c) required+exclusive with only mutually-exclusive: NOT enforced",
			cmdPath: "test/mutex",
			ag: parity.ArgGroup{
				Name:     "choice",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: true,
				Multiple: false,
			},
			want: "unknown",
		},
		{
			name:    "(d) required+multiple with one-required over all: enforced",
			cmdPath: "test/reqmulti",
			ag: parity.ArgGroup{
				Name:     "sources",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: true,
				Multiple: true,
			},
			want: "enforced",
		},
		{
			name:    "(e) required+multiple one-required covers only 2 of 3: NOT enforced",
			cmdPath: "test/reqmultipart",
			ag: parity.ArgGroup{
				Name:     "sources",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: true,
				Multiple: true,
			},
			want: "unknown",
		},
		{
			name:    "(f) optional+exclusive with mutually-exclusive over all: enforced",
			cmdPath: "test/optexcl",
			ag: parity.ArgGroup{
				Name:     "output",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: false,
				Multiple: false,
			},
			want: "enforced",
		},
		{
			name:    "(g) optional+exclusive split across two cobra groups: NOT enforced",
			cmdPath: "test/splitgroup",
			ag: parity.ArgGroup{
				Name:     "output",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: false,
				Multiple: false,
			},
			want: "unknown",
		},
		{
			name:    "(h) optional+multiple all flags present no annotations: enforced",
			cmdPath: "test/optmulti",
			ag: parity.ArgGroup{
				Name:     "extras",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: false,
				Multiple: true,
			},
			want: "enforced",
		},
		{
			name:    "(i) optional+multiple one flag missing: NOT enforced",
			cmdPath: "test/optmultimiss",
			ag: parity.ArgGroup{
				Name:     "extras",
				Args:     []string{"alpha", "beta", "gamma"},
				Required: false,
				Multiple: true,
			},
			want: "unknown",
		},
		{
			name:    "(j) underscore upstream name matched to hyphen cobra flag",
			cmdPath: "test/underscore",
			ag: parity.ArgGroup{
				Name:     "style",
				Args:     []string{"my_flag", "your_flag"},
				Required: false,
				Multiple: false,
			},
			want: "enforced",
		},
		{
			name:    "(k) not-enforced group in knownGaps → known_gap",
			cmdPath: "test/gapped",
			ag: parity.ArgGroup{
				Name: "grp",
				Args: []string{"x", "y"},
			},
			want: "known_gap",
		},
		{
			name:    "(k2) not-enforced group NOT in knownGaps → unknown",
			cmdPath: "test/nogap",
			ag: parity.ArgGroup{
				Name: "grp",
				Args: []string{"x", "y"},
			},
			want: "unknown",
		},
		{
			name:    "(l) command missing from cobra tree",
			cmdPath: "test/nonexistent",
			ag: parity.ArgGroup{
				Name:     "grp",
				Args:     []string{"a", "b"},
				Required: true,
				Multiple: false,
			},
			want: "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyArgGroup(tt.cmdPath, tt.ag, cobraTree, localGaps)
			if got != tt.want {
				t.Errorf("classifyArgGroup(%q, %q) = %q, want %q", tt.cmdPath, tt.ag.Name, got, tt.want)
			}
		})
	}
}
