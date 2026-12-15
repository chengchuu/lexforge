# Mobile code example readability plan

**Status** · Completed on 2026-12-15 at the user’s request. Repository changes are implemented. No AnkiDroid device results were recorded.

Make the statement, its explanation, and its expected output readable together on a portrait phone. Keep examples runnable and preserve the desktop layout.

## Implementation results

Reviewed all 440 examples by stable ID. Updated 358 and kept 82 unchanged. No example was deferred.

| Group | Reviewed | Edited | Verification |
| --- | ---: | ---: | --- |
| Go and module commands | 69 | 62 | Compared output, tests, and expected failure modes. Ran the module checksum example in LexForge. |
| JavaScript and TypeScript | 95 | 89 | Compared Node output or emitted declarations. Used strict ES2022 module isolation to avoid conflicts with browser globals. |
| React | 52 | 50 | Compared rendered content and interactions, including server rendering and hydration. |
| HTML, CSS, and Bootstrap | 177 | 137 | Compared browser layout and controls. Corrected whitespace changes in four labels and a dropdown. Compared the rotating spinner at the same animation time. |
| Docker | 23 | 15 | Ran the changed shell examples and checked the three Compose configurations. |
| NGINX | 24 | 5 | Passed the configuration test, all 14 route checks, and the reload check. |

The revised examples contain 5,013 lines. Of those, 436 exceed 36 columns and 68 exceed 44. The only line over 60 is the 64-column compiler command in [declaration emit](../entries/declaration-emit-tech.yml). Keeping it intact lets readers copy the command without joining lines.

Chrome previews in both themes showed no horizontal overflow at the six narrow widths below. Wider previews at 481, 800, and 1280 pixels kept overflow inside the block. Selected text matched the source for every example. The longest block at 320px grew from 1,010 to 1,460 CSS pixels after reformatting. The Chrome previews did not verify vertical scrolling or text scaling on either phone.

Go tests, vet, vocabulary validation, and two byte-identical builds passed. The 89 duplicate-word warnings matched the baseline. All 3,053 rows retained their order and 19 columns. Only column 17 changed for edited entries. All 3,748 media files, including 3,041 MP3s, retained their hashes.

## Baseline

