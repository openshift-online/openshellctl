package main

import (
	"fmt"
	"regexp"
	"strings"
)

// normaliseEnumDefault converts a Rust enum path like OutputFormat::Table to a
// CLI-style default like "table". If the value contains "::", the last segment
// is taken and converted from PascalCase to kebab-case. Plain values are
// returned unchanged.
func normaliseEnumDefault(s string) string {
	if s == "" {
		return s
	}
	if idx := strings.LastIndex(s, "::"); idx >= 0 {
		s = s[idx+2:]
	}
	if s == strings.ToLower(s) {
		return s
	}
	return camelToKebab(s)
}

// snakeToKebab converts a Rust snake_case identifier to a CLI kebab-case flag name.
func snakeToKebab(s string) string {
	return strings.ReplaceAll(s, "_", "-")
}

// camelToKebab converts a PascalCase enum variant to a kebab-case command name.
// E.g. "SshConfig" → "ssh-config", "ListProfiles" → "list-profiles",
// "ApproveAll" → "approve-all", "InlineSecrets" → "inline-secrets".
func camelToKebab(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('-')
			}
			b.WriteByte(byte(r - 'A' + 'a'))
		} else {
			b.WriteByte(byte(r))
		}
	}
	return b.String()
}

// parsedEnum holds a Subcommand enum's variants before resolution.
type parsedEnum struct {
	name     string
	variants []parsedVariant
}

// parsedVariant is an enum variant before tree assembly.
type parsedVariant struct {
	name           string
	aliases        []string
	visibleAliases []string
	hiddenAliases  []string
	hidden         bool
	argGroups      []ArgGroup
	subcommandEnum string // non-empty → group pointing to another enum
	fields         []parsedField
}

// parsedField is a struct field or enum-variant field.
type parsedField struct {
	name          string
	rustType      string
	argAttrs      string // raw #[arg(...)] content
	isFlatten     bool
	flattenStruct string
}

// parsedStruct holds a clap::Args or Parser struct's fields.
type parsedStruct struct {
	name   string
	fields []parsedField
}

var (
	reDeriveLine   = regexp.MustCompile(`#\[derive\(([^)]+)\)\]`)
	reEnumDecl     = regexp.MustCompile(`^enum\s+(\w+)\s*\{`)
	reStructDecl   = regexp.MustCompile(`^struct\s+(\w+)\s*\{`)
	reVariantStart = regexp.MustCompile(`^\s*(\w+)\s*[\{(,]`)
	reFieldDecl    = regexp.MustCompile(`^\s*(\w+)\s*:\s*(.+?),?\s*$`)
)

// Parse reads a Rust source file and extracts the CLI tree.
// It returns the tree and a list of problems encountered during parsing.
// A non-empty problem list means the source contained constructs the
// parser did not fully understand; callers should treat these as warnings
// or errors depending on context.
func Parse(src, tag string) (CLITree, []string) {
	lines := strings.Split(src, "\n")

	enums := parseSubcommandEnums(lines)
	structs := parseArgsStructs(lines)
	globalFlags, rootSubcmdEnum := parseRootCLI(lines)
	valueEnumDefaults := parseValueEnumDefaults(lines)

	enumMap := map[string]*parsedEnum{}
	for i := range enums {
		enumMap[enums[i].name] = &enums[i]
	}
	structMap := map[string]*parsedStruct{}
	for i := range structs {
		structMap[structs[i].name] = &structs[i]
	}

	var problems []string

	var commands []CommandDef
	if rootEnum, ok := enumMap[rootSubcmdEnum]; ok {
		commands = resolveEnum(rootEnum, nil, enumMap, structMap, valueEnumDefaults)
	} else if rootSubcmdEnum != "" {
		problems = append(problems, fmt.Sprintf("root subcommand enum %q not found", rootSubcmdEnum))
	}

	return CLITree{
		Tag:         tag,
		GlobalFlags: convertFlags(globalFlags, valueEnumDefaults),
		Commands:    commands,
	}, problems
}

