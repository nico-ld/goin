package prompt

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

var errCancelled = errors.New("selection cancelled")

// Choose prints a numbered list on out and reqds the qnswer from in
func Choose(paths []string, home string, in io.Reader, out io.Writer) (string, error) {
	fmt.Fprintf(out, "goin: %d directories match, wich one ?\n", len(paths))
	for i, p := range paths {
		fmt.Fprintf(out, " %d) %s\n", i+1, tilde(home, p))
	}

	r := bufio.NewReader(in)
	for {
		fmt.Fprintf(out, "Choice [1-%d, q to cancel]: ", len(paths))
		line, err := r.ReadString('\n')
		line = strings.TrimSpace(line)

		if line == "q" || (line == "" && err != nil) { // "q" or EOF
			return "", errCancelled
		}
		if n, convErr := strconv.Atoi(line); convErr == nil && n >= 1 && n <= len(paths) {
			return paths[n-1], nil
		}
		if err != nil {
			return "", errCancelled
		}
		fmt.Fprintln(out, "Invalid choice.")
	}
}

// tilde shortens "/home/user/dir" to "~/dir"
func tilde(home, p string) string {
	if (home != "" && strings.HasPrefix(p, home)) {
		return "~" + strings.TrimPrefix(p, home)
	}
	return p
}
