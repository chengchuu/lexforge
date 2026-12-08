# Partial pronunciation hints in Notes

**Status:** Planning only. Entry edits require separate approval.

## Display and placement

When a multiword English entry lacks a verified whole-phrase transcription, use a short first line in the existing `notes` field to show a verified component reading. The learner sees the hint on the back of the card. Keep the full-phrase `pronunciation` field reserved for a sourced reading of the complete expression. The existing Notes display and word audio support this workflow.

For Zelda entries with a hint, place it before the gameplay tip. Keep the gameplay citation immediately after its paragraph. Document this narrow exception to the existing gameplay-first rule when implementing the plan. [Repository guidance](../AGENTS.md)

## Mighty Bananas example

The proposed opening of Notes is shown below. Here, “—” means the hint supplies no IPA for that displayed word.

```text
发音提示：Mighty /ˈmaɪti/；Bananas —

烹饪：用 Mighty Bananas 做料理，可暂时提升攻击力（attack power）。等到要开打时再吃，把效果留给战斗。
玩法来源：[1]
```

The *mighty* entry records the American reading shown above and identifies its Collins source. The *banana* entry sources the singular form, while the item name uses the plural *Bananas*. Review the displayed form and sense before reusing a component reading. A prerequisite can identify a candidate for review. [Mighty Bananas](../entries/mighty-bananas-zelda.yml) · [Mighty](../entries/mighty-general.yml) · [Banana](../entries/banana-food.yml)

## Checks for implementation

- Start with Mighty Bananas. Preserve its existing learning prose, source references, image, and recording. Follow the [Notes reference conventions](ENTRY_SCHEMA.md#notes-references) if adding a pronunciation citation, including renumbering references by first appearance.
- Run vocabulary validation and rebuild the export. Check the row by stable ID: Notes begins with the hint, gameplay follows with its citation, Pronunciation is empty, and Audio references the original MP3.
- If a verified full-phrase reading becomes available later, populate `pronunciation` and review whether the component hint still adds learning value.