// parseValueEnumDefaults finds all enums deriving ValueEnum and extracts
// the #[default] variant name as a kebab-cased CLI default.
func parseValueEnumDefaults(lines []string) map[string]string {
	defaults := map[string]string{}
	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if !reDeriveLine.MatchString(trimmed) {
			continue
		}
		match := reDeriveLine.FindStringSubmatch(trimmed)
		if !strings.Contains(match[1], "ValueEnum") {
			continue
		}

		var enumName string
		for j := i + 1; j < len(lines) && j < i+10; j++ {
			t := strings.TrimSpace(lines[j])
			if m := reEnumDecl.FindStringSubmatch(t); m != nil {
				enumName = m[1]
				i = j
				break
			}
			if !strings.HasPrefix(t, "#[") && !strings.HasPrefix(t, "//") && t != "" {
				break
			}
		}
		if enumName == "" {
			continue
		}

		braceDepth := 1
		hasDefault := false
		for i++; i < len(lines); i++ {
			t := strings.TrimSpace(lines[i])
			if t == "}" {
				braceDepth--
				if braceDepth == 0 {
					break
				}
				continue
			}
			if strings.Contains(t, "#[default]") {
				hasDefault = true
				continue
			}
			if hasDefault {
				if m := reVariantStart.FindStringSubmatch(t); m != nil {
					defaults[enumName] = camelToKebab(m[1])
					hasDefault = false
				}
			}
		}
	}
	return defaults
}

// parseRootCLI extracts the root Parser struct's fields (global flags) and
// identifies which enum holds the top-level subcommands.
func parseRootCLI(lines []string) ([]parsedField, string) {
	var fields []parsedField
	var subcmdEnum string

	inParser := false
	braceDepth := 0
	pendingAttrs := []string{}

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])

		if !inParser {
			if reDeriveLine.MatchString(trimmed) {
				match := reDeriveLine.FindStringSubmatch(trimmed)
				if strings.Contains(match[1], "Parser") {
					// Scan forward to find the struct opening brace
					for j := i + 1; j < len(lines); j++ {
						t := strings.TrimSpace(lines[j])
						if reStructDecl.MatchString(t) {
							inParser = true
							braceDepth = 1
							i = j
							break
						}
						if !strings.HasPrefix(t, "#[") && t != "" {
							break
						}
					}
				}
			}
			continue
		}

		// Inside root struct
		if trimmed == "}" {
			braceDepth--
			if braceDepth == 0 {
				break
			}
			continue
		}

		if strings.HasPrefix(trimmed, "#[") {
			pendingAttrs = append(pendingAttrs, collectAttribute(lines, &i))
			continue
		}
		if strings.HasPrefix(trimmed, "///") || trimmed == "" {
			continue
		}

		m := reFieldDecl.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		fieldName := m[1]
		fieldType := cleanType(m[2])

		isSubcmd := false
		isFlatten := false
		argContent := ""
		for _, attr := range pendingAttrs {
			if strings.Contains(attr, "command(subcommand)") {
				isSubcmd = true
			}
			if strings.Contains(attr, "command(flatten)") {
				isFlatten = true
			}
			if strings.HasPrefix(attr, "arg(") {
				argContent = attr[4 : len(attr)-1]
			}
		}
		pendingAttrs = nil

		if isSubcmd {
			subcmdEnum = extractInnerType(fieldType)
			continue
		}

		fields = append(fields, parsedField{
			name:      fieldName,
			rustType:  fieldType,
			argAttrs:  argContent,
			isFlatten: isFlatten,
		})
	}

	return fields, subcmdEnum
}

