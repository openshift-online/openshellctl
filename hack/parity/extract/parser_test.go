package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func testdataPath(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", name)
}

func loadFixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(testdataPath(name))
	if err != nil {
		t.Fatalf("load fixture %s: %v", name, err)
	}
	return string(b)
}

func findCommand(cmds []CommandDef, path []string) *CommandDef {
	for i := range cmds {
		if matchPath(cmds[i].Path, path) {
			return &cmds[i]
		}
		if cmds[i].Children != nil {
			if c := findCommand(cmds[i].Children, path); c != nil {
				return c
			}
		}
	}
	return nil
}

func matchPath(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func countLeaves(cmds []CommandDef) int {
	n := 0
	for _, c := range cmds {
		if len(c.Children) > 0 {
			n += countLeaves(c.Children)
		} else {
			n++
		}
	}
	return n
}

func countGroups(cmds []CommandDef) int {
	n := 0
	for _, c := range cmds {
		if len(c.Children) > 0 {
			n++
			n += countGroups(c.Children)
		}
	}
	return n
}

func TestParse_V0110_LeafAndGroupCount(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	if tree.Tag != "v0.1.10" {
		t.Errorf("tag = %q, want v0.1.10", tree.Tag)
	}

	leaves := countLeaves(tree.Commands)
	if leaves != 95 {
		t.Errorf("leaf commands = %d, want 95", leaves)
	}

	groups := countGroups(tree.Commands)
	if groups != 17 {
		t.Errorf("command groups = %d, want 17", groups)
	}
}

func TestParse_V0110_TopLevelCommands(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	want := []string{
		"sandbox", "forward", "service", "logs", "policy", "settings",
		"rule", "provider", "profile", "workspace", "secret", "gateway",
		"status", "whoami", "doctor", "term", "completions", "ssh-proxy",
	}

	if len(tree.Commands) != len(want) {
		t.Fatalf("top-level commands = %d, want %d", len(tree.Commands), len(want))
	}
	for i, w := range want {
		if tree.Commands[i].Name != w {
			t.Errorf("command[%d] = %q, want %q", i, tree.Commands[i].Name, w)
		}
	}
}

func TestParse_V0110_GlobalFlags(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	if len(tree.GlobalFlags) != 8 {
		t.Fatalf("global flags = %d, want 8", len(tree.GlobalFlags))
	}

	gw := tree.GlobalFlags[0]
	if gw.Long != "gateway" || gw.Short != "g" || gw.Env != "OPENSHELL_GATEWAY" {
		t.Errorf("gateway flag: long=%q short=%q env=%q", gw.Long, gw.Short, gw.Env)
	}
}

func TestParse_V0110_GlobalFlagsMarkedGlobal(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	for _, gf := range tree.GlobalFlags {
		if !gf.Global {
			t.Errorf("global flag --%s has Global=false, want true", gf.Long)
		}
	}
}

func TestParse_GlobalEqualsTrue_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[arg(long, global = true, env = "MY_VAR")]
    verbose: bool,

    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Run {
        #[arg(long)]
        name: String,
    },
}
`
	tree, _ := Parse(src, "test")
	if len(tree.GlobalFlags) != 1 {
		t.Fatalf("global flags = %d, want 1", len(tree.GlobalFlags))
	}
	if !tree.GlobalFlags[0].Global {
		t.Error("verbose flag should have Global=true")
	}
}

func TestParse_V0110_Aliases(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	tests := []struct {
		name    string
		aliases []string
	}{
		{"sandbox", []string{"sb"}},
		{"forward", []string{"fwd"}},
		{"service", []string{"svc"}},
		{"logs", []string{"lg"}},
		{"policy", []string{"pol"}},
		{"rule", []string{"rl"}},
		{"workspace", []string{"ws"}},
		{"gateway", []string{"gw"}},
		{"doctor", []string{"dr"}},
	}
	for _, tt := range tests {
		cmd := findCommand(tree.Commands, []string{tt.name})
		if cmd == nil {
			t.Errorf("%s: not found", tt.name)
			continue
		}
		if len(cmd.Aliases) != len(tt.aliases) {
			t.Errorf("%s aliases = %v, want %v", tt.name, cmd.Aliases, tt.aliases)
			continue
		}
		for i := range tt.aliases {
			if cmd.Aliases[i] != tt.aliases[i] {
				t.Errorf("%s alias[%d] = %q, want %q", tt.name, i, cmd.Aliases[i], tt.aliases[i])
			}
		}
	}
}

func TestParse_V0110_HiddenCommands(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	rule := findCommand(tree.Commands, []string{"rule"})
	if rule == nil || !rule.Hidden {
		t.Error("rule should be hidden")
	}

	sshProxy := findCommand(tree.Commands, []string{"ssh-proxy"})
	if sshProxy == nil || !sshProxy.Hidden {
		t.Error("ssh-proxy should be hidden")
	}

	doctor := findCommand(tree.Commands, []string{"doctor"})
	if doctor == nil || !doctor.Hidden {
		t.Error("doctor should be hidden")
	}

	sandbox := findCommand(tree.Commands, []string{"sandbox"})
	if sandbox == nil || sandbox.Hidden {
		t.Error("sandbox should NOT be hidden")
	}
}

func TestParse_V0110_SandboxCreateFlags(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	create := findCommand(tree.Commands, []string{"sandbox", "create"})
	if create == nil {
		t.Fatal("sandbox create not found")
	}

	flagByLong := map[string]Flag{}
	for _, f := range create.Flags {
		flagByLong[f.Long] = f
	}

	t.Run("env flag uses long override", func(t *testing.T) {
		f, ok := flagByLong["env"]
		if !ok {
			t.Fatal("--env flag not found")
		}
		if f.Name != "envs" {
			t.Errorf("--env field name = %q, want 'envs'", f.Name)
		}
		if f.Type != "Vec<String>" {
			t.Errorf("--env type = %q, want Vec<String>", f.Type)
		}
	})

	t.Run("label flag uses long override", func(t *testing.T) {
		f, ok := flagByLong["label"]
		if !ok {
			t.Fatal("--label flag not found")
		}
		if f.Name != "labels" {
			t.Errorf("--label field name = %q, want 'labels'", f.Name)
		}
	})

	t.Run("output flag has short and value_enum", func(t *testing.T) {
		f, ok := flagByLong["output"]
		if !ok {
			t.Fatal("--output flag not found")
		}
		if f.Short != "o" {
			t.Errorf("--output short = %q, want 'o'", f.Short)
		}
		if !f.ValueEnum {
			t.Error("--output should be value_enum")
		}
	})

	t.Run("template conflicts_with", func(t *testing.T) {
		f, ok := flagByLong["template"]
		if !ok {
			t.Fatal("--template flag not found")
		}
		if len(f.ConflictsWith) == 0 {
			t.Error("--template should have conflicts_with")
		}
	})

	t.Run("keep is hidden", func(t *testing.T) {
		f, ok := flagByLong["keep"]
		if !ok {
			t.Fatal("--keep flag not found")
		}
		if !f.Hidden {
			t.Error("--keep should be hidden")
		}
	})

	t.Run("command positional is last", func(t *testing.T) {
		if len(create.Positionals) != 1 {
			t.Fatalf("positionals = %d, want 1", len(create.Positionals))
		}
		p := create.Positionals[0]
		if p.Name != "command" || !p.Last {
			t.Errorf("positional = %+v, want name=command last=true", p)
		}
	})
}

func TestParse_V0110_SandboxProviderChildren(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	sp := findCommand(tree.Commands, []string{"sandbox", "provider"})
	if sp == nil {
		t.Fatal("sandbox provider not found")
	}
	if len(sp.Children) != 4 {
		t.Fatalf("sandbox provider children = %d, want 4", len(sp.Children))
	}
	want := []string{"list", "attach", "detach", "status"}
	for i, w := range want {
		if sp.Children[i].Name != w {
			t.Errorf("sandbox provider child[%d] = %q, want %q", i, sp.Children[i].Name, w)
		}
	}
}

func TestParse_V0110_FlattenedFields(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	// provider update uses #[command(flatten)] readiness: ProviderReadinessArgs
	update := findCommand(tree.Commands, []string{"provider", "update"})
	if update == nil {
		t.Fatal("provider update not found")
	}

	flagByLong := map[string]Flag{}
	for _, f := range update.Flags {
		flagByLong[f.Long] = f
	}
	if _, ok := flagByLong["wait"]; !ok {
		t.Error("provider update missing --wait from flattened ProviderReadinessArgs")
	}
	if _, ok := flagByLong["timeout"]; !ok {
		t.Error("provider update missing --timeout from flattened ProviderReadinessArgs")
	}
}

func TestParse_V015_Parses(t *testing.T) {
	src := loadFixture(t, "main_v0.1.5.rs")
	tree, _ := Parse(src, "v0.1.5")

	if tree.Tag != "v0.1.5" {
		t.Errorf("tag = %q, want v0.1.5", tree.Tag)
	}

	leaves := countLeaves(tree.Commands)
	if leaves < 70 {
		t.Errorf("v0.1.5 leaf commands = %d, expected at least 70", leaves)
	}

	groups := countGroups(tree.Commands)
	if groups < 10 {
		t.Errorf("v0.1.5 command groups = %d, expected at least 10", groups)
	}
}

func TestCamelToKebab(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Create", "create"},
		{"SshConfig", "ssh-config"},
		{"ListProfiles", "list-profiles"},
		{"ApproveAll", "approve-all"},
		{"InlineSecrets", "inline-secrets"},
		{"SshProxy", "ssh-proxy"},
	}
	for _, tt := range tests {
		got := camelToKebab(tt.in)
		if got != tt.want {
			t.Errorf("camelToKebab(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSnakeToKebab(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"no_keep", "no-keep"},
		{"gateway_insecure", "gateway-insecure"},
		{"name", "name"},
		{"no_credential_warnings", "no-credential-warnings"},
	}
	for _, tt := range tests {
		got := snakeToKebab(tt.in)
		if got != tt.want {
			t.Errorf("snakeToKebab(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestSplitAttrParts(t *testing.T) {
	tests := []struct {
		in   string
		want []string
	}{
		{"long, short = 'g', env = \"OPENSHELL_GATEWAY\"", []string{"long", "short = 'g'", "env = \"OPENSHELL_GATEWAY\""}},
		{"conflicts_with_all = [\"keep\", \"editor\"]", []string{"conflicts_with_all = [\"keep\", \"editor\"]"}},
		{"short = 'o', long = \"output\", value_enum, default_value_t = OutputFormat::Table", []string{"short = 'o'", "long = \"output\"", "value_enum", "default_value_t = OutputFormat::Table"}},
	}
	for _, tt := range tests {
		got := splitAttrParts(tt.in)
		if len(got) != len(tt.want) {
			t.Errorf("splitAttrParts(%q) = %v (len %d), want %v (len %d)", tt.in, got, len(got), tt.want, len(tt.want))
			continue
		}
		for i := range tt.want {
			if got[i] != tt.want[i] {
				t.Errorf("splitAttrParts(%q)[%d] = %q, want %q", tt.in, i, got[i], tt.want[i])
			}
		}
	}
}

func TestExtractQuoted(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`long = "env"`, "env"},
		{`env = "OPENSHELL_GATEWAY"`, "OPENSHELL_GATEWAY"},
		{`long`, ""},
	}
	for _, tt := range tests {
		got := extractQuoted(tt.in)
		if got != tt.want {
			t.Errorf("extractQuoted(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestFindUnquotedClosingBracket(t *testing.T) {
	tests := []struct {
		in   string
		want int
	}{
		{"arg(long)]", 9},
		{`arg(value_name = "KEY[=VALUE]")]`, 31},
		{"arg(long", -1},
		{`]`, 0},
		{`""]`, 2},
	}
	for _, tt := range tests {
		got := findUnquotedClosingBracket(tt.in)
		if got != tt.want {
			t.Errorf("findUnquotedClosingBracket(%q) = %d, want %d", tt.in, got, tt.want)
		}
	}
}

func TestParse_V0110_BracketInValueName(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	create := findCommand(tree.Commands, []string{"provider", "create"})
	if create == nil {
		t.Fatal("provider create not found")
	}

	flagByLong := map[string]Flag{}
	for _, f := range create.Flags {
		flagByLong[f.Long] = f
	}

	cred, ok := flagByLong["credential"]
	if !ok {
		t.Fatal("--credential flag not found on provider create")
	}
	if len(cred.ConflictsWith) == 0 {
		t.Error("--credential should have conflicts_with (bracket-in-value_name bug if missing)")
	}
	if len(cred.ConflictsWith) != 3 {
		t.Errorf("--credential conflicts_with = %v, want 3 entries", cred.ConflictsWith)
	}
}

func TestParse_V0110_GroupField(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	create := findCommand(tree.Commands, []string{"provider", "create"})
	if create == nil {
		t.Fatal("provider create not found")
	}

	flagByLong := map[string]Flag{}
	for _, f := range create.Flags {
		flagByLong[f.Long] = f
	}

	gcloud, ok := flagByLong["from-gcloud-adc"]
	if !ok {
		t.Fatal("--from-gcloud-adc flag not found on provider create")
	}
	if gcloud.Group != "cred_source" {
		t.Errorf("--from-gcloud-adc group = %q, want \"cred_source\"", gcloud.Group)
	}
}

func TestParse_V0110_CommandLevelArgGroup(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	create := findCommand(tree.Commands, []string{"provider", "create"})
	if create == nil {
		t.Fatal("provider create not found")
	}

	if len(create.ArgGroups) == 0 {
		t.Fatal("provider create should have arg_groups")
	}

	var credGroup *ArgGroup
	for i := range create.ArgGroups {
		if create.ArgGroups[i].Name == "cred_source" {
			credGroup = &create.ArgGroups[i]
			break
		}
	}
	if credGroup == nil {
		t.Fatal("provider create missing cred_source ArgGroup")
	}
	if len(credGroup.Args) != 5 {
		t.Errorf("cred_source args = %v, want 5 members", credGroup.Args)
	}
	if credGroup.Required {
		t.Error("cred_source should not be required")
	}
	if !credGroup.Multiple {
		t.Error("cred_source should be multiple")
	}

	// Also check profile import has a "source" group that IS required
	importCmd := findCommand(tree.Commands, []string{"profile", "import"})
	if importCmd == nil {
		t.Fatal("profile import not found")
	}
	if len(importCmd.ArgGroups) == 0 {
		t.Fatal("profile import should have arg_groups")
	}
	var srcGroup *ArgGroup
	for i := range importCmd.ArgGroups {
		if importCmd.ArgGroups[i].Name == "source" {
			srcGroup = &importCmd.ArgGroups[i]
			break
		}
	}
	if srcGroup == nil {
		t.Fatal("profile import missing source ArgGroup")
	}
	if !srcGroup.Required {
		t.Error("source group should be required")
	}
	if len(srcGroup.Args) != 3 {
		t.Errorf("source args = %v, want 3 members", srcGroup.Args)
	}
}

func TestParse_BareDefaultValueT_ResolvesEnumDefault(t *testing.T) {
	src := `
