package gitframe

import (
	"os/exec"
	"strings"

	"gitfame/internal/filters"
	flags "gitfame/internal/flags"
)

type AuthorData struct {
	Name    string
	Lines   int
	Commits map[string]bool
	Files   int
}

type AuthorDataResult struct {
	Name    string `json:"name"`
	Lines   int    `json:"lines"`
	Commits int    `json:"commits"`
	Files   int    `json:"files"`
}

func ExecuteGitFrame(parsedFlags flags.Flags) ([]AuthorDataResult, error) {
	var files []string
	cmd := exec.Command("git", "ls-tree", "-r", "--name-only", parsedFlags.Revision)
	cmd.Dir = parsedFlags.Repository
	fileBytes, err := cmd.Output()

	if err != nil {
		return nil, err
	}

	fileStr := string(fileBytes)
	fileStr = strings.ReplaceAll(fileStr, "\r\n", "\n")
	fileStr = strings.TrimSpace(fileStr)

	if fileStr != "" {
		files = strings.Split(fileStr, "\n")
	} else {
		files = nil
	}

	authorStats := make(map[string]AuthorData)

	for i := 0; i < len(files); i++ {
		langCheck, err := filters.LanguagesCheck(parsedFlags, files[i])
		if err != nil {
			return nil, err
		}
		if filters.ExtensionCheck(parsedFlags, files[i]) && filters.ExcludesCheck(parsedFlags, files[i]) && filters.RestrictToCheck(parsedFlags, files[i]) && langCheck {
			fileStat, err := CollectFileStats(files[i], parsedFlags)

			if err != nil {
				return nil, err
			}

			for _, stat := range fileStat {
				authorStat, ok := authorStats[stat.Name]
				if !ok {
					authorStat = AuthorData{
						Name:    stat.Name,
						Commits: make(map[string]bool),
						Lines:   0,
						Files:   0,
					}
				}
				authorStat.Files++
				authorStat.Lines += stat.Lines
				for commitHash := range stat.Commits {
					authorStat.Commits[commitHash] = true
				}
				authorStats[stat.Name] = authorStat
			}

		}
	}
	result := make([]AuthorDataResult, len(authorStats))
	var dataResult AuthorDataResult
	index := 0
	for _, stat := range authorStats {
		dataResult.Name = stat.Name
		dataResult.Commits = len(stat.Commits)
		dataResult.Lines = stat.Lines
		dataResult.Files = stat.Files
		result[index] = dataResult
		index++
	}

	return result, nil
}
