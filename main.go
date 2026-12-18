package main

import (
	"errors"
	"fmt"
	"os"

	"goin/src/parser"
)

const errorTag = "\033[31mERROR\033[0m"

func main() {
	p := parser.Parser{IsAlias: func(arg string) bool {return arg == "-work"}}

	req, err := p.Parse(os.Args[1:])
	if (err != nil) {
		var ue *parser.UsageError

		if (errors.As(err, &ue)) {
			fmt.Fprintf(os.Stderr,"goin: %s: %s\n", errorTag, ue.Msg)
			if (ue.Usage != "") {
				fmt.Fprintln(os.Stderr, ue.Usage)
			}
			os.Exit(ue.Code)
		}
		fmt.Fprintln(os.Stderr, "goin:", err)
		os.Exit(1)
	}
	os.Exit(run(req))
}

func run(req parser.Request) int {
	switch req.Command {
		case parser.CmdGo:
			fmt.Printf("TODO research %q (create=%v hidden=%v)\n", req.Args[0], req.Options.Create, req.Options.Hidden)
		case parser.CmdAlias:
			fmt.Printf("TODO jump to alias %q\n", req.Args[0])
		case parser.CmdHelp:
			fmt.Println("TODO short help")
		case parser.CmdManual:
			fmt.Println("TODO man page")

		default:
			fmt.Printf("TODO %s %v\n", req.Command, req.Args)
	}
	return 0
}