#[derive(Clone, Copy, Debug, Default, PartialEq, Eq, ValueEnum)]
enum AuthMode {
    #[default]
    Strip,
    BearerPassthrough,
}

#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long, value_enum, default_value_t)]
        auth_mode: AuthMode,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create command not found")
	}
	for _, f := range create.Flags {
		if f.Name == "auth_mode" {
			if f.Default != "strip" {
				t.Errorf("auth_mode default = %q, want \"strip\"", f.Default)
			}
			return
		}
	}
	t.Error("auth_mode flag not found")
}

func TestParse_V0110_ExposeAuthorizationModeDefault(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	create := findCommand(tree.Commands, []string{"sandbox", "create"})
	if create == nil {
		t.Fatal("sandbox create not found")
	}
	for _, f := range create.Flags {
		if f.Long == "expose-authorization-mode" {
			if f.Default != "strip" {
				t.Errorf("expose-authorization-mode default = %q, want \"strip\"", f.Default)
			}
			return
		}
	}
	t.Error("expose-authorization-mode flag not found in sandbox create")
}

func TestParse_ShortOnlyFlag_NoInventedLong(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Logs {
        #[arg(short, default_value_t = 200)]
        n: u32,
        #[arg(long)]
        tail: bool,
    },
}
`
	tree, _ := Parse(src, "test")
	logs := findCommand(tree.Commands, []string{"logs"})
	if logs == nil {
		t.Fatal("logs command not found")
	}
	for _, f := range logs.Flags {
		if f.Name == "n" {
			if f.Long != "" {
				t.Errorf("flag n: Long = %q, want empty (short-only flag)", f.Long)
			}
			if f.Short != "n" {
				t.Errorf("flag n: Short = %q, want \"n\"", f.Short)
			}
			return
		}
	}
	t.Error("flag n not found in logs")
}

func TestParse_V0110_LogsNFlag_ShortOnly(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	logs := findCommand(tree.Commands, []string{"logs"})
	if logs == nil {
		t.Fatal("logs command not found")
	}

	for _, f := range logs.Flags {
		if f.Name == "n" {
			if f.Long != "" {
				t.Errorf("logs flag n: Long = %q, want empty (short-only)", f.Long)
			}
			if f.Short != "n" {
				t.Errorf("logs flag n: Short = %q, want \"n\"", f.Short)
			}
			return
		}
	}
	t.Error("logs flag n not found")
}

func TestExtractTupleType(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"    Provider(SandboxProviderCommands),", "SandboxProviderCommands"},
		{"    Template(SandboxTemplateCommands),", "SandboxTemplateCommands"},
		{"    Refresh(ProviderRefreshCommands),", "ProviderRefreshCommands"},
		{"    Member(WorkspaceMemberCommands),", "WorkspaceMemberCommands"},
	}
	for _, tt := range tests {
		got := extractTupleType(tt.in)
		if got != tt.want {
			t.Errorf("extractTupleType(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestParseCommandAttrs_EdgeCases(t *testing.T) {
	tests := []struct {
		name        string
		attrs       []string
		wantAliases []string
		wantHidden  bool
	}{
		{
			name:        "normal command with alias",
			attrs:       []string{`command(alias = "sb")`},
			wantAliases: []string{"sb"},
		},
		{
			name:       "hidden command",
			attrs:      []string{`command(hidden = true)`},
			wantHidden: true,
		},
		{
			name:  "malformed attr missing closing paren",
			attrs: []string{"command("},
		},
		{
			name:  "bare command keyword",
			attrs: []string{"command"},
		},
		{
			name:  "empty command parens",
			attrs: []string{"command()"},
		},
		{
			name:  "non-command attr ignored",
			attrs: []string{"arg(long)"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			aliases, hidden, _, _, _ := parseCommandAttrs(tt.attrs)
			if len(aliases) != len(tt.wantAliases) {
				t.Errorf("aliases = %v, want %v", aliases, tt.wantAliases)
			}
			if hidden != tt.wantHidden {
				t.Errorf("hidden = %v, want %v", hidden, tt.wantHidden)
			}
		})
	}
}

func TestExtractInnerType_EdgeCases(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"Option<String>", "String"},
		{"Vec<String>", "Vec<String>"},
		{"String", "String"},
		{"Option<>", ""},
		{"", ""},
	}
	for _, tt := range tests {
		got := extractInnerType(tt.in)
		if got != tt.want {
			t.Errorf("extractInnerType(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestExtractAttrValue_EdgeCases(t *testing.T) {
	tests := []struct {
		attrs, key, want string
	}{
		{`default_value_t = OutputFormat::Table`, "default_value_t", "OutputFormat::Table"},
		{`default_value_t`, "default_value_t", ""},
		{`long = "env"`, "long", "env"},
		{`long`, "long", ""},
		{``, "long", ""},
	}
	for _, tt := range tests {
		got := extractAttrValue(tt.attrs, tt.key)
		if got != tt.want {
			t.Errorf("extractAttrValue(%q, %q) = %q, want %q", tt.attrs, tt.key, got, tt.want)
		}
	}
}

func TestParse_V0110_NumArgs(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	create := findCommand(tree.Commands, []string{"sandbox", "create"})
	if create == nil {
		t.Fatal("sandbox create not found")
	}
	for _, f := range create.Flags {
		if f.Name == "gpu" {
			if f.NumArgs != "0..=1" {
				t.Errorf("gpu num_args = %q, want \"0..=1\"", f.NumArgs)
			}
			if f.DefaultMissingValue != "" {
				t.Errorf("gpu default_missing_value = %q, want empty string captured", f.DefaultMissingValue)
			}
			return
		}
	}
	t.Error("gpu flag not found on sandbox create")
}

func TestParse_V0110_ValueParserChoices(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	create := findCommand(tree.Commands, []string{"sandbox", "create"})
	if create == nil {
		t.Fatal("sandbox create not found")
	}
	for _, f := range create.Flags {
		if f.Long == "restart-policy" {
			if len(f.ValueParserChoices) != 3 {
				t.Errorf("restart-policy value_parser_choices = %v, want [never on-failure always]", f.ValueParserChoices)
			}
			return
		}
	}
	t.Error("restart-policy flag not found on sandbox create")
}

func TestParse_V0110_RequiredUnlessPresent(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	tree, _ := Parse(src, "v0.1.10")

	del := findCommand(tree.Commands, []string{"sandbox", "delete"})
	if del == nil {
		t.Fatal("sandbox delete not found")
	}
	for _, p := range del.Positionals {
		if p.Name == "names" {
			if p.RequiredUnlessPresent != "all" {
				t.Errorf("names required_unless_present = %q, want \"all\"", p.RequiredUnlessPresent)
			}
			return
		}
	}
	t.Error("names positional not found on sandbox delete")
}

func TestParse_ReturnsProblems(t *testing.T) {
	src := loadFixture(t, "main_v0.1.10.rs")
	_, problems := Parse(src, "v0.1.10")
	if len(problems) != 0 {
		t.Errorf("v0.1.10 fixture should produce 0 problems, got %d: %v", len(problems), problems)
	}
}

func TestParse_V015_ReturnsZeroProblems(t *testing.T) {
	src := loadFixture(t, "main_v0.1.5.rs")
	_, problems := Parse(src, "v0.1.5")
	if len(problems) != 0 {
		t.Errorf("v0.1.5 fixture should produce 0 problems, got %d: %v", len(problems), problems)
	}
}

func TestParse_ConflictsWithMerge(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long, conflicts_with = "bar", conflicts_with_all = ["baz", "qux"])]
        foo: bool,
    },
}
`
	tree, problems := Parse(src, "test")
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	for _, f := range create.Flags {
		if f.Name == "foo" {
			want := []string{"bar", "baz", "qux"}
			if len(f.ConflictsWith) != len(want) {
				t.Fatalf("foo conflicts_with = %v, want %v", f.ConflictsWith, want)
			}
			for i, w := range want {
				if f.ConflictsWith[i] != w {
					t.Errorf("foo conflicts_with[%d] = %q, want %q", i, f.ConflictsWith[i], w)
				}
			}
			return
		}
	}
	t.Error("foo flag not found")
}

