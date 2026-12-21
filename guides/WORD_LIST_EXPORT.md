# Export a plain-text word list

From the repository root, run the first command for English, one word or phrase per line. By default, each successful run replaces `dist/words.txt` with UTF-8 text. The command reads the YAML collection directly and leaves the Anki TSV untouched.

```bash
go run scripts/export-words/main.go
go run scripts/export-words/main.go --languages ja --output japanese.txt
go run scripts/export-words/main.go --languages en,ja,ko --exclude-tags tech
go run scripts/export-words/main.go --include-tags zelda-totk,tech --separator comma
```

- `--output` sets the filename inside `dist/`. Supply the full filename including any extension, such as `japanese.txt`. Paths and `vocabulary.tsv` are reserved. Only the selected file is replaced. Use `--separator` to change the content format.
- `--languages` accepts comma-separated primary language codes. The default is `en`, which includes regional variants such as `en-US`. An explicit list replaces the default. A language with no entries produces a warning.
- Only entries with a nonempty `pronunciation` field qualify. A hint in Notes or a recording alone is insufficient.
- Use either `--include-tags` or `--exclude-tags`. Each matches any listed YAML tag exactly. Omit both for no filtering. An empty value alone applies no filter. Specifying both flags, even with empty values, is an error.
- `--separator` accepts `newline` (default) or `comma` (no spaces). Use `newline` if a selected word contains a comma.

The exporter computes the full [learning order](LEARNING_ORDER.md#model) before filtering. It lowercases words, collapses whitespace and keeps the first eligible occurrence across all selected languages. Changing the order of the language codes has no effect. Counts go to the terminal. Invalid input, an empty result or a write failure leaves the previous list intact.
