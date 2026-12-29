# Entry schema

`language` is a BCP 47 tag, parsed with `golang.org/x/text/language` v0.38.0. Use `en`, `ja`, `ko`, `fr`, or a more specific tag such as `en-US` or `zh-Hant`. Underscores are rejected. Parser errors, including unknown subtags, fail validation. Case and deprecated aliases are canonicalized internally and in exports, without rewriting source spelling. Valid private-use tags and extensions are accepted according to the parser; they do not guarantee an available speech voice.

The exporter adds a lowercase `lang-<canonical-tag>` Anki tag and removes duplicates from the combined tag list. IDs remain globally unique across languages. Use descriptive Latin kebab-case filenames for Japanese and Korean entries too.

For Japanese, `word: 確認` and `pronunciation: かくにん` show 確認 and its kana reading on both sides. Use a Japanese example, such as 設定を確認してください。 Romanized Japanese readings, furigana markup, and pitch-accent fields are not required.

Required string fields are `id`, `language`, `word`, and `meaning`. Word can name a word, expression, term, or concept. For each new entry, choose Chinese or English for a self-contained definition or short explanation in Meaning. Preserve existing meanings unless a meaning edit is requested. Choose the meaning language independently of the entry's `language` tag. Validation requires a nonempty string and accepts either language.

Optional string fields are `context`, `example`, `code_example`, `etymology`, `word_formation`, `mnemonic`, `pronunciation`, `part_of_speech`, `notes`, `audio`, and `image`. For the first six fields, omission, empty or whitespace-only strings, and YAML null mean absent. Other optional fields must be nonempty when supplied. The optional `tags`, `prerequisites`, and `related_entries` fields are nonempty lists of strings. `learning_priority` is an optional integer from 1 to 3 (default: 2).

