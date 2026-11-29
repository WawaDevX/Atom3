package main

import (
	"math/rand"
)

/* cool banner logic thing */
var atoms = []string{"ATOM³", "( ˘▽˘)っ 𝐴𝑇𝑂𝑀3", "「 ATOM3 」", "𝗔𝗧𝗢𝗠 𝟯 ¯\\_(ツ)_/¯"}
var random = atoms[rand.Intn(len(atoms))]

func ShowVersion() {
	println(random)
	println("Release: 2026.0")
	println("by the Atom3 contributors.")
}

func ShowHelp() {
	println("Usage: atom3 <file.atom>")
	println("	- Runs any atom3 program.\n")
	println("atom3 --help")
	println("	- Shows this message.\n")
	println("atom3 --version")
	println("	- Prints the currently installed atom3 version. \n")
	println("atom3 init")
	println("	- Creates a new atom3 project.")
}