func TestParse_VisibleAliasVsAlias(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    #[command(visible_alias = "va", alias = "ha")]
    Foo {
        #[arg(long)]
        name: String,
    },
}
`
	tree, problems := Parse(src, "test")
	if len(problems) != 0 {
		t.Fatalf("unexpected problems: %v", problems)
	}
	foo := findCommand(tree.Commands, []string{"foo"})
	if foo == nil {
		t.Fatal("foo not found")
	}
	if len(foo.Aliases) != 2 {
		t.Fatalf("aliases = %v, want [va ha]", foo.Aliases)
	}
	if len(foo.VisibleAliases) != 1 || foo.VisibleAliases[0] != "va" {
		t.Errorf("visible_aliases = %v, want [va]", foo.VisibleAliases)
	}
	if len(foo.HiddenAliases) != 1 || foo.HiddenAliases[0] != "ha" {
		t.Errorf("hidden_aliases = %v, want [ha]", foo.HiddenAliases)
	}
}

func TestParse_HiddenCommand_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Visible {
        #[arg(long)]
        name: String,
    },
    #[command(hidden = true)]
    Hidden,
}
`
	tree, _ := Parse(src, "test")
	vis := findCommand(tree.Commands, []string{"visible"})
	if vis == nil || vis.Hidden {
		t.Error("visible should exist and NOT be hidden")
	}
	hid := findCommand(tree.Commands, []string{"hidden"})
	if hid == nil || !hid.Hidden {
		t.Error("hidden should exist and be hidden")
	}
}

