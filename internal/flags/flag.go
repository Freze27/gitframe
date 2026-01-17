package flag

import "github.com/spf13/pflag"

type Flags struct {
	Repository   string
	Revision     string
	OrderBy      string
	UseCommitter bool
	Format       string
	Extensions   []string
	Languages    []string
	Exclude      []string
	RestrictTo   []string
}

func ParseFlags() Flags {
	var flags Flags
	pflag.StringVar(&flags.Repository, "repository", ".", "Path to the Git repository")
	pflag.StringVar(&flags.Revision, "revision", "HEAD", "Commit reference")
	pflag.StringVar(&flags.OrderBy, "order-by", "lines", "Sort key: lines, commits, files")
	pflag.BoolVar(&flags.UseCommitter, "use-committer", false, "Use committer instead of author")
	pflag.StringVar(&flags.Format, "format", "tabular", "Output format: tabular, csv, json, json-lines")
	pflag.StringSliceVar(&flags.Extensions, "extensions", []string{}, "Comma-separated list of file extensions to include")
	pflag.StringSliceVar(&flags.Languages, "languages", []string{}, "Comma-separated list of languages to include")
	pflag.StringSliceVar(&flags.Exclude, "exclude", []string{}, "Comma-separated list of Glob patterns to exclude files")
	pflag.StringSliceVar(&flags.RestrictTo, "restrict-to", []string{}, "Comma-separated list of Glob patterns to include only matching files")
	pflag.Parse()
	return flags
}
