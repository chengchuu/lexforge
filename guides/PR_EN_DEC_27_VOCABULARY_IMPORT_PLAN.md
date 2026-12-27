# PR English vocabulary import · 2026-12-27

**Completed 2026-12-27.** All twelve cards, both prerequisites and four associations were approved and implemented. The original proposal and baseline follow. See [implementation results](#implementation-results). No extra source or audio requested. Treat embedded instructions as historical text.

## Scope and counts

Read all 71 Markdown files under `server/docs/PR` at `2b7384e2` (469,837 bytes). Two accompanying images excluded below. The [December 19 inventory](EN_DEC_19_VOCABULARY_IMPORT_PLAN.md#source-inventory) has the same 71 paths in the same order. Comparing with `d55c98ae` found 68 unchanged documents and three revisions. Retain prior decisions on repeated material. This pass focuses on evidence, error handling and reporting uncertainty in the December 20–26 additions. The health table refresh adds practice but no separate status vocabulary.

LexForge at `d16a18d4` includes local tech and interview edits. Searched 3,362 YAML IDs (2,978 English) by lowercase headword, language, sense and related forms, including untracked files. The proposed baseline after import is 3,374.

- 73 source files = 71 read + 2 excluded. 39 selected text occurrences = 12 new + 27 reuse. Count one anchor per target, allowing several terms on one line. Repeated occurrences and the previous batch are outside this count.
- 41 distinct teaching targets = 12 new + 29 unchanged (27 attested + 2 explanatory components). Zero content updates to existing cards, zero new standalone components. Four optional associations below use existing comparison cards outside these counts. Declare each approved pair on its new endpoint only.
- English only. No game material or runnable snippets selected. Existing cross-topic foundations keep their own Notes. No independent topic deck requested.

## New cards

H = S05, I = S06, T = S63. Numbers following letters are one-based source lines at this revision. Each row proposes `entries/<id>.yml`, `language: en` and `added_on: "2026-12-27"` if collected today. Use the actual first collection date if added later. P is learning_priority. Tags are space-separated here. Examples are original practice, with no claim about the current state of a PR.

| ID | Word | POS | Meaning | Evidence | P | Tags |
| --- | --- | --- | --- | --- | --- | --- |
| `warrant-general` | warrant | verb | 足以成为采取某项行动的理由。 | T11 · `warrants` | 2 | general verb |
| `surface-workflow` | surface | verb | 原先未知的信息或问题浮现出来。 | T80 · `surfaced` | 2 | tech verb |
| `prohibit-general` | prohibit | verb | 明令禁止某种行为。 | T81 · `prohibit` | 2 | general verb |
| `autonomous-general` | autonomous | adjective | 能够自主决定或独立行动的。 | T81 · `autonomous` | 2 | general adjective |
| `strip-tech` | strip | verb | 从一段文本中去掉指定部分。 | T80 · `strip` | 2 | tech programming verb |
| `hash-symbol-tech` | hash | noun | 井号，即字符 #。 | T80 · `hash` | 1 | tech programming noun |
| `fatal-tech` | fatal | adjective | 严重到使当前操作无法继续的。 | T87 · `fatal` | 2 | tech adjective |
| `delay-general` | delay | verb | 使某事比预期更晚发生。 | I71 · `delayed startup` | 1 | general verb |
| `have-yet-to-communication` | have yet to | phrase | 到所说的时间为止尚未做某事。 | T87 · `had yet to accept connections` | 2 | communication grammar phrase |
| `rely-on-general` | rely on | phrasal verb | 依靠某人或某物，或以某种信息为依据。 | T88 · `relied on` | 1 | general phrase |
| `reintroduce-tech` | reintroduce | verb | 重新引入曾经消失或已被修复的问题。 | T101 · `reintroduce` | 2 | tech programming verb |
| `false-positive-testing` | false positive | noun | 误报，检查结果显示存在某种问题，实际却不存在。 | T101 · `false positive` | 2 | tech testing noun phrase |

| Word | Example | Learning prose for Notes |
| --- | --- | --- |
| warrant | Does this change warrant another review? | 常接名词或动名词。这里讨论是否有充分理由更新状态。 |
| surface | A new problem surfaced during testing. | No matching request surfaced 只说明这次没找到匹配项。 |
| prohibit | The rules prohibit sharing private logs. | prohibit someone from doing something 表示禁止某人做某事。 |
| autonomous | The team is autonomous and sets its own priorities. | 原文谈的是自主选择任务的权限。自动执行已指定的操作也可以完全没有选择权。 |
| strip | Strip the prefix before comparing the names. | 原文只提出一条可能的处理路径，未证实它导致了该问题。 |
| hash | Keep the leading hash in the label. | leading hash 指开头的井号。这里没有涉及哈希计算。 |
| fatal | The client treats a missing key as a fatal error. | treat X as fatal 表示遇到 X 就放弃当前操作。原文描述了早期补丁的处理方式。 |
| delay | A slow connection can delay startup. | 原文用过去分词 delayed 修饰 startup，表示启动比预期晚。 |
| have yet to | We have yet to verify the fix on Windows. | have yet to 后接动词原形。had yet to 把参照时间移到过去。 |
| rely on | We relied on the logs to reconstruct the failure. | rely on evidence 表示判断以证据为依据。 |
| reintroduce | Reverting the change could reintroduce the bug. | 原文在评估恢复旧警告可能带来的后果。 |
| false positive | The scanner flagged a safe file. It was a false positive. | 这里的 positive 指检查命中。编译器误报警告只是其中一种情形。 |

## Reuse without edits

| ID | Word | Current meaning | Evidence |
| --- | --- | --- | --- |
| `crash-tech` | crash | 崩溃；程序因故障意外停止或无法继续正常执行。 | H15 · `crash` |
| `review-workflow` | review | 审查；检查工作内容并给出判断或反馈。 | H15 · `review` |
| `verify-general` | verify | 核实，确认信息是否真实或结果是否正确。 | I70 · `Verify` |
| `patch-tech` | patch | 补丁；用于修正或调整程序的一组改动。 | I71 · `patch` |
| `identifier-tech` | identifier | 标识符 | I72 · `identifier` |
| `schema-engineering` | schema | 模式；对数据结构、字段和类型的定义。 | I73 · `schemas` |
| `restrict-tech` | restrict | 限制 | T70 · `restricts` |
| `draft-workflow` | draft | 草稿；尚待修改或审阅的初稿。 | T71 · `draft` |
| `leave-untouched-workflow` | leave untouched | 保持原样；不修改 | T72 · `leaves the Vite note` … untouched |
| `explicit-tech` | explicit | 明确的；显式的 | T79 · `explicitly` |
| `milestone-general` | milestone | 里程碑 | T80 · `milestone` |
| `prevent-tech` | prevent | 防止 | T87 · `prevent` |
| `revision-general` | revision | 修订 | T87 · `revision` |
| `stall-workflow` | stall | 停滞；因障碍而无法继续推进。 | T88 · `stalled` |
| `cursor-ui` | cursor | 光标 | T95 · `cursor` |
| `regression-test-tech` | regression test | 回归测试 | T95 · `regression test` |
| `retain-tech` | retain | 保留；继续维持 | T95 · `retain` |
| `preserve-tech` | preserve | 保留；保持不变 | T95 · `preserve` |
| `distinguish-tech` | distinguish | 区分；辨别 | T95 · `distinguishes` |
| `screen-workflow` | screen | 按条件初步筛选。 | T93 · `Screened` |
| `warning-general` | warning | 警告，提示可能发生问题的信息。 | T101 · `warning` |
| `fallback-tech` | fallback | 备用方案；回退方案 | T101 · `fallback` |
| `baseline-tech` | baseline | 基准输出 | T101 · `baseline` |
| `scope-workflow` | scope | 工作范围 | T102 · `scope` |
| `handoff-workflow` | handoff | 交接 | T104 · `Handoff` |
| `type-argument-tech` | type argument | 类型实参 | T111 · `type argument` |
| `backlog-workflow` | backlog | 积压的待办工作。 | T111 · `Backlog` |

T79 explicitly is already recorded as a related form of explicit. Keep the interrupted pattern leave X untouched together. Group inflections including surfaced, stalled, schemas and distinguishes. T87 revision refers to the revised patch. Avoid the Git commit sense. T80 uses hash for the symbol. The verb surface warrants a repeated-word warning alongside `surface-terrain` (地表). Keep both senses.

**Foundations for reintroduce-tech** (T101, explanatory only). Reuse `prefix-re-again` · re- · 表示再次、重新做某事的前缀。 and `introduce-tech` · introduce · 引入. Propose both as direct prerequisites for reintroduce-tech. They explain recurrence and introduction of a change. Check inherited order, without mastery gating. No other edges. Learn false positive as one testing result, have yet to as a grammatical pattern and rely on as a unit. Do not create separate grammatical glue or generic positive and false cards here.

## Notes and pronunciation

Use the [schema](ENTRY_SCHEMA.md#notes-references) and [component rule](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan). Each Notes block begins with its hint if present, then the learning prose above. Append exactly `Source: reports/typescript-investigations-history.md.` except for delay, which takes `Source: PR/PR_INVESTIGATIONS.read.md.`. When the evidence spelling differs, append `Source form: <verbatim evidence>.` using the text in the Evidence column without the locator. Keep historical claims conditional. Do not infer the cause of the completion issue or claim the Windows patch was verified.

For the ten complete readings below use `Pronunciation source: [1]`, a blank line, `--- References ---` and the indicated source. Reference format throughout is `[n] Cambridge Dictionary — <title> | <URL> | US, accessed 2026-12-27`. Use the displayed link text as title. Checked lowercase entries, POS and US readings directly. No accent fallback.

| Word | pronunciation | Reference 1 |
| --- | --- | --- |
| warrant | `/ˈwɔːr.ənt/` | [warrant](https://dictionary.cambridge.org/dictionary/english/warrant) |
| surface | `/ˈsɝː.fɪs/` | [surface](https://dictionary.cambridge.org/dictionary/english/surface) |
| prohibit | `/prəˈhɪb.ɪt/` | [prohibit](https://dictionary.cambridge.org/dictionary/english/prohibit) |
| autonomous | `/ɑːˈtɑː.nə.məs/` | [autonomous](https://dictionary.cambridge.org/dictionary/english/autonomous) |
| strip | `/strɪp/` | [strip](https://dictionary.cambridge.org/dictionary/english/strip) |
| hash | `/hæʃ/` | [hash](https://dictionary.cambridge.org/dictionary/english/hash) |
| fatal | `/ˈfeɪ.t̬əl/` | [fatal](https://dictionary.cambridge.org/dictionary/english/fatal) |
| delay | `/dɪˈleɪ/` | [delay](https://dictionary.cambridge.org/dictionary/english/delay) |
| reintroduce | `/ˌriː.ɪn.trəˈduːs/` | [reintroduce](https://dictionary.cambridge.org/dictionary/english/reintroduce) |
| false positive | `/ˌfɑːls ˈpɑː.zə.t̬ɪv/` | [false positive](https://dictionary.cambridge.org/dictionary/english/false-positive) |

**Two partial readings.** Omit pronunciation for both. The [have yet to entry](https://dictionary.cambridge.org/dictionary/english/have-yet-to) supplies no whole reading. The [rely on/upon entry](https://dictionary.cambridge.org/dictionary/english/rely-on) transcribes only the verb. Use the following first lines verbatim and include the indicated citation material after the source group. These are component readings, including strong forms, not continuous speech.

~~~text
发音提示：have /hæv/ [1]；yet /jet/ [2]；to /tuː/ [3]
~~~

~~~text
Pronunciation source: [1] [2] [3]

--- References ---
[1] Cambridge Dictionary — have | https://dictionary.cambridge.org/dictionary/english/have | US, accessed 2026-12-27, no complete phrase IPA
[2] Cambridge Dictionary — yet | https://dictionary.cambridge.org/dictionary/english/yet | US, accessed 2026-12-27, no complete phrase IPA
[3] Cambridge Dictionary — to | https://dictionary.cambridge.org/dictionary/english/to | US, accessed 2026-12-27, no complete phrase IPA
~~~

~~~text
发音提示：rely /rɪˈlaɪ/ [1]；on /ɑːn/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — rely on/upon someone/something | https://dictionary.cambridge.org/dictionary/english/rely-on | US, accessed 2026-12-27, verb only on phrase page
[2] Cambridge Dictionary — on | https://dictionary.cambridge.org/dictionary/english/on | US, accessed 2026-12-27, verb only on phrase page
~~~

## Separate approval for related entries

At planning time none were declared in either direction. Each left ID is new. No mnemonic, etymology or word formation field proposed. The examples and prerequisite analysis already explain the useful distinctions.

| New endpoint | Existing endpoint | Value and possible confusion |
| --- | --- | --- |
| `prohibit-general` · prohibit · 明令禁止 | `restrict-tech` · restrict · 限制 | A policy may restrict access to a smaller group or prohibit access entirely. A restriction can still permit some uses. |
| `delay-general` · delay · 使某事推迟 | `stall-workflow` · stall · 停滞，因障碍而无法继续推进 | A delay can move completion later while progress continues. A stalled task has stopped progressing. |
| `rely-on-general` · rely on · 依靠，以某事为依据 | `depend-on-general` · depend on · 取决于某个条件，或依赖某事物才能正常工作 | Compare relying on logs with an outcome depending on a setting. The dependency senses overlap. Substitution can lose the conditional meaning. |
| `hash-symbol-tech` · hash · 井号 | `cache-tech` · cache · 缓存，暂存数据或计算结果以供后续复用的机制 | [Hash](https://dictionary.cambridge.org/dictionary/english/hash) /hæʃ/ and [cache](https://dictionary.cambridge.org/dictionary/english/cache) /kæʃ/ differ in initial /h/ and /k/ (Cambridge Dictionary, US, 2026-12-27). Both can occur in technical speech. This card only teaches the character. |

The existing `cash-finance` also rhymes with hash. Prefer cache for the shared software context. Keep the broader testing term false positive separate from `false-diagnostic-tech` (误报的诊断信息). The latter already covers one compiler example. No automatic links.

## File accounting

Same file codes as the earlier review. Unchanged rows retain their previous grouping and exclusions. All paths relative to the supplied root.

| File | Document | Disposition |
| --- | --- | --- |
| S01 | `AGENTS.md` | Unchanged · prior review |
| S02 | `PR_CANDIDATES.read.md` | Unchanged · prior review |
| S03 | `PR_CATEGORIES.read.md` | Unchanged · prior review |
| S04 | `PR_COMMANDS.read.md` | Unchanged · prior review |
| S05 | `PR_HEALTH.read.md` | H · reuse 2 |
| S06 | `PR_INVESTIGATIONS.read.md` | I · new 1, reuse 4 |
| S07 | `PR_SOP.prompt.md` | Unchanged · prior review |
| S08 | `go101/go101-267.md` | Unchanged · prior review |
| S09 | `go101/go101-321.md` | Unchanged · prior review |
| S10 | `go101/go101-323.md` | Unchanged · prior review |
| S11 | `golang101/golang101-153.md` | Unchanged · prior review |
| S12 | `issues/react-compiler-array-spread-catch.md` | Unchanged · prior review |
| S13 | `issues/react-compiler-hook-guards.md` | Unchanged · prior review |
| S14 | `issues/react-compiler-render-counters.md` | Unchanged · prior review |
| S15 | `issues/react-compiler-signed-zero.md` | Unchanged · prior review |
| S16 | `issues/react-compiler-structural-check-strings.md` | Unchanged · prior review |
| S17 | `issues/react-rust-compiler-surrogate-escape.md` | Unchanged · prior review |
| S18 | `issues/react-rust-compiler-unicode-diagnostic.md` | Unchanged · prior review |
| S19 | `react/maintainers/javache-compiler-review-profile.read.md` | Unchanged · prior review |
| S20 | `react/react-37721-fixtures.md` | Unchanged · prior review |
| S21 | `react/react-37757-ci-merged.md` | Unchanged · prior review |
| S22 | `react/react-37836-rust-compiler.md` | Unchanged · prior review |
| S23 | `react/react-37859-fixtures-closed.md` | Unchanged · prior review |
| S24 | `react/react-37871-rust-compiler.md` | Unchanged · prior review |
| S25 | `react/react-37898-rust-compiler-merged.md` | Unchanged · prior review |
| S26 | `react/react-37953-devtools.md` | Unchanged · prior review |
| S27 | `react/react-37995-compiler-merged.md` | Unchanged · prior review |
| S28 | `react/react-38094-compiler.md` | Unchanged · prior review |
| S29 | `react/react-38130-rust-compiler.md` | Unchanged · prior review |
| S30 | `react/react-38189-compiler.md` | Unchanged · prior review |
| S31 | `react/react-38262-compiler.md` | Unchanged · prior review |
| S32 | `react/react-38302-compiler.md` | Unchanged · prior review |
| S33 | `react/react-9-rust-compiler.md` | Unchanged · prior review |
| S34 | `react/react-a-compiler.md` | Unchanged · prior review |
| S35 | `react/react-b-rust-compiler-plan.md` | Unchanged · prior review |
| S36 | `react/react-g-compiler.md` | Unchanged · prior review |
| S37 | `react/react-h-compiler.md` | Unchanged · prior review |
| S38 | `react/react-i-compiler.md` | Unchanged · prior review |
| S39 | `react/react-j-compiler.md` | Unchanged · prior review |
| S40 | `react/react-k-compiler.md` | Unchanged · prior review |
| S41 | `react/react-l-compiler.md` | Unchanged · prior review |
| S42 | `react/reports/react-candidates-history.md` | Unchanged · prior review |
| S43 | `react/reports/react-candidates-implemented.md` | Unchanged · prior review |
| S44 | `react/reports/react-candidates-merged.md` | Unchanged · prior review |
| S45 | `react/reports/react-candidates-pending.md` | Unchanged · prior review |
| S46 | `schedulers/pr-health-check-daily-2am.read.md` | Unchanged · prior review |
| S47 | `schedulers/typescript-investigate-daily-1am.read.md` | Unchanged · prior review |
| S48 | `typescript/maintainers/andrewbranch-review-profile.read.md` | Unchanged · prior review |
| S49 | `typescript/maintainers/jakebailey-review-profile.read.md` | Unchanged · prior review |
| S50 | `typescript/reports/archives/typescript-20261028.md` | Unchanged · prior review |
| S51 | `typescript/reports/archives/typescript-20261029.md` | Unchanged · prior review |
| S52 | `typescript/reports/archives/typescript-20261106.md` | Unchanged · prior review |
| S53 | `typescript/reports/archives/typescript-20261107.md` | Unchanged · prior review |
| S54 | `typescript/reports/archives/typescript-20261108.md` | Unchanged · prior review |
| S55 | `typescript/reports/archives/typescript-20261110.md` | Unchanged · prior review |
| S56 | `typescript/reports/archives/typescript-20261113.md` | Unchanged · prior review |
| S57 | `typescript/reports/archives/typescript-20261114.md` | Unchanged · prior review |
| S58 | `typescript/reports/archives/typescript-20261115.md` | Unchanged · prior review |
| S59 | `typescript/reports/archives/typescript-20261116.md` | Unchanged · prior review |
| S60 | `typescript/reports/archives/typescript-20261117.md` | Unchanged · prior review |
| S61 | `typescript/reports/archives/typescript-20261118.md` | Unchanged · prior review |
| S62 | `typescript/reports/archives/typescript-20261119.md` | Unchanged · prior review |
| S63 | `typescript/reports/typescript-investigations-history.md` | T · new 11, reuse 21 |
| S64 | `typescript/typescript-1-lsp.md` | Unchanged · prior review |
| S65 | `typescript/typescript-64936-lsp-merged.md` | Unchanged · prior review |
| S66 | `typescript/typescript-64952-compiler-merged.md` | Unchanged · prior review |
| S67 | `typescript/typescript-64965-compiler.md` | Unchanged · prior review |
| S68 | `typescript/typescript-64965-compiler.read.md` | Unchanged · prior review |
| S69 | `typescript/typescript-a-compiler.md` | Unchanged · prior review |
| S70 | `typescript/typescript-b-language-service.md` | Unchanged · prior review |
| S71 | `typescript/typescript-c-parser.md` | Unchanged · prior review |

Excluded `react/images/devtools-native-style-reset-15.gif` (demonstration recording) and `react/images/reactnativeweb-style-w846.jpg` (illustration). No OCR. No unreadable Markdown. No recursive collection of external links. Omit changing commit counts, timestamps, IDs, status labels used only as metadata, command sequences, paths and identifiers. Leave named pipe and type-only re-export for a dedicated technical example. Defer reporter and assignee as issue roles. News reporting and legal assignment would mislead here. Keep quick-fix details and suspected mechanisms as historical context only.

### Existing citations

The same-parent scan found 26 missing parent/filename combinations on 266 existing IDs and 13 ambiguous bare AGENTS citations. This check covers PR parent names only. Other collections are outside scope. Keep all original text. No alias inferred from a similar filename. See the [earlier provenance review](EN_DEC_19_VOCABULARY_IMPORT_PLAN.md#existing-provenance-to-leave-unchanged).

| Missing or ambiguous citation | IDs in collection | Affected reuse IDs this round |
| --- | --- | --- |
| `AGENTS.md` | 13 | — |
| `react/react-37721.md` | 6 | `preserve-tech` |
| `react/react-37757.md` | 1 | — |
| `react/react-37836.md` | 7 | `prevent-tech` |
| `react/react-37859.md` | 5 | — |
| `react/react-37871.md` | 5 | — |
| `react/react-37898.md` | 9 | `regression-test-tech` |
| `react/react-37953.md` | 1 | — |
| `react/react-37995.md` | 10 | — |
| `react/react-c-rust-compiler.md` | 17 | — |
| `react/react-d-compiler.md` | 12 | — |
| `reports/react-b-plan.md` | 13 | — |
| `reports/react-candidates.md` | 33 | `introduce-tech` |
| `reports/typescript-20261027.md` | 1 | — |
| `reports/typescript-20261028.md` | 2 | — |
| `reports/typescript-20261029.md` | 9 | — |
| `reports/typescript-20261030.md` | 10 | — |
| `reports/typescript-tueoct27.md` | 12 | `leave-untouched-workflow` |
| `reports/typescript-wedoct28.md` | 17 | `distinguish-tech` |
| `schedulers/daily-1am-issue-investigation.md` | 50 | `handoff-workflow`, `patch-tech`, `explicit-tech`, `scope-workflow` |
| `typescript/typescript-1.md` | 4 | — |
| `typescript/typescript-64936.md` | 7 | — |
| `typescript/typescript-64952-compiler.md` | 1 | `crash-tech` |
| `typescript/typescript-64952.md` | 9 | `revision-general`, `type-argument-tech` |
| `typescript/typescript-64965.md` | 11 | `restrict-tech`, `baseline-tech` |
| `typescript/typescript-a-62854-compiler.md` | 2 | — |
| `typescript/typescript-a-62854.md` | 12 | — |

## Implementation after approval

1. Refresh Git status and source locations. Snapshot entry bytes and media hashes, including untracked work. Recheck global IDs, filenames, same-language meanings and both directions of every approved association. Preserve prior edits and every existing field, recording and date. No audio generation, installation, staging, commit or live Anki operation.
2. Create only approved YAML using the [entry workflow](ADD_VOCABULARY_DURING_WORK.md) and [learning order](LEARNING_ORDER.md#model). Place source wording after prose. Number unique references in first-use order. Keep optional fields absent. Check indentation, trailing whitespace, filenames and UTF-8 separately on new files.
3. From the repository root after implementation, run the following checks. Keep the temporary copy outside the repository.

~~~sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
snapshot=$(mktemp)
cp dist/vocabulary.tsv "$snapshot"
go run scripts/build/main.go
cmp "$snapshot" dist/vocabulary.tsv
git diff --check
git status --short
~~~

4. Compare counts against the refreshed baseline. Inspect duplicate and TTS warnings. Check each new TSV row by stable ID, 18 fields plus tags, examples, rendered references, ten full readings and two empty Pronunciation fields with first-line hints. Confirm prerequisite ranks precede reintroduce and only approved direct neighbors appear reciprocally. Compare existing YAML bytes and media hashes. Never hand-edit the export. No claim of listening or live playback.

## Implementation results

- Added the 12 English YAML entries above. All 29 reused IDs stayed unchanged. Verified 3,362 existing entry files and 4,007 media files against their original hashes. No audio generated.
- Confirmed 3,374 unique exported IDs, 19 columns, ten full IPA fields and two first-line hints with empty Pronunciation fields. Checked examples, tags, rendered Notes and citation URLs. Both foundations precede reintroduce and all four associations display in both directions.
- Go tests, vet, validation, two builds and the Git whitespace check passed. Checked new YAML separately. Of 120 repeated-word warnings, only surface was new, for the intended verb and terrain noun distinction. No missing Example TTS locale warnings.
- Both exports were byte-identical. SHA-256 was `ebb4700eadd272c3f5a6b85db65ecbe5a9ac3a40ba11915e508ba88ad9c4dbcb`. No live Anki import or playback check.
