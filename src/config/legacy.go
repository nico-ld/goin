package config

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

const legacyFileName = ".goin_config"

// LoadLegacy reads the old KEY="value" file written by the zsh version
// It is deliberately forgiving: a line it can't understand is skipped and
// the setting keeps its default
// 
// Kept:	ALIAS, LS_FLAG
// Dropped:	LAST_PATH, CREATE_FLAG, HIDDEN_FLAG, UPDATE_AVAILABLE, LAST_FETCH
func LoadLegacy(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	cfg := newDefault("")
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		key, val, ok := strings.Cut(sc.Text(), "=")
		if !ok {
			continue
		}
		key, val = strings.TrimSpace(key), strings.TrimSpace(val)

		switch key {
			case "ALIAS":
				var m map[string]string
				if json.Unmarshal([]byte(val), &m) == nil && m != nil {
					cfg.Aliases = m
				}
			case "LS_FLAG":
				cfg.LS = strings.Trim(val, `"`) == "true"
		}
	}
	return cfg, sc.Err()
}
