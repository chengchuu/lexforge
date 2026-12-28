package vocabulary

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const validEntry = `id: idiomatic-tech
language: en
word: idiomatic
meaning: 地道的；惯用的
context: 符合某种语言惯用方式的。
example: Prefer idiomatic Go code.
`

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
}

func readExport(t *testing.T, root string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "dist", "vocabulary.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestValidation(t *testing.T) {
	cases := []struct {
		name, data, want string
	}{
		{"malformed", "word: [", "malformed YAML"},
		{"empty file", "", "empty YAML"},
		{"root sequence", "- word", "expected a YAML mapping"},
		{"null document", "null", "expected a YAML mapping"},
		{"multiple documents", validEntry + "---\n" + validEntry, "exactly one YAML document"},
		{"empty second document", validEntry + "---\n", "exactly one YAML document"},
		{"missing field", strings.ReplaceAll(validEntry, "meaning: 地道的；惯用的\n", ""), `missing required field "meaning"`},
		{"empty required", strings.ReplaceAll(validEntry, "word: idiomatic", `word: "  "`), `field "word": must not be empty`},
		{"null required", strings.ReplaceAll(validEntry, "word: idiomatic", "word: null"), `field "word": expected a string`},
		{"numeric text", strings.ReplaceAll(validEntry, "word: idiomatic", "word: 42"), `field "word": expected a string`},
		{"boolean text", strings.ReplaceAll(validEntry, "word: idiomatic", "word: true"), `field "word": expected a string`},
		{"mapping text", strings.ReplaceAll(validEntry, "word: idiomatic", "word: {a: b}"), `field "word": expected a string`},
		{"unknown field", validEntry + "meaning_en: natural\n", `unknown field "meaning_en"`},
		{"duplicate key", validEntry + "word: other\n", `duplicate field "word"`},
		{"numeric key", validEntry + "12: value\n", "field names must be strings"},
		{"empty optional", validEntry + "notes: ''\n", `field "notes": must not be empty`},
		{"null optional", validEntry + "notes: null\n", `field "notes": expected a string`},
		{"Anki field separator", validEntry + "notes: \"text\\x1ftext\"\n", `field "notes": unsupported control character U+001F`},
		{"bad id", strings.ReplaceAll(validEntry, "idiomatic-tech", "Idiomatic-Tech"), `field "id": must use lowercase kebab-case`},
		{"padded id", strings.ReplaceAll(validEntry, "id: idiomatic-tech", `id: " idiomatic-tech "`), `field "id"`},
		{"empty tags", validEntry + "tags: []\n", `field "tags": expected a nonempty list`},
		{"scalar tags", validEntry + "tags: tech\n", `field "tags": expected a nonempty list`},
		{"null tags", validEntry + "tags: null\n", `field "tags": expected a nonempty list`},
		{"numeric tag", validEntry + "tags: [42]\n", "each tag must be a string"},
		{"bad tag", validEntry + "tags: [Tech]\n", `invalid tag "Tech"`},
		{"empty tag", validEntry + "tags: ['']\n", `invalid tag ""`},
		{"duplicate tag", validEntry + "tags: [tech, tech]\n", `duplicate tag "tech"`},
		{"missing audio", validEntry + "audio: idiomatic-tech.mp3\n", "cannot read media/idiomatic-tech.mp3"},
		{"wrong audio id", validEntry + "audio: another.mp3\n", "cannot read media/another.mp3"},
		{"audio extension", validEntry + "audio: idiomatic-tech.wav\n", "without a directory"},
		{"audio path", validEntry + "audio: ../idiomatic-tech.mp3\n", "without a directory"},
		{"alias", strings.ReplaceAll(validEntry, "word: idiomatic", "word: &word idiomatic") + "notes: *word\n", "aliases are not supported"},
		{"merge key", validEntry + "<<: {notes: merged}\n", "field names must be strings"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "entries/idiomatic.yml", tc.data)
			_, _, err := Load(root)
			if err == nil || !strings.Contains(err.Error(), filepath.Join("entries", "idiomatic.yml")+":") || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("want file and %q in error, got %v", tc.want, err)
			}
		})
	}
}

