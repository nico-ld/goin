package research

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
)

type Options struct {
	Hidden	bool
	Skip	[]string
}

// DefaultSkip lists huge directories that are almost never the target
func DefaultSkip() []string {
	skip := []string{"node_modules"}
	switch runtime.GOOS {
		case "darwin":
			skip = append(skip, "Library")
		case "windows":
			skip = append(skip, "AppData")
	}
	return skip
}

var ErrInvalidTarget = errors.New("Invalid directory name")

// matcher knows how to recognise the wanted directory.
// target is "dir" or "path/to/dir" (always with "/", whatever the OS).
type matcher struct {
	target	string
	last	string // last component of target: "dir"
}

func newMatcher(target string) (matcher, error) {
	t := strings.Trim(filepath.ToSlash(filepath.Clean(target)), "/")
	if (t == "" || t == ".") {
		return matcher{}, ErrInvalidTarget
	}
	for _, part := range strings.Split(t, "/") {
		if (part =="..") {
			return matcher{}, ErrInvalidTarget
		}
	}
	return matcher{target: t, last: t[strings.LastIndex(t, "/")+1:]}, nil
}

// matches: path is a directory called name, somewhere under root.
// The cheap test (name goes first: it rejects almost every directory)
// without any string building
func (m matcher) matches(root, path, name string) bool {
	if (name != m.last) {
		return false
	}
	if (m.target == m.last) { // plain name, nothing more to check
		return true
	}
	rel, err := filepath.Rel(root, path)
	if (err != nil) {
		return false
	}
	rel = filepath.ToSlash(rel)
	return rel == m.target || strings.HasSuffix(rel, "/"+m.target)
}

// Find returns every directory under root that matches target
// ("dir" or "path/to/dir"), sorted.
func Find(root, target string, opts Options) ([]string, error) {
	m, err := newMatcher(target)
	if (err != nil) {
		return nil, err
	}
	skipNames := opts.Skip
	if (skipNames == nil) {
		skipNames = DefaultSkip()
	}

	skip := make(map[string]bool, len(skipNames))
	for _, n := range skipNames {
		skip[n] = true
	}

	// enter reports whether a directory called name may be entered.
	enter := func(name string) bool {
		if (skip[name]) {
			return false
		}
		return opts.Hidden || !strings.HasPrefix(name, ".")
	}

	top, err := os.ReadDir(root)
	if (err != nil) {
		return nil, err
	}

	results := make(chan string, 64)
	var wg sync.WaitGroup

	for _, e := range top {
		// IsDir() is false for symlinks: they are ignored (no loops)
		if (!e.IsDir() || !enter(e.Name())) {
			continue
		}
		wg.Add(1)
		go func (dir string) { // one worker per top-level directory
			defer wg.Done()
			walk(root, dir, m, enter, results)
		}(filepath.Join(root, e.Name()))
	}

	// Only this goroutine knows when every producer is done, so it closes
	// the channel. That ends the `range` loop below
	go func() {
		wg.Wait()
		close(results)
	}()

	var found []string
	for p := range results { // single reader: no lock needed
		found = append(found, p)
	}
	sort.Strings(found) // workers finish in random order
	return found, nil
}

// walk searches one subtree and sends the matches to out.
func walk(root, top string, m matcher, enter func(string) bool, out chan<- string) {
	// WalkDir hands us a DirEntry, so no extra stat() call per file
	// (the old filepath.Walk did one for each entry)
	_ = filepath.WalkDir(top, func(path string, d fs.DirEntry, err error) error {
		if (err != nil || !d.IsDir()) {
			return nil // unreadable entry or plain file: ignore
		}
		if (path != top && !enter(d.Name())) {
			return fs.SkipDir // prune the whole subtree
		}
		if (m.matches(root, path, d.Name())) {
			out <- path
		}
		return nil
	})
}
