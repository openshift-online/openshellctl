package cli

import (
	"testing"

	"github.com/spf13/viper"
)

// TestStringArray_NoCommaSplitting verifies that repeatable flags use
// StringArray (not StringSlice), so commas in values are preserved.
// This is Decision D7: match upstream clap Vec<String> semantics.
func TestStringArray_NoCommaSplitting(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)

	root := NewRootCommand()

	tests := []struct {
		cmdPath []string
		flag    string
	}{
		{[]string{"sandbox", "create"}, "env"},
		{[]string{"sandbox", "create"}, "label"},
		{[]string{"sandbox", "create"}, "provider"},
		{[]string{"sandbox", "create"}, "upload"},
		{[]string{"sandbox", "exec"}, "env"},
		{[]string{"logs"}, "source"},
	}

	for _, tt := range tests {
		cmd := root
		for _, seg := range tt.cmdPath {
			var found bool
			for _, c := range cmd.Commands() {
				if c.Name() == seg {
					cmd = c
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("command %v not found", tt.cmdPath)
			}
		}

		f := cmd.Flags().Lookup(tt.flag)
		if f == nil {
			t.Errorf("%v: flag --%s not found", tt.cmdPath, tt.flag)
			continue
		}

		if err := f.Value.Set("a,b,c"); err != nil {
			t.Errorf("%v: --%s Set(\"a,b,c\"): %v", tt.cmdPath, tt.flag, err)
			continue
		}

		got := f.Value.String()
		// StringArray: Set("a,b,c") produces `["a,b,c"]` (one element, quoted)
		// StringSlice: Set("a,b,c") produces `[a,b,c]` (three elements, unquoted)
		if got != `["a,b,c"]` {
			t.Errorf("%v: --%s = %s after Set(\"a,b,c\"), want [\"a,b,c\"] (StringArray preserves commas); likely still StringSlice", tt.cmdPath, tt.flag, got)
		}
	}
}
