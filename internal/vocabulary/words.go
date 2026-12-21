package vocabulary

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/text/language"
)

const DefaultWordListName = "words.txt"

type WordListOptions struct {
	Output               string
	Languages, Separator string
	Tags                 string
	Exclude              bool
}

type WordListStats struct {
	Total, Filtered, Duplicates, Words int
	Languages                          map[string]LanguageCounts
}

type LanguageCounts struct {
	Entries, WithReading int
}

// ExportWords filters the full study order so excluded dependents still
// promote their prerequisites just as they do in the Anki export.
func ExportWords(root string, opts WordListOptions) (WordListStats, []string, error) {
	name := opts.Output
	if name == "" {
		name = DefaultWordListName
	}
	if !filepath.IsLocal(name) || name == "." || strings.ContainsAny(name, "/\\\r\n") || strings.TrimSpace(name) == "" || strings.EqualFold(strings.TrimRight(name, ". "), "vocabulary.tsv") {
		return WordListStats{}, nil, fmt.Errorf("--output: expected a filename in dist other than vocabulary.tsv, got %q", name)
	}
	entries, warnings, err := Load(root)
	if err != nil {
		return WordListStats{}, warnings, err
	}
	data, stats, err := wordList(entries, opts)
	if err != nil {
		return stats, warnings, err
	}
	return stats, warnings, writeExport(root, name, data)
}

func wordList(entries []Entry, opts WordListOptions) ([]byte, WordListStats, error) {
	stats := WordListStats{Total: len(entries), Languages: make(map[string]LanguageCounts)}
	if opts.Separator != "newline" && opts.Separator != "comma" {
		return nil, WordListStats{}, fmt.Errorf("--separator: expected newline or comma, got %q", opts.Separator)
	}
	for _, part := range strings.Split(opts.Languages, ",") {
		code := strings.TrimSpace(part)
		tag, err := language.Parse(code)
		if err != nil || len(code) < 2 || len(code) > 3 || strings.ContainsAny(code, "-_") {
			return nil, WordListStats{}, fmt.Errorf("--languages: invalid primary language code %q", code)
		}
		base, _, _ := tag.Raw()
		stats.Languages[base.String()] = LanguageCounts{}
	}
	filter := map[string]bool{}
	if opts.Tags != "" {
		known := map[string]bool{}
		for _, e := range entries {
			for _, tag := range e.Tags {
				known[tag] = true
			}
		}
		for _, part := range strings.Split(opts.Tags, ",") {
			tag := strings.TrimSpace(part)
			if !known[tag] {
				return nil, WordListStats{}, fmt.Errorf("unknown or empty tag %q", tag)
			}
			filter[tag] = true
		}
	}
	seen := map[string]bool{}
	var words []string
	for _, e := range learningOrder(entries) {
		// Load already canonicalized the BCP 47 tag.
		code, _, _ := strings.Cut(e.Language, "-")
		counts, selected := stats.Languages[code]
		if !selected {
			continue
		}
		counts.Entries++
		if e.Pronunciation != "" {
			counts.WithReading++
		}
		stats.Languages[code] = counts
		if e.Pronunciation == "" {
			continue
		}
		if len(filter) > 0 {
			match := slices.ContainsFunc(e.Tags, func(tag string) bool { return filter[tag] })
			if match == opts.Exclude {
				stats.Filtered++
				continue
			}
		}
		word := normalizedWord(e.Word)
		if seen[word] {
			stats.Duplicates++
			continue
		}
		if opts.Separator == "comma" && strings.Contains(word, ",") {
			return nil, WordListStats{}, fmt.Errorf("%s: word contains a comma; use --separator newline", e.ID)
		}
		seen[word] = true
		words = append(words, word)
	}
	stats.Words = len(words)
	if len(words) == 0 {
		return nil, stats, fmt.Errorf("no words matched; output file was not changed")
	}
	if opts.Separator == "comma" {
		return []byte(strings.Join(words, ",")), stats, nil
	}
	return []byte(strings.Join(words, "\n") + "\n"), stats, nil
}
