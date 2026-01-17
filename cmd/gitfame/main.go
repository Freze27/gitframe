package main

import (
	"fmt"
	"os"

	flags "gitfame/internal/flags"
	git "gitfame/internal/git"
	"gitfame/internal/output"
	"gitfame/internal/sort"
)

func main() {
	parsedFlags := flags.ParseFlags()
	result, err := git.ExecuteGitFrame(parsedFlags)

	checkErr(err)

	result, err = sort.SortAuthors(parsedFlags, result)

	checkErr(err)

	err = output.PrintResult(parsedFlags, result)

	checkErr(err)

}

func checkErr(err error) {
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}
