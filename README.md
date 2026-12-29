# LexForge

LexForge turns vocabulary and concepts encountered during work and learning into Anki cards. Each entry has a meaning, with optional context, examples, and memory aids. It supports English, Japanese, Korean, and other languages. Git tracks learning content; Anki manages review history and scheduling.

- [Quick start](#quick-start)
- [Guides](#guides)
- [Set up Anki once](#set-up-anki-once)
  - [Card badges](#card-badges)
  - [Example speech](#example-speech)
  - [Larger AnkiDroid answer buttons](#larger-ankidroid-answer-buttons)
  - [Import and update](#import-and-update)
  - [Images](#images)
  - [Audio](#audio)
- [Verify changes](#verify-changes)
- [Project layout](#project-layout)

## Quick start

Run these commands from the repository root:

```bash
go run scripts/validate/main.go
go run scripts/build/main.go
```

The first run downloads uncached Go dependencies. With the toolchain and dependencies installed, both commands work offline.

The build validates all entries and writes a deterministic `dist/vocabulary.tsv` in [learning order](guides/LEARNING_ORDER.md). Failed validation preserves the existing export.

`dist/` is Git-ignored. Rebuild before importing a batch into Anki; never edit the TSV manually.

## Guides

| Guide | Purpose |
| --- | --- |
| [Add vocabulary during work](guides/ADD_VOCABULARY_DURING_WORK.md) | Choose learning targets, create YAML entries and validate them. |
| [Maintenance prompts](guides/MAINTENANCE.prompt.md) | Collect vocabulary, generate missing audio and enrich memory aids. |
| [Entry schema](guides/ENTRY_SCHEMA.md) | Check YAML fields, formatting and validation rules. |
| [Learning order](guides/LEARNING_ORDER.md) | Set priorities and prerequisites, then apply `StudyOrder` in Anki. |
| [Export a plain-text word list](guides/WORD_LIST_EXPORT.md) | Export a text file filtered by language and tags. |
| [Code example style](guides/CODE_EXAMPLE_STYLE.md) | Write readable code examples for mobile cards. |
| [Frontend code example lab](guides/FRONTEND_CODE_EXAMPLE_LAB.md) | Test HTML, CSS, Bootstrap and React examples in a browser. |
| [NGINX location lab](guides/NGINX_LOCATION_LAB.md) | Verify NGINX location matching and routing. |
| [Anki migration guide](guides/ANKI_MIGRATION_GUIDE.md) | Update an existing note type while preserving review history. |

## Set up Anki once

Use a current Anki Desktop release. These instructions require Anki 2.1.58 or later for the CSV importer and its match-scope setting. The export contains eighteen note fields and Anki tags in column 19. See the [Anki release notes](https://changes.ankiweb.net/changes/2.1.50-59.html#changes-in-2158) for the import changes.

If you already have LexForge notes, use the [Anki migration guide](guides/ANKI_MIGRATION_GUIDE.md) to update the existing note type while preserving review history.

1. In **Tools → Manage Note Types**, clone the **Basic** note type and name it `LexForge`.
2. In **Fields**, rename `Front` to `ID` and `Back` to `Language`. Add the remaining fields in the recommended order below, which matches the TSV export:

   | No. | Field         |
   |:----|:--------------|
   | 1   | ID            |
   | 2   | Language      |
   | 3   | Word          |
   | 4   | Pronunciation |
   | 5   | PartOfSpeech  |
   | 6   | Meaning       |
   | 7   | Context       |
   | 8   | Example       |
   | 9   | Notes         |
   | 10  | Audio         |
   | 11  | TTSLanguage   |
   | 12  | StudyOrder    |
   | 13  | Etymology     |
   | 14  | WordFormation |
   | 15  | Mnemonic      |
   | 16  | RelatedWords  |
   | 17  | CodeExample   |
   | 18  | Image         |

3. Keep `ID` first. Select `StudyOrder` as the browser sort field. Do not create a custom `Tags` field or map `ID` to Anki's internal GUID.
4. In **Cards**, keep one forward card and replace its front, back, and styling with the templates below.
5. Create a deck named `LexForge`, or choose another deck for this collection.

The recommended field order keeps setup and import checks consistent. You can reorder fields after `ID` for editing convenience, provided each TSV column maps to the correct destination field when importing. LexForge always exports columns in the order shown above. The front and back templates determine card display order independently of the field list.

Front template:

```html
<div class="lexforge-card">
<div class="word"><span class="word-text">{{Word}}</span></div>
<hr class="answer-divider">
<div class="pronunciation-row">
{{#Pronunciation}}<div class="pronunciation">{{Pronunciation}}</div>{{/Pronunciation}}
{{#Audio}}<div class="audio">{{Audio}}</div>{{/Audio}}
</div>
<script>
(function () {
  var card = document.querySelector(".lexforge-card");
  var badges = {
    "code-js": ["_code-js.png", "JavaScript"],
    "code-ts": ["_code-ts.png", "TypeScript"],
    "code-go": ["_code-go.png", "Go"],
    "code-react": ["_code-react.png", "React"],
    "code-html": ["_code-html.png", "HTML"],
    "code-css": ["_code-css.png", "CSS"],
    "code-bootstrap": ["_code-bootstrap.png", "Bootstrap"],
    "code-docker": ["_code-docker.png", "Docker"],
    "code-nginx": ["_code-nginx.png", "NGINX"],
    "badge-totk": ["_badge-totk.png", "TOTK"],
    "badge-git": ["_badge-git.png", "Git"],
    "badge-finance": ["_badge-finance.png", "Finance"],
    "badge-anime": ["_badge-anime.png", "Anime"],
    "badge-tokusatsu": ["_badge-tokusatsu.png", "Tokusatsu"],
    "badge-restaurant": ["_badge-restaurant.png", "Restaurant"],
    "badge-codex": ["_badge-codex.png", "Codex"],
    "badge-agent-harness": ["_badge-agent-harness.png", "Agent"]
  };
  var matched = [];
  "{{Tags}}".split(/\s+/).forEach(function (tag) {
    if (Object.prototype.hasOwnProperty.call(badges, tag)) matched.push(tag);
  });
  if (matched.length === 1) {
    var badge = document.createElement("img");
    badge.className = "code-badge";
    badge.src = badges[matched[0]][0];
    badge.alt = badges[matched[0]][1];
    card.querySelector(".word").appendChild(badge);
  }
  var example = card.querySelector(".example-speech .replay-button, .example-speech .replaybutton");
  if (example) {
    example.setAttribute("aria-label", "Read example");
  }
  var word = card.querySelector(".audio .replay-button, .audio .replaybutton");
  if (word && !word.hasAttribute("data-autoplayed")) {
    word.setAttribute("data-autoplayed", "true");
    setTimeout(function () {
      if (word.isConnected) word.click();
    }, 0);
  }
})();
</script>
</div>
```

Back template:

```html
<div class="lexforge-card">
<div class="word"><span class="word-text">{{Word}}</span></div>
<hr class="answer-divider">
<div class="pronunciation-row">
{{#Pronunciation}}<div class="pronunciation">{{Pronunciation}}</div>{{/Pronunciation}}
{{#Audio}}<div class="audio">{{Audio}}</div>{{/Audio}}
</div>
{{#PartOfSpeech}}<div class="part-of-speech">{{PartOfSpeech}}</div>{{/PartOfSpeech}}
{{#Image}}<div class="entry-image">{{Image}}</div>{{/Image}}
<div class="meaning">{{Meaning}}</div>
{{#Context}}<div class="context">{{Context}}</div>{{/Context}}
{{#Example}}<div class="example">{{Example}}
{{#TTSLanguage}}<span class="example-speech">[anki:tts lang={{TTSLanguage}}]{{Example}}[/anki:tts]</span>{{/TTSLanguage}}
</div>{{/Example}}
{{#CodeExample}}<pre class="code-example" role="region" aria-label="Code example" tabindex="0"><code>{{CodeExample}}</code></pre>{{/CodeExample}}
{{#Etymology}}<div class="memory-aid"><strong>Etymology</strong><br>{{Etymology}}</div>{{/Etymology}}
{{#WordFormation}}<div class="memory-aid"><strong>Word Formation</strong><br>{{WordFormation}}</div>{{/WordFormation}}
{{#Mnemonic}}<div class="memory-aid"><strong>Mnemonic</strong><br>{{Mnemonic}}</div>{{/Mnemonic}}
{{#RelatedWords}}<div class="memory-aid"><strong>Related Words</strong><br>{{RelatedWords}}</div>{{/RelatedWords}}
{{#Notes}}<div class="notes">{{Notes}}</div>{{/Notes}}
<script>
(function () {
  var card = document.querySelector(".lexforge-card");
  var code = card.querySelector(".code-example code");
  if (code) {
    // The export separates lines with <br>. Keep the indent and first character together.
    Array.from(code.childNodes).forEach(function (line) {
      if (line.nodeType !== Node.TEXT_NODE) return;
      if (line.previousSibling && line.previousSibling.nodeName !== "BR") return;
      var start = line.data.match(/^([ \t]+)(\S)/u);
      if (!start) return;
      var lead = document.createElement("span");
      lead.className = "code-start";
      var spaces = document.createElement("span");
      spaces.textContent = start[1];
      lead.append(spaces, start[2]);
      line.deleteData(0, start[0].length);
      line.before(lead);
    });
  }
  var badges = {
    "code-js": ["_code-js.png", "JavaScript"],
    "code-ts": ["_code-ts.png", "TypeScript"],
    "code-go": ["_code-go.png", "Go"],
    "code-react": ["_code-react.png", "React"],
    "code-html": ["_code-html.png", "HTML"],
    "code-css": ["_code-css.png", "CSS"],
    "code-bootstrap": ["_code-bootstrap.png", "Bootstrap"],
    "code-docker": ["_code-docker.png", "Docker"],
    "code-nginx": ["_code-nginx.png", "NGINX"],
    "badge-totk": ["_badge-totk.png", "TOTK"],
    "badge-git": ["_badge-git.png", "Git"],
    "badge-finance": ["_badge-finance.png", "Finance"],
    "badge-anime": ["_badge-anime.png", "Anime"],
    "badge-tokusatsu": ["_badge-tokusatsu.png", "Tokusatsu"],
    "badge-restaurant": ["_badge-restaurant.png", "Restaurant"],
    "badge-codex": ["_badge-codex.png", "Codex"],
    "badge-agent-harness": ["_badge-agent-harness.png", "Agent"]
  };
  var matched = [];
  "{{Tags}}".split(/\s+/).forEach(function (tag) {
    if (Object.prototype.hasOwnProperty.call(badges, tag)) matched.push(tag);
  });
  if (matched.length === 1) {
    var badge = document.createElement("img");
    badge.className = "code-badge";
    badge.src = badges[matched[0]][0];
    badge.alt = badges[matched[0]][1];
    card.querySelector(".word").appendChild(badge);
  }
  var example = card.querySelector(".example-speech .replay-button, .example-speech .replaybutton");
  if (example) {
    example.setAttribute("aria-label", "Read example");
  }
  var word = card.querySelector(".audio .replay-button, .audio .replaybutton");
  if (word && !word.hasAttribute("data-autoplayed")) {
    word.setAttribute("data-autoplayed", "true");
    setTimeout(function () {
      if (word.isConnected) word.click();
    }, 0);
  }
})();
</script>
</div>
```

Styling:

```css
:root {
  color-scheme: light;
  --color-primary: #4d8ffb;
  --color-on-primary: #141414;
  --color-surface: #ffffff;
  --color-heading: #2d2d2d;
  --color-body: #626262;
  --color-muted: #828282;
  --color-divider: #f6f6f6;
  --color-field: #ebebeb;
  --color-focus: #d9d9d9;
  --color-fieldset: #c0c0c0;
  --color-code-bg: #eeeeee;
  --color-code: #e83e8c;
  --color-highlight: #fff9c0;
}

.card.nightMode {
  color-scheme: dark;
  --color-primary: #5089e8;
  --color-surface: #141414;
  --color-heading: #d6d6d6;
  --color-body: #a5a5a5;
  --color-muted: #878787;
  --color-divider: #1d1d1d;
  --color-field: #272727;
  --color-focus: #373737;
  --color-fieldset: #4e4e4e;
  --color-code-bg: #242424;
  --color-code: #d44386;
  --color-highlight: #413f2b;
}

.card,
.card.nightMode {
  background: var(--color-surface);
  color: var(--color-body);
  margin: 0;
  padding: 20px 16px 32px;
  font-family: sans-serif;
  font-size: 22px;
  font-size: clamp(22px, 5.5vw, 26px);
  line-height: 1.5;
  text-align: left;
  overflow-wrap: break-word;
  overflow-wrap: anywhere;
}

.word {
  color: var(--color-heading);
  font-size: 48px;
  font-size: clamp(48px, 12vw, 56px);
  font-weight: bold;
  line-height: 1.15;
}

/* A normal space disappears when the badge wraps to the next line. */
.word-text::after {
  content: " ";
}

.code-badge {
  display: inline-block;
  height: 0.42em;
  width: auto;
  vertical-align: middle;
}

.answer-divider {
  max-width: 42rem;
  margin: 24px 0 16px;
  border: 0;
  border-top: 1px solid var(--color-divider);
}

.pronunciation {
  font-size: 20px;
  font-size: clamp(20px, 5vw, 22px);
}

.pronunciation-row {
  display: flex;
  align-items: center;
}

.pronunciation-row .pronunciation {
  min-width: 0;
  flex: 0 1 auto;
}

.pronunciation-row .audio {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
}

.pronunciation-row .audio .replay-button,
.pronunciation-row .audio .replaybutton,
.example-speech .replay-button,
.example-speech .replaybutton {
  box-sizing: border-box;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  min-width: 44px;
  min-height: 44px;
  margin: 0;
  padding: 0;
  line-height: 1;
}

.pronunciation-row .audio .replay-button span,
.pronunciation-row .audio .replaybutton span,
.example-speech .replay-button span,
.example-speech .replaybutton span {
  display: flex;
  align-items: center;
  justify-content: center;
  margin: 0;
  padding: 0;
  line-height: 1;
}

.pronunciation-row .audio .replay-button svg,
.pronunciation-row .audio .replay-button img,
.pronunciation-row .audio .replaybutton svg,
.pronunciation-row .audio .replaybutton img,
.example-speech .replay-button svg,
.example-speech .replay-button img,
.example-speech .replaybutton svg,
.example-speech .replaybutton img {
  display: block;
  width: 24px;
  height: 24px;
  min-width: 24px;
  min-height: 24px;
  max-width: 24px;
  max-height: 24px;
}

.pronunciation-row .audio .replay-button:focus,
.pronunciation-row .audio .replaybutton:focus,
.example-speech .replay-button:focus,
.example-speech .replaybutton:focus {
  outline: 2px solid var(--color-heading);
  outline-offset: 2px;
}

/* Keep the focus outline as a fallback for older renderers. */
.pronunciation-row .audio .replay-button:focus:not(:focus-visible),
.pronunciation-row .audio .replaybutton:focus:not(:focus-visible),
.example-speech .replay-button:focus:not(:focus-visible),
.example-speech .replaybutton:focus:not(:focus-visible) {
  outline: none;
}

.pronunciation + .audio {
  margin-left: 8px;
}

.part-of-speech,
.notes {
  font-size: 19px;
  font-size: clamp(19px, 4.5vw, 20px);
}

/* Small metadata uses the body color in light mode for contrast. */
.nightMode .pronunciation,
.nightMode .part-of-speech,
.nightMode .notes {
  color: var(--color-muted);
}

.entry-image {
  margin-top: 12px;
}

.entry-image img {
  display: block;
  width: auto;
  height: auto;
  max-width: 100%;
  max-height: 180px;
  max-height: min(180px, 28vh);
  object-fit: contain;
}

.meaning {
  margin-top: 20px;
  color: var(--color-heading);
  font-size: 26px;
  font-size: clamp(26px, 7vw, 30px);
  font-weight: bold;
  line-height: 1.4;
}

.context,
.example,
.code-example,
.memory-aid,
.notes {
  box-sizing: border-box;
  max-width: 42rem;
  margin-top: 16px;
}

.example {
  padding-left: 14px;
  border-left: 3px solid var(--color-fieldset);
  font-size: 21px;
  font-size: clamp(21px, 5.25vw, 24px);
}

.example-speech {
  display: inline-flex;
  vertical-align: middle;
  margin-left: 0.4em;
}

.note-references > ol {
  margin: 0.35em 0 0;
  padding-left: 1.4em;
  list-style-position: outside;
}

.code-example {
  margin-bottom: 0;
  padding: 12px 14px;
  overflow-x: auto;
  white-space: pre;
  overflow-wrap: normal;
  background: var(--color-code-bg);
  color: var(--color-heading);
  font-family: monospace;
  font-size: 16px;
  font-size: clamp(16px, 4vw, 19px);
}

@media (max-width: 480px) {
  .code-example {
    padding: 10px 8px;
    font-size: 15px;
    line-height: 1.5;
    white-space: pre-wrap;
    overflow-wrap: anywhere;
    word-break: normal;
    tab-size: 2;
  }

  .code-start {
    white-space: pre;
  }

  /* Reserve room for code while keeping the original whitespace selectable. */
  .code-start > span {
    display: inline-block;
    max-width: calc(100% - 4ch);
    overflow: hidden;
    vertical-align: bottom;
  }
}

@media (min-width: 700px) {
  .card,
  .card.nightMode {
    padding: 28px 32px 40px;
  }
}
```

The styling uses Anki's [night-mode class](https://docs.ankiweb.net/templates/styling.html#night-mode), also supported by AnkiDroid. Font sizes adapt to the viewport and stop growing at desktop widths.

The front shows the word, with pronunciation and audio when available. The back adds part of speech, an optional image, meaning, optional context, a prose example, a code example, memory aids, related entries, and notes. Read Aloud uses only the prose example. Absent sections leave no labels, spacing, or replay controls. Japanese pronunciation uses kana.

At viewport widths up to 480 CSS pixels, long lines in `CodeExample` wrap visually. The back template keeps indentation with the first character and shortens deep indents on screen when space is tight. Copying the code preserves the original indentation and line breaks. Wider screens scroll horizontally inside the code block.

To update installed cards, replace **Back Template** and **Styling**, [reimport the export](#import-and-update) to refresh edited snippets, then sync.

Both sides render pronunciation and word audio explicitly, once per side. They share a row: long readings wrap while the native replay icon stays beside the reading. Missing pronunciation or audio fields do not leave an empty row.

Word and example replay controls use 24px icons inside 44px touch targets. On renderers supporting `:focus-visible`, ordinary taps do not leave an outline; keyboard focus remains visible. Older renderers retain the focus outline. To apply this styling-only update, replace **Styling** in the existing note type and sync; no TSV reimport or audio regeneration is needed.

### Card badges

One explicit badge tag displays a wordmark beside the headword on both sides. The templates read `{{Tags}}` and hide the tag text. Topic tags remain searchable in Anki. Without a badge tag, the card reserves no space for a wordmark. The `Image` field remains available for a learning illustration.

| Label | Badge tag | Shared file |
| --- | --- | --- |
| JavaScript | `code-js` | `_code-js.png` |
| TypeScript | `code-ts` | `_code-ts.png` |
| Go | `code-go` | `_code-go.png` |
| React | `code-react` | `_code-react.png` |
| HTML | `code-html` | `_code-html.png` |
| CSS | `code-css` | `_code-css.png` |
| Bootstrap | `code-bootstrap` | `_code-bootstrap.png` |
| Docker | `code-docker` | `_code-docker.png` |
| NGINX | `code-nginx` | `_code-nginx.png` |
| TOTK | `badge-totk` | `_badge-totk.png` |
| Git | `badge-git` | `_badge-git.png` |
| FIN (Finance) | `badge-finance` | `_badge-finance.png` |
| Anime | `badge-anime` | `_badge-anime.png` |
| Toku (Tokusatsu) | `badge-tokusatsu` | `_badge-tokusatsu.png` |
| Dine (Restaurant) | `badge-restaurant` | `_badge-restaurant.png` |
| Codex | `badge-codex` | `_badge-codex.png` |
| Agent (Agent Harness) | `badge-agent-harness` | `_badge-agent-harness.png` |

Copy the shared PNGs from `media/` into Anki's collection media folder once. The underscore prefix keeps these template assets separate from individual note references. The wordmarks are locally drawn. Use the [badge selection rules](guides/ENTRY_SCHEMA.md#card-badges) when editing entries.

When upgrading, copy any missing files in the table. Replace both card templates, keep the current Styling and [reimport the complete TSV](#import-and-update) with updates matched by ID and column 19 mapped to tags. Check for stale badge tags on existing notes, then sync the note type, notes and media. No new note fields or audio files are required.

### Example speech

For an existing note type, first follow the [Anki migration guide](guides/ANKI_MIGRATION_GUIDE.md).

In the LexForge deck's options, enable **Don't play audio automatically** and keep replay buttons visible in both clients. Use a separate deck preset if other decks should retain native autoplay.

The template script plays only the word recording automatically, once on each side. Tap the native replay icon beside the example to hear the full example; its accessible label is **Read example**. Leaving native autoplay enabled can play the example automatically and play the word twice. The app's general Replay Audio action may replay all audio on that side, including the example. Use the individual controls to choose one.

Example speech requires AnkiDroid 2.17 or later and a matching installed TTS voice. Anki Desktop on macOS uses system voices; AnkiDroid uses its configured Android speech engine. Install the desired language's voice in the device's text-to-speech settings; `{{tts-voices:}}` in a temporary template lists Anki's available voices. Missing voices produce Anki's native playback error. Japanese names and fictional readings in examples may be mispronounced. No example MP3s are generated or synced.

`TTSLanguage` is derived during export, not stored in YAML. Bare `en`, `ja`, `ko`, and `fr` map to `en_US`, `ja_JP`, `ko_KR`, and `fr_FR`. Ordinary language-region tags such as `en-GB` become `en_GB`. Other valid tags remain accepted, but produce an empty TTS locale and a build warning until an explicit mapping is added in `internal/vocabulary/export.go`. Cards with an empty locale show the example without a speech control. A locale mapping does not guarantee an installed voice.

After setup, check English and Japanese cards on Anki Desktop and each Android device:

- Confirm that word audio plays once on the front and once on the back.
- Confirm that examples stay silent until tapped and each control plays only its own content.
- Check rapid card transitions, repeated taps, missing word audio, and light and dark modes.

Verify playback on the actual devices; template checks do not establish device behavior. To roll back the playback behavior, remove the example speech span and both scripts, then restore native autoplay. The extra note field can remain.

Later styling-only edits do not require a rebuild or reimport. See Anki's [native TTS documentation](https://docs.ankiweb.net/templates/fields.html#text-to-speech-for-individual-fields) and [audio options](https://docs.ankiweb.net/deck-options.html#audio).

If multiple meanings make the prompt ambiguous, optionally add `{{Example}}` below `{{Word}}` on the front. Keep translations on the back.

### Larger AnkiDroid answer buttons

To enlarge **Again**, **Hard**, **Good**, and **Easy**, open AnkiDroid's **Settings → Accessibility** and increase **Answer buttons height** (called **Answer button size** in some versions). Try **150%**, then adjust toward **200%** if needed. Current [AnkiDroid accessibility preferences](https://github.com/ankidroid/Anki-Android/blob/main/AnkiDroid/src/main/res/xml/preferences_accessibility.xml) provide this control; older layouts place **Answer button size** under **Reviewing → Display**, as described in the [AnkiDroid manual](https://docs.ankidroid.org/#_display).

These are AnkiDroid controls outside the card content. Change their size in the app; the card template's CSS controls the content above them. No TSV rebuild or reimport is needed.

### Import and update

1. Build `dist/vocabulary.tsv`.
2. In Anki Desktop, import the TSV and select the `LexForge` note type and your deck.
3. Verify that the preview uses tabs and has HTML enabled. Map columns 1–18 to the matching fields by name. Keep `ID` first, map `CodeExample` to column 17 and `Image` to column 18, and map column 19 to Anki tags. The export headers supply defaults. Check the mapping even if you use the recommended field order.
4. Choose to **update** existing notes. Use **note type** as the match scope, rather than note type and deck. Keep these settings for later imports.
5. Import, inspect a card, and sync with AnkiWeb. Then sync AnkiDroid to review on mobile.

Anki matches the first field within the selected note type and preserves scheduling when updating notes in place. See the [official import documentation](https://docs.ankiweb.net/manual/importing/text-files) for settings and behavior.

Make vocabulary corrections in YAML. Reimporting can overwrite edits made only in Anki. Keep tags in YAML as well: importing the mapped tags column can replace tags added only in Anki. Removing a source entry excludes it from future exports; it does not delete the existing Anki note. Handle deletions explicitly in Anki.

The exporter escapes plain text for HTML display and converts line breaks to `<br>`. Technical examples such as `<div>` display literally. Tabs are preserved in the TSV using quoting. The exporter generates media markup from the `audio` and `image` references.

Notes with a [marked reference block](guides/ENTRY_SCHEMA.md#notes-references) show a numbered list of linked sources at the end of the Notes field.

### Images

Add one JPEG or PNG at `media/<id>.jpg` or `media/<id>.png`, then set the entry's `image` to the filename. Use the stable entry ID for the filename. Record the source in Notes, and label illustrative images there when they depict a mnemonic. Verify redistribution terms before adding third-party images to the repository or a shared deck.

Use the Go image optimizer before importing large images. Pass a directory of `.jpg` and `.png` files and a new output directory whose parent already exists.

```bash
go run scripts/images/main.go path/to/images optimized-images
```

The optimizer reports dimensions and byte counts before and after processing. It copies images that are at most 200 pixels wide and 250 KiB. For larger images, it targets 150 KiB and preserves aspect ratio, format, and PNG transparency. It never enlarges an image and rejects results over 250 KiB. Rotate JPEGs with orientation metadata before resizing if needed. The optimizer preserves filenames and source files.

Before importing the TSV, copy the referenced images directly into the Anki profile's `collection.media` folder. The TSV carries the image references. Run **Tools → Check Media** in Anki Desktop and sync media to AnkiDroid. On both clients, check that an image appears between part of speech and meaning and that a card without an image has no empty section. On AnkiDroid, confirm that the image is visible offline after media sync.

### Audio

Generate pronunciation audio locally on macOS with an installed language-matching voice, LAME CLI, and `mpg123`. Install the command-line tools yourself if needed:

```bash
brew install lame mpg123
```

The command checks these prerequisites and voices needed for new recordings before processing entries; it does not install anything or call a remote service. Run it from the repository root:

```bash
go run scripts/audio/main.go --id preserve-tech
go run scripts/audio/main.go --all
```

Select exactly one of `--id` or `--all`. The command validates the collection first. By default, it reads each selected entry's `word` and generates `media/<id>.mp3` using the selected voice and LAME at 96 kbps mono.

One recording has one owner. That entry declares `audio: <id>.mp3`. Another entry may declare the same filename when it uses the same language and normalized word and the recording is the spoken form you want. The validator rejects a directory, a missing owner or file, a chain, a cycle, and a borrower whose language or word differs. Entries that already name a recording, including borrowers, are skipped. A borrower does not get its own generated file.

Before adding the `audio` field, the command verifies that the recording produces decoded audio samples. A successful decoder exit without samples is rejected. Other entry content and formatting are preserved. Omit unverified IPA even when audio is available.

Bare `en`, `ja`, and `ko` prefer Samantha, Kyoko, and Yuna respectively when installed. English defaults to 150 words per minute; other languages use the selected voice's native rate. Japanese and Korean native rates are starting points that need listening review, not a claim of pronunciation quality. Explicit regional tags require a matching region. Other languages use a unique matching installed voice; ambiguous or unavailable matches produce an actionable error.

Inspect installed voices with `say -v '?'`. For a single entry, choose `--voice "Voice Name"` or `--rate 160`. An explicit voice may select a different region of the same language, but cannot substitute another language. `--rate 0` uses the language default. These overrides require `--id`.

For a Japanese entry, add `--text-source pronunciation` to a single-entry command to speak its supplied kana reading instead of `word`. This accepts ordinary sentence punctuation and removes the grammar placeholders `～` and `〜` from speech input only; the YAML reading stays unchanged. It rejects missing readings, readings without kana, unsupported characters, and non-Japanese entries. It does not guarantee correct pitch accent. No voice selection is needed to validate or export vocabulary.

Existing referenced audio is skipped. A correctly named MP3 without an `audio` reference is decode-checked and reused. Replace an owner's recording only when intended:

```bash
go run scripts/audio/main.go --id preserve-tech --overwrite
```

`--id` with `--overwrite` on a borrower fails before any file is written and names the owner to select. `--all --overwrite` replaces each owner once and skips borrowers. Replacing an owner's file changes playback for every entry that references it. Without `--overwrite`, reruns preserve existing recordings. An empty or undecodable unreferenced MP3 causes an error instead of being silently replaced. Validation errors, including missing referenced files, must be resolved before generation. `--overwrite` does not bypass a missing declared file.

Batch processing follows stable-ID order and stops at the first failure with a nonzero exit status and the affected entry ID. Completed entries remain valid. Without `--overwrite`, rerun the same command to resume while preserving completed recordings.

Avoid editing selected entries while the command runs. It checks for source edits before attaching audio, cleans up temporary files on handled failures, and reports generated, reused, and skipped counts. Filenames and settings are stable, but audio bytes can differ across macOS or encoder versions.

Audio generation does not build the export or perform Git operations. After a successful batch, run:

```bash
go run scripts/validate/main.go
go run scripts/build/main.go
```

Generation requires macOS; validation, export, and the resulting MP3s remain portable. Decoding checks confirm that files are readable, not that every technical term is pronounced correctly. Audition unfamiliar terms before importing them into Anki.

Alternatively, point `audio` at an existing owner's `<owner-id>.mp3` when the entries share the spoken word. A recording you add for a new owner is still `media/<id>.mp3`. The build emits `[sound:<owner-id>.mp3]` from the declared `audio` value without modifying the media file.

Before importing, copy referenced MP3 files directly into your Anki profile's `collection.media` folder, without subdirectories. Anki's **Tools → Check Media** command helps identify missing files. See [Anki file locations](https://docs.ankiweb.net/files.html) to find your profile. Sync media through AnkiWeb to AnkiDroid.

The validator checks that `audio` is a bare stable-ID filename, that the owner declares that same file, and that the file is a nonempty regular file. It does not decode MP3 data or decide whether two readings match. The build does not synthesize audio or require a TTS service. Keep media in Git and reuse existing files; replace an owner's audio only when you intend to update every entry that plays it.

The five original sample pronunciations were generated locally with macOS's Samantha voice (US English) at 150 words per minute and encoded as 96 kbps mono MP3s using LAME through `lameenc` 1.9.0. The `vocabulary` recording and subsequent recordings use LAME CLI. Existing recordings do not need to be regenerated.

## Verify changes

```bash
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

Tests cover strict YAML validation, duplicate handling, deterministic ordering and output, escaping, media references, and preservation of an existing export after validation fails.

Before using a new note type with your main collection, check it in a separate Anki profile: import twice without increasing the note count, review a card, update its YAML example, rebuild, and reimport. Confirm that the example changes while note identity and scheduling remain intact. Check audio playback and AnkiDroid sync separately when you add media.

## Project layout

```text
entries/               Canonical vocabulary, one meaning per YAML file
media/                 Optional pronunciation MP3 files and entry images
internal/vocabulary/   Shared validation and export logic, with tests
scripts/validate/      Validation command
scripts/build/         Build command
scripts/export-words/  Plain-text word list export
scripts/audio/         Local macOS pronunciation command
scripts/images/        Image optimization command
dist/                  Generated Anki TSV and word list, ignored by Git
```
