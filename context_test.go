package command_test

import (
	"math"
	"slices"
	"testing"

	command "github.com/gloo-foo/cmd-awk"
)

// contextOf returns the context of a line.
func contextOf(t *testing.T, line string, options ...command.Option) command.Context {
	t.Helper()
	var got command.Context
	run(t, script{action: func(c command.Context) (command.Context, string, bool) {
		got = c
		return c, "", false
	}}, line, options...)
	return got
}

// check compares the whole line, the fields and their number.
func check(t *testing.T, c command.Context, line string, fields ...string) {
	t.Helper()
	if c.Field(0) != line || !slices.Equal(c.Fields(), fields) || c.NF() != len(fields) {
		t.Errorf("got the line %q with %d fields %q, want %q with %q", c.Field(0), c.NF(), c.Fields(), line, fields)
	}
}

func TestContext_Field(t *testing.T) {
	c := contextOf(t, "a b")
	for index, want := range map[int]string{-1: "", 0: "a b", 1: "a", 2: "b", 3: "", 99: ""} {
		if got := c.Field(index); got != want {
			t.Errorf("Field(%d) = %q, want %q", index, got, want)
		}
	}
	if c.NR() != 1 {
		t.Errorf("NR() = %d, want 1", c.NR())
	}
}

func TestContext_SetField(t *testing.T) {
	tests := []struct {
		name, text, line string
		fields           []string
		index            int
	}{
		{name: "F1 the whole line", index: 0, text: "x  y z", line: "x  y z", fields: []string{"x", "y", "z"}},
		{name: "F1 an empty line", index: 0},
		{name: "F2 a field", index: 1, text: "X", line: "X-b", fields: []string{"X", "b"}},
		{name: "F2 the last field", index: 2, text: "X y", line: "a-X y", fields: []string{"a", "X y"}},
		{name: "F3 the next field", index: 3, text: "c", line: "a-b-c", fields: []string{"a", "b", "c"}},
		{
			name:   "F3 empty fields before it",
			index:  5,
			text:   "e",
			line:   "a-b---e",
			fields: []string{"a", "b", "", "", "e"},
		},
		{name: "F4 a negative index", index: -1, text: "X", line: "a  b", fields: []string{"a", "b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := contextOf(t, "a  b", command.AwkOutputFieldSeparator("-"))
			check(t, c.SetField(tt.index, tt.text), tt.line, tt.fields...)
			check(t, c, "a  b", "a", "b")
		})
	}
}

func TestContext_Zero(t *testing.T) {
	var zero command.Context
	check(t, zero, "")
	check(t, zero.SetField(0, "a\nb"), "a\nb", "a", "b")
}

func TestContext_FieldsIsACopy(t *testing.T) {
	c := contextOf(t, "a b")
	c.Fields()[0] = "X"
	check(t, c, "a b", "a", "b")
}

func TestContext_SetVar(t *testing.T) {
	for name, options := range map[string][]command.Option{
		"no variables":  nil,
		"one variable":  {command.AwkVariable{Name: "a", Value: 1}},
		"the last wins": {command.AwkVariable{Name: "a", Value: 0}, command.AwkVariable{Name: "a", Value: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			c := contextOf(t, "", options...)
			before := c.Var("a")
			changed := c.SetVar("a", 2).SetVar("b", 3)
			if len(options) > 0 && before != 1 {
				t.Errorf("Var(a) = %v, want 1", before)
			}
			if changed.Var("a") != 2 || changed.Var("b") != 3 || changed.Var("c") != nil {
				t.Errorf("got %v, %v, %v, want 2, 3 and nil", changed.Var("a"), changed.Var("b"), changed.Var("c"))
			}
			if c.Var("a") != before || c.Var("b") != nil {
				t.Errorf("SetVar changed the context it was called on")
			}
		})
	}
}

func TestContext_Print(t *testing.T) {
	c := contextOf(t, "a  b", command.AwkOutputFieldSeparator("-"))
	tests := []struct {
		want   string
		values []any
	}{
		{want: "a  b"},
		{want: "x-1-true", values: []any{"x", 1, true}},
		{want: "1000000-0.1-3.14159", values: []any{1e6, 0.1, math.Pi}},
		{want: "4611686018427387904--4611686018427387904", values: []any{float64(1 << 62), -float64(1 << 62)}},
		{want: "9.22337e+18--9.22337e+18-1e-07", values: []any{float64(1 << 63), -float64(1 << 63), 1e-7}},
		{want: "+Inf-NaN", values: []any{math.Inf(1), math.NaN()}},
	}
	for _, tt := range tests {
		if got := c.Print(tt.values...); got != tt.want {
			t.Errorf("Print(%v) = %q, want %q", tt.values, got, tt.want)
		}
	}
}
