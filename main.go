package main

import (
	"os"

	"goin/src/parser"
)

func main() {
	if (len(os.Args) < 2) {
		parser.Usage()
		os.Exit(2)
	}

	parser.PrintArg(os.Args[1])
}
