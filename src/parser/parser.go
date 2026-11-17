package parser

import (
	"os"
	"fmt"
	"flag"
)

func Usage() {
	fmt.Fprintf(os.Stderr, "Usage: [flags] <name>\n\n")
	flag.PrintDefaults()
}

func PrintArg(arg string) {
	fmt.Println(arg)
}
