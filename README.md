# goin
## Description
Goin is a command that increase your navigation speed in your terminal. As typing `cd path/to/dest` is slow and can be really long, just type `goin dest` and that's it ! As the most part of time you navigate only inside `/home/user`, the research start from here, so you can't jump in `/tmp`.

## Installation

> **⚠️ WARNING ⚠️**: I'm currently working on a total refactor, so some bugs may be in there. Also the installation and update management are missing. If you install it now, check this [repo](https://github.com/nico-ld/goin) for the coming days. thanks <3

If you still want to install it right now, two version in two language are available.

### Zsh

First version is on zsh, this is less optimized, but it works. The below command will install it:

```bash
git clone https://github.com/nico-ld/goin ~/.goin && echo "source ~/.goin" >> ~/.zshrc
source ~/.zshrc
```

### Go

> [REMINDER](#installation): The second version is in Go. **This isn't stable and not ended** !

## Prerequisites

Before building or running Goin, make sure you have the following installed:

- **[Go](https://go.dev/dl/)** — version **1.27.4 or later**.

You can check your installed Go version with:

```bash
go version
```

Then the below command will build the executable

```bash
git clone https://github.com/nico-ld ~/.goin
cd ~/.goin && go build -o goin-bin -ldflags="-s -w" . && cd - > /dev/null
```

Once that is done, it is up to you to create your own alias. The executable print the destination in **stdout** so your alias should read it and call `cd` on it.  
Here an example:
```shell
alias goin="cd \"$(goin-bin "$@")\""
```
> Works only if `goin-bin` is in $PATH

**What is missing ?**

- _The installation script_: The difference between between the two version is Go use an executable, so any movement are in child process. In pratical terms, when you want to move in a directory, the child move inside it, but not you. So the installation script should change this and add a `cd target` in your bashrc (or other config file).  
_This is the current hypothesis, it may changes in the future._

- _The update management_: This project isn't finish, I want to add some useful features to this command, so the update management will warn you that a new version is available and install it for you.

## Usage
To use this function, you just need to specify which directory you want to go to. It can be a directory name, a relative path, or an absolute path (although using an absolute path is basically just a regular `cd`).

```bash
goin [flag] <directory_name>
goin [flag] <path/to/dir>
goin <option>
```

The difference between flags and options is that options must be used alone. Options are used to configure the function:

* `--help`: Display the man page.
* `--set-ls` / `--unset-ls`: Enable or disable a setting in the configuration file to run `ls` every time you use the function.
* `--update`: Get the latest version.
* `--version`: Print the current version.


> There is also alias configuration options : [here](#alias).

The flags are used to change the behavior of the function for the current execution (except for `-h` and `-b`):

* `-h`: Display the help menu.
* `-b`: Behave like `cd -`, but without printing the destination path.
* `-a`: Include hidden directories in the search.
* `-p`: If the directory does not exist, it is created. If a relative or absolute path is provided, the directory will be created there; otherwise, it will be created in the current working directory.

> If you provide a relative or absolute path containing hidden directories, the `-a` option will be automatically enabled.

## Alias
This function also allows you to create some aliases to go faster. You can set or modify them with:

```zsh
goin --set-alias <name> <path>
```
Your alias must start like a real flag (with '-'), otherwhise it will not be reconized.

To delete it, use :
```zsh
goin --unset-alias <name>
```
Then, to use them, execute the command in the normal way, but only type:

```zsh
goin <alias>
```
You can also list your aliases with :
```zsh
goin --list-alias
```
