package main

import (
	"fmt"
	"flag"
	"os"
)

func main() {
	if (len(os.Args) < 2) {
		usage()
		os.Exit(2)
	}

	fmt.Println(os.Args[1:])
}

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: [flags] <name>\n\n")
	flag.PrintDefaults()
}