func TestMissingOrEmptyEntries(t *testing.T) {
	root := t.TempDir()
	if _, _, err := Load(root); err == nil || !strings.Contains(err.Error(), "entries:") {
		t.Fatalf("missing directory: %v", err)
	}
	writeFile(t, root, "entries/.gitkeep", "")
	if _, _, err := Load(root); err == nil || !strings.Contains(err.Error(), "no vocabulary found") {
		t.Fatalf("empty directory: %v", err)
	}
}

func TestInvalidFilenames(t *testing.T) {
	for _, name := range []string{"Bad.yml", "bad_name.yml", "word.yaml", "word.yml.bak", "-word.yml", "word--name.yml"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "entries/"+name, validEntry)
			_, _, err := Load(root)
			if err == nil || !strings.Contains(err.Error(), "invalid filename") {
				t.Fatalf("got %v", err)
			}
		})
	}
}

func TestDirectoryIsNotEntry(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "entries", "word.yml"), 0755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Load(root); err == nil || !strings.Contains(err.Error(), "expected a regular file") {
		t.Fatalf("got %v", err)
	}
}

func TestDuplicateIDsAndDeterministicErrors(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "entries/b.yml", validEntry)
	writeFile(t, root, "entries/a.yml", validEntry)
	writeFile(t, root, "entries/c.yml", validEntry+"typo: value\n")
	_, _, err := Load(root)
	want := fmt.Sprintf("%s: duplicate id \"idiomatic-tech\" (also in %s); use a unique stable ID\n%s: line 7: unknown field \"typo\"; check the schema in README.md",
		filepath.Join("entries", "b.yml"), filepath.Join("entries", "a.yml"), filepath.Join("entries", "c.yml"))
	if err == nil || err.Error() != want {
		t.Fatalf("want %q, got %v", want, err)
	}
	_, _, repeated := Load(root)
	if repeated == nil || repeated.Error() != err.Error() {
		t.Fatalf("nondeterministic errors: %v", repeated)
	}
}

func TestDistinctMeaningsAndIDSorting(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "entries/a.yml", "id: commit-git\nlanguage: en\nword: commit\nmeaning: 提交\ncontext: 保存一组 Git 更改。\nexample: Commit the fix.\n")
	writeFile(t, root, "entries/z.yml", "id: commit-general\nlanguage: en\nword: Commit\nmeaning: 承诺\ncontext: 承诺投入时间或资源。\nexample: Commit to a schedule.\n")
	entries, warnings, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 || entries[0].ID != "commit-general" || entries[1].ID != "commit-git" {
		t.Fatalf("entries not sorted by ID: %+v", entries)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "review meaning and context") {
		t.Fatalf("want a review warning, got %v", warnings)
	}
}

func TestAudio(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "entries/idiomatic.yml", validEntry+"audio: idiomatic-tech.mp3\n")
	writeFile(t, root, "media/idiomatic-tech.mp3", "")
	if _, _, err := Load(root); err == nil || !strings.Contains(err.Error(), "nonempty regular file") {
		t.Fatalf("empty audio accepted: %v", err)
	}
	// This tests references and file checks, not MP3 decoding.
	writeFile(t, root, "media/idiomatic-tech.mp3", "audio fixture")
	entries, _, err := Load(root)
	if err != nil || entries[0].Audio != "idiomatic-tech.mp3" {
		t.Fatalf("valid reference: %v", err)
	}
}

func writeAudioEntry(t *testing.T, root, file, id, language, word, audio string) {
	t.Helper()
	writeFile(t, root, file, fmt.Sprintf("id: %s\nlanguage: %s\nword: %s\nmeaning: sense\naudio: %s\n", id, language, word, audio))
}

