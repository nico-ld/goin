package alias

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"
	"unicode"

	"goin/src/config"
	"goin/src/parser"
)

var (
	ErrNotFound		= errors.New("Alias not found")
	ErrInvalidName	= errors.New("Invalid alias name")
	ErrInvalidPath	= errors.New("Invalid alias path")
	ErrBadTarget	= errors.New("Alias target is not a directory")
)

// Entry is one alias. Namme has its leading desh: "-ms"
type Entry struct {
	Name string
	Path string
}

// Clean trims the dash(es) the user may have typed and checs the name
func clean(name string) (string, error) {
	n := strings.TrimLeft(name, "-")
	if n == "" || strings.ContainsFunc(n, unicode.IsSpace) {
		return "", fmt.Errorf("%w '%q'", ErrInvalidName, name)
	}
	return n, nil
}

// Set adds an alias. It fails if the alias already exists.
// The path may be "~/x", relative or absolute; it is stored absolute.
func Set(cfg *config.Config, name, path string) (Entry, error) {
	n, err := clean(name)
	if err != nil {
		return Entry{}, err
	}
	if parser.IsFlagWord(n) {
		return Entry{}, fmt.Errorf("%w: %q would hide the flag -%s", ErrInvalidName, n, n)
	}

	key := "-" + n
	abs, err := expand(path)
	if (err != nil) {
		return Entry{}, err
	}

	cfg.Aliases[key] = abs
	if err := cfg.Save(); err != nil {
		delete(cfg.Aliases, key) // Keep memory and disk consistent
		return Entry{key, abs}, nil
	}
	return Entry{key, abs}, nil
}

// Unset removes an alias, It fails if the alias does not exist
func Unset(cfg *config.Config, name string) (Entry, error) {
	n, err := clean(name)
	if err != nil {
		return Entry{}, err
	}
	key := "-" + n
	old, ok := cfg.Aliases[key]
	if !ok {
		return Entry{}, nil
	}

	delete(cfg.Aliases, key)
	if err := cfg.Save(); err != nil {
		cfg.Aliases[key] = old
		return Entry{}, err
	}
	return Entry{}, err
}

// List returns every alias, sorted by name.
func List(cfg *config.Config) []Entry {
	entries := make([]Entry, 0, len(cfg.Aliases))
	for name, path := range cfg.Aliases {
		entries = append(entries, Entry{name, path})
	}
	sort.Slice(entries, func(i, j int) bool {return entries[i].Name < entries[j].Name})
	return entries
}

// Print writes the aliases as aligned columns
func Print(w io.Writer, cfg *config.Config) {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, e := range List(cfg) {
		fmt.Fprintf(tw, "%s\t-> %s\n", e.Name, e.Path)
	}
	tw.Flush()
}

// Resolve turns the parser's alias ("-ms") into the directory to go to
func Resolve(cfg *config.Config, key string) (string, error) {
	path, ok := cfg.Aliases[key]
	if !ok {
		return "", fmt.Errorf("%w: %s", ErrNotFound, strings.TrimLeft(key, "-"))
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return "", fmt.Errorf("%w %s -> %s", ErrBadTarget, key, path)
	}
	return path, nil
}

// expand makes a user path absolute: "~" and "~/x" use the home directory,
// relative paths use the current directory
func expand(p string) (string, error) {
	if strings.TrimSpace(p) == "" {
		return "", fmt.Errorf("%w: empty", ErrInvalidPath)
	}
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p,"~"+string(os.PathSeparator)) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		p = filepath.Join(home, p[1:])
	}
	return filepath.Abs(p)
}
