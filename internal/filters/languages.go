package filters

import (
	"encoding/json"
	"path/filepath"
	"strings"

	config "gitfame/configs"
	flags "gitfame/internal/flags"
)

func LanguagesCheck(parsedFlags flags.Flags, fileName string) (bool, error) {
	if len(parsedFlags.Languages) == 0 {
		return true, nil
	}

	extension := filepath.Ext(fileName)

	for i := 0; i < len(parsedFlags.Languages); i++ {
		langExts, err := GetExtensions(parsedFlags.Languages[i])
		if err != nil {
			return false, err
		}
		for _, ext := range langExts {
			if ext == extension {
				return true, nil
			}
		}
	}

	return false, nil
}

var mapOfLanguages = make(map[string][]string)

type Language struct {
	Name       string
	Type       string
	Extensions []string
}

func GetExtensions(lang string) ([]string, error) {
	if len(mapOfLanguages) == 0 {
		var languages []Language
		err := json.Unmarshal(config.File, &languages)

		if err != nil {
			return nil, err
		}

		for _, l := range languages {
			mapOfLanguages[strings.ToLower(l.Name)] = l.Extensions
		}
	}

	return mapOfLanguages[strings.ToLower(lang)], nil
}
