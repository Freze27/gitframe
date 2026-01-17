package filters

import (
	"path"

	flags "gitfame/internal/flags"
)

func ExcludesCheck(parsedFlags flags.Flags, fileName string) bool {
	if len(parsedFlags.Exclude) == 0 {
		return true
	}

	for i := 0; i < len(parsedFlags.Exclude); i++ {
		matchResult, _ := path.Match(parsedFlags.Exclude[i], fileName)
		if matchResult {
			return false
		}
	}

	return true
}
