package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// upstreamCLITree is the JSON schema produced by hack/parity/extract/.
type upstreamCLITree struct {
	Tag         string             `json:"tag"`
	GlobalFlags []upstreamTreeFlag `json:"global_flags"`
	Commands    []upstreamTreeCmd  `json:"commands"`
}

type upstreamTreeCmd struct {
	Path        []string           `json:"path"`
	Name        string             `json:"name"`
	Aliases     []string           `json:"aliases"`
	Hidden      bool               `json:"hidden"`
	Positionals []upstreamTreePos  `json:"positionals"`
	Flags       []upstreamTreeFlag `json:"flags"`
	Children    []upstreamTreeCmd  `json:"children"`
}

type upstreamTreeFlag struct {
	Name          string   `json:"name"`
	Long          string   `json:"long"`
	Short         string   `json:"short"`
	Type          string   `json:"type"`
	Default       string   `json:"default"`
	Env           string   `json:"env"`
	ConflictsWith []string `json:"conflicts_with"`
	Requires      []string `json:"requires"`
	Hidden        bool     `json:"hidden"`
	ValueEnum     bool     `json:"value_enum"`
}

type upstreamTreePos struct {
	Name string `json:"name"`
	Type string `json:"type"`
	Last bool   `json:"last"`
}

// commandClassification is the status of an upstream command in openshellctl.
type commandClassification struct {
	Status     string // "implemented", "unimplemented", "excluded"
	CardID     string // MCS-XXXX for unimplemented
	DecisionID string // D2 etc for excluded
}

