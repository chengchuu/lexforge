package vocabulary

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWordsUseGlobalOrder(t *testing.T) {
	entries := []Entry{
		{ID: "a", Word: "Alpha", Language: "en", Pronunciation: "a", AddedOn: "2026-02-01", LearningPriority: 2},
		{ID: "b", Word: "Beta", Language: "en", Pronunciation: "b", AddedOn: "2026-02-01", LearningPriority: 1},
		{ID: "c", Word: "Another", Language: "en", Pronunciation: "c", AddedOn: "2026-02-01", LearningPriority: 2},
		{ID: "z", Word: "Zebra", Language: "en-US", Pronunciation: "UK /z/", AddedOn: "2025-01-01"},
		{ID: "mid", Word: "Middle", Language: "en", Prerequisites: []string{"z"}, Notes: "发音提示：middle", Audio: "mid.mp3"},
		{ID: "recent", Word: "New", Language: "ja", AddedOn: "2026-03-01", Prerequisites: []string{"mid"}, Pronunciation: "にゅー"},
	}
	data, stats, err := wordList(entries, WordListOptions{Languages: "en", Separator: "newline"})
	if err != nil || string(data) != "zebra\nbeta\nalpha\nanother\n" || stats.Languages["en"] != (LanguageCounts{5, 4}) {
		t.Fatal(string(data), stats, err)
	}
}

func TestWordsFilterBeforeDeduplication(t *testing.T) {
	entries := []Entry{
		{ID: "a", Language: "en", Word: "Build", Pronunciation: "a", Tags: []string{"game"}},
		{ID: "b", Language: "en", Word: "  Review\tNow ", Pronunciation: "b"},
		{ID: "c", Language: "en", Word: "BUILD", Pronunciation: "c", Tags: []string{"tech", "git"}},
		{ID: "d", Language: "ja", Word: "日本語", Pronunciation: "にほんご", Tags: []string{"tech"}},
		{ID: "e", Language: "ko", Word: "한국어", Pronunciation: "한국어"},
		{ID: "f", Language: "ja", Word: "Review Now", Pronunciation: "レビュー"},
	}
	for _, tc := range []struct {
		langs, tags          string
		exclude              bool
		want                 string
		filtered, duplicates int
	}{
		{"ja,EN,ko, en", "game", true, "review now,build,日本語,한국어", 1, 1},
		{"en,ja,ko", "tech, git,tech", false, "build,日本語", 4, 0},
		{"en,ja,ko", "game,tech", true, "review now,한국어", 3, 1},
		{"en", "game", false, "build", 2, 0},
		{"ja", "", false, "日本語,review now", 0, 0},
		{"ko", "", true, "한국어", 0, 0},
		{"fr,ko,en,ja", "", false, "build,review now,日本語,한국어", 0, 2},
	} {
		data, s, err := wordList(entries, WordListOptions{Languages: tc.langs, Separator: "comma", Tags: tc.tags, Exclude: tc.exclude})
		if err != nil || string(data) != tc.want || s.Filtered != tc.filtered || s.Duplicates != tc.duplicates || s.Total != 6 {
			t.Errorf("%+v: %q %+v %v", tc, data, s, err)
		}
	}
}

func TestWordListPreservesOutput(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "dist", "words.txt")
	writeFile(t, root, "entries/sample.yml", validEntry+"pronunciation: /a/\ntags: [tech]\n")
	good := WordListOptions{Languages: "en", Separator: "newline"}
	if _, _, err := ExportWords(root, good); err != nil {
		t.Fatal(err)
	}
	check := func(opts WordListOptions) {
		t.Helper()
		if _, _, err := ExportWords(root, opts); err == nil {
			t.Fatalf("accepted %+v", opts)
		}
		if got, err := os.ReadFile(path); err != nil || string(got) != "idiomatic\n" {
			t.Fatal(string(got), err)
		}
	}
	for _, lang := range []string{"", "en,", "ja", "en-US", "bogus", "en,,ko"} {
		check(WordListOptions{Languages: lang, Separator: "newline"})
	}
	for _, tags := range []string{"unknown", "tech,,tech", "tech,"} {
		check(WordListOptions{Languages: "en", Separator: "newline", Tags: tags})
	}
	check(WordListOptions{Languages: "en", Separator: "space"})
	writeFile(t, root, "entries/comma.yml", "id: hello\nlanguage: en\nword: Hello, world\nmeaning: greeting\npronunciation: /a/\n")
	check(WordListOptions{Languages: "en", Separator: "comma"})
	writeFile(t, root, "entries/bad.yml", "bad: data\n")
	check(good)
}

func TestWordListReplaceFailure(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "entries/sample.yml", validEntry+"pronunciation: /a/\n")
	writeFile(t, root, "dist/words.txt/keep", "original")
	if _, _, err := ExportWords(root, WordListOptions{Languages: "en", Separator: "newline"}); err == nil {
		t.Fatal("replaced directory")
	}
	files, err := os.ReadDir(filepath.Join(root, "dist"))
	if err != nil || len(files) != 1 || files[0].Name() != "words.txt" {
		t.Fatal(files, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "dist", "words.txt", "keep")); err != nil || string(data) != "original" {
		t.Fatal(string(data), err)
	}
}

func TestWordListDoesNotReportPartialCounts(t *testing.T) {
	entries := []Entry{
		{ID: "a", Word: "Hello, world", Language: "en", Pronunciation: "/a/"},
		{ID: "b", Word: "日本", Language: "ja", Pronunciation: "にほん"},
	}
	for _, opts := range []WordListOptions{
		{Languages: "en,invalid", Separator: "newline"},
		{Languages: "en,Ko", Separator: "newline"},
		{Languages: "en", Separator: "newline", Tags: "unknown"},
		{Languages: "en,ja", Separator: "comma"},
	} {
		_, stats, err := wordList(entries, opts)
		if err == nil || len(stats.Languages) != 0 {
			t.Errorf("%+v: got stats %+v, error %v", opts, stats, err)
		}
	}
	// A completed scan can still report an absent language.
	_, stats, err := wordList(entries, WordListOptions{Languages: "ko", Separator: "newline"})
	if _, ok := stats.Languages["ko"]; err == nil || !ok {
		t.Fatalf("missing zero-match counts: %+v, %v", stats, err)
	}
}

func TestWordListOutputName(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "entries/sample.yml", validEntry+"pronunciation: /a/\n")
	writeFile(t, root, "dist/words.txt", "default")
	writeFile(t, root, "dist/vocabulary.tsv", "anki")
	opts := WordListOptions{Languages: "en", Separator: "newline", Output: "学习 list.txt"}
	if _, _, err := ExportWords(root, opts); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"..", ".", "../outside", "sub/file", "/abs", "sub\\file", "vocabulary.tsv", "Vocabulary.TSV", "   "} {
		opts.Output = name
		if _, _, err := ExportWords(root, opts); err == nil {
			t.Errorf("accepted %q", name)
		}
	}
	for name, want := range map[string]string{"words.txt": "default", "vocabulary.tsv": "anki", "学习 list.txt": "idiomatic\n"} {
		got, err := os.ReadFile(filepath.Join(root, "dist", name))
		if err != nil || string(got) != want {
			t.Errorf("%s: %q, %v", name, got, err)
		}
	}
}
