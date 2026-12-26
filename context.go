package command

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Context is what a [Program] knows about the current line. It is a value: the
// Set methods return a changed copy, and a program returns that copy to keep it
// for the next line. The zero Context is an empty line without a number.
type Context struct {
	variables       map[string]any
	split           splitter
	outputSeparator string
	line            string
	fields          []string
	number          int
}

// NR returns the number of the current line. The first line is 1.
func (c Context) NR() int { return c.number }

// NF returns the number of fields.
func (c Context) NF() int { return len(c.fields) }

// Field returns the whole line for 0, and the first field for 1. The text of a
// field that is not there is empty.
func (c Context) Field(index int) string {
	switch {
	case index == 0:
		return c.line
	case index < 0 || index > len(c.fields):
		return ""
	default:
		return c.fields[index-1]
	}
}

// SetField returns a copy in which a field has the given text.
//
//   - F1: A new text for field 0 is a new line, which is cut into fields again.
//   - F2: A new text for another field joins all fields with the output separator
//     into the new line.
//   - F3: A field after the last one adds the empty fields before it.
//   - F4: A negative index changes nothing.
func (c Context) SetField(index int, text string) Context {
	switch {
	case index < 0:
		return c
	case index == 0:
		c.line, c.fields = text, c.cut(record(text))
		return c
	}
	fields := make([]string, max(len(c.fields), index))
	copy(fields, c.fields)
	fields[index-1] = text
	c.line, c.fields = strings.Join(fields, c.outputSeparator), fields
	return c
}

// cut returns the fields of a line. The zero Context cuts at blanks.
func (c Context) cut(text record) []string {
	if c.split == nil {
		return splitBlanks(text)
	}
	return c.split(text)
}

// Fields returns a copy of all fields.
func (c Context) Fields() []string { return slices.Clone(c.fields) }

// Var returns the value of a variable, or nil if it has none.
func (c Context) Var(name string) any { return c.variables[name] }

// SetVar returns a copy in which a variable has the given value.
func (c Context) SetVar(name string, value any) Context {
	c.variables = with(c.variables, AwkVariable{Name: name, Value: value})
	return c
}

// Print returns the values as text, joined with the output separator, or the
// whole line if there are none. A float64 is a number of awk: a whole number of
// less than 64 bits has all its digits, and another number has 6 digits.
func (c Context) Print(values ...any) string {
	if len(values) == 0 {
		return c.line
	}
	texts := make([]string, len(values))
	for i, value := range values {
		texts[i] = textOf(value)
	}
	return strings.Join(texts, c.outputSeparator)
}

// maxWhole is the limit of the whole numbers that an int64 holds.
const maxWhole = 1 << 63

// textOf returns a value as text.
func textOf(value any) string {
	number, isFloat := value.(float64)
	switch {
	case !isFloat:
		return fmt.Sprint(value)
	case number == math.Trunc(number) && math.Abs(number) < maxWhole:
		return fmt.Sprintf("%d", int64(number))
	default:
		return fmt.Sprintf("%.6g", number)
	}
}
