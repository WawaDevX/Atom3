package main

import (
	interpreter "Atom3/src/core/interpreter"
	"os"
)

func main() {

	if len(os.Args) < 2 {
		ShowHelp()
		return
	}

	if os.Args[1] == "--version" {
		ShowVersion()
	} else if os.Args[1] == "--help" {
		ShowHelp()
	} else if os.Args[1] == "init" {
		InitNewProject()
	} else {
		interpreter.RunFile(os.Args[1])
	}
	
}
