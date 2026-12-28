// Package vocabulary validates source entries and builds Anki import data.
package vocabulary

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"

	"go.yaml.in/yaml/v3"
	"golang.org/x/text/language"
)

type Entry struct {
	ID               string
	Language         string
	Word             string
	Pronunciation    string
	PartOfSpeech     string
	Meaning          string
	Context          string
	Example          string
	CodeExample      string
	Notes            string
	Etymology        string
	WordFormation    string
	Mnemonic         string
	RelatedEntries   []string
	Audio            string
	Image            string
	Tags             []string
	AddedOn          string
	LearningPriority int
	Prerequisites    []string
	sourcePath       string
	sourceData       []byte
}

var kebabCase = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var badgeFiles = map[string]string{
	"code-js":             "_code-js.png",
	"code-ts":             "_code-ts.png",
	"code-go":             "_code-go.png",
	"code-react":          "_code-react.png",
	"code-html":           "_code-html.png",
	"code-css":            "_code-css.png",
	"code-bootstrap":      "_code-bootstrap.png",
	"code-docker":         "_code-docker.png",
	"code-nginx":          "_code-nginx.png",
	"badge-totk":          "_badge-totk.png",
	"badge-git":           "_badge-git.png",
	"badge-finance":       "_badge-finance.png",
	"badge-anime":         "_badge-anime.png",
	"badge-tokusatsu":     "_badge-tokusatsu.png",
	"badge-restaurant":    "_badge-restaurant.png",
	"badge-codex":         "_badge-codex.png",
	"badge-agent-harness": "_badge-agent-harness.png",
}

// Load reads entries once, reports errors in filename order, and sorts by ID.
// Repeated words require human review; they may represent distinct meanings.
func Load(root string) ([]Entry, []string, error) {
	files, err := os.ReadDir(filepath.Join(root, "entries"))
	if err != nil {
		return nil, nil, fmt.Errorf("entries: %w", err)
	}
	var entries []Entry
	var warnings []string
	var problems []error
	ids := make(map[string]string)
	words := make(map[string]string)
	for _, file := range files {
		name := file.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		path := filepath.Join("entries", name)
		if !strings.HasSuffix(name, ".yml") || !kebabCase.MatchString(strings.TrimSuffix(name, ".yml")) {
			problems = append(problems, fmt.Errorf("%s: invalid filename: use lowercase kebab-case with a .yml extension", path))
			continue
		}
		if !file.Type().IsRegular() {
			problems = append(problems, fmt.Errorf("%s: expected a regular file; directories and symlinks are not supported", path))
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", path, err))
			continue
		}
		entry, err := parse(data)
		if err == nil {
			err = validate(entry, root)
		}
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", path, err))
			continue
		}
		entry.sourcePath = path
		entry.sourceData = data
		if previous, ok := ids[entry.ID]; ok {
			problems = append(problems, fmt.Errorf("%s: duplicate id %q (also in %s); use a unique stable ID", path, entry.ID, previous))
		} else {
			ids[entry.ID] = path
		}
		word := entry.Language + "\x00" + strings.ToLower(strings.Join(strings.Fields(entry.Word), " "))
		if previous, ok := words[word]; ok {
			warnings = append(warnings, fmt.Sprintf("%s: word %q also appears in %s; review meaning and context before keeping both entries", path, entry.Word, previous))
		} else {
			words[word] = path
		}
		entries = append(entries, entry)
	}
	if len(problems) > 0 {
		return nil, warnings, errors.Join(problems...)
	}
	if len(entries) == 0 {
		return nil, warnings, errors.New("entries: no vocabulary found; add a lowercase kebab-case .yml file")
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })
	if err := validatePrerequisites(entries); err != nil {
		return nil, warnings, err
	}
	if err := validateRelatedEntries(entries); err != nil {
		return nil, warnings, err
	}
	if err := validateSharedAudio(entries); err != nil {
		return nil, warnings, err
	}
	return entries, warnings, nil
}