func TestParse_FlagLongOverride_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long = "env")]
        envs: Vec<String>,
        #[arg(long = "label")]
        labels: Vec<String>,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	flagByLong := map[string]Flag{}
	for _, f := range create.Flags {
		flagByLong[f.Long] = f
	}
	env, ok := flagByLong["env"]
	if !ok {
		t.Fatal("--env flag not found")
	}
	if env.Name != "envs" {
		t.Errorf("--env field name = %q, want 'envs'", env.Name)
	}
	lbl, ok := flagByLong["label"]
	if !ok {
		t.Fatal("--label flag not found")
	}
	if lbl.Name != "labels" {
		t.Errorf("--label field name = %q, want 'labels'", lbl.Name)
	}
}

func TestParse_HiddenFlag_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long, hide = true)]
        keep: bool,
        #[arg(long)]
        name: String,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	for _, f := range create.Flags {
		if f.Name == "keep" {
			if !f.Hidden {
				t.Error("--keep should be hidden")
			}
			return
		}
	}
	t.Error("keep flag not found")
}

func TestParse_ShortAndValueEnum_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(short = 'o', long = "output", value_enum, default_value_t = OutputFormat::Table)]
        output: OutputFormat,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	for _, f := range create.Flags {
		if f.Long == "output" {
			if f.Short != "o" {
				t.Errorf("--output short = %q, want 'o'", f.Short)
			}
			if !f.ValueEnum {
				t.Error("--output should be value_enum")
			}
			if f.Default != "table" {
				t.Errorf("--output default = %q, want 'table'", f.Default)
			}
			return
		}
	}
	t.Error("output flag not found")
}

