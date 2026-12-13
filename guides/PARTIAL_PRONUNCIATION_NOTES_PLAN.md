# Partial pronunciation hints in Notes

**Status:** Implemented on 2026-12-12. Mighty Bananas was the first card. A collection scan then added the same hint to 483 other multiword English entries.

## Display and placement

When a multiword English entry lacks a verified whole-phrase transcription, use a short first line in the existing `notes` field to show a verified component reading. Apply this to every later multiword English entry, not only to cards from the 2026-12-12 scan. Use the reuse rule in [Collection scan](#collection-scan). Add no hint when every displayed word would be an em dash. The learner sees the hint on the back of the card. Keep the full-phrase `pronunciation` field reserved for a sourced reading of the complete expression. The existing Notes display and word audio support this workflow. The build does not insert the hint.

For Zelda entries with a hint, place it before the gameplay tip. Keep the gameplay citation immediately after its paragraph. This narrow exception to the gameplay-first rule is recorded in [repository guidance](../AGENTS.md).

## Mighty Bananas example

The opening of Notes on the implemented card is shown below. Here, “—” means the hint supplies no IPA for that displayed word. The hint citation is [1] because it appears first, and the gameplay citation is [2].

```text
发音提示：Mighty /ˈmaɪti/ [1]；Bananas —

烹饪：用 Mighty Bananas 做料理，可暂时提升攻击力（attack power）。等到要开打时再吃，把效果留给战斗。
玩法来源：[2]
```

The *mighty* entry records the American reading shown above and identifies its Collins source. The *banana* entry sources the singular form, while the item name uses the plural *Bananas*. Review the displayed form and sense before reusing a component reading. A prerequisite can identify a candidate for review. [Mighty Bananas](../entries/mighty-bananas-zelda.yml) · [Mighty](../entries/mighty-general.yml) · [Banana](../entries/banana-food.yml)

## Checks for implementation

- Mighty Bananas was the first card. When editing it, preserve its learning prose, source references, image, and recording. Follow the [Notes reference conventions](ENTRY_SCHEMA.md#notes-references) if adding a pronunciation citation, including renumbering references by first appearance.
- For each later multiword English entry that has no whole-phrase pronunciation, apply the [collection scan](#collection-scan) reuse rule in the same edit. Add no dash-only hint, and do not copy the hint into `pronunciation`.
- Run vocabulary validation and rebuild the export. For a card with a hint, check the row by stable ID: Notes begins with the hint and Pronunciation is empty. On a Zelda card, the gameplay paragraph and its citation follow the hint. Audio still references the original MP3.
- If a verified full-phrase reading becomes available later, populate `pronunciation` and review whether the component hint still adds learning value.

## Implementation

[mighty-bananas-zelda](../entries/mighty-bananas-zelda.yml) opens with `发音提示：Mighty /ˈmaɪti/ [1]；Bananas —`. The gameplay paragraph and its citation follow. `pronunciation` stays empty. `audio` stays `mighty-bananas-zelda.mp3`, and the image is unchanged.

`/ˈmaɪti/` is the American adjective reading already on [mighty-general](../entries/mighty-general.yml). That card also uses Mighty as the attack-up cooking prefix, so the word form and sense match this item name. The citation is that card's Collins record, accessed 2026-11-18. It is [1] because the hint is the first citation, and the existing Kiranico and game-text records are now [2] and [3].

[banana-food](../entries/banana-food.yml) sources singular `banana`, not plural `Bananas`, so the hint uses an em dash for the second word.

## Collection scan

The 2026-12-12 scan covered 3,053 entries and 874 multiword English entries. 133 already had a whole-phrase `pronunciation` and stayed unchanged. Mighty Bananas already had a hint and stayed unchanged. 257 had no reusable cited component, so they did not receive a dash-only hint. The other 483 now open with `发音提示`.

The original scan required matching IPA and source URLs across entries. Use the following rules for new hints and for gaps in existing hints.

1. Match the displayed form case-insensitively, ignoring surrounding punctuation. Keep hyphenated words intact. Preserve the displayed capitalization and use an em dash for placeholders such as `A`, `B`, `X`, and `Y`.
2. Check the sense and part of speech in the expression. When the same reading has several reliable sources, cite one applicable source. Prefer an existing citation in the target Notes. Different URLs alone do not disqualify a reading.
3. When readings differ, choose the one supported by the context. For example, use the noun reading of `Construct` in `Captain Construct`. If no suitable cited reading exists, verify the exact form directly under the [pronunciation conventions](ENTRY_SCHEMA.md#pronunciation). A standalone entry is optional. Never derive a plural from a singular or transcribe a recording.
4. Copy the selected IPA and accent label as published. Use an em dash for unresolved forms. Keep existing verified hints, full pronunciations, and recordings intact. Never combine component readings into a full transcription.
5. Cite each reading on the hint line. Preserve existing reference details, reuse each URL once, and renumber citations and records by first appearance. Update the `Pronunciation source` line with the corresponding numbers. See [Notes references](ENTRY_SCHEMA.md#notes-references).
