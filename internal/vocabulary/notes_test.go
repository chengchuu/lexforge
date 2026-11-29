package vocabulary

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderNoteReferences(t *testing.T) {
	notes := "Read <b> [1]. Again [1]. Another [2].\r\n\r\n--- References ---\r\n" +
		"[1] First & <title> | https://example.org/art?q=a&lang=en#one | version: <1>; [sound:literal.mp3]\r\n" +
		"[2] Second | https://example.org/art?q=a&lang=en#two"
	got, err := renderNotes(notes)
	if err != nil {
		t.Fatal(err)
	}
	want := `Read &lt;b&gt; &#91;1]. Again &#91;1]. Another &#91;2].<div class="note-references"><strong>References</strong><ol><li><a href="https://example.org/art?q=a&amp;lang=en#one">First &amp; &lt;title&gt;</a> · example.org<br>version: &lt;1&gt;; &#91;sound:literal.mp3]</li><li><a href="https://example.org/art?q=a&amp;lang=en#two">Second</a> · example.org</li></ol></div>`
	if got != want {
		t.Fatalf("got %s\nwant %s", got, want)
	}
	plain := "See [1] and https://example.org.\nA literal --- References --- marker."
	if got, err := renderNotes(plain); err != nil || got != displayText(plain) {
		t.Fatalf("plain Notes rendered as %q with error %v", got, err)
	}
}

func TestRejectInvalidNoteReferences(t *testing.T) {
	const record = "[1] First | https://example.org"
	tests := map[string]string{
		"duplicate marker": "[1]\n\n--- References ---\n" + record + "\n--- References ---",
		"empty block":      "[1]\n\n--- References ---",
		"duplicate URL":    "[1] [2]\n\n--- References ---\n" + record + "\n[2] Again | https://example.org",
		"missing citation": "No citation\n\n--- References ---\n" + record,
		"unknown citation": "[1] [2]\n\n--- References ---\n" + record,
		"out of order":     "[2] [1]\n\n--- References ---\n" + record + "\n[2] Second | https://example.org/#second",
		"invalid number":   "[01]\n\n--- References ---\n" + record,
		"no title":         "[1]\n\n--- References ---\n[1]  | https://example.org",
		"unsafe scheme":    "[1]\n\n--- References ---\n[1] Unsafe | javascript:alert(1)",
		"invalid hostname": "[1]\n\n--- References ---\n[1] Invalid | https://.example.org",
		"unsafe attribute": "[1]\n\n--- References ---\n[1] Invalid | https://example.org/\"onclick",
		"port exceeds max": "[1]\n\n--- References ---\n[1] Invalid | https://example.org:65536/docs",
		"overflowing port": "[1]\n\n--- References ---\n[1] Invalid | https://[::1]:99999999999999999999/docs",
		"literal citation": "\\[1]\n\n--- References ---\n" + record,
	}
	for name, notes := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := renderNotes(notes); err == nil {
				t.Fatal("invalid Notes did not return an error")
			}
		})
	}
}

func TestLiteralBracketedNumbersInNoteReferences(t *testing.T) {
	entry, err := parse([]byte(validEntry + `notes: |-
  Use \[3]int for a fixed-size array. Index \[1] starts the example. Source: [1].

  --- References ---
  [1] Arrays | https://example.org:65535/docs
`))
	if err != nil {
		t.Fatal(err)
	}
	got, err := renderNotes(entry.Notes)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "Use &#91;3]int for a fixed-size array. Index &#91;1] starts the example. Source: &#91;1].") ||
		!strings.Contains(got, `href="https://example.org:65535/docs"`) {
		t.Fatalf("unexpected Notes rendering: %s", got)
	}
	plain := `Use \[3]int without a References block.`
	if got, err := renderNotes(plain); err != nil || got != displayText(plain) {
		t.Fatalf("plain Notes rendered as %q with error %v", got, err)
	}
}

func TestInvalidReferencesPreserveExport(t *testing.T) {
	root := t.TempDir()
	entry := filepath.Join(root, "entries", "example-tech.yml")
	if err := os.Mkdir(filepath.Dir(entry), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte(validEntry), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Build(root); err != nil {
		t.Fatal(err)
	}
	export := filepath.Join(root, "dist", "vocabulary.tsv")
	before, err := os.ReadFile(export)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(entry, []byte(validEntry+"notes: |-\n  Ref [1]\n\n  --- References ---\n  [1] Ref | javascript:alert(1)\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Build(root); err == nil || !strings.Contains(err.Error(), `example-tech.yml: field "notes": reference [1]`) {
		t.Fatalf("expected a field-specific validation error, got %v", err)
	}
	after, err := os.ReadFile(export)
	if err != nil || string(after) != string(before) {
		t.Fatalf("invalid References changed the previous export: %v", err)
	}
}