func TestParse_PositionalLast_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long)]
        name: String,
        #[arg(last = true)]
        command: Vec<String>,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	if len(create.Positionals) != 1 {
		t.Fatalf("positionals = %d, want 1", len(create.Positionals))
	}
	p := create.Positionals[0]
	if p.Name != "command" || !p.Last {
		t.Errorf("positional = %+v, want name=command last=true", p)
	}
}

func TestParse_GlobalFlagEnvAndShort_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[arg(long, short = 'g', global = true, env = "MY_GATEWAY")]
    gateway: String,
    #[arg(long, global = true)]
    verbose: bool,

    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Run,
}
`
	tree, _ := Parse(src, "test")
	if len(tree.GlobalFlags) != 2 {
		t.Fatalf("global flags = %d, want 2", len(tree.GlobalFlags))
	}
	gw := tree.GlobalFlags[0]
	if gw.Long != "gateway" || gw.Short != "g" || gw.Env != "MY_GATEWAY" {
		t.Errorf("gateway flag: long=%q short=%q env=%q", gw.Long, gw.Short, gw.Env)
	}
	if !gw.Global {
		t.Error("gateway should have Global=true")
	}
}

func TestParse_BracketInValueName_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long, value_name = "KEY[=VALUE]", conflicts_with_all = ["bar", "baz", "qux"])]
        credential: String,
        #[arg(long)]
        bar: bool,
        #[arg(long)]
        baz: bool,
        #[arg(long)]
        qux: bool,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	flagByLong := map[string]Flag{}
	for _, f := range create.Flags {
		flagByLong[f.Long] = f
	}
	cred, ok := flagByLong["credential"]
	if !ok {
		t.Fatal("--credential flag not found")
	}
	if len(cred.ConflictsWith) != 3 {
		t.Errorf("--credential conflicts_with = %v, want 3 entries (bracket-in-value_name bug if fewer)", cred.ConflictsWith)
	}
}

func TestParse_ArgGroupField_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long, group = "cred_source")]
        from_gcloud_adc: bool,
        #[arg(long, group = "cred_source")]
        from_file: bool,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	for _, f := range create.Flags {
		if f.Long == "from-gcloud-adc" {
			if f.Group != "cred_source" {
				t.Errorf("--from-gcloud-adc group = %q, want \"cred_source\"", f.Group)
			}
			return
		}
	}
	t.Error("--from-gcloud-adc flag not found")
}

func TestParse_CommandLevelArgGroup_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    #[command(group = clap::ArgGroup::new("cred_source").multiple(true).args(["from-gcloud", "from-file", "credential", "from-env", "from-vault"]))]
    Create {
        #[arg(long, group = "cred_source")]
        from_gcloud: bool,
        #[arg(long, group = "cred_source")]
        from_file: bool,
        #[arg(long, group = "cred_source")]
        credential: String,
        #[arg(long, group = "cred_source")]
        from_env: bool,
        #[arg(long, group = "cred_source")]
        from_vault: bool,
    },
    #[command(group = clap::ArgGroup::new("source").required(true).args(["from-url", "from-file", "from-stdin"]))]
    Import {
        #[arg(long, group = "source")]
        from_url: String,
        #[arg(long, group = "source")]
        from_file: String,
        #[arg(long, group = "source")]
        from_stdin: bool,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	if len(create.ArgGroups) == 0 {
		t.Fatal("create should have arg_groups")
	}
	var credGroup *ArgGroup
	for i := range create.ArgGroups {
		if create.ArgGroups[i].Name == "cred_source" {
			credGroup = &create.ArgGroups[i]
			break
		}
	}
	if credGroup == nil {
		t.Fatal("create missing cred_source ArgGroup")
	}
	if len(credGroup.Args) != 5 {
		t.Errorf("cred_source args = %v, want 5 members", credGroup.Args)
	}
	if credGroup.Required {
		t.Error("cred_source should not be required")
	}
	if !credGroup.Multiple {
		t.Error("cred_source should be multiple")
	}

	importCmd := findCommand(tree.Commands, []string{"import"})
	if importCmd == nil {
		t.Fatal("import not found")
	}
	if len(importCmd.ArgGroups) == 0 {
		t.Fatal("import should have arg_groups")
	}
	var srcGroup *ArgGroup
	for i := range importCmd.ArgGroups {
		if importCmd.ArgGroups[i].Name == "source" {
			srcGroup = &importCmd.ArgGroups[i]
			break
		}
	}
	if srcGroup == nil {
		t.Fatal("import missing source ArgGroup")
	}
	if !srcGroup.Required {
		t.Error("source group should be required")
	}
	if len(srcGroup.Args) != 3 {
		t.Errorf("source args = %v, want 3 members", srcGroup.Args)
	}
}

func TestParse_NumArgsAndDefaultMissingValue_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long, num_args = 0..=1, default_missing_value = "")]
        gpu: Option<String>,
        #[arg(long, num_args = 1..=3, default_missing_value = "auto")]
        accel: Option<String>,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	for _, f := range create.Flags {
		if f.Name == "gpu" {
			if f.NumArgs != "0..=1" {
				t.Errorf("gpu num_args = %q, want \"0..=1\"", f.NumArgs)
			}
			if f.DefaultMissingValue != "" {
				t.Errorf("gpu default_missing_value = %q, want empty string", f.DefaultMissingValue)
			}
		}
		if f.Name == "accel" {
			if f.NumArgs != "1..=3" {
				t.Errorf("accel num_args = %q, want \"1..=3\"", f.NumArgs)
			}
			if f.DefaultMissingValue != "auto" {
				t.Errorf("accel default_missing_value = %q, want \"auto\"", f.DefaultMissingValue)
			}
		}
	}
}

func TestParse_ValueParserChoices_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Create {
        #[arg(long, value_parser = ["never", "on-failure", "always"])]
        restart_policy: String,
    },
}
`
	tree, _ := Parse(src, "test")
	create := findCommand(tree.Commands, []string{"create"})
	if create == nil {
		t.Fatal("create not found")
	}
	for _, f := range create.Flags {
		if f.Long == "restart-policy" {
			if len(f.ValueParserChoices) != 3 {
				t.Errorf("restart-policy value_parser_choices = %v, want [never on-failure always]", f.ValueParserChoices)
			}
			return
		}
	}
	t.Error("restart-policy flag not found")
}

