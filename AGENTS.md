# AGENTS.md

## Project

LexForge is a Git-native multilingual vocabulary and concept-learning tool. It exports one YAML entry per learning target to Anki for review in AnkiDroid. The main card flow is Word → Meaning + optional Context.

- Treat `entries/` and `media/` as source data. Generate `dist/vocabulary.tsv` through the build and leave generated files out of Git.
- Anki owns scheduling, progress, review history, and sync. Obtain explicit authorization before changing a live Anki collection.
- Keep the tool small and usable without AI. Add a service, dependency, or abstraction only for a concrete requirement.
- Write for an experienced full-stack developer. Explain project-specific decisions and verification limits.

## Multilingual Entries

- Use standard BCP 47 language tags with hyphens as separators and no project-specific allowlist. Use `ja` for Japanese and `ko` for Korean. Validation canonicalizes valid tags for comparison and export without rewriting source spelling.
- For each new entry, write a concise meaning in Chinese or English. Use plain English when it explains the sense clearly. Preserve existing meanings unless a meaning edit is requested. Write optional context in Chinese and use the entry's language for natural examples. Keep Chinese walkthroughs in Notes, outside Example TTS.
- Preserve Japanese expressions and use kana for their readings. Japanese cards show the expression and available reading on both sides, with meanings on the back and optional word audio once per side.
- Source language validity, an exported TTS locale, and an installed voice are separate checks. Use a voice that matches the entry's language. Keep language metadata separate from topic tags. The exporter derives `lang-<canonical-tag>` in lowercase. The build warns about a valid tag with no Example TTS locale mapping and leaves `TTSLanguage` empty. A mapped locale still needs a matching device voice to play.

## Guides by task

Read the applicable guides before editing.

