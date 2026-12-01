package cli

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/openshift-online/openshellctl/internal/parity"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

type (
	upstreamCLITree  = parity.CLITree
	upstreamTreeCmd  = parity.CommandDef
	upstreamTreeFlag = parity.Flag
)

// classificationStatus is a typed constant for command implementation status.
type classificationStatus string

const (
	statusImplemented   classificationStatus = "implemented"
	statusUnimplemented classificationStatus = "unimplemented"
	statusExcluded      classificationStatus = "excluded"
	statusKnownGap      classificationStatus = "known_gap"
)

// commandClassification is the status of an upstream command in openshellctl.
type commandClassification struct {
	Status     classificationStatus // statusImplemented / statusUnimplemented / statusExcluded
	CardID     string               // MCS-XXXX for unimplemented
	DecisionID string               // D2 etc for excluded
}

// upstreamCommandClassifications maps "path/to/command" (e.g. "sandbox/create")
// to its implementation status in openshellctl. Every upstream leaf command must
// appear here — the test fails on unclassified entries.
//

var upstreamCommandClassifications = map[string]commandClassification{
	// Sandbox commands
	"sandbox/create":     {Status: statusImplemented},
	"sandbox/get":        {Status: statusImplemented},
	"sandbox/list":       {Status: statusImplemented},
	"sandbox/delete":     {Status: statusImplemented},
	"sandbox/stop":       {Status: statusImplemented},
	"sandbox/start":      {Status: statusImplemented},
	"sandbox/exec":       {Status: statusImplemented},
	"sandbox/connect":    {Status: statusImplemented},
	"sandbox/upload":     {Status: statusImplemented},
	"sandbox/download":   {Status: statusImplemented},
	"sandbox/ssh-config": {Status: statusImplemented},
	"sandbox/suspend":    {Status: statusUnimplemented, CardID: "MCS-1637"},
	"sandbox/resume":     {Status: statusUnimplemented, CardID: "MCS-1638"},

	// Sandbox provider subcommands
	"sandbox/provider/list":   {Status: statusImplemented},
	"sandbox/provider/attach": {Status: statusImplemented},
	"sandbox/provider/detach": {Status: statusImplemented},
	"sandbox/provider/status": {Status: statusUnimplemented, CardID: "MCS-1639"},

	// Sandbox template subcommands
	"sandbox/template/create": {Status: statusUnimplemented, CardID: "MCS-1640"},
	"sandbox/template/get":    {Status: statusUnimplemented, CardID: "MCS-1641"},
	"sandbox/template/list":   {Status: statusUnimplemented, CardID: "MCS-1642"},
	"sandbox/template/delete": {Status: statusUnimplemented, CardID: "MCS-1643"},

	// Top-level logs (leaf at top level)
	"logs": {Status: statusImplemented},

	// Policy commands
	"policy/lint":   {Status: statusImplemented},
	"policy/set":    {Status: statusUnimplemented, CardID: "MCS-1667"},
	"policy/update": {Status: statusUnimplemented, CardID: "MCS-1669"},
	"policy/get":    {Status: statusUnimplemented, CardID: "MCS-1665"},
	"policy/list":   {Status: statusUnimplemented, CardID: "MCS-1666"},
	"policy/delete": {Status: statusUnimplemented, CardID: "MCS-1668"},

	// Settings commands
	"settings/get":    {Status: statusUnimplemented, CardID: "MCS-1674"},
	"settings/set":    {Status: statusUnimplemented, CardID: "MCS-1675"},
	"settings/delete": {Status: statusUnimplemented, CardID: "MCS-1676"},

	// Rule commands
	"rule/get":         {Status: statusUnimplemented, CardID: "MCS-1677"},
	"rule/approve":     {Status: statusUnimplemented, CardID: "MCS-1678"},
	"rule/reject":      {Status: statusUnimplemented, CardID: "MCS-1679"},
	"rule/approve-all": {Status: statusUnimplemented, CardID: "MCS-1680"},
	"rule/clear":       {Status: statusUnimplemented, CardID: "MCS-1681"},
	"rule/history":     {Status: statusUnimplemented, CardID: "MCS-1682"},

	// Provider commands
	"provider/create":        {Status: statusImplemented},
	"provider/get":           {Status: statusImplemented},
	"provider/list":          {Status: statusImplemented},
	"provider/update":        {Status: statusImplemented},
	"provider/delete":        {Status: statusImplemented},
	"provider/list-profiles": {Status: statusUnimplemented, CardID: "MCS-1657"},

	// Provider profile subcommands (under provider/profile/)
	"provider/profile/list":     {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/describe": {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/export":   {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/import":   {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/update":   {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/lint":     {Status: statusUnimplemented, CardID: "MCS-1656"},
	"provider/profile/delete":   {Status: statusUnimplemented, CardID: "MCS-1656"},

	// Provider refresh subcommands
	"provider/refresh/status":         {Status: statusUnimplemented, CardID: "MCS-1658"},
	"provider/refresh/configure":      {Status: statusUnimplemented, CardID: "MCS-1659"},
	"provider/refresh/rotate":         {Status: statusUnimplemented, CardID: "MCS-1660"},
	"provider/refresh/delete":         {Status: statusUnimplemented, CardID: "MCS-1661"},
	"provider/refresh/inline-secrets": {Status: statusUnimplemented, CardID: "MCS-1662"},

	// Profile commands (top-level)
	"profile/list":     {Status: statusUnimplemented, CardID: "MCS-1649"},
	"profile/describe": {Status: statusUnimplemented, CardID: "MCS-1650"},
	"profile/export":   {Status: statusUnimplemented, CardID: "MCS-1651"},
	"profile/import":   {Status: statusUnimplemented, CardID: "MCS-1652"},
	"profile/update":   {Status: statusUnimplemented, CardID: "MCS-1653"},
	"profile/lint":     {Status: statusUnimplemented, CardID: "MCS-1654"},
	"profile/delete":   {Status: statusUnimplemented, CardID: "MCS-1655"},

	// Workspace commands
	"workspace/create": {Status: statusUnimplemented, CardID: "MCS-1683"},
	"workspace/get":    {Status: statusUnimplemented, CardID: "MCS-1684"},
	"workspace/list":   {Status: statusUnimplemented, CardID: "MCS-1685"},
	"workspace/delete": {Status: statusUnimplemented, CardID: "MCS-1686"},

	// Workspace member subcommands
	"workspace/member/add":    {Status: statusUnimplemented, CardID: "MCS-1687"},
	"workspace/member/remove": {Status: statusUnimplemented, CardID: "MCS-1688"},
	"workspace/member/list":   {Status: statusUnimplemented, CardID: "MCS-1689"},

	// Secret commands
	"secret/create": {Status: statusUnimplemented, CardID: "MCS-1691"},
	"secret/update": {Status: statusUnimplemented, CardID: "MCS-1692"},
	"secret/get":    {Status: statusUnimplemented, CardID: "MCS-1693"},
	"secret/list":   {Status: statusUnimplemented, CardID: "MCS-1694"},
	"secret/delete": {Status: statusUnimplemented, CardID: "MCS-1695"},

	// Gateway commands
	"gateway/add":    {Status: statusImplemented},
	"gateway/remove": {Status: statusImplemented},
	"gateway/login":  {Status: statusImplemented},
	"gateway/logout": {Status: statusImplemented},
	"gateway/select": {Status: statusImplemented},
	"gateway/info":   {Status: statusUnimplemented, CardID: "MCS-1710"},
	"gateway/list":   {Status: statusImplemented},

	// Forward commands
	"forward/start":   {Status: statusUnimplemented, CardID: "MCS-1701"},
	"forward/stop":    {Status: statusUnimplemented, CardID: "MCS-1704"},
	"forward/list":    {Status: statusUnimplemented, CardID: "MCS-1703"},
	"forward/service": {Status: statusUnimplemented, CardID: "MCS-1700"},

	// Service commands
	"service/expose": {Status: statusUnimplemented, CardID: "MCS-1696"},
	"service/list":   {Status: statusUnimplemented, CardID: "MCS-1697"},
	"service/get":    {Status: statusUnimplemented, CardID: "MCS-1698"},
	"service/delete": {Status: statusUnimplemented, CardID: "MCS-1699"},

	// Top-level leaf commands
	"status":       {Status: statusUnimplemented, CardID: "MCS-1711"},
	"whoami":       {Status: statusImplemented},
	"doctor/check": {Status: statusUnimplemented, CardID: "MCS-1712"},
	"completions":  {Status: statusUnimplemented, CardID: "MCS-1713"},
	// Excluded
	"term": {Status: statusExcluded, DecisionID: "D2"},
	// Unimplemented top-level
	"ssh-proxy": {Status: statusUnimplemented, CardID: "MCS-1626"},
}

func loadUpstreamTree(t *testing.T) upstreamCLITree {
	t.Helper()
	data, err := os.ReadFile("../../hack/parity/upstream_cli_v0.1.10.json")
	if err != nil {
		t.Fatalf("upstream CLI JSON not found (run: go run ./hack/parity/extract/ --tag v0.1.10 hack/parity/extract/testdata/main_v0.1.10.rs > hack/parity/upstream_cli_v0.1.10.json): %v", err)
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

// extensionsDoc is the JSON schema of hack/parity/openshellctl_extensions.json.
type extensionsDoc struct {
	ExtensionCommands []string `json:"extension_commands"`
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

// knownFlagGaps lists upstream flags that are not yet implemented on
// openshellctl commands, keyed by command path → flag long name → card ID.
// When a gap is closed, remove its entry; unknown gaps fail the test.
//

var knownFlagGaps = map[string]map[string]string{
	"sandbox/list": {
		"page-size":  "MCS-1631",
		"page-token": "MCS-1631",
	},
	"sandbox/get": {
		"policy-only": "MCS-1630",
	},
	"sandbox/create": {
		"template":                  "MCS-1644",
		"expose":                    "MCS-1696",
		"expose-authorization-mode": "MCS-1696",
		"restart-policy":            "MCS-1645",
		"timeout":                   "MCS-1646",
		"annotation":                "MCS-1645",
		"env-from":                  "MCS-1645",
	},
	"sandbox/exec": {
		"no-login-shell": "MCS-1628",
	},
	"sandbox/provider/attach": {
		"wait":    "MCS-1632",
		"timeout": "MCS-1632",
		"output":  "MCS-1632",
	},
	"sandbox/provider/detach": {
		"wait":    "MCS-1632",
		"timeout": "MCS-1632",
		"output":  "MCS-1632",
	},
	"sandbox/provider/list": {
		"page-size":  "MCS-1631",
		"page-token": "MCS-1631",
		"output":     "MCS-1632",
	},
	"provider/list": {
		"page-size":      "MCS-1631",
		"page-token":     "MCS-1631",
		"label-selector": "MCS-1631",
	},
	"provider/create": {
		"label":           "MCS-1633",
		"from-oidc-token": "MCS-1633",
	},
	"provider/update": {
		"from-oidc-token": "MCS-1633",
		"wait":            "MCS-1633",
		"timeout":         "MCS-1633",
		"output":          "MCS-1633",
	},
	"whoami": {
		"output": "MCS-1635",
	},
	"gateway/add": {
		"remote": "MCS-1715",
		"local":  "MCS-1715",
	},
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

// upstreamPinTag is the single source of truth for the upstream tag used in
// parity tests. It must match line 1 of hack/openshell-pin.
const upstreamPinTag = "v0.1.10"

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

// knownPositionalGaps lists implemented commands whose upstream positional
// args are not yet validated by cobra, keyed by command path → card ID.
//

var knownPositionalGaps = map[string]string{
	"sandbox/exec":   "MCS-1628",
	"sandbox/delete": "MCS-1629",
	"sandbox/create": "MCS-1629",
	"gateway/login":  "MCS-1715",
	"gateway/logout": "MCS-1715",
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

// knownShortFlagGaps lists upstream short-flag mismatches that are not yet
// fixed, keyed by "command/flag" → card ID. Unknown mismatches fail the test.
//

var knownShortFlagGaps = map[string]string{}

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

// knownConflictGaps lists upstream conflicts_with declarations that are not
// yet enforced via cobra flag-group annotations. Keyed by "command/flag" →
// card ID. A new upstream declaration not in this list fails the test.
//

var knownConflictGaps = map[string]string{
	"sandbox/delete/all":                  "MCS-1629",
	"sandbox/create/template":             "MCS-1629",
	"sandbox/create/upload":               "MCS-1629",
	"sandbox/create/no-keep":              "MCS-1629",
	"sandbox/create/editor":               "MCS-1629",
	"sandbox/create/forward":              "MCS-1629",
	"sandbox/create/expose":               "MCS-1629",
	"sandbox/create/detach":               "MCS-1629",
	"sandbox/create/output":               "MCS-1629",
	"sandbox/exec/name":                   "MCS-1628",
	"provider/create/from-existing":       "MCS-1663",
	"provider/create/credential":          "MCS-1663",
	"provider/create/from-gcloud-adc":     "MCS-1663",
	"provider/create/from-oidc-token":     "MCS-1633",
	"provider/create/runtime-credentials": "MCS-1663",
	"sandbox/get/policy-only":             "MCS-1630",
	"sandbox/list/ids":                    "MCS-1631",
	"sandbox/list/names":                  "MCS-1631",
	"sandbox/list/output":                 "MCS-1631",
	"provider/list/names":                 "MCS-1631",
	"provider/list/output":                "MCS-1631",
	"provider/update/from-existing":       "MCS-1633",
	"provider/update/from-oidc-token":     "MCS-1633",
	"provider/update/credential":          "MCS-1633",
	"gateway/add/remote":                  "MCS-1715",
	"gateway/add/local":                   "MCS-1715",
	"gateway/add/oidc-issuer":             "MCS-1715",
}

// enforcedConflicts lists upstream conflicts_with declarations that are
// enforced by hand-written RunE validation (not cobra annotations). Keyed
// by "command/flag" → test function name that proves the enforcement.
//

var enforcedConflicts = map[string]string{}

// enforcedRequires lists upstream requires declarations that are enforced
// by hand-written RunE validation (not cobra annotations). Keyed by
// "command/flag" → test function name that proves the enforcement.
//

var enforcedRequires = map[string]string{}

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

// knownRequiresGaps lists upstream requires declarations that are not yet
// enforced via cobra flag-group annotations. Keyed by "command/flag" → card
// ID. A new upstream declaration not in this list fails the test.
//

var knownRequiresGaps = map[string]string{
	"gateway/add/oidc-client-id":               "MCS-1715",
	"gateway/add/oidc-audience":                "MCS-1715",
	"gateway/add/oidc-scopes":                  "MCS-1715",
	"sandbox/create/no-git-ignore":             "MCS-1629",
	"sandbox/create/expose-authorization-mode": "MCS-1629",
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

// knownDefaultGaps lists upstream default-value mismatches that are not yet
// fixed, keyed by "command/flag" → card ID. Unknown mismatches fail the test.
//

var knownDefaultGaps = map[string]string{
	"sandbox/create/output":      "MCS-1629",
	"gateway/add/oidc-client-id": "MCS-1715",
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

// globalFlagClassification is the status of an upstream global flag in
// openshellctl.
type globalFlagClassification struct {
	Status     classificationStatus // statusImplemented, etc.
	CardID     string               // MCS-XXXX for known_gap
	DecisionID string               // for excluded
}

// upstreamGlobalFlagClassifications maps upstream global flag long names to
// their implementation status in openshellctl. Every upstream global flag
// must appear here.
var upstreamGlobalFlagClassifications = map[string]globalFlagClassification{
	"gateway":          {Status: statusImplemented},
	"gateway-endpoint": {Status: statusImplemented},
	"gateway-insecure": {Status: statusImplemented},
	"workspace":        {Status: statusImplemented},
	"verbose":          {Status: statusImplemented},
	"color":            {Status: statusKnownGap, CardID: "MCS-1716"},
	"help":             {Status: statusExcluded, DecisionID: "cobra-builtin-help-version"},
	"version":          {Status: statusExcluded, DecisionID: "cobra-builtin-help-version"},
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
		Subcommands     map[string]json.RawMessage `json:"subcommands"`
		PersistentFlags struct {
			OpenshellctlOnly []struct {
				Long string `json:"long"`
			} `json:"openshellctl_only"`
		} `json:"persistent_flags"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatalf("parsing openshellctl_extensions.json: %v", err)
	}

	result := map[string]map[string]bool{}

	persistentOnly := map[string]bool{}
	for _, pf := range raw.PersistentFlags.OpenshellctlOnly {
		persistentOnly[pf.Long] = true
	}
	result["__persistent__"] = persistentOnly

	for cmd, flags := range raw.Subcommands {
		var entries []struct {
			Long string `json:"long"`
		}
		if err := json.Unmarshal(flags, &entries); err != nil {
			continue
		}
		m := map[string]bool{}
		for _, e := range entries {
			m[e.Long] = true
		}
		result[cmd] = m
	}
	return result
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

// knownArgGroupGaps lists upstream arg groups that are not yet enforced via
// cobra flag-group annotations, keyed by "command/group-name" → card ID.
var knownArgGroupGaps = map[string]string{
	"provider/create/cred_source": "MCS-1663",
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

	if ag.Required && !ag.Multiple {
		allPresent := true
		for _, member := range ag.Args {
			memberKebab := strings.ReplaceAll(member, "_", "-")
			f := cobraCmd.Flags().Lookup(memberKebab)
			if f == nil {
				allPresent = false
				break
			}
			groups, hasAnno := f.Annotations["cobra_annotation_one_required"]
			if !hasAnno || len(groups) == 0 {
				allPresent = false
				break
			}
			found := false
			for _, g := range groups {
				for _, name := range strings.Split(g, " ") {
					for _, other := range ag.Args {
						if name == strings.ReplaceAll(other, "_", "-") && name != memberKebab {
							found = true
						}
					}
				}
			}
			if !found {
				allPresent = false
				break
			}
		}
		if allPresent {
			return "enforced"
		}
	}

	if !ag.Multiple {
		allMutex := true
		for _, member := range ag.Args {
			memberKebab := strings.ReplaceAll(member, "_", "-")
			f := cobraCmd.Flags().Lookup(memberKebab)
			if f == nil {
				allMutex = false
				break
			}
			groups, hasAnno := f.Annotations["cobra_annotation_mutually_exclusive"]
			if !hasAnno || len(groups) == 0 {
				allMutex = false
				break
			}
			covered := 0
			for _, g := range groups {
				for _, name := range strings.Split(g, " ") {
					for _, other := range ag.Args {
						otherKebab := strings.ReplaceAll(other, "_", "-")
						if name == otherKebab && name != memberKebab {
							covered++
						}
					}
				}
			}
			if covered < len(ag.Args)-1 {
				allMutex = false
				break
			}
		}
		if allMutex {
			return "enforced"
		}
	}

	if _, ok := knownGaps[key]; ok {
		return "known_gap"
	}
	return "unknown"
}

// TestClassifyArgGroup_Unit exercises classifyArgGroup with synthetic inputs.
func TestClassifyArgGroup_Unit(t *testing.T) {
	mutexCmd := &cobra.Command{Use: "create"}
	mutexCmd.Flags().Bool("from-gcloud-adc", false, "")
	mutexCmd.Flags().Bool("credential", false, "")
	mutexCmd.MarkFlagsMutuallyExclusive("from-gcloud-adc", "credential")

	cobraTree := map[string]*cobra.Command{
		"provider/create": mutexCmd,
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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := classifyArgGroup(tt.cmdPath, tt.ag, cobraTree, knownArgGroupGaps)
			if got != tt.want {
				t.Errorf("classifyArgGroup(%q, %q) = %q, want %q", tt.cmdPath, tt.ag.Name, got, tt.want)
			}
		})
	}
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