// parseSubcommandEnums finds all enums deriving Subcommand.
func parseSubcommandEnums(lines []string) []parsedEnum {
	var result []parsedEnum

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if !reDeriveLine.MatchString(trimmed) {
			continue
		}
		match := reDeriveLine.FindStringSubmatch(trimmed)
		if !strings.Contains(match[1], "Subcommand") {
			continue
		}

		// Find the enum declaration (may be a few lines later)
		var enumName string
		for j := i + 1; j < len(lines) && j < i+10; j++ {
			t := strings.TrimSpace(lines[j])
			if m := reEnumDecl.FindStringSubmatch(t); m != nil {
				enumName = m[1]
				i = j
				break
			}
			if !strings.HasPrefix(t, "#[") && !strings.HasPrefix(t, "//") && t != "" {
				break
			}
		}
		if enumName == "" {
			continue
		}

		variants := parseEnumBody(lines, &i)
		result = append(result, parsedEnum{name: enumName, variants: variants})
	}

	return result
}

// parseArgsStructs finds all structs deriving clap::Args.
func parseArgsStructs(lines []string) []parsedStruct {
	var result []parsedStruct

	for i := 0; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if !reDeriveLine.MatchString(trimmed) {
			continue
		}
		match := reDeriveLine.FindStringSubmatch(trimmed)
		if !strings.Contains(match[1], "Args") && !strings.Contains(match[1], "clap::Args") {
			continue
		}

		var structName string
		for j := i + 1; j < len(lines) && j < i+5; j++ {
			t := strings.TrimSpace(lines[j])
			if m := reStructDecl.FindStringSubmatch(t); m != nil {
				structName = m[1]
				i = j
				break
			}
		}
		if structName == "" {
			continue
		}

		fields := parseStructFields(lines, &i)
		result = append(result, parsedStruct{name: structName, fields: fields})
	}

	return result
}

// parseEnumBody parses variants inside an enum { ... } block. i should
// point to the line with the opening brace.
func parseEnumBody(lines []string, i *int) []parsedVariant {
	var variants []parsedVariant
	braceDepth := 1
	pendingAttrs := []string{}
	*i++ // move past enum declaration line

	for ; *i < len(lines); *i++ {
		trimmed := strings.TrimSpace(lines[*i])

		if trimmed == "}" {
			braceDepth--
			if braceDepth == 0 {
				break
			}
			continue
		}

		if strings.HasPrefix(trimmed, "#[") {
			pendingAttrs = append(pendingAttrs, collectAttribute(lines, i))
			continue
		}
		if strings.HasPrefix(trimmed, "///") || trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}

		// Match variant start
		m := reVariantStart.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		variantName := m[1]

		// Parse command attributes
		aliases, hidden, argGroups, visibleAliases, hiddenAliasesSlice := parseCommandAttrs(pendingAttrs)

		// Determine if this variant has inline fields or is a unit variant
		var fields []parsedField
		subcmdEnum := ""

		if strings.Contains(trimmed, "{") {
			// Struct variant — parse fields until matching }
			fields, subcmdEnum = parseVariantFields(lines, i)
		} else if strings.Contains(trimmed, "(") {
			// Tuple variant — check if it's a subcommand reference
			isSubcmd := false
			for _, attr := range pendingAttrs {
				if strings.Contains(attr, "command(subcommand") {
					isSubcmd = true
				}
			}
			if isSubcmd {
				subcmdEnum = extractTupleType(trimmed)
			}
			skipToCloseParen(lines, i)
		}
		// else: unit variant (like DoctorCommands::Check)

		pendingAttrs = nil

		variants = append(variants, parsedVariant{
			name:           variantName,
			aliases:        aliases,
			visibleAliases: visibleAliases,
			hiddenAliases:  hiddenAliasesSlice,
			hidden:         hidden,
			argGroups:      argGroups,
			subcommandEnum: subcmdEnum,
			fields:         fields,
		})
	}

	return variants
}

