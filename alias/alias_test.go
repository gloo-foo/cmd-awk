package alias_test

import (
	"slices"
	"testing"

	"github.com/gloo-foo/testable"

	awk "github.com/gloo-foo/cmd-awk/alias"
)

// swap outputs a variable and the 2 fields of a line, the last one first.
type swap struct{ awk.SimpleProgram }

func (swap) Action(c awk.Context) (awk.Context, string, bool) {
	return c, c.Print(c.Var("tag"), c.Field(2), c.Field(1)), true
}

// The alias package gives the names of the command package without their
// prefix. A wrong name compiles, so the test checks the effect of each name.
func TestAlias(t *testing.T) {
	var program awk.Program = swap{}
	options := []awk.Option{
		awk.FieldSeparator(","), awk.OutputFieldSeparator("-"), awk.Variable{Name: "tag", Value: "t"},
	}
	got, err := testable.TestLines(awk.Awk(program, options...), "a b,c\n")
	if err != nil || !slices.Equal(got, []string{"t-c-a b"}) {
		t.Errorf("got %q, %v", got, err)
	}
}