Use `added_on` for the date an entry first joined the collection. Write a quoted calendar date in `YYYY-MM-DD` format, such as `added_on: "2026-12-01"`. Omit it if the date is unknown and preserve it during ordinary edits. It is optional source metadata used to derive [StudyOrder](LEARNING_ORDER.md#model).

Use `etymology` for verified historical origins, `word_formation` for supported construction patterns, and `mnemonic` for memory aids clearly distinguished from fact. Preserve uncertainty and put source titles and URLs in Notes. Notes can hold detailed explanations, steps, comparisons, and sources; it appears in full at the bottom of the back, without a length limit or collapse control. Keep the core explanation in Meaning. Context and Example can be omitted when they add no useful information.

Use `related_entries` for human-approved associations with existing stable IDs. Declare each pair once. On both card backs, `RelatedWords` shows the other entry’s word, its pronunciation when available, and its meaning. The pronunciation comes directly from `pronunciation`. Partial hints in Notes stay on the original card. Only direct neighbors appear, sorted by stable ID; cross-language neighbors include their language tag. Reciprocal declarations deduplicate, and cycles are allowed. Missing targets, self-links, duplicate list members, and malformed IDs fail validation. Associations do not change prerequisites or learning order. If both endpoints declare a pair, remove both declarations to remove it, then rebuild and reimport the complete collection. Codex can propose candidates, but only approved pairs enter source data; explanatory mnemonic edits need content approval too.

For example, `related_entries: [disclosure-workflow]` on `closure-tech` supplies both display directions. These particular senses are not opposites. Related entries display as text, without cross-card navigation.

- Use lowercase letters, digits, and single separating hyphens for IDs, filename stems, and tags.
- Keep one YAML mapping in each file directly under `entries/`. Nested directories, symlinks, aliases, merge keys, unknown fields, and duplicate keys are rejected. Dot-prefixed files are ignored.
- Quote text that YAML would interpret as a number or boolean, and text containing `: ` or other YAML syntax.
- Tabs and line breaks are supported in text; other control characters are rejected.
- Keep meanings concise and use plain English for English definitions. Write optional practical context in Chinese and examples in the entry’s language. Put Chinese walkthroughs or symbolic traces in Notes rather than sending them to Example TTS. Keep text as plain text, not HTML or Markdown formatting.
- Put runnable snippets or configuration examples in `code_example`. Use a literal YAML block (`|-`) for multiline code and omit Markdown fences. Keep the source indentation and intentional blank lines. The exporter escapes the snippet as text and converts line breaks to `<br>`. The back template keeps indentation with the code when lines wrap at 480 CSS pixels or less. Wider screens scroll inside the block. Follow the [code example style](CODE_EXAMPLE_STYLE.md) in every language. Line width is an authoring guideline only. Read Aloud uses the prose sentence in `example`.
- Use verified IPA for English and kana readings for Japanese. Look up pronunciation for common English words and everyday phrases; follow the [pronunciation conventions](#pronunciation). Existing samples retain their original values.
- Set `audio` to a bare `<owner-id>.mp3` filename. The owner is the entry with that ID, and it must declare the same filename. Other entries may share the file when they use the same canonical language and the same normalized word. Add the nonempty file at `media/<owner-id>.mp3` first. Paths, a missing owner or file, chains, and cycles are rejected. Matching spelling alone does not justify sharing a recording; different spoken readings keep separate files.
- Use at most one [card badge](#card-badges) in `tags`.
- Set optional `image` to a single stable-ID filename, `<id>.jpg` or `<id>.png`, in `media/`. Record the image source in Notes and identify original memory illustrations as such. The exporter generates the image markup, and the card displays it on the back above Meaning. See [Images](../README.md#images).

Validation rejects missing or blank required fields, incorrect types, invalid names or tags, duplicate IDs or tags, and invalid media references. Image validation checks the filename, regular-file status, and format header. Errors go to stderr and return a nonzero exit status.

Learning metadata validation also rejects invalid priorities, malformed or repeated prerequisite IDs, missing entries, self-references, and dependency cycles. Cycle errors include the involved IDs.

Repeated words within the same canonical language tag produce warnings for human review, including when their capitalization or whitespace differs. Distinct meanings and independently useful examples in different technologies remain valid. This check does not infer semantic equivalence or detect synonyms. Warnings do not block a build.

## Card badges

Use at most one explicit badge tag across all categories. Both templates use [shared PNGs](../README.md#card-badges). Keep them out of `image`. The validator rejects multiple badge tags and checks the selected PNG header.

### Technology badges

For a `code_example` with a clear primary technology, choose one of `code-go`, `code-js`, `code-ts`, `code-react`, `code-html`, `code-css`, `code-bootstrap`, `code-docker` or `code-nginx`. Leave the code badge off when the example is absent, ambiguous or outside this set. Topic tags and unrelated tags such as `code-unit-tech` never select a badge.

Choose the technology that explains the example. Use JS for plain JavaScript behavior and TS for type checking or inference. Use React for React components and Bootstrap for its utilities. Native markup and CSS rules keep their own badges even when a framework topic includes them as prerequisites. Use the tool's badge for its CLI or configuration, including Go toolchain commands, Docker Compose and NGINX directives.

### Tears of the Kingdom badge

Use `badge-totk` on a `zelda-totk` card when the learning target is a specific name, item, interface label, ability or mechanic in Tears of the Kingdom. For example, [Construct](../entries/construct-being-zelda.yml) names a being in the game. The verb [construct](../entries/construct-general.yml) keeps its ordinary meaning.

Leave general vocabulary and common gaming terms unbadged even when the example or Notes describe gameplay. The topic tag `zelda-totk` and the ID suffix `-zelda` do not select a badge.

### Git badge

Use `badge-git` with the `git` topic tag when the card teaches a Git concept or repository workflow, such as a merge base, a pull request or an isolated worktree. A code example is optional. The `git` tag alone keeps a card searchable without displaying a badge.

Use the meaning to distinguish a Git revision from a revision to a document. Leave general vocabulary such as the prefix `un-` unbadged even when the example mentions untracked files.

### Finance badge

Use `badge-finance` with the `finance` topic tag for financial senses, including banking, investing, trading and company reporting. For example, [margin](../entries/margin-finance.yml) in trading gets FIN, while [margin](../entries/margin-css.yml) in a stylesheet keeps CSS.

Keep general vocabulary and prerequisites such as `estimate`, `fear` and `pre-` unbadged even when an example uses financial terms. The `finance` tag alone keeps these cards in the study topic.

### Anime badge

Use `badge-anime` with the `anime` topic tag when the work gives a name, title, concept, reading or line of dialogue its intended sense. For example, [小宇宙](../entries/kosumo-saint-seiya.yml) uses the reading コスモ in Saint Seiya.

Keep everyday expressions, grammar and proverbs unbadged when the work only supplies an example. The `anime` tag alone keeps those cards searchable by topic.

### Tokusatsu badge

Use `badge-tokusatsu` with the `tokusatsu` topic tag when a live-action special-effects series gives a line its meaning or dramatic tone. For example, [光になれるんだ](../entries/hikari-ni-nareru-nda.yml) gets Toku for its Ultraman Tiga context. Keep [自分自身の力で](../entries/jibun-jishin-no-chikara-de.yml) unbadged because it teaches a reusable expression from the same line.

### Restaurant badge

Use `badge-restaurant` with the `restaurant` topic tag when a card teaches restaurant service, ordering, meal etiquette or asking for the bill. [これお願いします](../entries/kore-onegaishimasu.yml) gets Dine because the card teaches how to order by pointing at a menu. Keep [これ](../entries/kore.yml), general counters and everyday payment expressions unbadged.

### Codex badge

Use `badge-codex` with the `codex-cli` topic tag when a card teaches Codex itself, a command or a workflow such as managing sessions or goals. For example, [fork a session](../entries/fork-session-tech.yml) gets Codex and [fork a repository](../entries/fork-git.yml) gets Git. Keep general concepts such as [approval](../entries/approval-workflow.yml) unbadged when Codex only supplies the example.

### Agent Harness badge

Use `badge-agent-harness` with the `agent-harness` topic tag when a card teaches how an agent runs, coordinates work, retains information or uses tools. For example, [agent memory](../entries/memory-ai.yml) gets Agent. Keep general concepts such as [configuration](../entries/configuration-tech.yml) unbadged.

When topics overlap, choose the badge for the primary learning target. [Agent](../entries/agent-ai.yml) and [compact](../entries/compact-context-tech.yml) both have the `agent-harness` and `codex-cli` tags. The first teaches the general agent concept and gets Agent. The second teaches the Codex command and keeps Codex.

## YAML formatting

Use two-space indentation and keep existing field order when editing an entry. For new files, use this field order where practical and omit unused optional fields.

```text
id
language
word
pronunciation
part_of_speech
meaning
context
example
code_example
notes
etymology
word_formation
mnemonic
related_entries
audio
image
added_on
learning_priority
prerequisites
tags
```

## Notes references

Start Notes with a [partial pronunciation hint](#partial-pronunciation-hints) when applicable. Put learning prose next. For Tears of the Kingdom entries, begin that prose with gameplay and keep each `玩法来源` line immediately after its paragraph.

Place each `Source:` provenance group after that prose. Keep associated details such as `Source form:`, `Related form:`, `Source example:`, and revision information with their source. When an entry has several groups, the later metadata follows the last one. Then place `Pronunciation source`, `配图来源` or `配图`, and `Game text reference` or `Game text source`, preserving the order those lines already have. If there is no `Source:` line, that metadata ends the Notes body. Keep `--- References ---` last. If a `Source:` line also contains a citation for a specific claim, put that citation on its own line beside the claim. A game-text citation that supports a specific claim stays beside the claim and is reused on the moved metadata line. Flag unclear boundaries for review.

Use numbered citations for web sources in Notes. Put `[1]`, `[2]`, and subsequent numbers beside the text they support. Start a final block with the exact line `--- References ---` after a blank line. Write one record per line and number the records in the order their citations first appear.

```yaml
notes: |-
  Prefer the usual American pronunciation.

  Source: Prompt/example.md.

  Pronunciation source: [1]

  --- References ---
  [1] Collins Dictionary — crash | https://www.collinsdictionary.com/dictionary/english/crash | American English; accessed 2026-11-18
```

- Give each record a short title and an absolute HTTP(S) URL. Use ` | ` to separate the title, URL, and optional details. Keep this delimiter out of the title and details.
- In Notes with a References block, put a backslash before a literal bracketed number. In a YAML literal block, `\[3]int` displays as `[3]int`. Use unescaped numbers such as `[1]` for citations.
- Reuse the number when citing the same URL again. Keep different query strings and fragments as distinct targets. Preserve the details that tie each source to a claim, such as accent, access date, game text key, version, or license.
- After moving text, check the order in which citations first appear. Renumber affected citations and their reference records together, preserving each citation's original target.
- Keep local file references and URLs that are part of an example in the prose. Reserve the exact block marker for source lists. Notes without the marker render as plain text.
- The exported Notes field shows a numbered References list with linked titles and hostnames. Invalid marked blocks fail validation.

## Pronunciation

`pronunciation` remains an optional plain-text string. Look up reliable IPA for common English words and everyday phrases. Prefer a verified American transcription, followed by a verified British transcription. If a reasonable lookup cannot establish either, use another English variety with a reliable written IPA transcription. Among those varieties, choose the form that best fits the entry's context and has the clearest evidence. A blocked or missing page leaves that lookup unresolved.

Use the lowercase form of the entire English headword or expression as a search key. Check existing entries case-insensitively and verify their cited sources. If the lowercase lookup leaves the reading uncertain, search the original spelling too. Keep the original capitalization in `word`. A spelling match alone cannot establish the pronunciation of a name, acronym, or technical term. For example, `US` and `us` have different readings.

Write American IPA as `/…/` without a `US ` prefix. Use `UK /…/` for the British fallback and an explicit label for other varieties, such as `AU /…/`, `CA /…/`, or `NZ /…/`. Match the source's stated pronunciation variety and retain a more specific label when needed. A regional usage label, an audio label, or a speaker's nationality alone cannot establish the accent of a written transcription.

Match the current meaning, part of speech, and word form. Use the source's transcription conventions and one complete form for a phrase. Defer transcriptions that rely on assembled component readings, mixed accents, automated conversions from another notation, or transcription from audio under this workflow. That limit applies to `pronunciation`. The Notes hint for a multiword English entry is separate and follows [Partial pronunciation hints](#partial-pronunciation-hints). Official recordings and pronunciation spellings can help locate evidence for technical terms, abbreviations, and fictional names. If no reliable written IPA is available, leave the field absent and report the specific limitation.

Append the source title, specific URL, accent, access date, and reason for any non-US fallback to Notes. Preserve existing Notes, avoid duplicate citations, and keep prior pronunciation values unless a separate change is approved. Historical plans retain their approved wording.

English IPA labels apply only to the written transcription. A labeled fallback may accompany existing American audio. Preserve the recording, its metadata, `language`, `TTSLanguage`, and voice selection unless their update is separately authorized. Japanese continues to use kana without English accent labels.

### Partial pronunciation hints

When a multiword English entry lacks a verified whole-phrase reading, omit `pronunciation`. If at least one component has a verified reading, put a single `发音提示` line first in Notes, before any gameplay prose. The build does not generate this line.

1. Match each displayed form case-insensitively, ignoring surrounding punctuation. Keep hyphenated words intact and preserve the displayed capitalization.
2. Check the exact form, sense and part of speech in the expression. Reuse a cited reading from an entry or check a dictionary directly. Resolve competing readings in context. Never infer a plural from a singular or transcribe a recording.
3. Copy the verified IPA and accent label for each component. Use an em dash for unresolved words and placeholders such as `A`, `B`, `X` and `Y`. Omit the hint if every word would be a dash. Never combine component readings into a phrase transcription.
4. Cite each reading on the hint line. When several sources support the same reading, choose one, preferably a source already cited in the target Notes. Reuse each URL once, number references by first appearance and update `Pronunciation source` to match. Follow the [Notes reference rules](#notes-references).
5. Preserve existing verified hints, whole-phrase readings and recordings unless their replacement is separately authorized.