func parse(data []byte) (Entry, error) {
	entry := Entry{LearningPriority: 2}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	if err := decoder.Decode(&document); err != nil {
		if errors.Is(err, io.EOF) {
			return entry, errors.New("empty YAML: expected one vocabulary mapping")
		}
		return entry, fmt.Errorf("malformed YAML: %w", err)
	}
	var extra yaml.Node
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err != nil {
			return entry, fmt.Errorf("malformed YAML: %w", err)
		}
		return entry, errors.New("expected exactly one YAML document per file")
	}
	if len(document.Content) != 1 || document.Content[0].Kind != yaml.MappingNode || document.Content[0].Tag != "!!map" {
		return entry, errors.New("expected a YAML mapping of vocabulary fields")
	}
	fields := map[string]*string{
		"id": &entry.ID, "language": &entry.Language, "word": &entry.Word, "pronunciation": &entry.Pronunciation,
		"part_of_speech": &entry.PartOfSpeech, "meaning": &entry.Meaning,
		"context": &entry.Context, "example": &entry.Example, "code_example": &entry.CodeExample, "notes": &entry.Notes,
		"audio": &entry.Audio, "image": &entry.Image, "etymology": &entry.Etymology, "word_formation": &entry.WordFormation, "mnemonic": &entry.Mnemonic,
	}
	seen := make(map[string]bool)
	nodes := document.Content[0].Content
	for i := 0; i < len(nodes); i += 2 {
		key, value := nodes[i], nodes[i+1]
		if key.Kind != yaml.ScalarNode || key.Tag != "!!str" {
			return entry, fmt.Errorf("line %d: field names must be strings", key.Line)
		}
		name := key.Value
		if seen[name] {
			return entry, fmt.Errorf("line %d: duplicate field %q; keep one value", key.Line, name)
		}
		seen[name] = true
		if name == "added_on" {
			if value.Kind != yaml.ScalarNode || value.Tag != "!!str" {
				return entry, errors.New(`field "added_on": expected a quoted date in YYYY-MM-DD format`)
			}
			date, err := time.Parse(time.DateOnly, value.Value)
			if err != nil || date.Year() < 1 || date.Format(time.DateOnly) != value.Value {
				return entry, errors.New(`field "added_on": expected a valid date in YYYY-MM-DD format`)
			}
			entry.AddedOn = value.Value
			continue
		}
		if name == "learning_priority" {
			if value.Kind != yaml.ScalarNode || value.Tag != "!!int" {
				return entry, errors.New(`field "learning_priority": expected an integer from 1 to 3`)
			}
			if err := value.Decode(&entry.LearningPriority); err != nil || entry.LearningPriority < 1 || entry.LearningPriority > 3 {
				return entry, errors.New(`field "learning_priority": expected an integer from 1 to 3`)
			}
			continue
		}
		if name == "prerequisites" || name == "related_entries" {
			destination := &entry.Prerequisites
			if name == "related_entries" {
				destination = &entry.RelatedEntries
			}
			if value.Kind != yaml.SequenceNode || value.Tag != "!!seq" || len(value.Content) == 0 {
				return entry, fmt.Errorf("field %q: expected a nonempty list of IDs; omit when unused", name)
			}
			for _, id := range value.Content {
				if id.Kind != yaml.ScalarNode || id.Tag != "!!str" || !kebabCase.MatchString(id.Value) {
					return entry, fmt.Errorf("field %q: each ID must be a lowercase kebab-case string", name)
				}
				*destination = append(*destination, id.Value)
			}
			continue
		}
		if name == "tags" {
			if value.Kind != yaml.SequenceNode || value.Tag != "!!seq" || len(value.Content) == 0 {
				return entry, errors.New(`field "tags": expected a nonempty list of strings; omit unused optional fields`)
			}
			for _, tag := range value.Content {
				if tag.Kind != yaml.ScalarNode || tag.Tag != "!!str" {
					return entry, errors.New(`field "tags": each tag must be a string`)
				}
				entry.Tags = append(entry.Tags, tag.Value)
			}
			continue
		}
		destination, ok := fields[name]
		if !ok {
			return entry, fmt.Errorf("line %d: unknown field %q; check the schema in README.md", key.Line, name)
		}
		optionalText := name == "context" || name == "example" || name == "code_example" || name == "etymology" || name == "word_formation" || name == "mnemonic"
		if optionalText && value.Kind == yaml.ScalarNode && value.Tag == "!!null" {
			continue
		}
		if value.Kind != yaml.ScalarNode || value.Tag != "!!str" {
			return entry, fmt.Errorf("field %q: expected a string (quote numeric or boolean text); aliases are not supported", name)
		}
		for _, character := range value.Value {
			if unicode.IsControl(character) && character != '\t' && character != '\n' && character != '\r' {
				return entry, fmt.Errorf("field %q: unsupported control character %U; remove it", name, character)
			}
		}
		if strings.TrimSpace(value.Value) == "" {
			if optionalText {
				continue
			}
			return entry, fmt.Errorf("field %q: must not be empty; omit unused optional fields", name)
		}
		*destination = value.Value
	}
	for _, name := range []string{"id", "language", "word", "meaning"} {
		if !seen[name] {
			return entry, fmt.Errorf("missing required field %q", name)
		}
	}
	if strings.Contains(entry.Language, "_") {
		return entry, errors.New(`field "language": use BCP 47 hyphens, not underscores`)
	}
	tag, err := language.Parse(entry.Language)
	if err != nil {
		return entry, fmt.Errorf("field %q: %w", "language", err)
	}
	entry.Language = tag.String()
	return entry, nil
}

