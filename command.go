// Package command provides nl, which numbers lines.
package command

import (
	"bytes"
	"fmt"
	"slices"

	gloo "github.com/gloo-foo/framework"
	"github.com/gloo-foo/framework/patterns"
)

const (
	// ErrBody is the error of a run whose NlBody is not one of the constants.
	ErrBody gloo.Error = "nl: unknown body"
	// ErrFormat is the error of a run whose NlFormat is not one of the constants.
	ErrFormat gloo.Error = "nl: unknown format"
	// ErrWidth is the error of a run whose NlWidth is below 1.
	ErrWidth gloo.Error = "nl: the width is not positive"
)

// Nl puts a number before the lines of its input, as GNU nl does.
//
//   - N1: By default, each line that is not empty gets a number. NlBodyAll
//     numbers each line, and NlBodyNone numbers no line.
//   - N2: A numbered line is the number, the separator and the line. NlWidth,
//     NlFormat and NlSep set the form.
//   - N3: A line without a number starts with as many spaces as the number and
//     the separator use.
//   - N4: The first number is NlStart, and each next one adds NlIncrement.
//   - N5: An unknown body, an unknown format or a width below 1 fails with
//     ErrBody, ErrFormat or ErrWidth.
//
// Section delimiters, such as a line "\:\:\:", have no special meaning.
func Nl(options ...Option) gloo.Command[[]byte, []byte] {
	s := gloo.Configure(Settings{
		body: NlBodyNonEmpty, separator: "\t", format: NlFormatRN, start: 1, increment: 1, width: 6,
	}, options...)
	hasNumber, isBody := bodies()[s.body]
	format, isFormat := formats()[s.format]
	switch {
	case !isBody:
		return patterns.Fail[[]byte](ErrBody.With(nil, "body", s.body))
	case !isFormat:
		return patterns.Fail[[]byte](ErrFormat.With(nil, "format", s.format))
	case s.width < 1:
		return patterns.Fail[[]byte](ErrWidth.With(nil, "width", int(s.width)))
	}
	blank := bytes.Repeat([]byte{' '}, int(s.width)+len(s.separator))
	return patterns.StatefulMap(func() func([]byte) ([]byte, error) {
		next := int(s.start)
		return func(line []byte) ([]byte, error) {
			if !hasNumber(line) {
				return slices.Concat(blank, line), nil
			}
			number := fmt.Appendf(nil, format, int(s.width), next)
			next += int(s.increment)
			return append(append(number, s.separator...), line...), nil
		}
	})
}

// bodies returns the lines that each body numbers.
func bodies() map[NlBody]func([]byte) bool {
	return map[NlBody]func([]byte) bool{
		NlBodyAll:      func([]byte) bool { return true },
		NlBodyNonEmpty: func(line []byte) bool { return len(line) > 0 },
		NlBodyNone:     func([]byte) bool { return false },
	}
}

// formats returns the printf form of each format, for a width and a number.
func formats() map[NlFormat]string {
	return map[NlFormat]string{NlFormatLN: "%-*d", NlFormatRN: "%*d", NlFormatRZ: "%0*d"}
}
