package command

import (
	"regexp"
	"strings"
	"unicode/utf8"

	gloo "github.com/gloo-foo/framework"
)

// ErrSeparator reports an AwkFieldSeparator that is not a regular expression.
const ErrSeparator gloo.Error = "awk: invalid field separator"

// record is the text of a line.
type record string

// splitter cuts a line into its fields.
type splitter func(text record) []string

// splitter returns the splitter that s describes.
func (s AwkFieldSeparator) splitter() (splitter, error) {
	switch {
	case s == " ":
		return splitBlanks, nil
	case utf8.RuneCountInString(string(s)) < 2:
		return func(text record) []string { return split(text, s) }, nil
	}
	expression, err := regexp.Compile(string(s))
	if err != nil {
		return nil, ErrSeparator.With(err, "separator", string(s))
	}
	expression.Longest()
	return func(text record) []string { return splitMatches(text, expression) }, nil
}

func splitBlanks(text record) []string {
	return strings.FieldsFunc(string(text), func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' })
}

// split cuts text at each separator. An empty text has no fields.
func split(text record, separator AwkFieldSeparator) []string {
	if text == "" {
		return nil
	}
	return strings.Split(string(text), string(separator))
}

// splitMatches cuts text at each match that is not empty. An empty text has no
// fields.
func splitMatches(text record, separator *regexp.Regexp) []string {
	if text == "" {
		return nil
	}
	var fields []string
	start := 0
	for _, match := range separator.FindAllStringIndex(string(text), -1) {
		if match[0] < match[1] {
			fields = append(fields, string(text[start:match[0]]))
			start = match[1]
		}
	}
	return append(fields, string(text[start:]))
}
