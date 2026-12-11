# Shared word audio plan

**Implemented on 2026-12-11.** The eight programming examples were approved for the plan, and implementation, including the interface recording cleanup, was approved the same day. The design below is unchanged. The result is recorded at the end.

Use one MP3 for entries in the same language that teach the same word with the same spoken pronunciation. Each sense keeps its stable ID, meaning, and learning order. Apply this convention to the current collection and to new entries to reduce the size of the active media directory.

## Recording ownership

One entry owns each recording and declares its own `<id>.mp3` in `audio`. Other entries share it by declaring that exact filename. For example, if listening confirms that one recording of *scope* suits both the lexical and workflow senses, both entries can reference it. A word already represented by one entry with several topic tags needs no migration.

The [validator](../internal/vocabulary/entries.go) currently requires each filename to match the declaring entry's ID. The [audio generator](../internal/vocabulary/audio.go) also derives its output path from the selected ID. The [exporter](../internal/vocabulary/export.go) already emits the declared filename as an Anki sound reference. Use the existing field and export format.

## Language-specific programming entries

For new programming terms, create a separate entry when the rule a learner should remember depends on the programming language. Use a language suffix in the stable ID, add the corresponding topic tag, and name the programming language in the meaning or context. Keep the spoken headword in `word` and its natural language in `language`. Use a shared entry when the same rule and example apply across topics.

Give each language-specific entry a runnable `code_example` that demonstrates its rule. Run the exact snippet in that programming language and check the observable result.

| Entry | Learning target and example | Planned audio |
| --- | --- | --- |
| Existing [`array-tech`](../entries/array-tech.yml) | Keep the JavaScript example that appends a third name and prints `Ada 3`. Keep the JavaScript and TypeScript tags because the example demonstrates runtime behavior shared by both. | Keep ownership of `array-tech.mp3`. |
| Planned `array-go` | Explain that length is part of a Go array's type. Use a runnable Go program that prints the types of two integer arrays and verify the output includes both `[2]int` and `[3]int`. Use the `go` tag. | Set `audio: array-tech.mp3` after shared references are supported and the recording is verified. |

Both entries use `word: array` and `language: en`. When implementing the split, review Go entries that depend on `array-tech`, point the relevant prerequisites to `array-go`, and check the Go topic's learning order before removing the `go` tag from `array-tech`. Verify that both exported rows reference `[sound:array-tech.mp3]`.

### Interface, type assertion, any, and defer

| Headword | Existing entries and planned examples | Audio and badge decision |
| --- | --- | --- |
| **interface** | The [Go entry](../entries/interface-go.yml) calls `Size()` through an interface and prints `2`. The [TypeScript entry](../entries/interface-typescript.yml) checks an object's shape and computes a distance of `5`. Reuse both IDs and snippets. | Start the migration trial here. The two current MP3s have identical SHA-256 hashes. After verifying the spoken word, keep one recording and use `code-go` and `code-ts` on the respective cards. |
| **type assertion** | The existing [TypeScript entry](../entries/type-assertion-tech.yml) uses `as string`, which supplies type information at compile time. The planned `type-assertion-go` example attempts to read an integer from an interface value holding a string. The two-result assertion should return `0, false` at runtime. | Keep the TypeScript ID. Have the Go entry reference `type-assertion-tech.mp3` after a listening check. Use the badge matching each snippet’s language. |
| **any** | The [TypeScript entry](../entries/any-typescript.yml) reads a missing property and gets `undefined`. The planned `any-go` example stores `7` in a variable of type `any` and recovers it with an integer type assertion, printing `7 true`. Go's `any` is an alias for the empty interface. | Use the TypeScript and Go badges for the two snippets. Review `any-typescript.mp3` for reuse by the planned Go entry. |
| **defer** | The [general technical entry](../entries/defer-tech.yml) uses the verb to describe postponing cleanup. The [Go entry](../entries/defer-go.yml) demonstrates two deferred calls running in reverse order as the function returns. Reuse both entries. | Only the Go snippet needs a badge. The recordings have different hashes, so audition them before choosing an owner. A difference in file bytes alone says nothing about the spoken reading. |

### Runnable CodeExample snippets

Run each block independently. The existing entries supply the TypeScript, interface, and defer snippets. The two planned Go snippets demonstrate successful and failed assertions with the same two-result syntax.

#### Interface

`interface-typescript`

```ts
interface Point {
  x: number;
  y: number;
}
const p: Point = { x: 3, y: 4 };
console.log(Math.hypot(p.x, p.y)); // 5
```

`interface-go`

```go
package main

import (
    "fmt"
)

type sizer interface{ Size() int }
type batch []string

func (b batch) Size() int { return len(b) }

func main() {
    var value sizer = batch{"a", "b"}
    fmt.Println(value.Size()) // 2
}
```

#### Type assertion

`type-assertion-tech`

```ts
const input: unknown = "hello";
const text = input as string;
console.log(text.toUpperCase()); // HELLO
// as string gives the checker a type without converting the value.
```

`type-assertion-go`