func TestParse_RequiredUnlessPresent_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    Delete {
        #[arg(required_unless_present = "all")]
        names: Vec<String>,
        #[arg(long)]
        all: bool,
    },
}
`
	tree, _ := Parse(src, "test")
	del := findCommand(tree.Commands, []string{"delete"})
	if del == nil {
		t.Fatal("delete not found")
	}
	for _, p := range del.Positionals {
		if p.Name == "names" {
			if p.RequiredUnlessPresent != "all" {
				t.Errorf("names required_unless_present = %q, want \"all\"", p.RequiredUnlessPresent)
			}
			return
		}
	}
	t.Error("names positional not found")
}

func TestParse_FlattenedArgs_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(clap::Args)]
struct ReadinessArgs {
    #[arg(long)]
    wait: bool,
    #[arg(long)]
    timeout: u64,
}
#[derive(Subcommand)]
enum Commands {
    Update {
        #[arg(long)]
        name: String,
        #[command(flatten)]
        readiness: ReadinessArgs,
    },
}
`
	tree, _ := Parse(src, "test")
	update := findCommand(tree.Commands, []string{"update"})
	if update == nil {
		t.Fatal("update not found")
	}
	flagByLong := map[string]Flag{}
	for _, f := range update.Flags {
		flagByLong[f.Long] = f
	}
	if _, ok := flagByLong["wait"]; !ok {
		t.Error("update missing --wait from flattened ReadinessArgs")
	}
	if _, ok := flagByLong["timeout"]; !ok {
		t.Error("update missing --timeout from flattened ReadinessArgs")
	}
	if _, ok := flagByLong["name"]; !ok {
		t.Error("update missing --name")
	}
}

