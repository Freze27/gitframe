package gitframe

import (
	"os/exec"
	"strconv"
	"strings"

	flags "gitfame/internal/flags"
)

func CollectFileStats(fileName string, parsedFlags flags.Flags) (map[string]AuthorData, error) {
	stat := make(map[string]AuthorData)
	cmd := exec.Command("git", "blame", fileName, "--porcelain", parsedFlags.Revision)
	cmd.Dir = parsedFlags.Repository
	output, err := cmd.Output()

	if err != nil {
		return nil, err
	}

	if len(output) == 0 {
		cmd = exec.Command("git", "log", "-n", "1", "--format=%H %an", parsedFlags.Revision, "--", fileName)
		cmd.Dir = parsedFlags.Repository
		output, err = cmd.Output()

		if err != nil {
			return nil, err
		}
		output = []byte(strings.ReplaceAll(string(output), "\r\n", "\n"))
		outputStrings := strings.Split(string(output), "\n")
		for i := 0; i < len(outputStrings); i++ {
			if len(outputStrings[i]) != 0 {
				currentFields := strings.Fields(outputStrings[i])
				name := strings.TrimPrefix(outputStrings[i], currentFields[0]+" ")
				data, ok := stat[name]
				if !ok {
					data = AuthorData{
						Name:    name,
						Commits: make(map[string]bool),
						Lines:   0,
						Files:   0,
					}
				}

				data.Commits[currentFields[0]] = true
				stat[name] = data
			}
		}

		return stat, nil
	}

	output = []byte(strings.ReplaceAll(string(output), "\r\n", "\n"))
	outputStrings := strings.Split(string(output), "\n")

	person := "author"

	if parsedFlags.UseCommitter {
		person = "committer"
	}

	var currentHash string
	amountLines := make(map[string]int)
	for i := 0; i < len(outputStrings); i++ {
		currentFields := strings.Fields(outputStrings[i])
		if len(currentFields) != 0 {
			if len(currentFields) == 4 {
				currentHash = currentFields[0]
				count, _ := strconv.Atoi(currentFields[3])
				amountLines[currentHash] += count

			} else if currentFields[0] == person {
				name := strings.TrimPrefix(outputStrings[i], currentFields[0]+" ")
				data, ok := stat[name]
				if !ok {
					data = AuthorData{
						Name:    name,
						Commits: make(map[string]bool),
						Lines:   0,
						Files:   0,
					}
				}

				data.Commits[currentHash] = true
				stat[name] = data
			}
		}
	}

	for key := range stat {
		for hash := range stat[key].Commits {
			current := stat[key]
			current.Lines += amountLines[hash]
			stat[key] = current
		}
	}

	return stat, nil
}
