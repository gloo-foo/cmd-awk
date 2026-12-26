package command_test

import (
	"errors"
	"testing"

	command "github.com/gloo-foo/cmd-awk"
)

func TestAwkFieldSeparator(t *testing.T) {
	tests := []struct {
		name, separator, line string
		want                  []string
	}{
		{name: "one space", separator: " ", line: " \ta \t b ", want: []string{"a", "b"}},
		{name: "one space, other blanks are text", separator: " ", line: "a\u00a0b\rc", want: []string{"a\u00a0b\rc"}},
		{name: "one space, no fields", separator: " ", line: " \t"},
		{name: "one character", separator: ",", line: ",a,,b", want: []string{"", "a", "", "b"}},
		{name: "one character, no text", separator: ","},
		{name: "one character is not an expression", separator: "|", line: "a|b.c", want: []string{"a", "b.c"}},
		{name: "one character of 2 bytes", separator: "é", line: "aéb", want: []string{"a", "b"}},
		{name: "a tab", separator: "\t", line: "a b\tc", want: []string{"a b", "c"}},
		{name: "empty", separator: "", line: "aé", want: []string{"a", "é"}},
		{name: "expression", separator: ", *", line: "a,b,   c", want: []string{"a", "b", "c"}},
		{
			name:      "expression, at the start and the end",
			separator: "[0-9]+",
			line:      "1a22b3",
			want:      []string{"", "a", "b", ""},
		},
		{name: "expression, no text", separator: "ab"},
		{name: "expression, the longest match", separator: "x|xy", line: "axyb", want: []string{"a", "b"}},
		{name: "expression, empty matches", separator: "x*", line: "abxxc", want: []string{"ab", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			check(t, contextOf(t, tt.line, command.AwkFieldSeparator(tt.separator)), tt.line, tt.want...)
		})
	}
}

func TestAwkFieldSeparator_NotValid(t *testing.T) {
	got, err := output(t, command.SimpleProgram{}, "a", command.AwkFieldSeparator("(a"))
	if !errors.Is(err, command.ErrSeparator) || got != nil {
		t.Errorf("got %q, %v, want ErrSeparator", got, err)
	}
}
