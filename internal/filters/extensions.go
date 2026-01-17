package filters

import (
	"path/filepath"

	flags "gitfame/internal/flags"
)

func ExtensionCheck(parsedFlags flags.Flags, fileName string) bool {
	if len(parsedFlags.Extensions) == 0 {
		return true
	}

	extension := filepath.Ext(fileName)

	for i := 0; i < len(parsedFlags.Extensions); i++ {
		if extension == parsedFlags.Extensions[i] {
			return true
		}
	}

	return false
}
