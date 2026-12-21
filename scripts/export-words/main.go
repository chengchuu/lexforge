package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"

	"lexforge/internal/vocabulary"
)

func parseOptions(flags *flag.FlagSet, args []string) (vocabulary.WordListOptions, error) {
	var opts vocabulary.WordListOptions
	flags.StringVar(&opts.Output, "output", vocabulary.DefaultWordListName, "output filename inside dist")
	flags.StringVar(&opts.Languages, "languages", "en", "comma-separated primary language codes")
	flags.StringVar(&opts.Separator, "separator", "newline", "newline or comma")
	include := flags.String("include-tags", "", "keep words matching any listed tag (comma-separated)")
	exclude := flags.String("exclude-tags", "", "omit words matching any listed tag (comma-separated)")
	if err := flags.Parse(args); err != nil {
		return opts, err
	}
	if opts.Output == "" {
		return opts, errors.New("--output requires a filename")
	}
	if flags.NArg() != 0 {
		return opts, fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	var hasInclude bool
	flags.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "include-tags":
			hasInclude = true
		case "exclude-tags":
			opts.Exclude = true
		}
	})
	if hasInclude && opts.Exclude {
		return opts, errors.New("--include-tags and --exclude-tags cannot be used together")
	}
	opts.Tags = *include
	if opts.Exclude {
		opts.Tags = *exclude
	}
	return opts, nil
}

func main() {
	opts, err := parseOptions(flag.CommandLine, os.Args[1:])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	stats, warnings, err := vocabulary.ExportWords(".", opts)
	for _, w := range warnings {
		fmt.Fprintln(os.Stderr, "Warning:", w)
	}
	for _, code := range slices.Sorted(maps.Keys(stats.Languages)) {
		counts := stats.Languages[code]
		if counts.Entries == 0 {
			fmt.Fprintf(os.Stderr, "Warning: no entries for %s\n", code)
		}
		fmt.Printf("%s: %d entries, %d with pronunciation\n", code, counts.Entries, counts.WithReading)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("Collection: %d entries, %d filtered by tags, %d duplicates removed\nWrote dist/%s: %d words\n", stats.Total, stats.Filtered, stats.Duplicates, opts.Output, stats.Words)
}
