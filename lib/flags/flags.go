package flags

import "github.com/integrii/flaggy"

type Input struct {
	version string
}

func (i *Input) Parse() {
	flaggy.SetName("SandCastle")
	flaggy.SetDescription("A high-performance, lightweight build tool.")

	flaggy.DefaultParser.ShowHelpOnUnexpected = true
	flaggy.DefaultParser.AdditionalHelpPrepend = "By Samuel Mo : https://github.com/s4m-mo/sandcastle"

	flaggy.SetVersion(i.version)
	flaggy.Parse()
}

/* Show help and exit. */
func (i *Input) EmptyInput() {
	flaggy.DefaultParser.ShowHelpAndExit("")
}

func NewInput(version string) *Input {
	return &Input{
		version: version,
	}
}