The [back template and styling](../README.md#set-up-anki-once) display `CodeExample` inside a focusable `pre` element. The original `white-space: pre` kept each source line intact. Scrolling right to read a trailing comment can hide the expression it describes. At 480 CSS pixels or less, the original rule changed padding, font size, and line height but still required horizontal scrolling for long lines.

The planning scan covered 440 examples and 2,949 lines. The longest line spanned 135 columns.

| Width exceeded | Lines | Examples with at least one such line |
| --- | ---: | ---: |
| 36 columns | 894 | 398 |
| 44 columns | 651 | 343 |
| 60 columns | 324 | 222 |
| 80 columns | 82 | 69 |

These counts overlap. The scan expanded tabs to four-column stops and counted wide and fullwidth characters as two columns. Among lines over 36 columns, 113 lines in 96 examples contained a possible trailing `//` comment. Review these matches in context. The scan estimates width and cannot predict a device's exact line breaks.

## Phase 1. Preview narrow-screen wrapping

Change only the mobile `.code-example` rule in the README during this phase. Keep the existing breakpoint and test these proposed values.

| Property | Proposed value | Purpose |
| --- | --- | --- |
| `white-space` | `pre-wrap` | Preserve indentation and explicit newlines while allowing visual wraps. |
| `overflow-wrap` | `anywhere` | Keep unbroken URLs, strings, and identifiers inside the block. |
| `word-break` | `normal` | Prefer natural break opportunities. |
| `tab-size` | `2` | Reduce the displayed width of tabs without changing source text. |
| `font-size` | `15px` | Retain the current mobile text size. |
| `line-height` | `1.5` | Separate wrapped lines. |
| `padding` | `10px 8px` | Add vertical space without reducing usable width. |
| `overflow-x` | `auto` | Retain local scrolling as a fallback for exceptional overflow. |

Apply the rule at up to and including 480 CSS pixels, regardless of device orientation. Above 480px, retain the current whitespace and horizontal scrolling behavior. Check both sides of the breakpoint before editing the collection. Soft wraps must leave copied code and source line breaks intact.

Keep the front and back HTML, focus behavior, themes, and Read Aloud controls unchanged. Keep code out of speech. No new field, exporter change, runtime formatter, or project dependency is needed.

## Phase 2. Document authoring conventions

Update [repository guidance](../AGENTS.md), [code example style](CODE_EXAMPLE_STYLE.md), the [entry schema guide](ENTRY_SCHEMA.md), and [maintenance prompts](MAINTENANCE.prompt.md) together. Distinguish the mobile wrapping rule from desktop scrolling. Apply these conventions to new examples and use them to review existing ones.

- Place explanations immediately above the statement they explain. Put expected output immediately below the statement that produces it. Keep directives, annotations, and comments with syntactic meaning in their required positions.
- Aim for 36 columns including indentation. Accept 37–44 when clearer. Consider splitting 45–60 and review every line over 60. Treat these as review thresholds. Avoid a hard validation limit.
- Break long statements at natural syntax boundaries. Keep short statements together when extra lines would obscure the example or force unnecessary vertical scrolling.
- Preserve the language's formatting conventions, evaluation order, literal values, and teaching point. Never insert a newline into a string or URL just to fit the screen. Keep YAML literal blocks and the separate prose example.
- Review comments in the target language. Avoid bulk substitutions that could alter URLs, quoted text, shell continuations, or compiler directives.

For example, the [JavaScript array card](../entries/array-tech.yml) originally ended with `console.log(names[0], names.length); // Ada 3`. The updated layout keeps the short call intact and puts its output directly below it.

```js
console.log(names[0], names.length);
// Ada 3
```

## Phase 3. Review the collection in batches

Refresh the inventory before editing. Snapshot source entries, media hashes, and a baseline export. Track reviewed, changed, unchanged, and deferred examples by stable ID. Review every example, including short ones. Count each ID once across overlapping batches and edit only examples that benefit.

| Batch | Focus | Checks |
| --- | --- | --- |
| A | Trailing comments and output across languages | Preserve the association between each statement and its result. |
| B | JavaScript and TypeScript | Split arguments, arrays, and object literals. Keep async behavior and inferred types intact. |
| C | Go | Use valid multiline calls and composite literals. Check commas, formatting, and output. |
| D | React and JSX | Break props across lines. Preserve event timing, state updates, and rendered whitespace. |
| E | HTML, CSS, and Bootstrap | Split attributes and declarations. Preserve selectors, layout, and behavior. |
| F | Docker, shell, and NGINX | Preserve quoting, continuation syntax, directive boundaries, and route behavior. |
| G | Remaining long lines and special cases | Inspect long tokens and deep nesting. Record why any difficult line still needs horizontal scrolling. |

## Phase 4. Validate before rollout

### Snippet behavior

- Run the exact changed snippets in their intended environments. Compare observable output, types, and expected diagnostics with the originals. Check that output comments still match. Keep test files and dependencies in scratch directories.
- Use the [frontend lab](FRONTEND_CODE_EXAMPLE_LAB.md) for HTML, CSS, React, and Bootstrap. Check the browser console, layout, and interactions. Use the [NGINX lab](NGINX_LOCATION_LAB.md) for `nginx -t` and route checks with `curl`. Test Docker and shell examples with isolated resources.
- Report unavailable runtimes, skipped cases, and unexpected behavior separately. Record actual results alongside expected results.

### Card layout

Render the exported field through the back template. Include short and long examples, nested indentation, trailing output, long URLs, escaped HTML, and a card without code.

| Test surface | Acceptance criteria |
| --- | --- |
| 320, 360, 390, 412, 430, and 480 CSS pixels | Read ordinary code and its output without panning. Preserve indentation and explicit breaks. Check for clipping, page-level overflow, and excessive card height. |
| 481px, landscape, and desktop | Above the breakpoint, long lines scroll inside the code block. Verify keyboard access and unchanged surrounding content. |
| Light and dark themes | Maintain contrast, readable spacing, and visible focus. Empty examples leave no gap. |
| Pixel 8 Pro and Galaxy S25 Ultra, AnkiDroid 2.25.3 | Check portrait and landscape, touch scrolling, text scaling, and the boundary between wrapped lines and separate statements. Record actual device results separately from browser previews. |

### Repository and export

Run from the repository root during implementation.

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

Review warnings. Build a second time and compare the two TSV files byte for byte. Compare rows with the baseline by stable ID. Preserve row order, all 19 columns, and every value outside column 17 (`CodeExample`). Only reviewed edits may change that field. Verify the rendered code against the YAML, including indentation, literal characters, and line breaks. Check that only `code_example` changed in entry files and that media hashes match. Repeat the width scan and report remaining exceptions.

### Applying the changes in Anki

A styling-only update requires replacing Styling in the existing note type and syncing. After snippet edits, also [reimport the complete export](../README.md#import-and-update) using the existing ID mapping, then sync. Follow the [Anki migration guide](ANKI_MIGRATION_GUIDE.md). Leave live collections, scheduling, and review history untouched unless separately authorized.