```go
package main

import "fmt"

func main() {
    var input any = "7"
    number, ok := input.(int)
    fmt.Println(number, ok) // 0 false
}
```

#### Any

`any-typescript`

```ts
const value: any = { id: 7 };
console.log(value.id); // 7
console.log(value.missing); // undefined; TypeScript permits the access.
```

`any-go`

```go
package main

import "fmt"

func main() {
    var input any = 7
    number, ok := input.(int)
    fmt.Println(number, ok) // 7 true
}
```

#### Defer

`defer-go`

```go
package main

import (
    "fmt"
)

func main() {
    defer fmt.Println("first deferred")
    defer fmt.Println("second deferred")
    fmt.Println("body")
    // Output: body, second deferred, first deferred (one per line).
}
```

### Map, constant, and type alias

These three pairs use existing entries as potential recording owners. Confirm the spoken headword before sharing each MP3. The IDs below identify the planned new entries.

#### Map

The [Go map entry](../entries/map-go.yml) demonstrates the two-result lookup that distinguishes a missing key from a stored zero. For the planned `map-javascript` card, show why JavaScript provides both `Map.get` and `Map.has`. A stored `undefined` and a missing key produce the same value from `get`, but different results from `has`. Use `code-js` and review `map-go.mp3` for reuse.

```js
const seats = new Map([["A1", undefined]]);
for (const seat of ["A1", "B2"]) {
  console.log(seat, seats.get(seat), seats.has(seat));
}
// A1 undefined true
// B2 undefined false
```

#### Constant

The [Go constant entry](../entries/constant-go.yml) computes seconds per hour from compile-time constants. The planned `constant-javascript` card teaches what stays fixed when a learner declares an object with `const`: the binding keeps the same object while its properties can change. Use the English headword *constant*, the `code-js` badge, and `constant-go.mp3` if the recording is suitable.

```js
const ticket = { seat: "A1" };
const original = ticket;
ticket.seat = "B2";
console.log(original === ticket, original.seat); // true B2
```

#### Type alias

The [TypeScript type alias entry](../entries/type-alias-typescript.yml) gives a union of strings and numbers a name. The planned `type-alias-go` card shows that the Go alias and its target have the same type identity. The assignment below compiles directly, and printing the dynamic type shows the original type name. Use `code-go` and review `type-alias-typescript.mp3` for reuse.

```go
package main

import "fmt"

type TicketID int
type BookingID = TicketID

func main() {
    var booking BookingID = 42
    var ticket TicketID = booking
    fmt.Printf("%T %v\n", booking, ticket) // main.TicketID 42
}
```

### Shared programming-language badges

Show one small, horizontal badge beside the headword on both the front and back. Each programming language gets one tightly cropped transparent PNG shared by all entries that display that badge. A short wordmark such as “JS” or “Go” can fit on the headword line. Give the lettering enough contrast in light and dark themes and use the full language name as the image's alternative text.

Select the badge by an exact `code-*` tag identifying the language demonstrated by the snippet. For the array examples, assign `code-js` to `array-tech` and `code-go` to the planned `array-go`. Both can play `array-tech.mp3` while showing different badges. Keep ordinary topic tags for search and filtering. Use at most one badge tag per entry. Entries without a badge tag display the headword without reserving space for an image.

Map each supported tag to one shared template media file, such as `_code-js.png` or `_code-go.png`, and copy each asset once into Anki's media collection. Keep the per-entry `Image` field available for learning illustrations. Use the existing tags export for this version and defer a dedicated `code_language` field.

## Pronunciation decisions

Group candidates by canonical language and normalized word. Review each sense, part of speech, reading, and the actual recording before sharing. Matching spelling or IPA alone cannot establish that an MP3 contains the intended pronunciation. Record uncertain candidates for later review and retain their current references.

When the same spelling has different readings, keep a recording for each verified reading and explain the contrast in the learning prose of **each affected entry's `notes`**. For example, the verb *lead* could say “表示‘带领’时读 /liːd/；表示金属‘铅’时读 /lɛd/。” The metal entry should explain its own reading first. Follow the [pronunciation and Notes conventions](ENTRY_SCHEMA.md) for evidence and citation placement. Preserve existing notes and pronunciations. Resolve audio ownership from `audio` alone.

## Implementation