func validate(entry Entry, root string) error {
	if !kebabCase.MatchString(entry.ID) {
		return errors.New(`field "id": must use lowercase kebab-case (letters, digits, and single hyphens)`)
	}
	if _, _, err := parseNoteReferences(entry.Notes); err != nil {
		return fmt.Errorf("field %q: %w", "notes", err)
	}
	seen := make(map[string]bool)
	for _, tag := range entry.Tags {
		if !kebabCase.MatchString(tag) {
			return fmt.Errorf("field %q: invalid tag %q; use lowercase kebab-case", "tags", tag)
		}
		if seen[tag] {
			return fmt.Errorf("field %q: duplicate tag %q; keep one occurrence", "tags", tag)
		}
		seen[tag] = true
	}
	if entry.Audio != "" {
		stem, ok := strings.CutSuffix(entry.Audio, ".mp3")
		if !ok || !kebabCase.MatchString(stem) {
			return fmt.Errorf("field %q: must be a bare stable-ID .mp3 filename, without a directory", "audio")
		}
		path := filepath.Join(root, "media", entry.Audio)
		info, err := os.Lstat(path)
		if err != nil {
			return fmt.Errorf("field %q: cannot read media/%s: %w", "audio", entry.Audio, err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			return fmt.Errorf("field %q: media/%s must be a nonempty regular file", "audio", entry.Audio)
		}
	}
	if err := validateBadge(root, entry); err != nil {
		return err
	}
	if entry.Image != "" {
		return validateImage(root, entry)
	}
	return nil
}

func validateBadge(root string, entry Entry) error {
	var found []string
	for _, tag := range entry.Tags {
		if _, ok := badgeFiles[tag]; ok {
			found = append(found, tag)
		}
	}
	if len(found) == 0 {
		return nil
	}
	if len(found) > 1 {
		return fmt.Errorf("field %q: at most one card badge; found %s", "tags", strings.Join(found, " and "))
	}
	filename := badgeFiles[found[0]]
	path := filepath.Join(root, "media", filename)
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("field %q: cannot read media/%s for %s: %w", "tags", filename, found[0], err)
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("field %q: media/%s for %s must be a nonempty regular file", "tags", filename, found[0])
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("field %q: cannot read media/%s for %s: %w", "tags", filename, found[0], err)
	}
	defer file.Close()
	config, detected, err := image.DecodeConfig(file)
	if err != nil || detected != "png" || config.Width <= 0 || config.Height <= 0 {
		return fmt.Errorf("field %q: media/%s for %s must contain a valid png header", "tags", filename, found[0])
	}
	return nil
}

func normalizedWord(word string) string {
	return strings.ToLower(strings.Join(strings.Fields(word), " "))
}

// validateSharedAudio allows several entries to name one owner recording.
// The owner is the entry whose ID is the filename stem and which declares that same file.
func validateSharedAudio(entries []Entry) error {
	byID := make(map[string]Entry, len(entries))
	for _, entry := range entries {
		byID[entry.ID] = entry
	}
	var problems []error
	for _, entry := range entries {
		if entry.Audio == "" {
			continue
		}
		ownerID := strings.TrimSuffix(entry.Audio, ".mp3")
		owner, ok := byID[ownerID]
		if !ok || owner.Audio != entry.Audio {
			if !ok {
				problems = append(problems, fmt.Errorf("%s: field %q: entry %q: %q has no owner; expected entry %q to declare that file", entry.sourcePath, "audio", entry.ID, entry.Audio, ownerID))
				continue
			}
			declared := owner.Audio
			if declared == "" {
				declared = "no audio"
			}
			problems = append(problems, fmt.Errorf("%s: field %q: entry %q: %q is not owned by %q (%q declares %s); chains and cycles are not allowed", entry.sourcePath, "audio", entry.ID, entry.Audio, ownerID, ownerID, declared))
			continue
		}
		if owner.ID == entry.ID {
			continue
		}
		if owner.Language != entry.Language || normalizedWord(owner.Word) != normalizedWord(entry.Word) {
			problems = append(problems, fmt.Errorf("%s: field %q: %q owned by %q has language %q and word %q; %q has language %q and word %q", entry.sourcePath, "audio", entry.Audio, owner.ID, owner.Language, owner.Word, entry.ID, entry.Language, entry.Word))
		}
	}
	return errors.Join(problems...)
}

func validateImage(root string, entry Entry) error {
	format := ""
	switch entry.Image {
	case entry.ID + ".jpg":
		format = "jpeg"
	case entry.ID + ".png":
		format = "png"
	default:
		return fmt.Errorf("field %q: must be %q or %q, without a directory", "image", entry.ID+".jpg", entry.ID+".png")
	}
	path := filepath.Join(root, "media", entry.Image)
	info, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("field %q: cannot read media/%s: %w", "image", entry.Image, err)
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("field %q: media/%s must be a nonempty regular file", "image", entry.Image)
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("field %q: cannot read media/%s: %w", "image", entry.Image, err)
	}
	defer file.Close()
	config, detected, err := image.DecodeConfig(file)
	if err != nil {
		return fmt.Errorf("field %q: cannot read image header in media/%s: %w", "image", entry.Image, err)
	}
	if detected != format || config.Width <= 0 || config.Height <= 0 {
		return fmt.Errorf("field %q: media/%s must contain a valid %s header", "image", entry.Image, format)
	}
	return nil
}
