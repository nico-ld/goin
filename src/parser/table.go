package parser

type longCommand struct {
	command	Command
	minArgs	int
	usage	string
}

var longCommands = map[string]longCommand{
	"--help":			{CmdManual, 0, ""},
	"--set-alias":		{CmdSetAlias, 2, "Usage: goin --set-alias <name> <~/path/from/home>"},
	"--unset-alias":	{CmdUnsetAlias, 1, "Usage: goin --unset_alias <name>"},
	"--list-alias":		{CmdListAlias, 0, ""},
	"--set-ls":			{CmdSetLS, 0, ""},
	"--unset-ls":		{CmdUnsetLS, 0, ""},
	"--update":			{CmdUpdate, 0, ""},
	"--version":		{CmdVersion, 0, ""},
}

var shortCommands = map[rune]Command{
	'h': CmdHelp,
}

var shortModifiers = map[rune]func(*Options){
	'p': func(o *Options) {o.Create = true},
	'a': func(o *Options) {o.Hidden = true},
}
