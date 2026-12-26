package command_test

import (
	"errors"
	"testing"

	"github.com/gloo-foo/testable"
	"github.com/gloo-foo/testable/run"

	command "github.com/gloo-foo/cmd-nl"
)

func TestNl(t *testing.T) {
	for _, tt := range []struct {
		wantErr error
		name    string
		input   run.Input
		want    string
		options []command.Option
	}{
		{name: "N1 lines with text", input: "a\n\n b\n", want: "     1\ta\n       \n     2\t b\n"},
		{name: "N1 a line of spaces", input: " \n", want: "     1\t \n"},
		{name: "N1 each line", options: []command.Option{command.NlBodyAll}, input: "a\n\n b\n", want: "     1\ta\n     2\t\n     3\t b\n"},
		{name: "N1 no line", options: []command.Option{command.NlBodyNone}, input: "a\n\n b\n", want: "       a\n       \n        b\n"},
		{name: "N1 the default body", options: []command.Option{command.NlBodyAll, command.NlBodyNonEmpty}, input: "a\n\n b\n", want: "     1\ta\n       \n     2\t b\n"},
		{name: "N2 the width", options: []command.Option{command.NlWidth(3)}, input: "a\n\n b\n", want: "  1\ta\n    \n  2\t b\n"},
		{name: "N2 a number over the width", options: []command.Option{command.NlWidth(1), command.NlStart(100)}, input: "a\n\n b\n", want: "100\ta\n  \n101\t b\n"},
		{name: "N2 at the left", options: []command.Option{command.NlFormatLN}, input: "a\n\n b\n", want: "1     \ta\n       \n2     \t b\n"},
		{name: "N2 with zeros", options: []command.Option{command.NlFormatRZ}, input: "a\n\n b\n", want: "000001\ta\n       \n000002\t b\n"},
		{name: "N2 a negative number with zeros", options: []command.Option{command.NlFormatRZ, command.NlStart(-5)}, input: "a\n\n b\n", want: "-00005\ta\n       \n-00004\t b\n"},
		{name: "N2 at the right", options: []command.Option{command.NlFormatRZ, command.NlFormatRN}, input: "a\n\n b\n", want: "     1\ta\n       \n     2\t b\n"},
		{name: "N2 the separator", options: []command.Option{command.NlSep(": ")}, input: "a\n\n b\n", want: "     1: a\n        \n     2:  b\n"},
		{name: "N2 an empty separator", options: []command.Option{command.NlSep("")}, input: "a\n\n b\n", want: "     1a\n      \n     2 b\n"},
		{name: "N4 the start", options: []command.Option{command.NlStart(0)}, input: "a\n\n b\n", want: "     0\ta\n       \n     1\t b\n"},
		{name: "N4 the increment", options: []command.Option{command.NlIncrement(5)}, input: "a\n\n b\n", want: "     1\ta\n       \n     6\t b\n"},
		{name: "N4 an increment of zero", options: []command.Option{command.NlIncrement(0)}, input: "a\n\n b\n", want: "     1\ta\n       \n     1\t b\n"},
		{name: "N4 a negative increment", options: []command.Option{command.NlStart(1), command.NlIncrement(-2)}, input: "a\n\n b\n", want: "     1\ta\n       \n    -1\t b\n"},
		{name: "N5 an unknown body", options: []command.Option{command.NlBody("x")}, input: "a\n\n b\n", wantErr: command.ErrBody},
		{name: "N5 an empty body", options: []command.Option{command.NlBody("")}, input: "a\n\n b\n", wantErr: command.ErrBody},
		{name: "N5 an unknown format", options: []command.Option{command.NlFormat("x")}, input: "a\n\n b\n", wantErr: command.ErrFormat},
		{name: "N5 a width of zero", options: []command.Option{command.NlWidth(0)}, input: "a\n\n b\n", wantErr: command.ErrWidth},
		{name: "no input", input: ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := testable.Test(command.Nl(tt.options...), tt.input)
			if !errors.Is(err, tt.wantErr) || got != tt.want {
				t.Errorf("got %q, %v, want %q, %v", got, err, tt.want, tt.wantErr)
			}
		})
	}
}

func TestNlStartsAgainForEachRun(t *testing.T) {
	numbered := command.Nl()
	for range 2 {
		if got, err := testable.Test(numbered, "a\n"); err != nil || got != "     1\ta\n" {
			t.Errorf("got %q, %v", got, err)
		}
	}
}
