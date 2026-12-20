package manual

import (
	_ "embed" // needed for //go:embed
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

//go:embed goin.1
var page string

func Show() error {
	manPath, err := exec.LookPath("man")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "goin-man-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	file := filepath.Join(dir, "goin.1")
	if err := os.WriteFile(file, []byte(page), 0o600); err != nil {
		return err
	}

	cmd := exec.Command(manPath, file)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("man: %w", err)
	}
	return nil
}