func TestSharedAudio(t *testing.T) {
	t.Run("owner and borrowers", func(t *testing.T) {
		root := t.TempDir()
		writeAudioEntry(t, root, "entries/owner.yml", "scope-tech", "en", "Scope", "scope-tech.mp3")
		writeAudioEntry(t, root, "entries/workflow.yml", "scope-workflow", "en", "scope", "scope-tech.mp3")
		writeAudioEntry(t, root, "entries/lexical.yml", "scope-lexical", "en", " scope ", "scope-tech.mp3")
		writeFile(t, root, "media/scope-tech.mp3", "shared")
		entries, _, err := Load(root)
		if err != nil || len(entries) != 3 {
			t.Fatalf("shared audio: %v", err)
		}
		for _, entry := range entries {
			if entry.Audio != "scope-tech.mp3" {
				t.Fatalf("audio %s: %s", entry.ID, entry.Audio)
			}
		}
	})

	t.Run("missing owner", func(t *testing.T) {
		root := t.TempDir()
		writeAudioEntry(t, root, "entries/scope.yml", "scope-tech", "en", "scope", "missing-tech.mp3")
		writeFile(t, root, "media/missing-tech.mp3", "orphan")
		_, _, err := Load(root)
		if err == nil || !strings.Contains(err.Error(), `missing-tech.mp3" has no owner`) || !strings.Contains(err.Error(), "scope-tech") {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("mismatched word and language", func(t *testing.T) {
		root := t.TempDir()
		writeAudioEntry(t, root, "entries/owner.yml", "scope-tech", "en", "scope", "scope-tech.mp3")
		writeAudioEntry(t, root, "entries/other.yml", "other-tech", "en", "other", "scope-tech.mp3")
		writeAudioEntry(t, root, "entries/ja.yml", "scope-ja", "ja", "scope", "scope-tech.mp3")
		writeFile(t, root, "media/scope-tech.mp3", "shared")
		_, _, err := Load(root)
		if err == nil || !strings.Contains(err.Error(), "other-tech") || !strings.Contains(err.Error(), `word "scope"`) || !strings.Contains(err.Error(), "scope-ja") || !strings.Contains(err.Error(), `language "ja"`) {
			t.Fatalf("got %v", err)
		}
	})

	t.Run("chain and cycle", func(t *testing.T) {
		root := t.TempDir()
		writeAudioEntry(t, root, "entries/a.yml", "scope-owner", "en", "scope", "scope-owner.mp3")
		writeAudioEntry(t, root, "entries/b.yml", "scope-mid", "en", "scope", "scope-owner.mp3")
		writeAudioEntry(t, root, "entries/c.yml", "scope-end", "en", "scope", "scope-mid.mp3")
		writeFile(t, root, "media/scope-owner.mp3", "owner")
		writeFile(t, root, "media/scope-mid.mp3", "indirect")
		_, _, err := Load(root)
		if err == nil || !strings.Contains(err.Error(), "scope-end") || !strings.Contains(err.Error(), "chains and cycles") || !strings.Contains(err.Error(), "scope-mid") {
			t.Fatalf("chain: %v", err)
		}

		root = t.TempDir()
		writeAudioEntry(t, root, "entries/a.yml", "left-tech", "en", "scope", "right-tech.mp3")
		writeAudioEntry(t, root, "entries/b.yml", "right-tech", "en", "scope", "left-tech.mp3")
		writeFile(t, root, "media/left-tech.mp3", "left")
		writeFile(t, root, "media/right-tech.mp3", "right")
		_, _, err = Load(root)
		if err == nil || !strings.Contains(err.Error(), "left-tech") || !strings.Contains(err.Error(), "right-tech") || !strings.Contains(err.Error(), "chains and cycles") {
			t.Fatalf("cycle: %v", err)
		}
	})

	t.Run("card badges", func(t *testing.T) {
		pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
		var pngImage bytes.Buffer
		if err := png.Encode(&pngImage, pixel); err != nil {
			t.Fatal(err)
		}
		root := t.TempDir()
		writeFile(t, root, "entries/unit.yml", validEntry+"tags: [code-unit-tech, zelda-totk, git, finance, anime, tokusatsu, restaurant, codex-cli, agent-harness]\n")
		if _, _, err := Load(root); err != nil {
			t.Fatalf("ordinary topic tags: %v", err)
		}
		writeFile(t, root, "entries/unit.yml", validEntry+"tags: [code-js, code-go]\n")
		_, _, err := Load(root)
		if err == nil || !strings.Contains(err.Error(), "at most one card badge") || !strings.Contains(err.Error(), "code-js and code-go") {
			t.Fatalf("two badges: %v", err)
		}
		writeFile(t, root, "entries/unit.yml", validEntry+"tags: [code-js]\n")
		_, _, err = Load(root)
		if err == nil || !strings.Contains(err.Error(), "media/_code-js.png") {
			t.Fatalf("missing badge: %v", err)
		}
		writeFile(t, root, "media/_code-js.png", "invalid")
		if _, _, err := Load(root); err == nil || !strings.Contains(err.Error(), "valid png header") {
			t.Fatalf("invalid badge: %v", err)
		}
		writeFile(t, root, "media/_code-js.png", pngImage.String())
		entries, _, err := Load(root)
		if err != nil || len(entries) != 1 || len(entries[0].Tags) != 1 {
			t.Fatalf("valid badge: %v", err)
		}
		writeFile(t, root, "entries/unit.yml", validEntry+"tags: [badge-totk, code-js]\n")
		if _, _, err := Load(root); err == nil || !strings.Contains(err.Error(), "badge-totk and code-js") {
			t.Fatalf("mixed badges: %v", err)
		}
		writeFile(t, root, "entries/unit.yml", validEntry+"tags: [badge-git, badge-totk]\n")
		if _, _, err := Load(root); err == nil || !strings.Contains(err.Error(), "badge-git and badge-totk") {
			t.Fatalf("two context badges: %v", err)
		}
		writeFile(t, root, "entries/unit.yml", validEntry+"tags: [zelda-totk, badge-totk]\n")
		if _, _, err := Load(root); err == nil || !strings.Contains(err.Error(), "media/_badge-totk.png") {
			t.Fatalf("missing TOTK badge: %v", err)
		}
		writeFile(t, root, "media/_badge-totk.png", pngImage.String())
		if _, _, err := Load(root); err != nil {
			t.Fatalf("TOTK badge with topic tag: %v", err)
		}
	})
}

func TestSharedAudioExport(t *testing.T) {
	root := t.TempDir()
	writeAudioEntry(t, root, "entries/owner.yml", "scope-tech", "en", "scope", "scope-tech.mp3")
	writeAudioEntry(t, root, "entries/other.yml", "scope-workflow", "en", "scope", "scope-tech.mp3")
	writeFile(t, root, "media/scope-tech.mp3", "shared")
	if _, _, err := Build(root); err != nil {
		t.Fatal(err)
	}
	data := string(readExport(t, root))
	if strings.Count(data, "[sound:scope-tech.mp3]") != 2 || strings.Contains(data, "[sound:scope-workflow.mp3]") {
		t.Fatalf("export sounds:\n%s", data)
	}
}

func TestCardBadges(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	const own = "Object.prototype.hasOwnProperty.call(badges, tag)"
	if got := strings.Count(text, own); got != 2 {
		t.Fatalf("front and back badge checks: got %d, want 2", got)
	}
	if strings.Contains(text, "if (badges[tag])") {
		t.Fatal("badge lookup still walks the prototype chain")
	}
	labels := map[string]string{
		"code-js": "JavaScript", "code-ts": "TypeScript", "code-go": "Go",
		"code-react": "React", "code-html": "HTML", "code-css": "CSS",
		"code-bootstrap": "Bootstrap", "code-docker": "Docker", "code-nginx": "NGINX",
		"badge-totk": "TOTK", "badge-git": "Git", "badge-finance": "Finance",
		"badge-anime": "Anime", "badge-tokusatsu": "Tokusatsu", "badge-restaurant": "Restaurant",
		"badge-codex": "Codex", "badge-agent-harness": "Agent",
	}
	if len(badgeFiles) != len(labels) {
		t.Fatalf("got %d badges, want %d", len(badgeFiles), len(labels))
	}
	want := make(map[string][]string)
	for tag, label := range labels {
		file := "_" + tag + ".png"
		if badgeFiles[tag] != file {
			t.Errorf("%s should select %s", tag, file)
		}
		want[tag] = []string{file, label}
		data, err := os.ReadFile(filepath.Join("..", "..", "media", file))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := png.Decode(bytes.NewReader(data)); err != nil {
			t.Errorf("%s: %v", file, err)
		}
	}
	for _, side := range []string{"Front", "Back"} {
		_, block, _ := strings.Cut(text, side+" template:")
		template, _, _ := strings.Cut(block, "</script>")
		_, declaration, _ := strings.Cut(template, "var badges = ")
		mapping, _, _ := strings.Cut(declaration, ";")
		var got map[string][]string
		if err := json.Unmarshal([]byte(mapping), &got); err != nil {
			t.Fatalf("%s badge mapping: %v", side, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s badges: got %v, want %v", side, got, want)
		}
	}
}

func TestImage(t *testing.T) {
	pixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
	var jpg, pngImage bytes.Buffer
	if err := jpeg.Encode(&jpg, pixel, nil); err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(&pngImage, pixel); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, field, data, wantError string
		write                        bool
	}{
		{name: "jpeg", field: "idiomatic-tech.jpg", data: jpg.String(), write: true},
		{name: "png", field: "idiomatic-tech.png", data: pngImage.String(), write: true},
		{name: "missing", field: "idiomatic-tech.png", wantError: "cannot read media/idiomatic-tech.png"},
		{name: "empty", field: "idiomatic-tech.png", write: true, wantError: "nonempty regular file"},
		{name: "wrong format", field: "idiomatic-tech.jpg", data: pngImage.String(), write: true, wantError: "valid jpeg header"},
		{name: "unreadable", field: "idiomatic-tech.png", data: "not an image", write: true, wantError: "cannot read image header"},
		{name: "path", field: "../idiomatic-tech.jpg", wantError: "without a directory"},
		{name: "wrong ID", field: "idiomatic.jpg", wantError: "without a directory"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, root, "entries/idiomatic.yml", validEntry+"image: "+tc.field+"\n")
			if tc.write {
				writeFile(t, root, "media/"+tc.field, tc.data)
			}
			entries, _, err := Load(root)
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("want %q, got %v", tc.wantError, err)
				}
				return
			}
			if err != nil || len(entries) != 1 || entries[0].Image != tc.field {
				t.Fatalf("valid image reference: %v", err)
			}
		})
	}
}