// parseVariantFields parses the fields inside a variant { ... } block.
func parseVariantFields(lines []string, i *int) ([]parsedField, string) {
	var fields []parsedField
	subcmdEnum := ""
	braceDepth := 1
	pendingAttrs := []string{}

	*i++ // move past variant declaration line

	for ; *i < len(lines); *i++ {
		trimmed := strings.TrimSpace(lines[*i])

		for _, ch := range trimmed {
			switch ch {
			case '{':
				braceDepth++
			case '}':
				braceDepth--
			}
		}
		if braceDepth == 0 {
			break
		}

		if strings.HasPrefix(trimmed, "#[") {
			pendingAttrs = append(pendingAttrs, collectAttribute(lines, i))
			continue
		}
		if strings.HasPrefix(trimmed, "///") || trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}

		m := reFieldDecl.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		fieldName := m[1]
		fieldType := cleanType(m[2])

		isSubcmd := false
		isFlatten := false
		flattenStruct := ""
		argContent := ""
		for _, attr := range pendingAttrs {
			if strings.Contains(attr, "command(subcommand") {
				isSubcmd = true
			}
			if strings.Contains(attr, "command(flatten") {
				isFlatten = true
				flattenStruct = extractInnerType(fieldType)
			}
			if strings.HasPrefix(attr, "arg(") {
				argContent = attr[4 : len(attr)-1]
			}
		}
		pendingAttrs = nil

		if isSubcmd {
			subcmdEnum = extractInnerType(fieldType)
			continue
		}

		fields = append(fields, parsedField{
			name:          fieldName,
			rustType:      fieldType,
			argAttrs:      argContent,
			isFlatten:     isFlatten,
			flattenStruct: flattenStruct,
		})
	}

	return fields, subcmdEnum
}

// parseStructFields parses fields inside a struct { ... } block.
func parseStructFields(lines []string, i *int) []parsedField {
	var fields []parsedField
	braceDepth := 1
	pendingAttrs := []string{}

	*i++

	for ; *i < len(lines); *i++ {
		trimmed := strings.TrimSpace(lines[*i])

		if trimmed == "}" {
			braceDepth--
			if braceDepth == 0 {
				break
			}
			continue
		}

		if strings.HasPrefix(trimmed, "#[") {
			pendingAttrs = append(pendingAttrs, collectAttribute(lines, i))
			continue
		}
		if strings.HasPrefix(trimmed, "///") || trimmed == "" || strings.HasPrefix(trimmed, "//") {
			continue
		}

		m := reFieldDecl.FindStringSubmatch(trimmed)
		if m == nil {
			continue
		}
		fieldName := m[1]
		fieldType := cleanType(m[2])

		argContent := ""
		for _, attr := range pendingAttrs {
			if strings.HasPrefix(attr, "arg(") {
				argContent = attr[4 : len(attr)-1]
			}
		}
		pendingAttrs = nil

		fields = append(fields, parsedField{
			name:     fieldName,
			rustType: fieldType,
			argAttrs: argContent,
		})
	}

	return fields
}

// collectAttribute reads a potentially multi-line #[...] attribute and
// returns the inner content (e.g. "arg(long, short = 'g')" for #[arg(...)]).
// Advances *i past the attribute. Handles brackets inside quoted strings
// (e.g. value_name = "KEY[=VALUE]") without truncating the attribute.
func collectAttribute(lines []string, i *int) string {
	line := strings.TrimSpace(lines[*i])
	inner := strings.TrimPrefix(line, "#[")

	if idx := findUnquotedClosingBracket(inner); idx >= 0 {
		return strings.TrimSpace(inner[:idx])
	}

	var parts []string
	parts = append(parts, inner)
	for *i++; *i < len(lines); *i++ {
		t := strings.TrimSpace(lines[*i])
		parts = append(parts, t)
		combined := strings.Join(parts, " ")
		if idx := findUnquotedClosingBracket(combined); idx >= 0 {
			return strings.TrimSpace(combined[:idx])
		}
	}

	return strings.TrimSpace(strings.Join(parts, " "))
}

