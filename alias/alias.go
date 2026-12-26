// Package alias provides unprefixed names for awk command flags.
//
//	import awk "github.com/gloo-foo/cmd-awk/alias"
//	awk.Awk(program, awk.FieldSeparator(","))
package alias

import (
	gloo "github.com/gloo-foo/framework"

	command "github.com/gloo-foo/cmd-awk"
)

// Option is one setting of [Awk].
type Option = command.Option

// Awk runs a program for each line; see the command package.
func Awk(program Program, options ...Option) gloo.Command[[]byte, []byte] {
	return command.Awk(program, options...)
}

type (
	// Program is an awk program.
	Program = command.Program
	// SimpleProgram is a program that outputs each line. Embed it.
	SimpleProgram = command.SimpleProgram
	// Context is what a program knows about the current line.
	Context = command.Context
	// FieldSeparator is the -F flag.
	FieldSeparator = command.AwkFieldSeparator
	// OutputFieldSeparator is the variable OFS.
	OutputFieldSeparator = command.AwkOutputFieldSeparator
	// Variable is the -v flag.
	Variable = command.AwkVariable
)