// upstreamCommandClassifications maps "path/to/command" (e.g. "sandbox/create")
// to its implementation status in openshellctl. Every upstream leaf command must
// appear here — the test fails on unclassified entries.
//
//nolint:gochecknoglobals // test classification data
var upstreamCommandClassifications = map[string]commandClassification{
	// Sandbox commands
	"sandbox/create":     {Status: "implemented"},
	"sandbox/get":        {Status: "implemented"},
	"sandbox/list":       {Status: "implemented"},
	"sandbox/delete":     {Status: "implemented"},
	"sandbox/stop":       {Status: "implemented"},
	"sandbox/start":      {Status: "implemented"},
	"sandbox/exec":       {Status: "implemented"},
	"sandbox/connect":    {Status: "implemented"},
	"sandbox/upload":     {Status: "implemented"},
	"sandbox/download":   {Status: "implemented"},
	"sandbox/ssh-config": {Status: "implemented"},
	"sandbox/suspend":    {Status: "unimplemented", CardID: "MCS-1637"},
	"sandbox/resume":     {Status: "unimplemented", CardID: "MCS-1638"},

	// Sandbox provider subcommands
	"sandbox/provider/list":   {Status: "implemented"},
	"sandbox/provider/attach": {Status: "implemented"},
	"sandbox/provider/detach": {Status: "implemented"},
	"sandbox/provider/status": {Status: "unimplemented", CardID: "MCS-1639"},

	// Sandbox template subcommands
	"sandbox/template/create": {Status: "unimplemented", CardID: "MCS-1640"},
	"sandbox/template/get":    {Status: "unimplemented", CardID: "MCS-1641"},
	"sandbox/template/list":   {Status: "unimplemented", CardID: "MCS-1642"},
	"sandbox/template/delete": {Status: "unimplemented", CardID: "MCS-1643"},

	// Top-level logs (leaf at top level)
	"logs": {Status: "implemented"},

	// Policy commands
	"policy/lint":   {Status: "implemented"},
	"policy/set":    {Status: "unimplemented", CardID: "MCS-1667"},
	"policy/update": {Status: "unimplemented", CardID: "MCS-1669"},
	"policy/get":    {Status: "unimplemented", CardID: "MCS-1665"},
	"policy/list":   {Status: "unimplemented", CardID: "MCS-1666"},
	"policy/delete": {Status: "unimplemented", CardID: "MCS-1668"},

	// Settings commands
	"settings/get":    {Status: "unimplemented", CardID: "MCS-1674"},
	"settings/set":    {Status: "unimplemented", CardID: "MCS-1675"},
	"settings/delete": {Status: "unimplemented", CardID: "MCS-1676"},

	// Rule commands
	"rule/get":         {Status: "unimplemented", CardID: "MCS-1677"},
	"rule/approve":     {Status: "unimplemented", CardID: "MCS-1678"},
	"rule/reject":      {Status: "unimplemented", CardID: "MCS-1679"},
	"rule/approve-all": {Status: "unimplemented", CardID: "MCS-1680"},
	"rule/clear":       {Status: "unimplemented", CardID: "MCS-1681"},
	"rule/history":     {Status: "unimplemented", CardID: "MCS-1682"},

	// Provider commands
	"provider/create":        {Status: "implemented"},
	"provider/get":           {Status: "implemented"},
	"provider/list":          {Status: "implemented"},
	"provider/update":        {Status: "implemented"},
	"provider/delete":        {Status: "implemented"},
	"provider/list-profiles": {Status: "unimplemented", CardID: "MCS-1657"},

	// Provider profile subcommands (under provider/profile/)
	"provider/profile/list":     {Status: "unimplemented", CardID: "MCS-1656"},
	"provider/profile/describe": {Status: "unimplemented", CardID: "MCS-1656"},
	"provider/profile/export":   {Status: "unimplemented", CardID: "MCS-1656"},
	"provider/profile/import":   {Status: "unimplemented", CardID: "MCS-1656"},
	"provider/profile/update":   {Status: "unimplemented", CardID: "MCS-1656"},
	"provider/profile/lint":     {Status: "unimplemented", CardID: "MCS-1656"},
	"provider/profile/delete":   {Status: "unimplemented", CardID: "MCS-1656"},

	// Provider refresh subcommands
	"provider/refresh/status":         {Status: "unimplemented", CardID: "MCS-1658"},
	"provider/refresh/configure":      {Status: "unimplemented", CardID: "MCS-1659"},
	"provider/refresh/rotate":         {Status: "unimplemented", CardID: "MCS-1660"},
	"provider/refresh/delete":         {Status: "unimplemented", CardID: "MCS-1661"},
	"provider/refresh/inline-secrets": {Status: "unimplemented", CardID: "MCS-1662"},

	// Profile commands (top-level)
	"profile/list":     {Status: "unimplemented", CardID: "MCS-1649"},
	"profile/describe": {Status: "unimplemented", CardID: "MCS-1650"},
	"profile/export":   {Status: "unimplemented", CardID: "MCS-1651"},
	"profile/import":   {Status: "unimplemented", CardID: "MCS-1652"},
	"profile/update":   {Status: "unimplemented", CardID: "MCS-1653"},
	"profile/lint":     {Status: "unimplemented", CardID: "MCS-1654"},
	"profile/delete":   {Status: "unimplemented", CardID: "MCS-1655"},

	// Workspace commands
	"workspace/create": {Status: "unimplemented", CardID: "MCS-1683"},
	"workspace/get":    {Status: "unimplemented", CardID: "MCS-1684"},
	"workspace/list":   {Status: "unimplemented", CardID: "MCS-1685"},
	"workspace/delete": {Status: "unimplemented", CardID: "MCS-1686"},

	// Workspace member subcommands
	"workspace/member/add":    {Status: "unimplemented", CardID: "MCS-1687"},
	"workspace/member/remove": {Status: "unimplemented", CardID: "MCS-1688"},
	"workspace/member/list":   {Status: "unimplemented", CardID: "MCS-1689"},

	// Secret commands
	"secret/create": {Status: "unimplemented", CardID: "MCS-1691"},
	"secret/update": {Status: "unimplemented", CardID: "MCS-1692"},
	"secret/get":    {Status: "unimplemented", CardID: "MCS-1693"},
	"secret/list":   {Status: "unimplemented", CardID: "MCS-1694"},
	"secret/delete": {Status: "unimplemented", CardID: "MCS-1695"},

	// Gateway commands
	"gateway/add":    {Status: "implemented"},
	"gateway/remove": {Status: "implemented"},
	"gateway/login":  {Status: "implemented"},
	"gateway/logout": {Status: "implemented"},
	"gateway/select": {Status: "implemented"},
	"gateway/info":   {Status: "unimplemented", CardID: "MCS-1710"},
	"gateway/list":   {Status: "implemented"},

	// Forward commands
	"forward/start":   {Status: "unimplemented", CardID: "MCS-1701"},
	"forward/stop":    {Status: "unimplemented", CardID: "MCS-1704"},
	"forward/list":    {Status: "unimplemented", CardID: "MCS-1703"},
	"forward/service": {Status: "unimplemented", CardID: "MCS-1700"},

	// Service commands
	"service/expose": {Status: "unimplemented", CardID: "MCS-1696"},
	"service/list":   {Status: "unimplemented", CardID: "MCS-1697"},
	"service/get":    {Status: "unimplemented", CardID: "MCS-1698"},
	"service/delete": {Status: "unimplemented", CardID: "MCS-1699"},

	// Top-level leaf commands
	"status":       {Status: "unimplemented", CardID: "MCS-1711"},
	"whoami":       {Status: "implemented"},
	"doctor/check": {Status: "unimplemented", CardID: "MCS-1712"},
	"completions":  {Status: "unimplemented", CardID: "MCS-1713"},
	// Excluded commands
	"term":      {Status: "excluded", DecisionID: "D2"},
	"ssh-proxy": {Status: "unimplemented", CardID: "MCS-1626"},
}

