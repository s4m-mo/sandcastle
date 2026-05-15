package main

import (
	"castle/lib/flags"
	"castle/lib/parse"

	"github.com/davecgh/go-spew/spew"
)

var (
	version = "1.0.0"
	input   = flags.NewInput(version)
)

func init() {
	input.Parse()
}

func main() {
	spew.Dump(parse.ParseConfigFile("test/yaml/1.yaml"))

	switch {
	default:
		input.EmptyInput()
	}
}
