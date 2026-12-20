package parser

import (
	"fmt"
	"strings"
)

type Parser struct {
	IsAlias func(arg string) bool
}

func usageErr(code int, usage, format string, a ...any) *UsageError {
	return (&UsageError{Code: code, Usage: usage, Msg: fmt.Sprintf(format, a...)})
}

func (p *Parser) Parse(args []string) (Request, error) {
	if (len(args) == 0) {
		return Request{}, usageErr(3, "Usage: goin [option] <directory_name>", "Missing arguments")
	}

	var req Request
	for i, arg := range args {
		switch {
			case strings.HasPrefix(arg, "--"):
				return p.parseLong(args, i, req.Options)

			case strings.HasPrefix(arg, "-"):
				if p.IsAlias != nil && p.IsAlias(arg) {
					return Request{Command: CmdAlias, Args: []string{arg}, Options: req.Options}, nil
				}
				done, err := parseShort(arg, &req)
				if err != nil {
					return Request{}, err
				}
				if done {
					return req, nil
				}

			default:
				req.Command = CmdGo
				req.Args = []string{arg}
				return req, nil
		}
	}
	return Request{}, usageErr(1, "Usage: goin [option] <directory_name>", "Missing directory name")
}

func (p *Parser) parseLong(args []string, pos int, opts Options) (Request, error) {
	name := args[pos]
	if pos != 0 {
		return Request{}, usageErr(1, "", "%s have to be used alone", name)
	}
	lc, ok := longCommands[name]
	if !ok {
		return Request{}, usageErr(1, "", "%s: Unknown option", name)
	}
	rest := args[1:]
	if len(rest) < lc.minArgs {
		return Request{}, usageErr(1, lc.usage, "missing arguments")
	}
	req := Request{Command: lc.command, Options: opts}
	if lc.minArgs > 0 {
		req.Args = rest [:lc.minArgs]
	}
	return req, nil
}

func parseShort(arg string, req *Request) (done bool, err error) {
	for _, c := range strings.TrimPrefix(arg, "-") {
		if cmd, ok := shortCommands[c]; ok {
			req.Command = cmd
			return true, nil
		}
		if apply, ok := shortModifiers[c]; ok {
			apply(&req.Options)
			continue
		}
		return false, usageErr(1, "", "Unknow flag or alias: '%c'", c)
	}
	return false, nil
}
