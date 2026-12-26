package command

import gloo "github.com/gloo-foo/framework"

// Option is one setting of [Nl]. The options are [NlBody], [NlSep], [NlStart],
// [NlIncrement], [NlWidth] and [NlFormat].
type Option = gloo.Option[Settings]

// NlBody selects the lines that get a number (-b).
type NlBody string

const (
	// NlBodyAll numbers each line.
	NlBodyAll NlBody = "a"
	// NlBodyNonEmpty is the default: number each line that is not empty.
	NlBodyNonEmpty NlBody = "t"
	// NlBodyNone numbers no line.
	NlBodyNone NlBody = "n"
)

// NlSep is the text between the number and the line (-s). Default: a tab.
type NlSep string

// NlStart is the first number (-v). Default: 1.
type NlStart int

// NlIncrement is the difference between two numbers (-i). Default: 1.
type NlIncrement int

// NlWidth is the width of the number (-w). Default: 6.
type NlWidth int

// NlFormat selects how a number fills its width (-n).
type NlFormat string

const (
	// NlFormatLN puts the number at the left.
	NlFormatLN NlFormat = "ln"
	// NlFormatRN is the default: put the number at the right.
	NlFormatRN NlFormat = "rn"
	// NlFormatRZ puts the number at the right, after zeros.
	NlFormatRZ NlFormat = "rz"
)

// Settings is what the options of one [Nl] call select.
type Settings struct {
	body      NlBody
	separator NlSep
	format    NlFormat
	start     NlStart
	increment NlIncrement
	width     NlWidth
}

// Configure selects the lines that get a number.
func (v NlBody) Configure(s Settings) Settings { s.body = v; return s }

// Configure sets the text between the number and the line.
func (v NlSep) Configure(s Settings) Settings { s.separator = v; return s }

// Configure sets the first number.
func (v NlStart) Configure(s Settings) Settings { s.start = v; return s }

// Configure sets the difference between two numbers.
func (v NlIncrement) Configure(s Settings) Settings { s.increment = v; return s }

// Configure sets the width of the number.
func (v NlWidth) Configure(s Settings) Settings { s.width = v; return s }

// Configure selects how a number fills its width.
func (v NlFormat) Configure(s Settings) Settings { s.format = v; return s }