func TestExportEscapingAndMetadata(t *testing.T) {
	code, err := parse([]byte(validEntry + "code_example: |2-\n    <tag> & \"quotes\"\n\n  \t[sound:example.mp3] [anki:tts]\n"))
	if err != nil {
		t.Fatal(err)
	}
	entries := []Entry{{
		ID: "example-tech", Language: "en", Word: "a \"quote\" [sound:literal.mp3]", Pronunciation: "/test/", PartOfSpeech: "noun",
		Meaning: "示例", Context: "Use <div> & \"quotes\".\r\nNext\rLast",
		Example: "one\ttwo", Notes: "Literal [sound:other.mp3]", Audio: "example-tech.mp3",
		Image:       "example-tech.png",
		CodeExample: code.CodeExample, Tags: []string{"tech", "programming"},
	}}
	data, err := render(entries)
	if err != nil {
		t.Fatal(err)
	}
	headers := "#separator:Tab\n#html:true\n#notetype:LexForge\n#tags column:19\n#columns:ID\tLanguage\tWord\tPronunciation\tPartOfSpeech\tMeaning\tContext\tExample\tNotes\tAudio\tTTSLanguage\tStudyOrder\tEtymology\tWordFormation\tMnemonic\tRelatedWords\tCodeExample\tImage\tTags\n"
	if !bytes.HasPrefix(data, []byte(headers)) {
		t.Fatalf("wrong headers: %s", data)
	}
	reader := csv.NewReader(bytes.NewReader(data[len(headers):]))
	reader.Comma = '\t'
	reader.FieldsPerRecord = 19
	rows, err := reader.ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"example-tech", "en", "a &#34;quote&#34; &#91;sound:literal.mp3]", "/test/", "noun", "示例", "Use &lt;div&gt; &amp; &#34;quotes&#34;.<br>Next<br>Last", "one\ttwo", "Literal &#91;sound:other.mp3]", "[sound:example-tech.mp3]", "en_US", "1", "", "", "", "", "  &lt;tag&gt; &amp; &#34;quotes&#34;<br><br>\t&#91;sound:example.mp3] &#91;anki:tts]", `<img src="example-tech.png" alt="a &#34;quote&#34; &#91;sound:literal.mp3]">`, "lang-en programming tech"}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("want %#v, got %#v", want, rows)
	}
	if entries[0].Tags[0] != "tech" {
		t.Fatal("export changed source tag order")
	}
}

