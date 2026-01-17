package filters

import (
	"path"

	flags "gitfame/internal/flags"
)

func RestrictToCheck(parsedFlags flags.Flags, fileName string) bool {
	if len(parsedFlags.RestrictTo) == 0 {
		return true
	}

	for i := 0; i < len(parsedFlags.RestrictTo); i++ {
		matchResult, err := path.Match(parsedFlags.RestrictTo[i], fileName)
		if err != nil {
			return false
		}
		if matchResult {
			return true
		}
	}

	return false
}
