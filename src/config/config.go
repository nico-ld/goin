package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const currentVersion = "3.0.0"

type Config struct {
	Version	string	`json:"version"`
	LS		bool	`json:"ls"`
	Aliases	map[string]string `json:"aliases"`
	path	string
}

func newDefault(path string) *Config {
	return &Config{
		Version:	currentVersion,
		Aliases:	map[string]string{},
		LS:			false,
		path:		path,
	}
}

// DefaultPath is where the config lives:
//
// Linux	~/.config/goin/config.json
// macOS	~/Library/Application Support/goin/config.json
// Windows	%AppData%\goin\config.json
//
// GOIN_CONFIG ovverides it
func DefaultPath() (string, error) {
	if p := os.Getenv("GOIN_CONFIG"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "goin", "config.json"), nil
}

func Open() (*Config, error) {
	path, err := DefaultPath()
	if err != nil {
		return nil, err
	}

	cfg, err := Load(path)
	if err == nil {
		return cfg, err
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	if home, herr := os.UserHomeDir(); herr == nil {
		old, lerr := LoadLegacy(filepath.Join(home, legacyFileName))
		switch {
			case lerr == nil:
				old.path = path
				if serr := old.Save(); serr != nil {
					return nil, serr
				}
				return old, nil
			case !errors.Is(lerr, os.ErrNotExist):
			return nil, lerr
		}
	}
	return newDefault(path), nil
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	// Unmarshal into a struct that already holds the defaults: keys absent
	// from the file keep their default. Keys unknow to this struct
	// (removed settings) are ignored, and disappear at the next Save
	cfg := newDefault(path)
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if cfg.Version > currentVersion {
		return nil, fmt.Errorf("%s: written by a newer goin (config version %d, this goin knows %d)",
			path, cfg.Version, currentVersion)
	}
	cfg.Version = currentVersion

	if cfg.Aliases == nil {
		cfg.Aliases = map[string]string{}
	}
	return cfg, nil
}


// Save writes the config atomically: write a temp file, then rename it over
// the real one. If goin is killed halfway, the old config is still intact.
func (c *Config) Save() error {
	if c.path == "" {
		return errors.New("config: no file path")
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), c.path)
}

// IsAlias reports whether name (e.g. "-ms") is a saved alias
// Used as a method value: parser.Parser{IsAlias: cfg.IsAlias}
func (c *Config) IsAlias(name string) bool {
	_, ok := c.Aliases[name]
	return ok
}
