# Add vocabulary during work

Capture useful words, expressions, or concepts as you encounter them. Run commands from the repository root.

## Workflow

1. Search `entries/` for the word in the same language and check whether its meaning is already covered.
2. Create one lowercase kebab-case `.yml` file for a new learning target and set `added_on` to its first collection date as a quoted `YYYY-MM-DD` date. When updating an existing entry, preserve its ID and original date.
3. [Validate](#validate-and-export), review the diff, and commit the source file.
4. Build and import a batch when convenient.

For AI-assisted entry creation, use the reusable prompt in [Add vocabulary](MAINTENANCE.prompt.md#add-vocabulary).

## Choose a learning target

Choose one useful learning target per entry. Prefer dictionary headwords where appropriate, while keeping meaningful fixed expressions, grammatical forms, and natural plural forms. Put ordinary sentences and freely assembled descriptions in `example` or `notes`; create a phrase entry when the phrase itself is the learning target. For example, reuse `beef`, `rice`, and `sauce` for a meal description, but keep a useful expression such as `mashed potatoes` or the pattern `Would you like A or B?`. Do not generate every combination of existing words or split phrases solely by length.

Use separate IDs and descriptive filenames for distinct meanings, such as `commit-git` and `commit-general`. Changing an ID can create another Anki note. Renaming a source file while preserving its ID does not change its identity.

For useful compounds, reuse matching component entries and add missing components only when they are independent learning targets within the approved scope. Keep the whole term's distinct meaning and use selective prerequisites to introduce components first.

For [English pronunciation](ENTRY_SCHEMA.md#pronunciation), search the collection and dictionaries in lowercase first. Retry the original spelling if needed. Keep the displayed spelling and reuse a cited reading only after checking the word form, sense, part of speech, and pronunciation in context.

When a new multiword English entry has no sourced reading for the whole expression and a component reading can be verified from a cited entry or directly from a dictionary, add a component-reading hint in Notes and leave `pronunciation` empty. Follow [Partial pronunciation hints](ENTRY_SCHEMA.md#partial-pronunciation-hints).

If the new English entry's displayed form has no verified reading, check whether a related form offers a useful pronunciation hint. For example, for `quests` cite `quest` and label it `单数 quest`. Use the same approach for an inflected form's base form, an abbreviation's confirmed expansion, or a name's recognizable component. Open Notes with `发音提示：`, name the exact form each IPA transcription belongs to, and cite its source using the [Notes reference format](ENTRY_SCHEMA.md#notes-references). Preserve the source's accent label where applicable. Leave `pronunciation` empty until the displayed form itself is verified. Omit the hint if no useful reading can be verified.

When a name has limited context, verify recognizable components before proposing a split. Preserve the name's ID, spelling, and recording. Use Notes to explain how components fit together and keep any unverified naming origin, identity, or business scope uncertain. Leave ambiguous kanji and unknown initials unresolved.

When consolidating a supplied list, record how each source item maps to a retained entry or preserved example. Follow the approved scope when deleting entries or changing IDs or recordings.

For programming concepts, search by headword, sense and demonstrated technology. Reuse a matching card. Propose a separate card when another technology offers an independently useful idiomatic example, even for the same rule. Preserve existing IDs and use a technology suffix for new ones. Follow the [code example guidance](CODE_EXAMPLE_STYLE.md#choose-a-technology).

## Check for easily confused pronunciations

When adding or reviewing a word or expression, look for existing entries that a learner could plausibly confuse by ear. Prioritize useful contrasts such as *alive* /əˈlaɪv/ and *arrive* /əˈraɪv/, and homophones with distinct meanings such as *steak* and *stake*. Spelling can help locate candidates. Check the cited pronunciation for the exact word form and sense before proposing a pair. Compare readings in the same accent and defer uncertain matches.

Check both directions for an existing association. For each new candidate, list both stable IDs, headwords, meanings, verified readings, and the sound or context that helps tell them apart. After the pair is approved, declare it once in `related_entries`. The exporter shows it in Related Words on both cards. For the field behavior, see the [entry schema](ENTRY_SCHEMA.md).

## Write the entry

For example, `entries/idiomatic.yml` can contain:

```yaml
id: idiomatic-tech
language: en
word: idiomatic
pronunciation: /ˌɪdiəˈmætɪk/
part_of_speech: adjective
meaning: 地道的；惯用的
context: 符合某种语言、框架或技术生态惯用方式的。
example: Prefer idiomatic Go code.
tags:
  - tech
  - programming
```

Use the [Entry schema guide](ENTRY_SCHEMA.md) for required and optional fields. Add learning priorities and useful prerequisites using the [Learning order guide](LEARNING_ORDER.md).

Pronunciation audio is optional. Follow the [audio workflow](../README.md#audio) to generate or reuse a recording before adding its audio reference.

## Validate and export

Validate source changes before committing:

```bash
go run scripts/validate/main.go
git diff --check
```

Review changed and new files before committing. When ready to import a batch, build the export:

```bash
go run scripts/build/main.go
```

The build validates the collection and writes `dist/vocabulary.tsv`. Never edit this generated file manually. Follow [Import and update](../README.md#import-and-update) to update Anki, then [apply the learning order](LEARNING_ORDER.md#apply-the-order-in-anki) to new cards when needed. Building and importing can be batched; they are not required after every word you capture.
