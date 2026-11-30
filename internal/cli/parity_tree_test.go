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
	Tag         string               `json:"tag"`
	GlobalFlags []upstreamTreeFlag   `json:"global_flags"`
	Commands    []upstreamTreeCmd    `json:"commands"`
}

type upstreamTreeCmd struct {
	Path        []string            `json:"path"`
	Name        string              `json:"name"`
	Aliases     []string            `json:"aliases"`
	Hidden      bool                `json:"hidden"`
	Positionals []upstreamTreePos   `json:"positionals"`
	Flags       []upstreamTreeFlag  `json:"flags"`
	Children    []upstreamTreeCmd   `json:"children"`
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
	"sandbox/suspend":    {Status: "implemented"},
	"sandbox/resume":     {Status: "implemented"},

	// Sandbox provider subcommands
	"sandbox/provider/list":   {Status: "implemented"},
	"sandbox/provider/attach": {Status: "implemented"},
	"sandbox/provider/detach": {Status: "implemented"},
	"sandbox/provider/status": {Status: "implemented"},

	// Sandbox template subcommands
	"sandbox/template/create": {Status: "implemented"},
	"sandbox/template/get":    {Status: "implemented"},
	"sandbox/template/list":   {Status: "implemented"},
	"sandbox/template/delete": {Status: "implemented"},

	// Top-level logs (leaf at top level)
	"logs": {Status: "implemented"},

	// Policy commands
	"policy/lint":   {Status: "implemented"},
	"policy/set":    {Status: "implemented"},
	"policy/update": {Status: "implemented"},
	"policy/get":    {Status: "implemented"},
	"policy/list":   {Status: "implemented"},
	"policy/delete": {Status: "implemented"},

	// Settings commands
	"settings/get":    {Status: "implemented"},
	"settings/set":    {Status: "implemented"},
	"settings/delete": {Status: "implemented"},

	// Rule commands
	"rule/get":         {Status: "implemented"},
	"rule/approve":     {Status: "implemented"},
	"rule/reject":      {Status: "implemented"},
	"rule/approve-all": {Status: "implemented"},
	"rule/clear":       {Status: "implemented"},
	"rule/history":     {Status: "implemented"},

	// Provider commands
	"provider/create":       {Status: "implemented"},
	"provider/get":          {Status: "implemented"},
	"provider/list":         {Status: "implemented"},
	"provider/update":       {Status: "implemented"},
	"provider/delete":       {Status: "implemented"},
	"provider/list-profiles": {Status: "implemented"},

	// Provider profile subcommands (under provider/profile/)
	"provider/profile/list":     {Status: "implemented"},
	"provider/profile/describe": {Status: "implemented"},
	"provider/profile/export":   {Status: "implemented"},
	"provider/profile/import":   {Status: "implemented"},
	"provider/profile/update":   {Status: "implemented"},
	"provider/profile/lint":     {Status: "implemented"},
	"provider/profile/delete":   {Status: "implemented"},

	// Provider refresh subcommands
	"provider/refresh/status":         {Status: "implemented"},
	"provider/refresh/configure":      {Status: "implemented"},
	"provider/refresh/rotate":         {Status: "implemented"},
	"provider/refresh/delete":         {Status: "implemented"},
	"provider/refresh/inline-secrets": {Status: "implemented"},

	// Profile commands (top-level)
	"profile/list":     {Status: "implemented"},
	"profile/describe": {Status: "implemented"},
	"profile/export":   {Status: "implemented"},
	"profile/import":   {Status: "implemented"},
	"profile/update":   {Status: "implemented"},
	"profile/lint":     {Status: "implemented"},
	"profile/delete":   {Status: "implemented"},

	// Workspace commands
	"workspace/create": {Status: "implemented"},
	"workspace/get":    {Status: "implemented"},
	"workspace/list":   {Status: "implemented"},
	"workspace/delete": {Status: "implemented"},

	// Workspace member subcommands
	"workspace/member/add":    {Status: "implemented"},
	"workspace/member/remove": {Status: "implemented"},
	"workspace/member/list":   {Status: "implemented"},

	// Secret commands
	"secret/create": {Status: "implemented"},
	"secret/update": {Status: "implemented"},
	"secret/get":    {Status: "implemented"},
	"secret/list":   {Status: "implemented"},
	"secret/delete": {Status: "implemented"},

	// Gateway commands
	"gateway/add":    {Status: "implemented"},
	"gateway/remove": {Status: "implemented"},
	"gateway/login":  {Status: "implemented"},
	"gateway/logout": {Status: "implemented"},
	"gateway/select": {Status: "implemented"},
	"gateway/info":   {Status: "unimplemented", CardID: "MCS-1710"},
	"gateway/list":   {Status: "implemented"},

	// Forward commands
	"forward/start":   {Status: "implemented"},
	"forward/stop":    {Status: "implemented"},
	"forward/list":    {Status: "implemented"},
	"forward/service": {Status: "implemented"},

	// Service commands
	"service/expose": {Status: "implemented"},
	"service/list":   {Status: "implemented"},
	"service/get":    {Status: "implemented"},
	"service/delete": {Status: "implemented"},

	// Top-level leaf commands
	"status":      {Status: "unimplemented", CardID: "MCS-1711"},
	"whoami":      {Status: "implemented"},
	"doctor/check": {Status: "unimplemented", CardID: "MCS-1712"},
	"completions": {Status: "unimplemented", CardID: "MCS-1713"},
	// Excluded commands
	"term":      {Status: "excluded", DecisionID: "D2"},
	"ssh-proxy": {Status: "implemented"},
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
