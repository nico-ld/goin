package parser

// IsFlagWord reports wehter s (without its dash) is made ony of know
// short flags. An alias with such a name would hide those flags, because the
// parser checks aliases BEFORE reading letters: with an alias "p", the
// command `goin -p dir`would jump to the alias instead of meaning -p.
func IsFlagWord(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		_, isCmd := shortCommands[c]
		_, isMod := shortModifiers[c]
		if !isCmd && !isMod {
			return false
		}
	}
	return true
}