// findUnquotedClosingBracket returns the index of the outermost ] that is not
// inside a quoted string or nested brackets. Returns -1 if not found.
func findUnquotedClosingBracket(s string) int {
	depth := 0
	inQuote := false
	var quoteChar byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inQuote {
			if ch == quoteChar {
				inQuote = false
			}
			continue
		}
		switch ch {
		case '"', '\'':
			inQuote = true
			quoteChar = ch
		case '[':
			depth++
		case ']':
			if depth > 0 {
				depth--
			} else {
				return i
			}
		}
	}
	return -1
}

// parseCommandAttrs extracts aliases, hidden, and arg groups from #[command(...)] attributes.
func parseCommandAttrs(attrs []string) (aliases []string, hidden bool, argGroups []ArgGroup, visibleAliases []string, hiddenAliases []string) {
	for _, attr := range attrs {
		inner, ok := strings.CutPrefix(attr, "command(")
		if !ok {
			continue
		}
		inner, _ = strings.CutSuffix(inner, ")")

		// aliases — distinguish visible_alias from (hidden) alias
		for _, part := range splitAttrParts(inner) {
			part = strings.TrimSpace(part)
			if strings.HasPrefix(part, "visible_alias =") || strings.HasPrefix(part, "visible_alias=") {
				val := extractQuoted(part)
				if val != "" {
					aliases = append(aliases, val)
					visibleAliases = append(visibleAliases, val)
				}
			} else if strings.HasPrefix(part, "alias =") || strings.HasPrefix(part, "alias=") {
				val := extractQuoted(part)
				if val != "" {
					aliases = append(aliases, val)
					hiddenAliases = append(hiddenAliases, val)
				}
			}
		}

		// hidden
		if strings.Contains(inner, "hide = true") || strings.Contains(inner, "hidden = true") {
			hidden = true
		}

		// arg groups: group = clap::ArgGroup::new("name")...
		for _, part := range splitAttrParts(inner) {
			part = strings.TrimSpace(part)
			if !strings.HasPrefix(part, "group = clap::ArgGroup::new(") && !strings.HasPrefix(part, "group=clap::ArgGroup::new(") {
				continue
			}
			if ag, ok := parseArgGroupDecl(part); ok {
				argGroups = append(argGroups, ag)
			}
		}
	}
	return
}

// parseArgGroupDecl parses a clap::ArgGroup::new("name").required(bool).multiple(bool).args([...]) declaration.
func parseArgGroupDecl(s string) (ArgGroup, bool) {
	var ag ArgGroup

	_, after, found := strings.Cut(s, `ArgGroup::new("`)
	if !found {
		return ag, false
	}
	name, _, found := strings.Cut(after, `"`)
	if !found {
		return ag, false
	}
	ag.Name = name

	if strings.Contains(s, ".required(true)") {
		ag.Required = true
	}
	if strings.Contains(s, ".multiple(true)") {
		ag.Multiple = true
	}

	_, argsBody, found := strings.Cut(s, ".args([")
	if found {
		argsList, _, _ := strings.Cut(argsBody, "])")
		for _, item := range strings.Split(argsList, ",") {
			item = strings.TrimSpace(item)
			item = strings.Trim(item, "\"")
			if item != "" {
				ag.Args = append(ag.Args, item)
			}
		}
	}

	return ag, true
}

// resolveEnum recursively resolves a Subcommand enum into CommandDefs.
func resolveEnum(enum *parsedEnum, parentPath []string, enumMap map[string]*parsedEnum, structMap map[string]*parsedStruct, valueEnumDefaults map[string]string) []CommandDef {
	var result []CommandDef

	for _, v := range enum.variants {
		cmdName := camelToKebab(v.name)
		path := append(append([]string{}, parentPath...), cmdName)

		cmd := CommandDef{
			Path:           path,
			Name:           cmdName,
			Aliases:        v.aliases,
			VisibleAliases: v.visibleAliases,
			HiddenAliases:  v.hiddenAliases,
			Hidden:         v.hidden,
			ArgGroups:      v.argGroups,
		}

		if v.subcommandEnum != "" {
			childEnum, ok := enumMap[v.subcommandEnum]
			if ok {
				cmd.Children = resolveEnum(childEnum, path, enumMap, structMap, valueEnumDefaults)
			}
		} else {
			allFields := expandFlattenedFields(v.fields, structMap)
			cmd.Flags, cmd.Positionals = classifyFields(allFields, valueEnumDefaults)
		}

		result = append(result, cmd)
	}

	return result
}

