// Package command provides awk, which runs a program for each line of its
// input. The program is a Go value, not a text in the language of awk.
package command

import (
	"bytes"
	"context"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

// Awk runs program for its input.
//
//   - A1: Begin runs first. If it fails, its error is the only output.
//   - A2: For each line, Condition and then Action get a context with the number
//     of the line, its text, and its fields as AwkFieldSeparator (-F) describes
//     them.
//   - A3: The context that Action returns holds the variables for the next line.
//   - A4: End runs after the last line, with the context of that line.
//   - A5: Each newline in an output of the program ends a line of the output.
//   - A6: Each run of the command starts with the variables of AwkVariable (-v).
//   - A7: An AwkFieldSeparator that is not valid fails with ErrSeparator.
func Awk(program Program, options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{fieldSeparator: " ", outputFieldSeparator: " "}, options...)
	split, err := s.fieldSeparator.splitter()
	if err != nil {
		return patterns.Fail[[]byte](err)
	}
	start := Context{variables: s.variables, split: split, outputSeparator: string(s.outputFieldSeparator)}
	return gloo.FuncCommand[[]byte, []byte](func(ctx context.Context, in gloo.Stream[[]byte]) gloo.Stream[[]byte] {
		first, err := program.Begin(start)
		if err != nil {
			return patterns.Fail[[]byte](err).Execute(ctx, in)
		}
		return patterns.Scan(steps(program, first)).Execute(ctx, in)
	})
}

// steps returns the steps of one run: one for each line, and one for the end.
func steps(program Program, c Context) func() (func([]byte) ([][]byte, error), func() ([][]byte, error)) {
	return func() (func([]byte) ([][]byte, error), func() ([][]byte, error)) {
		each := func(line []byte) (output [][]byte, err error) {
			c, output = act(program, c.next(record(line)))
			return output, nil
		}
		return each, func() ([][]byte, error) { return finish(program, c) }
	}
}

// act runs the program for one line. It returns the context for the next line.
func act(program Program, c Context) (Context, [][]byte) {
	if !program.Condition(c) {
		return c, nil
	}
	next, output, hasOutput := program.Action(c)
	if !hasOutput {
		return next, nil
	}
	return next, linesOf(record(output))
}

// finish runs the end of the program.
func finish(program Program, c Context) ([][]byte, error) {
	output, err := program.End(c)
	if err != nil || output == "" {
		return nil, err
	}
	return linesOf(record(output)), nil
}

// next returns the context of the line after the current one.
func (c Context) next(line record) Context {
	c.number++
	return c.SetField(0, string(line))
}

// linesOf cuts an output of a program at its newlines.
func linesOf(output record) [][]byte { return bytes.Split([]byte(output), []byte{'\n'}) }