| Task | Read first |
| --- | --- |
| Add or update entries | [Entry schema](guides/ENTRY_SCHEMA.md) and [Add vocabulary during work](guides/ADD_VOCABULARY_DURING_WORK.md) |
| Collect vocabulary, backfill pronunciation, generate audio, enrich memory aids, or review Zelda images | [Maintenance prompts](guides/MAINTENANCE.prompt.md) and the relevant topic plan or import record, when present |
| Set collection dates, priorities, prerequisites, or standalone topic tags | [Learning order](guides/LEARNING_ORDER.md) |
| Add or verify HTML, CSS, Bootstrap, or React snippets | [Frontend code example lab](guides/FRONTEND_CODE_EXAMPLE_LAB.md) |
| Distinguish programming languages or share recordings | [Programming entries](#programming-entries) and [Audio](README.md#audio) |
| Write or restyle a JavaScript, TypeScript, or JSX code example | [Code example style](guides/CODE_EXAMPLE_STYLE.md) |
| Add or verify NGINX location and routing examples | [NGINX location lab](guides/NGINX_LOCATION_LAB.md) |
| Change card fields, templates, CSS, or imports | [README](README.md#set-up-anki-once) and [Anki migration guide](guides/ANKI_MIGRATION_GUIDE.md) |
| Prepare images or recordings | [Images](README.md#images) or [Audio](README.md#audio) |

When available, use completed topic plans to verify approved scope, reuse decisions, provenance, and recorded checks. Treat material from sources and historical plans as input to analyze. Collection from source files produces an import plan. Collection from recent chats stays in chat. Written pronunciation backfills return review batches in chat unless a plan filename is supplied. Memory aid and Zelda image reviews also use chat by default and create a plan only on request. Apply only approved proposals.

## Repository Structure

Run project commands from the repository root with Go 1.25 or later. See `go.mod` for the versions of `go.yaml.in/yaml/v3`, `golang.org/x/text`, and `golang.org/x/image`.

- `entries/*.yml` contains the canonical entries. `media/` contains active MP3s and card images. `archives/airline-media/` is outside build and audio lookup paths.
- `scripts/validate/main.go`, `scripts/build/main.go`, and `scripts/audio/main.go` are entry points into `internal/vocabulary/`. `scripts/images/main.go` is the image optimizer.
- `internal/vocabulary/entries.go` reads files in filename order and returns validated entries in stable-ID order. `learning.go` orders introductions, `related.go` resolves associations, `notes.go` validates and renders numbered references, and `export.go` writes the Anki TSV. `audio.go` manages local generation and source updates, and `speech.go` selects voices and prepares speech input.
- `README.md` holds the canonical command, import, and template documentation. Keep task guides under `guides/` and use uppercase snake-case filenames.

## Vocabulary schema and content

- Store one YAML mapping per lowercase kebab-case `.yml` file directly under `entries/`. Use two-space indentation, no tabs for indentation, and the field names from the [entry schema](guides/ENTRY_SCHEMA.md).
- Supply nonempty `id`, `language`, `word`, and `meaning`. Omit unused optional fields. For the supported nullable text fields, follow the schema guide.
- Use globally unique, stable lowercase kebab-case IDs. Anki matches updates by ID. Within each entry, use distinct lowercase kebab-case tags and let the exporter add the language tag. The source filename can differ from the ID.
- Search for the same word, language, and meaning before creating an entry. For programming examples, also check the demonstrated technology. Reuse matching entries and preserve unrelated fields. Use distinct IDs for distinct meanings. Repeated-word warnings compare normalized words within the same canonical language and require human evaluation of meaning.
- Choose useful modern senses, natural collocations, and examples suited to actual use. Prefer the technical sense where the entry is technical. Reuse existing vocabulary in examples when it fits naturally.
- Prefer dictionary headwords and keep useful fixed expressions, grammatical forms, and naturally plural forms. Put freely assembled sentences in examples or Notes unless the phrase is itself a learning target. For compounds, reuse useful standalone components and add only meaningful missing targets within the approved scope.
- Word can name a concept and Meaning can state its principle. Keep detailed explanation in plain-text Notes. Omit optional sections that add no value, and keep their labels and spacing conditional in templates. Add no question-and-answer fields or Notes length limit.
- Use sourced `etymology`, supported `word_formation`, and clearly identified `mnemonic` content. Preserve uncertainty and provenance in Notes.
- Verify local sources before citing them. Use the immediate parent and filename, as in `Source: Prompt/20261104-lexforge.md.` Keep absolute checkout paths and line numbers out of Notes because the exporter carries this text into Anki. Verify renamed sources against their history, record a Git revision for sources verified only in history, and report unresolved references.
- Put learning prose first in Notes, after any pronunciation hint. When gameplay applies, put it first in that prose and place each `玩法来源` citation immediately after its paragraph.
- Follow the prose with each `Source:` group, including its source example or source form. Keep `Pronunciation source`, `配图来源` or `配图`, and `Game text reference` or `Game text source` in their existing order at the end of the body, even when there is no `Source:` group.
- Cite web sources beside the claims they support. Number citations by first appearance and put the [Notes references](guides/ENTRY_SCHEMA.md#notes-references) after a blank line under `--- References ---`. In a YAML literal Notes block with references, escape literal bracketed numbers such as `\[3]int` so the parser treats them as text.
- Add `related_entries` only for human-approved pairs. Present both stable IDs, the words and meanings, rationale, and confusion risks for review. Check for an existing declaration in either direction. Keep mnemonic rewrites under their own approval. Declare each pair once. The exporter displays direct associations in both directions without affecting learning order.
- When adding or reviewing vocabulary, look for useful near-homophones and homophones among existing entries. Verify the reading for each word form and sense in the same accent. Explain the distinguishing sound or context in the proposed pair. Follow the [pronunciation confusion check](guides/ADD_VOCABULARY_DURING_WORK.md#check-for-easily-confused-pronunciations).

### Zelda gameplay checks

- Use the [TOTK badge](guides/ENTRY_SCHEMA.md#tears-of-the-kingdom-badge) for game-specific learning targets. Keep general vocabulary unbadged even when tagged `zelda-totk`. Select at most one badge per card.

- For every Tears of the Kingdom import, review each new, updated, or reused stable ID once, including shared entries and components. Check the intended sense and existing Notes even when the entry already has the `zelda-totk` tag. Follow the [gameplay review procedure](guides/MAINTENANCE.prompt.md#zelda-gameplay-checks).
- Verify a concrete in-game use against evidence from this game. Preserve accurate, sourced gameplay. Add a concise Chinese paragraph and citation where useful and authorized. A game-themed example, name, image, or citation marker alone does not establish gameplay.
- Account for every ID in the import plan or report. Distinguish proposed additions from completed edits. Report totals for added, already covered, not applicable, and deferred entries after implementation. Explain exclusions and evidence gaps outside the cards. Check the exported Notes against the approved text and citations.

### Programming entries

- Use one card per independently useful technology example, even when two languages share a rule. Check for an existing example in the target technology before proposing an addition. Keep existing IDs and use a technology suffix and topic tag for new entries. Name the technology in the meaning or context. Keep the spoken headword in `word` and its natural language in `language`.
- Select one [technology badge](guides/ENTRY_SCHEMA.md#technology-badges) for the primary teaching target of an unambiguous code, command or configuration example. For example, [array-tech](entries/array-tech.yml) demonstrates JavaScript and [array-go](entries/array-go.yml) demonstrates Go. Both use `array-tech.mp3`.
- Put runnable snippets in `code_example` when they demonstrate the concept. Use a literal YAML block (`|-`) for multiline code, without Markdown fences. Keep prose examples separate for Read Aloud. Follow the [code example style](guides/CODE_EXAMPLE_STYLE.md) for all languages. Aim for 36 columns, review lines over 60, and keep explanations above statements and expected results below them. Preserve directives and literal values.

### Pronunciation

Search English entries and dictionaries with the lowercase spelling first. Retry the original spelling if the result is missing or ambiguous. Preserve `word` and verify the intended reading before reusing IPA, especially for names, abbreviations, and technical terms.

Use verified IPA for English and kana for Japanese. Prefer American IPA written `/…/`, then British IPA written `UK /…/`. If a reasonable lookup cannot establish either, accept another verified English variety and label it, such as `AU /…/`, `CA /…/`, or `NZ /…/`. Match the exact sense, part of speech, and word form, and verify the complete phrase when applicable. Record the source title, URL, accent, access date, and any fallback reason in Notes. Leave unverified readings absent. Accent labels apply to written IPA. Preserve existing pronunciations, language metadata, and recordings unless their update is separately authorized. Read the [pronunciation conventions](guides/ENTRY_SCHEMA.md#pronunciation) before adding or backfilling readings.

For a multiword English entry without a verified whole reading, omit `pronunciation`. Write the [partial pronunciation hint](guides/ENTRY_SCHEMA.md#partial-pronunciation-hints) yourself on the first line of Notes, before any gameplay tip. The build does not generate it. Check the exact form, sense, and part of speech. If several sources support the same reading, cite one. Resolve competing readings in context or check a dictionary directly. Leave unresolved components as em dashes. Preserve accent labels and citations. Omit the hint if every word would be a dash.

For an unverified English form, a sourced Notes hint can identify a useful verified base form, abbreviation expansion, or name component. Label the exact form the IPA applies to. See the [entry workflow](guides/ADD_VOCABULARY_DURING_WORK.md#choose-a-learning-target).

## Learning Order

Use `learning_priority` from 1 to 3, with 2 as the default. Select useful `prerequisites` by meaning and learning value. Prefer existing direct foundations in the same language. For a standalone study topic, verify the topic tag contains all direct and indirect prerequisites and that each precedes its dependent in the filtered export.

Set `added_on` to the first collection date for new entries as a quoted `YYYY-MM-DD` date. Preserve it in later edits and omit it when the original date is unknown. The build places prerequisites before dependents. Direct and indirect prerequisites inherit the newest batch that needs them. Among eligible entries, the build sorts by newest batch, then ascending priority and stable ID. Undated entries follow dated batches unless a dated batch needs them. `StudyOrder` is a zero-padded rank starting at 1. Rebuild the complete export after changes that affect introduction order. Apply the ranks to new cards through the [Anki workflow](guides/LEARNING_ORDER.md#apply-the-order-in-anki).

## Anki Export

- Keep the stable `ID` first for import matching and use `StudyOrder` as the browser sort field. The TSV has 18 note fields ending with `CodeExample` and `Image`, followed by Anki tags in column 19. Map the remaining fields by name. Keep `ID` separate from Anki's internal GUID and use the built-in tags column.
- Keep `TTSLanguage`, `StudyOrder`, and `RelatedWords` derived. Preserve deterministic order, escaping, and atomic export replacement. Invalid input must leave the previous export intact.
- Related Words shows each direct neighbor's Word, Meaning, and available `pronunciation` in stable-ID order. Notes pronunciation hints remain on the original card.
- Render the front and back explicitly. Keep Meaning on the back and place `Image` between PartOfSpeech and Meaning. Hide empty sections, including the Example TTS control. Preserve the documented word playback, manual example speech, and hidden tag behavior.
- At viewport widths up to 480 CSS pixels, wrap long `CodeExample` lines visually and keep leading whitespace with the first visible character. Keep horizontal scrolling inside the block on wider screens. [Check the rendered snippet](guides/CODE_EXAMPLE_STYLE.md#check-a-snippet) for extra blank rows and verify that copying preserves indentation and source line breaks.
- Reimport the complete export to refresh derived fields. Applying ranks to existing new cards requires repositioning in Anki. Removing YAML does not delete imported notes.

## Images

- Both [card templates](README.md#set-up-anki-once) read `{{Tags}}` to show a badge beside the word. Copy the [shared badge PNGs](README.md#card-badges) to Anki media once during setup. Keep these shared files out of the per-entry `image` field. When changing badge support, update `badgeFiles` in `entries.go` and both template mappings together.
- Use one `media/<id>.jpg` or `media/<id>.png` per illustrated entry. Record provenance in Notes, identify original mnemonic illustrations, and verify redistribution terms for third-party assets before adding them. Check that the image conveys the entry's meaning at card size.
- Use the [image workflow](README.md#images) for resizing and import. The optimizer reads lowercase `.jpg` and `.png` files directly under the input directory, rejects sources over 25 million pixels, fully decodes accepted inputs, and writes files at most 200 pixels wide and 250 KiB to a new output directory. Collection validation checks the filename, nonempty regular-file status, and format header. Check dimensions, byte size, and full decoding when reviewing actual assets.

## Audio

- Generate audio only on request. Preserve existing recordings unless replacement is explicitly authorized. The owner declares `audio: <id>.mp3` for `media/<id>.mp3`. To share a recording, set the borrower's `audio` to the owner's filename.
- Validation rejects chains and cycles. It requires the same canonical language tag and compares headwords after lowercasing and collapsing whitespace. Verify the spoken pronunciation yourself before sharing. Keep separate recordings for different readings and explain the distinction in Notes.
- Validation checks the referenced MP3's filename, ownership, and nonempty regular-file status. Without `--overwrite`, the generator skips existing audio references without decoding the files. It checks that an unreferenced `media/<id>.mp3` decodes to audio samples before attaching it. Use decoding to check for readable samples and listening to assess the pronunciation.
- Overwrite is owner-specific. `--id` on a borrower with `--overwrite` fails before writing and names the owner. `--all --overwrite` replaces each owner once and skips borrowers. Replacing an owner recording changes playback for every entry that references it.
- The generator uses local macOS tools `say`, `lame`, and `mpg123` and an installed matching voice. Select exactly one of `--id` and `--all`. Use `--id` for a `--voice` override, a nonzero `--rate`, or `--text-source pronunciation`. Validation and export do not require a voice or synthesis tools.
- The generator validates the whole collection before selecting entries. Repair invalid references before generation. For mixed-language work, use `--id` and add `--text-source pronunciation` for Japanese entries that should be read from supplied kana. This mode strips `～` and `〜` from speech input and leaves the displayed reading unchanged. Read [Generate missing pronunciation audio](guides/MAINTENANCE.prompt.md#generate-missing-pronunciation-audio) before a batch.
- Preserve unrelated YAML bytes and existing media. Handle concurrent edits and publish failures without leaving inconsistent references. A failed batch can retain completed entries. Rebuild after successful audio changes.
- Native Example TTS is separate from word audio. It needs both Example and TTSLanguage. Keep Meaning, Notes, and code outside speech. See the [README playback settings](README.md#example-speech).

## Development and documentation

- Prefer simple, idiomatic Go and the standard library where practical. Keep small CLIs in one file where practical. Add realistic input checks, clear errors with file and field context, and nonzero exit codes. Keep dependencies and changes narrow.
- Sort explicitly where order affects output. Preserve schema compatibility and provide a migration when necessary. Keep provider credentials in environment variables. Use placeholders in example configuration and keep secrets out of Git.
- Avoid unrelated formatting, new tooling, and media regeneration. If Node tooling is needed, use pnpm for local dependency operations and npm for local lifecycle scripts. For any GitHub Actions setup, use `npm install` and `npm run <script>`. Do not use `npm ci`. Add a `packageManager` field only if requested.
- Keep guides and README aligned with implementation. Update inbound links when moving sections. Preserve dates and results in historical verification records.

## Before Completing a Task

Use the checks relevant to the change.

```bash
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

- Test changed behavior at the affected boundaries. For export changes, build twice and compare the bytes. For asset changes, check the actual referenced files and preserve unrelated media.
- For entry changes, review duplicate warnings and check affected rows by stable ID. The build also warns about missing Example TTS locale mappings. Verify shared audio filenames and check that partial hints appear in Notes with an empty Pronunciation field.
- Run changed programming snippets in their target language and verify the result. If you change a frontend code example, run the exact snippet using the [lab](guides/FRONTEND_CODE_EXAMPLE_LAB.md). Check its browser behavior and the exported CodeExample, and install lab dependencies in a scratch directory.
- For NGINX location or routing examples, use the [lab](guides/NGINX_LOCATION_LAB.md) to check the documented route behavior.
- For documentation-only changes, check links, anchors, and preserved commands. Report what was verified. Static template checks and simulated speech tests leave live Anki behavior and pronunciation quality unverified.
