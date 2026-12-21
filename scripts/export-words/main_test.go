package main

import (
	"flag"
	"testing"
)

func TestOptions(t *testing.T) {
	defaults, err := parseOptions(flag.NewFlagSet("export-words", flag.ContinueOnError), nil)
	if err != nil || defaults.Output != "words.txt" || defaults.Languages != "en" || defaults.Separator != "newline" || defaults.Tags != "" || defaults.Exclude {
		t.Fatal(defaults, err)
	}
	for _, args := range [][]string{
		{"--include-tags=x", "--exclude-tags=y"},
		{"--exclude-tags=x", "--include-tags=x"},
		{"--include-tags=", "--exclude-tags=y"},
		{"--exclude-tags=", "--include-tags="},
		{"extra"},
		{"--output="},
	} {
		if _, err := parseOptions(flag.NewFlagSet("export-words", flag.ContinueOnError), args); err == nil {
			t.Errorf("accepted %v", args)
		}
	}
	for _, name := range []string{"--include-tags", "--exclude-tags"} {
		opts, err := parseOptions(flag.NewFlagSet("export-words", flag.ContinueOnError), []string{name, "tech,git", "--languages", "ja,ko", "--separator", "comma"})
		if err != nil || opts.Tags != "tech,git" || opts.Exclude != (name == "--exclude-tags") || opts.Languages != "ja,ko" || opts.Separator != "comma" {
			t.Fatal(opts, err)
		}
	}
}
