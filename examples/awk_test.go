// Package awk_test shows programs of awk in Go. The line above each call is the
// same program in the language of awk.
package awk_test

import (
	"context"
	"os"
	"strconv"
	"strings"

	gloo "github.com/gloo-foo/framework"
	"github.com/spf13/afero"

	awk "github.com/gloo-foo/cmd-awk/alias"
)

// runFile writes the output of a program for a file of testdata.
func runFile(program awk.Program, name gloo.File, options ...awk.Option) {
	lines := gloo.ByteFileSource(afero.NewOsFs(), []gloo.File{"testdata/" + name})
	_, err := gloo.Into(context.Background(), lines, awk.Awk(program, options...), gloo.ByteWriteTo(os.Stdout))
	if err != nil {
		panic(err)
	}
}

// number returns a field as a number. As in awk, other text is 0.
func number(c awk.Context, index int) float64 {
	value, err := strconv.ParseFloat(c.Field(index), 64)
	if err != nil {
		return 0
	}
	return value
}

// secondField outputs one field.
type secondField struct{ awk.SimpleProgram }

func (secondField) Action(c awk.Context) (awk.Context, string, bool) { return c, c.Field(2), true }

func ExampleAwk_field() {
	// awk '{print $2}' simple_fields.txt
	runFile(secondField{}, "simple_fields.txt")
	// Output:
	// two
	// beta
	// second
}

// errorLines selects lines with a condition.
type errorLines struct{ awk.SimpleProgram }

func (errorLines) Condition(c awk.Context) bool { return strings.Contains(c.Field(0), "ERROR") }

func ExampleAwk_condition() {
	// awk '/ERROR/' log_entries.txt
	runFile(errorLines{}, "log_entries.txt")
	// Output:
	// 2024-01-15 10:24:12 ERROR Connection failed
	// 2024-01-15 10:25:45 ERROR Database timeout
}

// average keeps a sum in a variable, and outputs only at the end.
type average struct{ awk.SimpleProgram }

func (average) Action(c awk.Context) (awk.Context, string, bool) {
	sum, _ := c.Var("sum").(float64)
	return c.SetVar("sum", sum+number(c, 1)), "", false
}

func (average) End(c awk.Context) (string, error) {
	sum, _ := c.Var("sum").(float64)
	return c.Print("average", sum/float64(c.NR())), nil
}

func ExampleAwk_average() {
	// awk '{sum += $1} END {print "average", sum/NR}' numbers.txt
	runFile(average{}, "numbers.txt")
	// Output:
	// average 25
}

// people changes the order of the fields, and starts with a header.
type people struct{ awk.SimpleProgram }

func (people) Action(c awk.Context) (awk.Context, string, bool) {
	line := c.Print(c.Field(3), c.Field(1))
	if c.NR() == 1 {
		line = "city;name\n" + line
	}
	return c, line, true
}

func ExampleAwk_separators() {
	// awk -F, -v 'OFS=;' 'NR == 1 {print "city", "name"} {print $3, $1}' people.csv
	runFile(people{}, "people.csv", awk.FieldSeparator(","), awk.OutputFieldSeparator(";"))
	// Output:
	// city;name
	// NYC;Alice
	// LA;Bob
	// Chicago;Charlie
	// Boston;Diana
}

// unique outputs only the first of equal lines. It keeps its own state.
type unique struct {
	awk.SimpleProgram
	seen map[string]bool
}

func (u unique) Condition(c awk.Context) bool {
	isSeen := u.seen[c.Field(0)]
	u.seen[c.Field(0)] = true
	return !isSeen
}

func ExampleAwk_unique() {
	// awk '!seen[$0]++' duplicates.txt
	runFile(unique{seen: map[string]bool{}}, "duplicates.txt")
	// Output:
	// apple
	// banana
	// cherry
	// grape
}

// raise changes a field, which changes the line too.
type raise struct{ awk.SimpleProgram }

func (raise) Condition(c awk.Context) bool {
	limit, _ := c.Var("limit").(float64)
	return number(c, 2) >= limit
}

func (raise) Action(c awk.Context) (awk.Context, string, bool) {
	c = c.SetField(2, c.Print(number(c, 2)*2))
	return c, c.Print(), true
}

func ExampleAwk_setField() {
	// awk -v limit=2 '$2 >= limit {$2 *= 2; print}' prices.txt
	runFile(raise{}, "prices.txt", awk.Variable{Name: "limit", Value: 2.0})
	// Output:
	// grape 4.6
	// cherry 6
}