func TestBuildDeterminismAndFailurePreservesExport(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "entries/z.yml", strings.ReplaceAll(validEntry, "id: idiomatic-tech", "id: a-tech"))
	writeFile(t, root, "entries/a.yml", strings.ReplaceAll(validEntry, "id: idiomatic-tech", "id: z-tech"))
	count, _, err := Build(root)
	if err != nil || count != 2 {
		t.Fatalf("build: count=%d, err=%v", count, err)
	}
	first := readExport(t, root)
	if bytes.Index(first, []byte("\na-tech\t")) > bytes.Index(first, []byte("\nz-tech\t")) {
		t.Fatal("export is not sorted by ID")
	}
	if !bytes.Contains(first, []byte("\tidiomatic\t\t\t")) {
		t.Fatal("missing optional fields shifted export columns")
	}
	if _, _, err := Build(root); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(first, readExport(t, root)) {
		t.Fatal("repeated build differs")
	}
	writeFile(t, root, "entries/broken.yml", "word: [")
	if _, _, err := Build(root); err == nil {
		t.Fatal("build accepted invalid data")
	}
	if !bytes.Equal(first, readExport(t, root)) {
		t.Fatal("invalid input changed the existing export")
	}
	files, err := os.ReadDir(filepath.Join(root, "dist"))
	if err != nil || len(files) != 1 || files[0].Name() != "vocabulary.tsv" {
		t.Fatalf("temporary export files left behind: %v, %v", files, err)
	}
}

