package sort

import (
	"errors"
	"sort"

	flags "gitfame/internal/flags"
	git "gitfame/internal/git"
)

func SortAuthors(parsedFlags flags.Flags, data []git.AuthorDataResult) ([]git.AuthorDataResult, error) {
	key := parsedFlags.OrderBy
	switch key {
	case "lines", "commits", "files":
	default:
		return nil, errors.New("unsupported orderBy: " + key)
	}

	sort.Slice(data, func(i, j int) bool {
		var vi, vj int
		switch key {
		case "lines":
			vi, vj = data[i].Lines, data[j].Lines
			if vi == vj && data[i].Commits != data[j].Commits {
				return data[i].Commits > data[j].Commits
			}
			if vi == vj && data[i].Files != data[j].Files {
				return data[i].Files > data[j].Files
			}
		case "commits":
			vi, vj = data[i].Commits, data[j].Commits
			if vi == vj && data[i].Lines != data[j].Lines {
				return data[i].Lines > data[j].Lines
			}
			if vi == vj && data[i].Files != data[j].Files {
				return data[i].Files > data[j].Files
			}
		case "files":
			vi, vj = data[i].Files, data[j].Files
			if vi == vj && data[i].Lines != data[j].Lines {
				return data[i].Lines > data[j].Lines
			}
			if vi == vj && data[i].Commits != data[j].Commits {
				return data[i].Commits > data[j].Commits
			}
		}
		if vi == vj {
			return data[i].Name < data[j].Name
		}
		return vi > vj
	})

	return data, nil
}
