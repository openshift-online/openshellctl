package parity

// CLITree is the top-level output of the extractor.
type CLITree struct {
	Tag         string       `json:"tag"`
	GlobalFlags []Flag       `json:"global_flags"`
	Commands    []CommandDef `json:"commands"`
}

// CommandDef describes a command node — either a group (has children) or a
// leaf (has flags/positionals).
type CommandDef struct {
	Path           []string     `json:"path"`
	Name           string       `json:"name"`
	Aliases        []string     `json:"aliases"`
	VisibleAliases []string     `json:"visible_aliases,omitempty"`
	HiddenAliases  []string     `json:"hidden_aliases,omitempty"`
	Hidden         bool         `json:"hidden,omitempty"`
	ArgGroups      []ArgGroup   `json:"arg_groups,omitempty"`
	Positionals    []Positional `json:"positionals,omitempty"`
	Flags          []Flag       `json:"flags,omitempty"`
	Children       []CommandDef `json:"children,omitempty"`
}

// ArgGroup describes a command-level clap::ArgGroup declaration.
type ArgGroup struct {
	Name     string   `json:"name"`
	Args     []string `json:"args"`
	Required bool     `json:"required,omitempty"`
	Multiple bool     `json:"multiple,omitempty"`
}

// Positional describes a positional argument (no --long prefix).
type Positional struct {
	Name                  string `json:"name"`
	Type                  string `json:"type"`
	Required              bool   `json:"required,omitempty"`
	Last                  bool   `json:"last,omitempty"`
	NumArgs               string `json:"num_args,omitempty"`
	RequiredUnlessPresent string `json:"required_unless_present,omitempty"`
}

// Flag describes a named flag (--long or -short).
type Flag struct {
	Name                  string   `json:"name"`
	Long                  string   `json:"long"`
	Short                 string   `json:"short,omitempty"`
	Type                  string   `json:"type"`
	Default               string   `json:"default,omitempty"`
	DefaultMissingValue   string   `json:"default_missing_value,omitempty"`
	Env                   string   `json:"env,omitempty"`
	NumArgs               string   `json:"num_args,omitempty"`
	ValueParserChoices    []string `json:"value_parser_choices,omitempty"`
	RequiredUnlessPresent string   `json:"required_unless_present,omitempty"`
	ConflictsWith         []string `json:"conflicts_with,omitempty"`
	Requires              []string `json:"requires,omitempty"`
	OverridesWith         string   `json:"overrides_with,omitempty"`
	Hidden                bool     `json:"hidden,omitempty"`
	ValueEnum             bool     `json:"value_enum,omitempty"`
	Global                bool     `json:"global,omitempty"`
	Group                 string   `json:"group,omitempty"`
}
