package parity

import (
	"encoding/json"
	"testing"
)

func TestCLITree_RoundTrip(t *testing.T) {
	tree := CLITree{
		Tag: "v0.1.10",
		GlobalFlags: []Flag{
			{Name: "gateway", Long: "gateway", Short: "g", Type: "String", Global: true},
		},
		Commands: []CommandDef{
			{
				Path: []string{"sandbox"},
				Name: "sandbox",
				Children: []CommandDef{
					{
						Path: []string{"sandbox", "create"},
						Name: "create",
						Flags: []Flag{
							{Name: "name", Long: "name", Type: "String"},
						},
						Positionals: []Positional{
							{Name: "command", Type: "Vec<String>", Last: true},
						},
					},
				},
			},
		},
	}

	data, err := json.Marshal(tree)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var got CLITree
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if got.Tag != tree.Tag {
		t.Errorf("tag = %q, want %q", got.Tag, tree.Tag)
	}
	if len(got.GlobalFlags) != 1 {
		t.Fatalf("global flags = %d, want 1", len(got.GlobalFlags))
	}
	if got.GlobalFlags[0].Long != "gateway" {
		t.Errorf("global flag long = %q, want gateway", got.GlobalFlags[0].Long)
	}
	if len(got.Commands) != 1 || len(got.Commands[0].Children) != 1 {
		t.Fatal("unexpected tree structure")
	}
	create := got.Commands[0].Children[0]
	if len(create.Positionals) != 1 || !create.Positionals[0].Last {
		t.Errorf("positional Last = %v, want true", create.Positionals[0].Last)
	}
}
