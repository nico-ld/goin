package main

import (
	"errors"
	"fmt"
	"os"

	"goin/src/alias"
	"goin/src/config"
	"goin/src/help"
	"goin/src/manual"
	"goin/src/parser"
	"goin/src/prompt"
	"goin/src/research"
)

const (
	errorTag	= "\033[31mERROR\033[0m"
	infoTag		= "\033[34mINFO\033[0m"
	successTag	= "\033[32mSUCCESS\033[0m"
)

// say prints a tagged message on STDERR
// Rule: STDOUT is only for results (a path to cd to, the alias list).
func say(tag, format string, a ...any) {
	fmt.Fprintf(os.Stderr, "goin: %s: %s\n", tag, fmt.Sprintf(format, a...))
}

func fail(err error) int {
	say(errorTag, "%v", err)
	return 1
}

func main() {
	cfg, err := config.Open()
	if err != nil {
		os.Exit(fail(err))
	}

	p := parser.Parser{IsAlias: cfg.IsAlias}

	req, err := p.Parse(os.Args[1:])
	if (err != nil) {
		var ue *parser.UsageError

		if (errors.As(err, &ue)) {
			say(errorTag,"%s", ue.Msg)
			if (ue.Usage != "") {
				fmt.Fprintln(os.Stderr, ue.Usage)
			}
			os.Exit(ue.Code)
		}
		os.Exit(fail(err))
	}
	os.Exit(run(req, cfg))
}

func run(req parser.Request, cfg *config.Config) int {
	switch req.Command {
		case parser.CmdGo:
			return goTo(req)

		case parser.CmdAlias:
			path, err := alias.Resolve(cfg, req.Args[0])
			if err != nil {
				return fail(err)
			}
			fmt.Println(path)

		case parser.CmdSetAlias:
			e, err := alias.Set(cfg, req.Args[0], req.Args[1])
			if err != nil {
				return fail(err)
			}
			say(successTag, "alias added: goin %s -> %s", e.Name, e.Path)

		case parser.CmdUnsetAlias:
			e, err := alias.Unset(cfg, req.Args[0])
			if err != nil {
				return fail(err)
			} else if e == (alias.Entry{}) {
				say(infoTag, "No alias named: %s", req.Args[0])
			} else {
				say(successTag, "alias removed: goin %s -> %s", e.Name, e.Path)
			}

		case parser.CmdListAlias:
			if len(cfg.Aliases) == 0 {
				say (infoTag, "no alias defined, add one with: goin --set-alias <name> <path>")
				break
			}
			alias.Print(os.Stdout, cfg)

		case parser.CmdSetLS, parser.CmdUnsetLS:
			cfg.LS = req.Command == parser.CmdSetLS
			if err := cfg.Save(); err != nil {
				return fail(err)
			}
			fmt.Fprintf(os.Stderr, "goin: ls after cd: %v\n", cfg.LS)

		case parser.CmdHelp:
			help.PrintHelp()

		case parser.CmdManual:
			err := manual.Show()
			if err != nil {
				return fail(err)
			}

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
