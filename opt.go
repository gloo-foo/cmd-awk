package command

import (
	"maps"

	gloo "github.com/gloo-foo/framework"
)

// Option is one setting of [Awk].
type Option = gloo.Option[Settings]

type (
	// AwkFieldSeparator is what separates the fields of a line (-F).
	//
	//   - One space, the default: runs of spaces, tabs and newlines. They have no
	//     effect at the start and at the end of a line.
	//   - The empty text: nothing, so each character is a field.
	//   - One other character: that character.
	//   - A longer text: each longest match of this regular expression, in the
	//     syntax of the regexp package. An empty match separates nothing.
	AwkFieldSeparator string
	// AwkOutputFieldSeparator is what joins the values of [Context.Print] and the
	// fields of a changed line (-v OFS=). The default is one space.
	AwkOutputFieldSeparator string
)

// AwkVariable is a variable that has its value before the program starts (-v).
type AwkVariable struct {
	Value any
	Name  string
}

// Settings is what the options of one [Awk] call select.
type Settings struct {
	variables            map[string]any
	fieldSeparator       AwkFieldSeparator
	outputFieldSeparator AwkOutputFieldSeparator
}

// Configure returns the settings with v in effect.
func (v AwkFieldSeparator) Configure(s Settings) Settings { s.fieldSeparator = v; return s }

// Configure returns the settings with v in effect.
func (v AwkOutputFieldSeparator) Configure(s Settings) Settings { s.outputFieldSeparator = v; return s }

// Configure returns the settings with v in effect.
func (v AwkVariable) Configure(s Settings) Settings {
	s.variables = with(s.variables, v)
	return s
}

// with returns a copy of variables that holds v.
func with(variables map[string]any, v AwkVariable) map[string]any {
	out := maps.Clone(variables)
	if out == nil {
		out = map[string]any{}
	}
	out[v.Name] = v.Value
	return out
}