func TestInvalidBuildCreatesNoOutput(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "entries/broken.yml", "word: [")
	if _, _, err := Build(root); err == nil {
		t.Fatal("build accepted invalid data")
	}
	if _, err := os.Stat(filepath.Join(root, "dist")); !os.IsNotExist(err) {
		t.Fatalf("invalid build created output: %v", err)
	}
}

func TestTTSLanguageExport(t *testing.T) {
	for _, tc := range []struct{ tag, want string }{
		{"en", "en_US"}, {"ja", "ja_JP"}, {"ko", "ko_KR"}, {"fr", "fr_FR"},
		{"en-GB", "en_GB"}, {"es-419", "es_419"}, {"de", ""}, {"zh-Hant-TW", ""}, {"und", ""},
	} {
		t.Run(tc.tag, func(t *testing.T) {
			root := t.TempDir()
			source := strings.Replace(validEntry, "language: en", "language: "+tc.tag, 1)
			writeFile(t, root, "entries/word.yml", source)
			count, warnings, err := Build(root)
			if err != nil || count != 1 {
				t.Fatalf("build: %d %v", count, err)
			}
			if (len(warnings) == 1) != (tc.want == "") {
				t.Fatalf("warnings: %v", warnings)
			}
			if tc.want == "" && !strings.Contains(warnings[0], "no TTS locale mapping") {
				t.Fatal(warnings)
			}
			lines := bytes.SplitN(readExport(t, root), []byte("\n"), 6)
			reader := csv.NewReader(bytes.NewReader(lines[5]))
			reader.Comma = '\t'
			reader.FieldsPerRecord = 19
			row, err := reader.Read()
			if err != nil {
				t.Fatal(err)
			}
			if row[0] != "idiomatic-tech" || row[10] != tc.want || row[16] != "" || row[17] != "" || row[18] != "lang-"+strings.ToLower(tc.tag) {
				t.Fatalf("row: %v", row)
			}
			actual, err := os.ReadFile(filepath.Join(root, "entries/word.yml"))
			if err != nil || string(actual) != source {
				t.Fatal("build changed source")
			}
		})
	}
}