// expandFlattenedFields replaces flatten fields with the referenced struct's fields.
func expandFlattenedFields(fields []parsedField, structMap map[string]*parsedStruct) []parsedField {
	var result []parsedField
	for _, f := range fields {
		if f.isFlatten && f.flattenStruct != "" {
			if s, ok := structMap[f.flattenStruct]; ok {
				result = append(result, s.fields...)
				continue
			}
		}
		result = append(result, f)
	}
	return result
}

// classifyFields splits parsed fields into flags and positionals.
func classifyFields(fields []parsedField, valueEnumDefaults map[string]string) ([]Flag, []Positional) {
	var flags []Flag
	var positionals []Positional

	for _, f := range fields {
		if f.isFlatten {
			continue
		}

		isPositional := isPositionalField(f)

		if isPositional {
			p := Positional{
				Name: snakeToKebab(f.name),
				Type: f.rustType,
			}
			if containsAttrKey(f.argAttrs, "required") {
				p.Required = true
			}
			if containsAttrKey(f.argAttrs, "last") {
				p.Last = true
			}
			if na := extractAttrValue(f.argAttrs, "num_args"); na != "" {
				p.NumArgs = na
			}
			if rup := extractAttrStringValue(f.argAttrs, "required_unless_present"); rup != "" {
				p.RequiredUnlessPresent = rup
			}
			positionals = append(positionals, p)
		} else {
			flags = append(flags, fieldToFlag(f, valueEnumDefaults))
		}
	}

	return flags, positionals
}

// isPositionalField determines whether a field is a positional argument.
// A field is positional if it has no long/short in #[arg()] and doesn't have
// action = Help/Version/Count.
func isPositionalField(f parsedField) bool {
	if f.argAttrs == "" {
		return true
	}
	attrs := f.argAttrs
	if containsAttrKey(attrs, "long") || containsAttrKey(attrs, "short") {
		return false
	}
	if strings.Contains(attrs, "action = clap::ArgAction::Help") ||
		strings.Contains(attrs, "action = clap::ArgAction::Version") ||
		strings.Contains(attrs, "action = clap::ArgAction::Count") {
		return false
	}
	return true
}

