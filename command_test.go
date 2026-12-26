package command_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-awk"
)

// script is a program made of functions. A function that is nil has the effect
// of SimpleProgram.
type script struct {
	command.SimpleProgram
	begin     func(command.Context) (command.Context, error)
	condition func(command.Context) bool
	action    func(command.Context) (command.Context, string, bool)
	end       func(command.Context) (string, error)
}

func (s script) Begin(c command.Context) (command.Context, error) {
	if s.begin == nil {
		return s.SimpleProgram.Begin(c)
	}
	return s.begin(c)
}

func (s script) Condition(c command.Context) bool {
	return s.condition == nil && s.SimpleProgram.Condition(c) || s.condition != nil && s.condition(c)
}

func (s script) Action(c command.Context) (command.Context, string, bool) {
	if s.action == nil {
		return s.SimpleProgram.Action(c)
	}
	return s.action(c)
}

func (s script) End(c command.Context) (string, error) {
	if s.end == nil {
		return s.SimpleProgram.End(c)
	}
	return s.end(c)
}

// sourceOf returns the lines of text, which are separated by newlines.
func sourceOf(text string) gloo.Source[[]byte] {
	var lines [][]byte
	for line := range strings.SplitSeq(text, "\n") {
		lines = append(lines, []byte(line))
	}
	return gloo.SliceSource(lines)
}

// output returns the lines before the first error, and that error.
func output(t *testing.T, p command.Program, text string, options ...command.Option) ([]string, error) {
	t.Helper()
	return collect(t, command.Awk(p, options...), sourceOf(text))
}

func collect(t *testing.T, cmd gloo.Command[[]byte, []byte], in gloo.Source[[]byte]) ([]string, error) {
	t.Helper()
	var lines []string
	for item := range gloo.From(t.Context(), in, cmd).Chan() {
		if item.Error != nil {
			return lines, item.Error
		}
		lines = append(lines, string(item.Value))
	}
	return lines, nil
}

// run returns the lines of a program that does not fail.
func run(t *testing.T, p command.Program, text string, options ...command.Option) []string {
	t.Helper()
	lines, err := output(t, p, text, options...)
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

// sum adds the length of the first field of each line to the variable "sum".
func sum(c command.Context) (command.Context, string, bool) {
	total, _ := c.Var("sum").(int)
	return c.SetVar("sum", total+len(c.Field(1))), "", false
}

func total(c command.Context) (string, error) { return c.Print("total", c.Var("sum")), nil }

func TestAwk(t *testing.T) {
	tests := []struct {
		name, text string
		program    script
		options    []command.Option
		want       []string
	}{
		{name: "the default outputs each line", text: "a  b\n\nc", want: []string{"a  b", "", "c"}},
		{
			name: "A2 the condition selects lines", text: "a\nb\nc",
			program: script{condition: func(c command.Context) bool { return c.NR() != 2 }},
			want:    []string{"a", "c"},
		},
		{
			name: "A2 number and fields", text: "a b\nc",
			program: script{action: func(c command.Context) (command.Context, string, bool) {
				return c, c.Print(c.NR(), c.NF(), c.Field(1)), true
			}},
			want: []string{"1 2 a", "2 1 c"},
		},
		{
			name: "A3 a changed line is not the next line", text: "a\nb",
			program: script{action: func(c command.Context) (command.Context, string, bool) {
				c = c.SetField(2, "x")
				return c, c.Print(), true
			}},
			want: []string{"a x", "b x"},
		},
		{
			name: "A3 a variable with an output", text: "a\nb",
			program: script{action: func(c command.Context) (command.Context, string, bool) {
				before, _ := c.Var("all").(string)
				c = c.SetVar("all", before+c.Field(0))
				return c, c.Print(c.Var("all")), true
			}},
			want: []string{"a", "ab"},
		},
		{
			name:    "A3 and A4 a sum",
			text:    "aa x\nbbb",
			program: script{action: sum, end: total},
			want:    []string{"total 5"},
		},
		{
			name: "A1 begin sets a variable", text: "aa",
			program: script{
				begin:  func(c command.Context) (command.Context, error) { return c.SetVar("sum", 10), nil },
				action: sum, end: total,
			},
			want: []string{"total 12"},
		},
		{
			name: "A4 the last line", text: "a\nb",
			program: script{
				condition: func(c command.Context) bool { return c.NR() < 2 },
				end:       func(c command.Context) (string, error) { return c.Print(c.NR(), c.Field(0)), nil },
			},
			want: []string{"a", "2 b"},
		},
		{
			name: "A5 newlines", text: "a",
			program: script{
				action: func(c command.Context) (command.Context, string, bool) { return c, "x\n\ny", true },
				end:    func(command.Context) (string, error) { return "z\n", nil },
			},
			want: []string{"x", "", "y", "z", ""},
		},
		{
			name: "A6 variables", text: "aa", program: script{action: sum, end: total},
			options: []command.Option{command.AwkVariable{Name: "sum", Value: 1}, command.AwkOutputFieldSeparator("")},
			want:    []string{"total3"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := run(t, tt.program, tt.text, tt.options...); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAwk_NoLines(t *testing.T) {
	number := func(c command.Context) (string, error) { return fmt.Sprint(c.NR(), c.NF(), c.Field(0) == ""), nil }
	got, err := collect(t, command.Awk(script{end: number}), gloo.SliceSource[[]byte](nil))
	if err != nil || !slices.Equal(got, []string{"0 0 true"}) {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestAwk_Errors(t *testing.T) {
	wrong := errors.New("wrong")
	tests := []struct {
		name    string
		program script
		want    []string
	}{
		{name: "A1 begin", program: script{
			begin: func(c command.Context) (command.Context, error) { return c, wrong },
		}},
		{name: "A4 end", want: []string{"a"}, program: script{
			end: func(command.Context) (string, error) { return "x", wrong },
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := output(t, tt.program, "a")
			if !errors.Is(err, wrong) || !slices.Equal(got, tt.want) {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, wrong)
			}
		})
	}
}

func TestAwk_EachRunStartsAgain(t *testing.T) {
	cmd := command.Awk(script{action: sum, end: total}, command.AwkVariable{Name: "sum", Value: 1})
	for range 2 {
		got, err := collect(t, cmd, sourceOf("aa"))
		if err != nil || !slices.Equal(got, []string{"total 3"}) {
			t.Errorf("got %q, %v, want the same total for each run", got, err)
		}
	}
}
