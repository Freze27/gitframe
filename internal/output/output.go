package output

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"text/tabwriter"

	flags "gitfame/internal/flags"
	git "gitfame/internal/git"
)

func PrintResult(parsedFlags flags.Flags, data []git.AuthorDataResult) error {
	format := parsedFlags.Format
	switch format {
	case "csv":
		return PrintCsv(data)
	case "json":
		return PrintJson(data)
	case "json-lines":
		return PrintJSONLines(data)
	case "tabular":
		return PrintTabular(data)
	default:
		return errors.New("unsupported format: " + format)
	}
}

func PrintCsv(data []git.AuthorDataResult) error {
	w := csv.NewWriter(os.Stdout)
	defer w.Flush()

	err := w.Write([]string{"Name", "Lines", "Commits", "Files"})
	if err != nil {
		return err
	}

	for _, author := range data {
		err = w.Write([]string{
			author.Name,
			strconv.Itoa(author.Lines),
			strconv.Itoa(author.Commits),
			strconv.Itoa(author.Files),
		})
		if err != nil {
			return err
		}
	}
	w.Flush()
	return nil
}

func PrintJson(data []git.AuthorDataResult) error {
	js, err := json.MarshalIndent(data, "", "")
	if err != nil {
		return err
	}
	fmt.Println(string(js))
	return nil
}

func PrintJSONLines(data []git.AuthorDataResult) error {
	for _, author := range data {
		js, err := json.Marshal(author)
		if err != nil {
			return err
		}
		fmt.Println(string(js))
	}
	return nil
}

func PrintTabular(data []git.AuthorDataResult) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 1, 1, ' ', 0)

	_, err := fmt.Fprintln(w, "Name\tLines\tCommits\tFiles")
	if err != nil {
		return err
	}

	for _, author := range data {
		_, err = fmt.Fprintf(w, "%s\t%d\t%d\t%d\n",
			author.Name,
			author.Lines,
			author.Commits,
			author.Files,
		)
		if err != nil {
			return err
		}
	}

	err = w.Flush()

	if err != nil {
		return err
	}
	return nil
}