// fieldToFlag converts a parsed field into a Flag.
func fieldToFlag(f parsedField, valueEnumDefaults map[string]string) Flag {
	flag := Flag{
		Name: f.name,
		Type: f.rustType,
	}

	attrs := f.argAttrs

	hasExplicitLong := containsAttrKey(attrs, "long")
	hasShort := containsAttrKey(attrs, "short")

	// Long name: only derive from field name when long is explicitly present
	// or when neither short nor long are specified (clap's default). A field
	// with only short and no long is short-only.
	if longVal := extractAttrStringValue(attrs, "long"); longVal != "" {
		flag.Long = longVal
	} else if hasExplicitLong || !hasShort {
		flag.Long = snakeToKebab(f.name)
	}

	// Short name
	if shortVal := extractAttrCharValue(attrs, "short"); shortVal != "" {
		flag.Short = shortVal
	} else if containsAttrBareKey(attrs, "short") {
		if len(f.name) > 0 {
			flag.Short = string(f.name[0])
		}
	}

	// Env
	if envVal := extractAttrStringValue(attrs, "env"); envVal != "" {
		flag.Env = envVal
	}

	// Default
	if defVal := extractAttrStringValue(attrs, "default_value"); defVal != "" {
		flag.Default = defVal
	} else if defVal := extractAttrValue(attrs, "default_value_t"); defVal != "" {
		flag.Default = normaliseEnumDefault(defVal)
	} else if containsAttrBareKey(attrs, "default_value_t") {
		typeName := extractInnerType(f.rustType)
		if def, ok := valueEnumDefaults[typeName]; ok {
			flag.Default = def
		}
	}

	// NumArgs
	if na := extractAttrValue(attrs, "num_args"); na != "" {
		flag.NumArgs = na
	}

	// DefaultMissingValue
	if dmv := extractAttrStringValue(attrs, "default_missing_value"); dmv != "" {
		flag.DefaultMissingValue = dmv
	} else if containsAttrKey(attrs, "default_missing_value") {
		flag.DefaultMissingValue = ""
	}

	// ValueParser choice lists: value_parser = ["a", "b", "c"]
	if vp := extractAttrList(attrs, "value_parser"); len(vp) > 0 {
		flag.ValueParserChoices = vp
	}

	// Conflicts — merge conflicts_with and conflicts_with_all
	if cw := extractAttrStringValue(attrs, "conflicts_with"); cw != "" {
		flag.ConflictsWith = append(flag.ConflictsWith, cw)
	}
	if cwa := extractAttrList(attrs, "conflicts_with_all"); len(cwa) > 0 {
		flag.ConflictsWith = append(flag.ConflictsWith, cwa...)
	}

	// Requires
	if req := extractAttrStringValue(attrs, "requires"); req != "" {
		flag.Requires = []string{req}
	}

	// Overrides
	if ow := extractAttrStringValue(attrs, "overrides_with"); ow != "" {
		flag.OverridesWith = ow
	}

	// Hidden
	if strings.Contains(attrs, "hide = true") || strings.Contains(attrs, "hidden = true") {
		flag.Hidden = true
	}

	// Value enum
	if containsAttrBareKey(attrs, "value_enum") {
		flag.ValueEnum = true
	}

	// Global — matches both bare `global` and `global = true`
	if containsAttrKey(attrs, "global") {
		flag.Global = true
	}

	// Group
	if grp := extractAttrStringValue(attrs, "group"); grp != "" {
		flag.Group = grp
	}

	return flag
}

// convertFlags converts parsed fields to Flags (for global flags).
func convertFlags(fields []parsedField, valueEnumDefaults map[string]string) []Flag {
	var result []Flag
	for _, f := range fields {
		result = append(result, fieldToFlag(f, valueEnumDefaults))
	}
	return result
}

// --- Attribute parsing helpers ---

