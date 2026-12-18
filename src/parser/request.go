package parser

type Command string

const (
	CmdGo			Command = "go"			// goin <dir>
	CmdHelp			Command = "help"		// -h
	CmdManual		Command = "manual"		// --help (man page)
	CmdAlias		Command = "alias"		// goin -work
	CmdSetAlias		Command = "set-alias"	// --set-alias <name> <path>
	CmdUnsetAlias	Command = "unset-alias"	// --unset-alias <name>
	CmdListAlias	Command = "list-alias"	// --list-alias
	CmdSetLS		Command = "set-ls"		// --set-ls
	CmdUnsetLS		Command = "unset-ls"	// --unset_ls
	CmdUpdate		Command = "update"		// --update
	CmdVersion		Command = "version"		// --version
)

type Options struct {
	Create	bool // -p
	Hidden	bool // -a
}

type Request struct {
	Command	Command
	Args	[]string
	Options	Options
}

type UsageError struct {
	Code	int
	Msg		string
	Usage	string
}

func (e *UsageError) Error() string {return (e.Msg)}
