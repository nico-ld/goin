package help

import "fmt"

func PrintTitle(text string) {
	fmt.Printf("  \033[1m%s:\033[0m\n", text)
}

func PrintHelp() {
	PrintTitle("Usage")
	fmt.Println("\tgoin [-ap] <directory | path/to/dir>")
	fmt.Println("\tgoin <option>")
	fmt.Println("\tgoin [-ap] <alias>\n")

	PrintTitle("Description")
	fmt.Println("\tThis command allows you to access any directory from anywhere.")
	fmt.Println("\tResearch start from /home/user (~) directory. Goin takes a specific")
	fmt.Println("\tdir, or a relative path.")
	fmt.Println("\tOn multiple path founded, the user get the final choice.\n")

	PrintTitle("Options")
	fmt.Println("\t-a			: Include hidden dir in researc.h")
	fmt.Println("\t-h --help	: Display informations about this page (--help display the man page).")
	fmt.Println("\t-p			: If the diretory does not exist it is created.")
	fmt.Println("\t--set-ls		: Execute `ls` when you arrive in the wanted directory.")
	fmt.Println("\t--unset-ls	: Remove `--set-ls` effect.\n")

	PrintTitle("Alias")
	fmt.Println("\tThis function contain an alias system to note a specific path, increasing command speed.\n")
	fmt.Println("\t--set-alias <name> <path>	: Create a new alias or modify the path if it already exist.")
	fmt.Println("\t--unset-alias <name>			: Delete an alias.")
	fmt.Println("\t--list-alias					: List user's aliases.\n")

	fmt.Printf("  \033[1mAuthor:\033[0m nico-ld.")
}