// splitAttrParts splits an attribute's inner content on commas, respecting
// parenthesized groups and quoted strings.
func splitAttrParts(s string) []string {
	var parts []string
	depth := 0
	inQuote := false
	quoteChar := byte(0)
	start := 0

	for i := 0; i < len(s); i++ {
		ch := s[i]
		if inQuote {
			if ch == quoteChar {
				inQuote = false
			}
			continue
		}
		if ch == '"' || ch == '\'' {
			inQuote = true
			quoteChar = ch
			continue
		}
		switch {
		case ch == '(' || ch == '[':
			depth++
		case ch == ')' || ch == ']':
			depth--
		case ch == ',' && depth == 0:
			parts = append(parts, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	if start < len(s) {
		parts = append(parts, strings.TrimSpace(s[start:]))
	}
	return parts
}

// containsAttrKey checks if a key appears in an attribute (as bare key or key = ...).
func containsAttrKey(attrs, key string) bool {
	for _, part := range splitAttrParts(attrs) {
		name := strings.SplitN(part, "=", 2)[0]
		name = strings.TrimSpace(name)
		if name == key {
			return true
		}
	}
	return false
}

// containsAttrBareKey checks if a key appears as a bare keyword (no = sign) in attrs.
func containsAttrBareKey(attrs, key string) bool {
	for _, part := range splitAttrParts(attrs) {
		part = strings.TrimSpace(part)
		if part == key {
			return true
		}
	}
	return false
}

// extractAttrStringValue extracts a quoted string value for a given key.
// E.g. for `long = "env"` returns "env".
func extractAttrStringValue(attrs, key string) string {
	for _, part := range splitAttrParts(attrs) {
		name := strings.SplitN(part, "=", 2)[0]
		name = strings.TrimSpace(name)
		if name != key {
			continue
		}
		return extractQuoted(part)
	}
	return ""
}

// extractAttrCharValue extracts a char value for a short flag.
// E.g. for `short = 'g'` returns "g".
func extractAttrCharValue(attrs, key string) string {
	for _, part := range splitAttrParts(attrs) {
		name := strings.SplitN(part, "=", 2)[0]
		name = strings.TrimSpace(name)
		if name != key {
			continue
		}
		if _, after, ok := strings.Cut(part, "'"); ok {
			if val, _, ok := strings.Cut(after, "'"); ok {
				return val
			}
		}
		return extractQuoted(part)
	}
	return ""
}

// extractAttrValue extracts a raw value (may not be quoted).
func extractAttrValue(attrs, key string) string {
	for _, part := range splitAttrParts(attrs) {
		name, rest, hasSep := strings.Cut(part, "=")
		name = strings.TrimSpace(name)
		if name != key || !hasSep {
			continue
		}
		val := strings.TrimSpace(rest)
		for _, q := range []string{`"`, `'`} {
			if after, ok := strings.CutPrefix(val, q); ok {
				val, _ = strings.CutSuffix(after, q)
				break
			}
		}
		return val
	}
	return ""
}

// extractAttrList extracts a list value like ["a", "b", "c"].
func extractAttrList(attrs, key string) []string {
	for _, part := range splitAttrParts(attrs) {
		parts := strings.SplitN(part, "=", 2)
		name := strings.TrimSpace(parts[0])
		if name != key || len(parts) < 2 {
			continue
		}
		val := strings.TrimSpace(parts[1])
		// Strip [ ]
		val = strings.TrimPrefix(val, "[")
		val = strings.TrimSuffix(val, "]")
		var items []string
		for _, item := range strings.Split(val, ",") {
			item = strings.TrimSpace(item)
			item = strings.Trim(item, "\"")
			if item != "" {
				items = append(items, item)
			}
		}
		return items
	}
	return nil
}

// extractQuoted returns the first quoted string found in s.
func extractQuoted(s string) string {
	if _, after, ok := strings.Cut(s, `"`); ok {
		if val, _, ok := strings.Cut(after, `"`); ok {
			return val
		}
	}
	return ""
}

// extractInnerType extracts the inner type from Option<T> or the bare type.
func extractInnerType(t string) string {
	if inner, ok := strings.CutPrefix(t, "Option<"); ok {
		inner, _ = strings.CutSuffix(inner, ">")
		return inner
	}
	return t
}

// cleanType strips trailing commas and whitespace from a Rust type.
func cleanType(t string) string {
	t = strings.TrimSpace(t)
	t = strings.TrimSuffix(t, ",")
	return strings.TrimSpace(t)
}

// extractTupleType extracts the type from a tuple variant like "Provider(SandboxProviderCommands),".
func extractTupleType(line string) string {
	start := strings.Index(line, "(")
	end := strings.Index(line, ")")
	if start < 0 || end < 0 || end <= start {
		return ""
	}
	return strings.TrimSpace(line[start+1 : end])
}

// skipToCloseParen advances past a tuple variant's closing paren.
func skipToCloseParen(lines []string, i *int) {
	depth := 0
	for ; *i < len(lines); *i++ {
		for _, ch := range lines[*i] {
			switch ch {
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 {
					return
				}
			}
		}
	}
}