func loadUpstreamTree(t *testing.T) upstreamCLITree {
	t.Helper()
	data, err := os.ReadFile("../../hack/parity/upstream_cli_v0.1.10.json")
	if err != nil {
		t.Skipf("upstream CLI JSON not found (run hack/parity/extract first): %v", err)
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
		if class.Status != "implemented" {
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
		if class.Status == "unimplemented" && class.CardID == "" {
			t.Errorf("unimplemented command %q has no CardID", path)
		}
	}
}

// TestParityTree_ExcludedHaveDecisionIDs ensures excluded entries have a
// decision reference.
func TestParityTree_ExcludedHaveDecisionIDs(t *testing.T) {
	for path, class := range upstreamCommandClassifications {
		if class.Status == "excluded" && class.DecisionID == "" {
			t.Errorf("excluded command %q has no DecisionID", path)
		}
	}
}

// TestParityTree_OpenshellctlOnlyCommandsRegistered ensures every command in
// the openshellctl tree is either an upstream command or a known extension.
func TestParityTree_OpenshellctlOnlyCommandsRegistered(t *testing.T) {
	tree := loadUpstreamTree(t)

	// Build set of all upstream paths (leaves + group intermediaries)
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

	// Known openshellctl-only commands
	extensionCommands := map[string]bool{
		"update":        true,
		"token":         true,
		"token/show":    true,
		"token/refresh": true,
		"token/inspect": true,
		"login":         true,
		"version":       true,
	}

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
		t.Errorf("openshellctl command %q is not upstream and not in extension list", path)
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

// TestParityTree_ImplementedCommandFlagsExist verifies that every non-hidden
// upstream flag exists on the cobra command for implemented commands. Missing
// flags are logged (not failed) until the command reaches full flag parity.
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

	var missing int
	for path, class := range upstreamCommandClassifications {
		if class.Status != "implemented" {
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
			if cobraCmd.Flags().Lookup(uf.Long) == nil && cobraCmd.InheritedFlags().Lookup(uf.Long) == nil {
				t.Logf("command %q: upstream flag --%s not found on cobra command", path, uf.Long)
				missing++
			}
		}
	}
	t.Logf("Flag parity: %d upstream flags missing from implemented commands", missing)
}

// TestParityTree_LeafCount validates the expected number of upstream leaf commands.
func TestParityTree_LeafCount(t *testing.T) {
	tree := loadUpstreamTree(t)
	leaves := flattenLeaves(tree.Commands)
	if len(leaves) < 90 {
		t.Errorf("expected at least 90 upstream leaf commands, got %d", len(leaves))
	}
	t.Logf("upstream leaf commands: %d", len(leaves))
}

// TestParityTree_Summary provides an informational count of parity status.
func TestParityTree_Summary(t *testing.T) {
	var implemented, unimplemented, excluded int
	for _, class := range upstreamCommandClassifications {
		switch class.Status {
		case "implemented":
			implemented++
		case "unimplemented":
			unimplemented++
		case "excluded":
			excluded++
		}
	}
	t.Logf("Parity tree: %d implemented, %d unimplemented, %d excluded (total %d)",
		implemented, unimplemented, excluded, implemented+unimplemented+excluded)
}