1. Validate references against the complete collection. Accept only a bare stable-ID MP3 filename whose owner declares that same file. Check the owner's language, word, and nonempty regular media file. Reject dangling references, paths, chains, and cycles. Identify affected entry IDs in diagnostics.
2. Keep generation and overwrite operations owner-specific. An ordinary run skips entries already referencing shared audio. An explicit borrower overwrite should fail before writing and name the owner to select. A batch overwrite processes each owner once and skips its borrowers. Document that replacing an owner's recording changes playback for every borrower.
3. Inventory current recordings, references, sizes, and hashes. For each verified group, retain a suitable existing recording and point borrowers directly to it. When adding a new sense, check for an existing suitable owner before generating audio. If a group needs its first recording, generate it for the chosen owner before attaching borrowers.
4. Validate and rebuild before cleanup. Remove only superseded MP3s from the reviewed groups after confirming zero references in both the complete source collection and its export. Recheck references after removal. Report files and bytes saved in active media, separately from Git history or media already copied into Anki.
5. Update the [entry schema](ENTRY_SCHEMA.md), [audio instructions](../README.md#audio), [maintenance prompts](MAINTENANCE.prompt.md), and [repository guidance](../AGENTS.md) with the approved ownership and overwrite rules.

## Acceptance checks

- Preview both array cards and an untagged card on both sides. Check that each array shows its snippet's badge, the untagged card has no gap, and long headwords wrap cleanly. After media sync, verify badge legibility in light and dark mode and offline display on AnkiDroid.
- Test self-owned audio, multiple borrowers, missing owners or files, invalid filenames, mismatched words or languages, and indirect references. Verify that borrower overwrite leaves all files intact and that batch overwrite generates a shared recording once.
- Check a same-pronunciation group and a different-pronunciation group. Confirm that every exported ID references the intended recording and that the latter group's notes explain both readings. Verify retained recording hashes and unrelated entry fields against the inventory.
- Run `go test ./...`, `go vet ./...`, vocabulary validation, the export build, and `git diff --check`. Build twice and compare TSV bytes. Report unresolved candidates and distinguish listening checks from file validation.

## Implementation result

Checked on 2026-12-11. The collection validates as 3020 entries. No new speech was generated.

Shared references now in source, each exported as the owner's `[sound:…]` value:

| Borrower | Owner file | Check |
| --- | --- | --- |
| `array-go` | `array-tech.mp3` | Approved owner. The file was not auditioned. |
| `interface-typescript` | `interface-go.mp3` | The two previous files were byte-identical, SHA-256 `88fc4fd3bc10c822939bc26ed3d1d80ba5352c6ebb93de003ca8f9db2e896118`, 15046 bytes. |
| `type-assertion-go` | `type-assertion-tech.mp3` | Approved owner. The file was not auditioned. The Go card has no IPA because the existing phrase transcription has no dictionary citation. |
| `any-go` | `any-typescript.mp3` | Approved owner. IPA copied from the TypeScript card with its Cambridge citation. |
| `map-javascript` | `map-go.mp3` | Approved owner. IPA copied from the Go card with its Cambridge citation. |
| `constant-javascript` | `constant-go.mp3` | Approved owner. IPA copied from the Go card with its Cambridge citation. |
| `type-alias-go` | `type-alias-typescript.mp3` | Approved owner. Neither card has IPA. |

`interface-typescript.mp3` was removed after entries and `dist/vocabulary.tsv` had no remaining reference. Active media lost that one 15046-byte file. Git history and any copy already in Anki are separate. The export bytes were unchanged by the deletion. Both array rows export `[sound:array-tech.mp3]`.

`defer-tech.mp3` is SHA-256 `695193dffc90a5b198fde97aa9af9b731ef08501ed7c9c5f1babb58a283e4e7c`, 7523 bytes. `defer-go.mp3` is SHA-256 `3a6cb999e9f2a35e4dcef4de9ffff324b7d05c9085d307dc9f6aacfe7bc1f8af`, 10971 bytes. No owner was chosen. The written IPA stays `/dɪˈfər/` and `/dɪˈfɝː/`. A file-size difference is not a listening result.

`slice-go` now depends on `array-go`. `tuple-typescript`, `array-spread-tech`, `rest-parameter-typescript`, and `array-hole-javascript` still depend on `array-tech`. `array-go` is StudyOrder 0001. `slice-go` is 1469, and `length-go`, `append-go`, `backing-array-go`, `make-go`, and `range-go` follow it. `any-go` and `type-assertion-go` depend on `interface-go`, so `method-tech`, `receiver-go`, `method-set-go`, and `interface-go` take StudyOrder 0002, 0005, 0006, and 0007 in this export. Live Anki was not repositioned.

The runnable snippets printed `[2]int` and `[3]int`, `0 false`, `7 true`, the defer lines `body` / `second deferred` / `first deferred`, `main.TicketID 42`, interface `2` and `5`, Map `A1 undefined true` / `B2 undefined false`, const `true B2`, and TypeScript `HELLO`, `7`, and `undefined`.

A headless Chrome page using the card CSS showed the JS, Go, and TS wordmarks on the array and type-assertion cards, in light and dark, with no badge gap on an untagged card. `type assertion` wrapped inside a 320px card, and its badge moved to the next line. The preview supplied the tag list directly. Anki's `{{Tags}}` replacement, live Anki, AnkiDroid, and offline media sync were not checked.

Other same-word groups were inventoried and left on their current files. Forty-six groups have byte-identical extra copies, including `confirmed-tech` / `confirmed-reservation` and `map-go` / `map-ui`. Twenty-five groups have more than one written pronunciation; the differences are existing transcriptions, not a reviewed heteronym pair, so no contrast notes were added. The lead/lead sentence above remains an example of the convention.
