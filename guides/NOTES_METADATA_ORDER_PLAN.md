# Notes metadata order plan

**Status:** Implemented on 2026-12-12. This plan covers Notes in all LexForge entries and the guidance for future batches.

## Proposed order

1. Keep learning prose first. Preserve Zelda gameplay placement and keep `玩法来源` with its paragraph.
2. Keep `Source:` lines and their associated details together, including source forms, quoted examples, and revision information. When an entry has multiple sources, place the metadata after the last provenance group.
3. Group `Pronunciation source`, `配图来源` or `配图`, and `Game text reference` or `Game text source` below the provenance. Preserve the order in which those lines appear in each entry. If there is no `Source:` line, put the group at the end of the Notes body.
4. Keep the `--- References ---` block last when present.

In [`arowana-general`](../entries/arowana-general.yml), move `配图来源：[2]` from above `Source:` to immediately after it. Keep the gameplay paragraph, `玩法来源：[1]`, and study-topic line in place. Both citation numbers stay the same.

## Candidate baseline

A read-only scan of `3247028d` checked 1,968 entries by stable ID. It found 1,023 entries containing at least one of the three metadata types. Of the 870 entries with `Source:`, 869 have target lines above the last `Source:`. The metadata already ends the Notes body in the remaining entry.

| Category above `Source:`           | Entries |
| :-------------------------------- | ------: |
| Pronunciation source              |     669 |
| Image credit or description       |     603 |
| Game-text reference               |     213 |

These category counts overlap. Of the 153 entries with target metadata and no `Source:`, 152 already have the group at the end of the Notes body. [`power-capacity`](../entries/power-capacity.yml) is the one remaining candidate in that group, for **870 total placement candidates**. The simulation for the 869 candidates with `Source:` flagged 120 entries where citation numbers would change. Recalculate that count after reviewing the claim-specific citations and the no-`Source:` candidate.

## Apply after approval

1. Check Git status and repeat the inventory by stable ID. Snapshot the current YAML and build a baseline TSV before editing. Preserve unrelated work.
2. Move the identified Notes lines with any clearly associated continuations. Preserve prose, metadata wording, source details, and the relative order of other Notes content. If a game-text citation supports a specific claim, keep the citation number beside that claim and reuse it in the moved metadata. Flag unclear associations and mixed prose for review.
3. Remap citations by first appearance. Apply the same mapping to every repeat citation and its reference record. Compare each citation's full original reference record after remapping. Preserve escaped literal numbers and every reference title, URL, and detail. Follow the [numbered reference format](ENTRY_SCHEMA.md#notes-references) and the [validator and renderer](../internal/vocabulary/notes.go).
4. Update [Entry schema](ENTRY_SCHEMA.md#notes-references), [Maintenance prompts](MAINTENANCE.prompt.md), and [AGENTS.md](../AGENTS.md) to reflect the placement rule. Keep the implementation scoped to Notes and those guides. Preserve stable IDs, other YAML fields, media files, schema, and Anki templates.

## Verify and record results

Run the following checks after applying approved edits. Build twice without source changes and compare the exports byte for byte.

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

Compare the rebuilt TSV with the baseline by stable ID. Check that Notes is the only changed column and that all rows retain their original `StudyOrder`. Check the final metadata placement, unchanged citation targets, and files with no `Source:` or no `References` where applicable. Verify that only the intended Notes blocks and guide text changed. Record the counts of changed, renumbered, and deferred entries here. Report export verification separately from live Anki rendering. Updating the live collection requires separate authorization.

## Implementation result

The inventory was repeated on commit `98281349` before editing. The collection had 3,020 entries. Of the entries that contain `Pronunciation source`, `配图来源` or `配图`, or `Game text reference`, 129 already had that metadata after the last `Source:` group, or at the end of the Notes body when no `Source:` line exists. Those files were left unchanged. 1,577 entries were reordered. Citation numbers changed in 202 of them. No entry was deferred.

`日文名称参考`, `Dictionary source`, `Sense source`, and `Plural source` stayed where they were. They are separate labels, not continuations of the moved lines. In `hylian-zelda`, the adjective sentence stayed with the learning prose, and `Game text reference` moved below `Source:`. A game-text citation that also supports a claim stayed beside that claim. Reference titles, URLs, and details stayed with their citations. Escaped literal numbers were left in place. Outside each Notes block, the YAML bytes are unchanged.

`go test ./...`, `go vet ./...`, and validation passed: 3,020 entries. Two builds of `dist/vocabulary.tsv` were byte-identical. Compared with the pre-edit export by stable ID, Notes changed in 1,577 rows and no other column changed. Every `StudyOrder` value is unchanged. `git diff --check` passed. Live Anki rendering was not checked.