func TestParse_NestedSubcommands_InlineSnippet(t *testing.T) {
	src := `
#[derive(Parser)]
struct Cli {
    #[command(subcommand)]
    cmd: Commands,
}
#[derive(Subcommand)]
enum Commands {
    #[command(subcommand)]
    Provider(ProviderCommands),
    Status,
}
#[derive(Subcommand)]
enum ProviderCommands {
    List,
    Attach {
        #[arg(long)]
        name: String,
    },
    Detach,
    Status,
}
`
	tree, _ := Parse(src, "test")
	if len(tree.Commands) != 2 {
		t.Fatalf("top-level commands = %d, want 2", len(tree.Commands))
	}
	prov := findCommand(tree.Commands, []string{"provider"})
	if prov == nil {
		t.Fatal("provider not found")
	}
	if len(prov.Children) != 4 {
		t.Fatalf("provider children = %d, want 4", len(prov.Children))
	}
	want := []string{"list", "attach", "detach", "status"}
	for i, w := range want {
		if prov.Children[i].Name != w {
			t.Errorf("provider child[%d] = %q, want %q", i, prov.Children[i].Name, w)
		}
	}
}

func TestNormaliseEnumDefault(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"OutputFormat::Table", "table"},
		{"ColorChoice::Auto", "auto"},
		{"RestartPolicy::Never", "never"},
		{"table", "table"},
		{"", ""},
		{"Some::Deep::Path", "path"},
		{"PascalCase", "pascal-case"},
	}
	for _, tt := range tests {
		got := normaliseEnumDefault(tt.in)
		if got != tt.want {
			t.Errorf("normaliseEnumDefault(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
