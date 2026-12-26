package command

// Program is an awk program. Embed [SimpleProgram] to write only the methods
// that differ from the default.
type Program interface {
	// Begin runs once, before the first line. It returns the context for the
	// first line.
	Begin(c Context) (Context, error)

	// Condition reports whether Action runs for the current line.
	Condition(c Context) bool

	// Action runs for each line that Condition selects. It returns the context
	// for the next line, the output, and whether there is an output.
	Action(c Context) (next Context, output string, hasOutput bool)

	// End runs once, after the last line. An empty output is no output.
	End(c Context) (output string, err error)
}

// SimpleProgram is a program that outputs each line.
type SimpleProgram struct{}

// Begin returns the context as it is.
func (SimpleProgram) Begin(c Context) (Context, error) { return c, nil }

// Condition selects each line.
func (SimpleProgram) Condition(Context) bool { return true }

// Action outputs the whole line.
func (SimpleProgram) Action(c Context) (Context, string, bool) { return c, c.Field(0), true }

// End outputs nothing.
func (SimpleProgram) End(Context) (string, error) { return "", nil }
