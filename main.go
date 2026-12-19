package main

import (
	"errors"
	"fmt"
	"os"

	"goin/src/parser"
	"goin/src/prompt"
	"goin/src/research"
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
			goTo(req)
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

// goTo searches the wanted directory under $HOME and prints the result
func goTo(req parser.Request) int {
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "goin: %s: no home directory: %v\n", errorTag, err)
		return 1
	}

	target := req.Args[0]
	paths, err := research.Find(home, target, research.Options{Hidden: req.Options.Hidden})
	if err != nil {
		fmt.Fprintf(os.Stderr, "goin: %s: %v\n", errorTag, err)
		return 1
	}

	var dest string
	switch len(paths) {
		case 0:
			fmt.Fprintf(os.Stderr, "goin: %s: %q not found\n", errorTag, target)
			return 1
		case 1:
			dest = paths[0]
		default:
			dest, err = prompt.Choose(paths, home, os.Stdin, os.Stderr)
			if err != nil {
				return 1
			}
	}

	fmt.Println(dest)
	return 0
}
