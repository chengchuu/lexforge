package vocabulary

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"html"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// Build validates all input before replacing the export. Invalid input leaves
// the previous export untouched. The temporary file stays on the same filesystem.
func Build(root string) (int, []string, error) {
	entries, warnings, err := Load(root)
	if err != nil {
		return 0, warnings, err
	}
	for _, entry := range entries {
		if ttsLanguage(entry.Language) == "" {
			warnings = append(warnings, fmt.Sprintf("%s: no TTS locale mapping for language %q; example speech is unavailable; add a mapping in export.go if a matching device voice exists", entry.sourcePath, entry.Language))
		}
	}
	data, err := render(learningOrder(entries))
	if err != nil {
		return 0, warnings, fmt.Errorf("encode TSV: %w", err)
	}
	if err := writeExport(root, "vocabulary.tsv", data); err != nil {
		return 0, warnings, err
	}
	return len(entries), warnings, nil
}

func writeExport(root, name string, data []byte) error {
	dir := filepath.Join(root, "dist")
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("dist: %w", err)
	}
	file, err := os.CreateTemp(dir, "."+name+"-*")
	if err != nil {
		return fmt.Errorf("dist: %w", err)
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := file.Chmod(0644); err != nil {
		return fmt.Errorf("set export permissions: %w", err)
	}
	if _, err := file.Write(data); err != nil {
		return fmt.Errorf("write export: %w", err)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("close export: %w", err)
	}
	if err := os.Rename(file.Name(), filepath.Join(dir, name)); err != nil {
		return fmt.Errorf("replace dist/%s: %w", name, err)
	}
	return nil
}

func render(entries []Entry) ([]byte, error) {
	related := relatedWords(entries)
	var output bytes.Buffer
	output.WriteString("#separator:Tab\n#html:true\n#notetype:LexForge\n#tags column:19\n")
	output.WriteString("#columns:ID\tLanguage\tWord\tPronunciation\tPartOfSpeech\tMeaning\tContext\tExample\tNotes\tAudio\tTTSLanguage\tStudyOrder\tEtymology\tWordFormation\tMnemonic\tRelatedWords\tCodeExample\tImage\tTags\n")
	writer := csv.NewWriter(&output)
	writer.Comma = '\t'
	// Equal-width ranks sort numerically in Anki's text-based Sort Field column.
	width := len(fmt.Sprint(len(entries)))
	for index, entry := range entries {
		fields := []string{entry.ID, entry.Language, entry.Word, entry.Pronunciation, entry.PartOfSpeech, entry.Meaning, entry.Context, entry.Example}
		for i := range fields {
			fields[i] = displayText(fields[i])
		}
		notes, err := renderNotes(entry.Notes)
		if err != nil {
			return nil, fmt.Errorf("entry %q: field %q: %w", entry.ID, "notes", err)
		}
		fields = append(fields, notes)
		audio := ""
		if entry.Audio != "" {
			audio = "[sound:" + entry.Audio + "]"
		}
		picture := ""
		if entry.Image != "" {
			alt := strings.ReplaceAll(html.EscapeString(entry.Word), "[", "&#91;")
			picture = `<img src="` + html.EscapeString(entry.Image) + `" alt="` + alt + `">`
		}
		tags := append([]string(nil), entry.Tags...)
		tags = append(tags, "lang-"+strings.ToLower(entry.Language))
		sort.Strings(tags)
		tags = slices.Compact(tags)
		fields = append(fields, audio, ttsLanguage(entry.Language), fmt.Sprintf("%0*d", width, index+1), displayText(entry.Etymology), displayText(entry.WordFormation), displayText(entry.Mnemonic), displayText(related[entry.ID]), displayText(entry.CodeExample), picture, strings.Join(tags, " "))
		if err := writer.Write(fields); err != nil {
			return nil, err
		}
	}
	writer.Flush()
	return output.Bytes(), writer.Error()
}

func displayText(value string) string {
	value = strings.ReplaceAll(value, "\r\n", "\n")
	value = strings.ReplaceAll(value, "\r", "\n")
	value = html.EscapeString(value)
	// Keep literal Anki media markers in vocabulary text from becoming audio.
	value = strings.ReplaceAll(value, "[", "&#91;")
	return strings.ReplaceAll(value, "\n", "<br>")
}

// Anki voice locales are distinct from the canonical BCP 47 source tags.
var ttsRegionTag = regexp.MustCompile(`^[a-z]{2,3}-(?:[A-Z]{2}|[0-9]{3})$`)

func ttsLanguage(tag string) string {
	switch tag {
	case "en":
		return "en_US"
	case "ja":
		return "ja_JP"
	case "ko":
		return "ko_KR"
	case "fr":
		return "fr_FR"
	}
	if ttsRegionTag.MatchString(tag) {
		return strings.ReplaceAll(tag, "-", "_")
	}
	return ""
}
