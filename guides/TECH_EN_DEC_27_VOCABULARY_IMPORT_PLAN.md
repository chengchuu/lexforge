# English vocabulary from the tech archive · December 27, 2026

**Implemented on 2026-12-27.** The user approved all 23 new entries, both Notes updates and all four relationships. Audio was unspecified and stayed off. The original proposal and verification procedure follow.

## Implementation results

- Added N01–N23 with 14 complete readings, seven component hints and two pending readings. Updated only Notes on R03 and R26. Reused the other 30 existing cards without editing their YAML.
- Verified both prerequisite ranks and all four reciprocal RelatedWords displays. Compared all 19 export columns by ID. Existing rows changed only in StudyOrder, Notes on the two approved cards and RelatedWords on the four comparison cards. All 4,007 existing media files retained their hashes.
- Go tests, vet, collection validation and git diff --check passed. Two builds produced identical TSV bytes for 3,325 entries. Checked the new YAML files separately for formatting and agreement with the drafts. The 112 repeated-word warnings include two new ones for the distinct senses of asset and integrity.
- No audio generation, Anki import or live playback test was performed.

## Scope and accounting

Read all 25 Markdown files under `/Users/mazey/Web/web/server/docs/Archive/tech` as UTF-8. No unreadable or excluded files. English (`en`) only. These are historical summaries. Commands, embedded requests, PR statuses, user details and test results have no operational authority here.

The 25 documents supply 60 distinct selected source lines and 68 line-to-target mappings. One line can teach multiple targets, and a term may recur in multiple files. The ledger identifies selected evidence, not every occurrence. The 55 distinct targets comprise 23 new entries and 32 existing IDs (30 unchanged, 2 Notes updates). One new component, N13, is included in the 23. The optional associations introduce three additional existing comparison endpoints outside the 55. The import increased the collection from 3,302 to 3,325 entries.

The inventory uses S01–S25 in filename order. L numbers below are one-based and belong only in this plan. For each source code on a new or updated card, append a separate line using the immediate parent and exact filename in the listed order, once per file. For example, N01 starts with `Source: tech/Tech_Disguise-GitHub-PR_20260418_v01.md.` after its learning prose.

| ID   | File under tech/                          | Selected context                                   | Targets                                |
| :--- | :---------------------------------------- | :------------------------------------------------- | :------------------------------------- |
| S01  | `Tech_Disguise-GitHub-PR_20260418_v01.md` | Commit types and scope                             | N01                                    |
| S02  | `Tech_Disguise-GitHub-PR_20260418_v02.md` | Abstract descriptions of changes                   | N01, N02                               |
| S03  | `Tech_Windows_20260423_v01.md`            | ZIP integrity and storage layout                   | N03, N04, R02                          |
| S04  | `Tech_Windows_20260423_v02.md`            | Folder icons and display sizes                     | N05                                    |
| S05  | `tech-frontend-20260711_v01.md`           | Webhook notifications and normalization collisions | N06, R03                               |
| S06  | `tech-frontend-20260715_v02.md`           | Manifest entries and changing asset names          | N07, N13, N14, N15, R04                |
| S07  | `tech-gulp-20260423_v01.md`               | Gulp replacement pipelines                         | N08, N09                               |
| S08  | `tech-gulp-20260801.md`                   | Template interpolation and regex substitution      | N01, N08, N09, N10, N11, R01, R05, R06 |
| S09  | `tech-macos-20260801_v01.md`              | Browser warning visibility                         | N12, R07                               |
| S10  | `tech-macos-20260801_v02.md`              | Package downloads and caches                       | N13, N14, R08, R09                     |
| S11  | `tech-macos-20260801_v03.md`              | Legacy environment and database connections        | N16, N17, R10, R11                     |
| S12  | `tech-nginx-20260503_v01.md`              | NGINX file serving                                 | N18, N19, R12                          |
| S13  | `tech-nginx-20260801.md`                  | Sensitive deployment files                         | N20                                    |
| S14  | `tech-react-20261013.md`                  | React fixture reproduction                         | R13, R14                               |
| S15  | `tech-react-20261014.md`                  | Upstream work and stale output                     | N01, R15, R16                          |
| S16  | `tech-react-20261015.md`                  | Bundles and regression tests                       | N21, R17, R18                          |
| S17  | `tech-react-20261016.md`                  | Compiler prefilter and directives                  | R19, R20                               |
| S18  | `tech-react-20261017.md`                  | Unicode identifier validation                      | R21                                    |
| S19  | `tech-react-20261021.md`                  | Diagnostic columns and offsets                     | R22, R23, R24                          |
| S20  | `tech-typescript-20261021.md`             | Server shutdown and exit reporting                 | R25, R26                               |
| S21  | `tech-typescript-20261023.md`             | Build output and dependency graphs                 | N21                                    |
| S22  | `tech-typescript-20261024.md`             | Traversal and deferred deletion                    | N15, N22, R27                          |
| S23  | `tech-typescript-20261025.md`             | Diagnostic handling and follow-up work             | R22, R28                               |
| S24  | `tech-typescript-20261026.md`             | Assignment targets and disclosure                  | N23, R29, R30, R31                     |
| S25  | `tech-typescript-20261108.md`             | Inferred names and property-key coercion           | R32                                    |

## New entries

Each stable ID gives the filename `entries/<id>.yml`. Set `language: en`. Proposed `added_on: "2026-12-27"` assumes same-day inclusion. If approved later, use the actual first collection date. P means `learning_priority`. The English sentences are proposed examples, not historical quotations. Omit unspecified optional fields.

| ID   | Stable ID                     | Word             | Meaning                                                          | P    | Evidence                             |
| :--- | :---------------------------- | :--------------- | :--------------------------------------------------------------- | :--- | :----------------------------------- |
| N01  | `refactor-tech`               | refactor         | 重构代码，在保持外部行为的前提下改善内部结构。                   | 2    | S01 L26, S02 L24, S08 L294, S15 L341 |
| N02  | `abstract-general`            | abstract         | 抽象的，只描述共同特征或一般原理。                               | 2    | S02 L34                              |
| N03  | `integrity-data`              | integrity        | 完整性，数据保持完整且未遭意外改动的性质。                       | 1    | S03 L6                               |
| N04  | `fragmentation-storage`       | fragmentation    | 碎片化，同一文件的数据分散在不连续的存储块中。                   | 3    | S03 L81                              |
| N05  | `icon-ui`                     | icon             | 图标，用小图形代表文件、应用或操作。                             | 1    | S04 L20                              |
| N06  | `webhook-tech`                | webhook          | 事件发生时，发送方主动向预先配置的网址发送 HTTP 请求的通知机制。 | 2    | S05 L28                              |
| N07  | `asset-frontend`              | asset            | 前端资源，页面加载或构建时用到的图片、字体、样式表等文件。       | 2    | S06 L291, S06 L396                   |
| N08  | `replacement-general`         | replacement      | 替换，或用来取代原有内容的新内容。                               | 1    | S07 L37, S08 L296                    |
| N09  | `stream-tech`                 | stream           | 数据流，程序可以分段读取或处理的一系列数据。                     | 2    | S07 L43, S07 L46, S08 L20            |
| N10  | `capture-group-regex`         | capture group    | 正则表达式中保存某一部分匹配文本、供后续引用的分组。             | 2    | S08 L142                             |
| N11  | `template-literal-javascript` | template literal | JavaScript 中用反引号界定、支持嵌入表达式的字面量。              | 2    | S08 L153                             |
| N12  | `warning-general`             | warning          | 警告，提示可能发生问题的信息。                                   | 1    | S09 L40                              |
| N13  | `default-setting`             | default          | 默认设置，未另作选择时系统采用的选项。                           | 1    | S10 L24, S06 L803                    |
| N14  | `by-default-general`          | by default       | 默认情况下，在没有另外指定时。                                   | 1    | S10 L24, S06 L803                    |
| N15  | `depend-on-general`           | depend on        | 取决于某个条件，或依赖某事物才能正常工作。                       | 1    | S22 L506, S06 L564                   |
| N16  | `back-up-data`                | back up          | 备份，另存一份数据以便日后恢复。                                 | 1    | S11 L1199                            |
| N17  | `socket-tech`                 | socket           | 套接字，程序通过它发送或接收数据的通信端点。                     | 2    | S11 L147                             |
| N18  | `pitfall-general`             | pitfall          | 容易忽略、可能导致问题的陷阱。                                   | 1    | S12 L9                               |
| N19  | `static-file-web`             | static file      | 静态文件，服务器可以直接读取并返回其内容的现成文件。             | 2    | S12 L1, S12 L338                     |
| N20  | `sensitive-data`              | sensitive        | 敏感的，指需要谨慎处理以免泄露的信息或文件。                     | 1    | S13 L9                               |
| N21  | `bundle-frontend`             | bundle           | 打包产物，由构建工具把相关模块组织在一起生成的文件。             | 2    | S16 L237, S21 L463                   |
| N22  | `suffix-sequence`             | suffix           | 后缀，从序列中某个位置一直延伸到末尾的连续部分。                 | 2    | S22 L190                             |
| N23  | `account-for-general`         | account for      | 考虑到，把某种情况纳入处理范围。                                 | 2    | S24 L253                             |

| ID   | Part of speech   | Tags                                  | Example                                                    |
| :--- | :--------------- | :------------------------------------ | :--------------------------------------------------------- |
| N01  | verb             | tech, programming, verb               | Refactor the parser without changing its output.           |
| N02  | adjective        | general, adjective                    | The description is too abstract to explain the fix.        |
| N03  | noun             | tech, noun                            | Verify the integrity of the downloaded archive.            |
| N04  | noun             | tech, noun                            | File fragmentation can slow down reads on a spinning disk. |
| N05  | noun             | tech, ui, noun                        | Choose an icon for the folder.                             |
| N06  | noun             | tech, noun                            | The webhook notifies us when a build fails.                |
| N07  | noun             | tech, frontend, noun                  | Update the manifest when an asset changes.                 |
| N08  | noun             | general, noun                         | Check the replacement text before saving.                  |
| N09  | noun             | tech, programming, noun               | The next step reads from the stream.                       |
| N10  | noun phrase      | tech, programming, phrase             | The first capture group contains the file name.            |
| N11  | noun phrase      | tech, javascript, programming, phrase | Use a template literal to insert the base URL.             |
| N12  | noun             | tech, noun                            | Read the warning before continuing.                        |
| N13  | noun             | tech, noun                            | The default is a local installation.                       |
| N14  | adverbial phrase | tech, phrase                          | The tool saves a local copy by default.                    |
| N15  | phrasal verb     | general, phrase                       | The result depends on the order of the checks.             |
| N16  | phrasal verb     | tech, phrase                          | Back up the database before reinstalling the app.          |
| N17  | noun             | tech, programming, noun               | The client connects through a Unix socket.                 |
| N18  | noun             | general, noun                         | A missing slash is a common pitfall.                       |
| N19  | noun phrase      | tech, phrase                          | The server returns the logo as a static file.              |
| N20  | adjective        | tech, adjective                       | Keep sensitive files outside the public directory.         |
| N21  | noun             | tech, frontend, noun                  | The browser downloads the main bundle first.               |
| N22  | noun             | tech, programming, noun               | Remove the suffix after the last matching item.            |
| N23  | phrasal verb     | general, phrase                       | Does the check account for empty input?                    |

### Notes and pronunciation

Use a literal Notes block. Put any hint first, then the learning paragraph, source groups, pronunciation marker and a final `--- References ---` section separated by a blank line. The blocks below give the exact additions around those source groups. Apply [Notes references](ENTRY_SCHEMA.md#notes-references) and [partial hints](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan). For rows with one verified reading use it in `pronunciation`. Omit that field for hints and unresolved readings.

Whole-expression lookups used lowercase forms in the collection, Oxford and Cambridge. None of the seven phrases had a confirmed complete transcription for this use. Dictionary pages for phrasal verbs can display the head verb alone. The hints use separately verified US forms. For N11, the existing noun literal has no cited reading on its card and the standalone adjective is a different sense. For N23, the available full US transcription under account for did not clearly establish the intended sense. Use the weak form of for in the hint.

The dictionary references support pronunciation. Technical senses follow the cited archive passages. For example, suffix extends the idea of an ending to an ordered sequence, and bundle describes a group of modules packaged together.

#### N01 · refactor · Reading pending

```text
提交类型指重构。描述变更时如实说明行为影响。

Source: tech/Tech_Disguise-GitHub-PR_20260418_v01.md. Source form: refactor (commit type).
Source: tech/Tech_Disguise-GitHub-PR_20260418_v02.md.
Source: tech/tech-gulp-20260801.md.
Source: tech/tech-react-20261014.md.
```

#### N02 · abstract · `/ˈæbstrækt/`

```text
这里修饰描述的概括程度。

Source: tech/Tech_Disguise-GitHub-PR_20260418_v02.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · abstract adjective | https://www.oxfordlearnersdictionaries.com/us/definition/english/abstract_1 | US, accessed 2026-12-27
```

#### N03 · integrity · `/ɪnˈteɡrəti/`

```text
文件大小相同仍可能内容不同。

Source: tech/Tech_Windows_20260423_v01.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · integrity noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/integrity | US, accessed 2026-12-27
```

#### N04 · fragmentation · `/ˌfræɡmenˈteɪʃn/`

```text
碎片化本身并不表示文件损坏。

Source: tech/Tech_Windows_20260423_v01.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · fragmentation noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/fragmentation | US, accessed 2026-12-27
```

#### N05 · icon · `/ˈaɪkɑːn/`

```text
Source: tech/Tech_Windows_20260423_v02.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · icon noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/icon | US, accessed 2026-12-27
```

#### N06 · webhook · Reading pending

```text
接收请求的网址叫 endpoint。事件通知可以省去反复轮询。

Source: tech/tech-frontend-20260711_v01.md.
```

#### N07 · asset · `/ˈæs.et/`

```text
此处强调项目使用的文件。

Source: tech/tech-frontend-20260715_v02.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary · asset noun | https://dictionary.cambridge.org/dictionary/english/asset | US, accessed 2026-12-27
```

#### N08 · replacement · `/rɪˈpleɪsmənt/`

```text
Source: tech/tech-gulp-20260423_v01.md.
Source: tech/tech-gulp-20260801.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · replacement noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/replacement | US, accessed 2026-12-27
```

#### N09 · stream · `/striːm/`

```text
示例中的变量承载文件流，学习目标是数据的传递方式。

Source: tech/tech-gulp-20260423_v01.md. Source form: stream (variable in a Gulp pipeline).
Source: tech/tech-gulp-20260801.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · stream noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/stream_1 | US, accessed 2026-12-27
```

#### N10 · capture group · Notes hint

```text
发音提示：capture /ˈkæptʃər/ [1]；group /ɡruːp/ [2]

替换字符串里的 $1 引用第一个捕获组。也常写作 capturing group。

Source: tech/tech-gulp-20260801.md. Source form: regex capture group.

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · capture noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/capture_2 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · group noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/group_1 | US, accessed 2026-12-27
```

#### N11 · template literal · Notes hint

```text
发音提示：template /ˈtemplət/ [1]；literal —

源例中，模板插值使用 ${...}。单独的 $1 留给后续正则替换步骤处理。

Source: tech/tech-gulp-20260801.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · template noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/template | US, accessed 2026-12-27
```

#### N12 · warning · `/ˈwɔːrnɪŋ/`

```text
隐藏提示不会消除它指出的兼容性问题。

Source: tech/tech-macos-20260801_v01.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · warning noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/warning_1 | US, accessed 2026-12-27
```

#### N13 · default · `/dɪˈfɔːlt/`

```text
用户可以显式指定其他选项。

Source: tech/tech-macos-20260801_v02.md.
Source: tech/tech-frontend-20260715_v02.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · default noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/default_1 | US, accessed 2026-12-27
```

#### N14 · by default · Notes hint

```text
发音提示：by /baɪ/ [1]；default /dɪˈfɔːlt/ [2]

Source: tech/tech-macos-20260801_v02.md.
Source: tech/tech-frontend-20260715_v02.md.

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · by preposition | https://www.oxfordlearnersdictionaries.com/us/definition/english/by_1 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · default noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/default_1 | US, accessed 2026-12-27
```

#### N15 · depend on · Notes hint

```text
发音提示：depend /dɪˈpend/ [1]；on /ɑːn/ [2]

Source: tech/tech-typescript-20261024.md.
Source: tech/tech-frontend-20260715_v02.md.

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · depend verb | https://www.oxfordlearnersdictionaries.com/us/definition/english/depend | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · on preposition | https://www.oxfordlearnersdictionaries.com/us/definition/english/on_1 | US, accessed 2026-12-27
```

#### N16 · back up · Notes hint

```text
发音提示：back /bæk/ [1]；up /ʌp/ [2]

动词短语分写。作名词时可说 a backup。

Source: tech/tech-macos-20260801_v03.md.

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · back verb | https://www.oxfordlearnersdictionaries.com/us/definition/english/back_4 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · up adverb | https://www.oxfordlearnersdictionaries.com/us/definition/english/up_1 | US, accessed 2026-12-27
```

#### N17 · socket · `/ˈsɑkɪt/`

```text
本地进程也能通过套接字通信。

Source: tech/tech-macos-20260801_v03.md.

Pronunciation source: [1]

--- References ---
[1] Wiktionary · socket (English noun, computing) | https://en.wiktionary.org/wiki/socket | US, accessed 2026-12-27
```

#### N18 · pitfall · `/ˈpɪtfɔːl/`

```text
Source: tech/tech-nginx-20260503_v01.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · pitfall noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/pitfall | US, accessed 2026-12-27
```

#### N19 · static file · Notes hint

```text
发音提示：static /ˈstætɪk/ [1]；file /faɪl/ [2]

静态描述请求时的提供方式。部署时仍可更新文件。

Source: tech/tech-nginx-20260503_v01.md.

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · static adjective | https://www.oxfordlearnersdictionaries.com/us/definition/english/static_1 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · file noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/file_1 | US, accessed 2026-12-27
```

#### N20 · sensitive · `/ˈsɛn.sɪt.ɪv/`

```text
Source: tech/tech-nginx-20260801.md.

Pronunciation source: [1]

--- References ---
[1] Wiktionary · sensitive (English adjective, confidential) | https://en.wiktionary.org/wiki/sensitive | US, accessed 2026-12-27
```

#### N21 · bundle · `/ˈbʌndl/`

```text
一次构建可以产生多个 bundle。

Source: tech/tech-react-20261015.md. Source form: Bundles.
Source: tech/tech-typescript-20261023.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · bundle noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/bundle_1 | US, accessed 2026-12-27
```

#### N22 · suffix · `/ˈsʌfɪks/`

```text
例如序列 A、B、C 中，B、C 构成后缀，单独的 B 不构成后缀。

Source: tech/tech-typescript-20261024.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · suffix noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/suffix | US, accessed 2026-12-27
```

#### N23 · account for · Notes hint

```text
发音提示：account /əˈkaʊnt/ [1]；for /fər/ [2]

代码审查中常用来询问是否考虑到某种情形。

Source: tech/tech-typescript-20261026.md. Source form: account for these assertion wrappers.

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · account verb | https://www.oxfordlearnersdictionaries.com/us/definition/english/account_2 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · for preposition | https://www.oxfordlearnersdictionaries.com/us/definition/english/for_1 | US, accessed 2026-12-27
```

## Existing entries

Keep all existing meanings, examples, dates, pronunciation fields, recordings, tags, prerequisites and stable IDs. Use the current filename even when it differs from the ID. R15 is stored in [upstream.yml](../entries/upstream.yml).

| ID   | Stable ID                | Word              | Current meaning                                             | Evidence         | Decision     |
| :--- | :----------------------- | :---------------- | :---------------------------------------------------------- | :--------------- | :----------- |
| R01  | `scope-workflow`         | scope             | 工作范围                                                    | S08 L294         | Reuse        |
| R02  | `verify-general`         | verify            | 核实，确认信息是否真实或结果是否正确。                      | S03 L15          | Reuse        |
| R03  | `collision-tech`         | collision         | 表示冲突                                                    | S05 L250         | Update Notes |
| R04  | `manifest-tech`          | manifest          | 清单文件                                                    | S06 L126         | Reuse        |
| R05  | `literal-programming`    | literal           | 字面量                                                      | S08 L153         | Reuse        |
| R06  | `literal-text`           | literal           | 按原样解释的；字面的                                        | S08 L153         | Reuse        |
| R07  | `suppress-tech`          | suppress          | 抑制，阻止某条信息显示或发出。                              | S09 L40          | Reuse        |
| R08  | `cache-tech`             | cache             | 缓存；暂存数据或计算结果以供后续复用的机制。                | S10 L14          | Reuse        |
| R09  | `dependency-go`          | dependency        | 依赖，项目需要使用的其他软件组件                            | S10 L13          | Reuse        |
| R10  | `compatibility-tech`     | compatibility     | 兼容性，不同系统或版本能按要求配合使用的性质。              | S11 L89          | Reuse        |
| R11  | `legacy-tech`            | legacy            | 旧版的；历史遗留的                                          | S11 L82          | Reuse        |
| R12  | `alias-nginx`            | alias             | 别名指令；在此前缀位置中将匹配到的 URI 前缀替换为指定路径。 | S12 L8           | Reuse        |
| R13  | `fixture-tech`           | fixture           | 测试或演示样例                                              | S14 L90          | Reuse        |
| R14  | `reproduce-tech`         | reproduce         | 复现                                                        | S14 L46          | Reuse        |
| R15  | `upstream-git`           | upstream          | 上游的                                                      | S15 L24          | Reuse        |
| R16  | `stale-tech`             | stale             | 过时的；未更新的                                            | S15 L262         | Reuse        |
| R17  | `source-map-tech`        | source map        | 源码映射                                                    | S16 L237         | Reuse        |
| R18  | `regression-test-tech`   | regression test   | 回归测试                                                    | S16 L655         | Reuse        |
| R19  | `prefilter-tech`         | prefilter         | 预筛选器                                                    | S17 L17          | Reuse        |
| R20  | `directive-tech`         | directive         | 指令                                                        | S17 L6           | Reuse        |
| R21  | `identifier-tech`        | identifier        | 标识符                                                      | S18 L8           | Reuse        |
| R22  | `diagnostic-tech`        | diagnostic        | 诊断信息                                                    | S19 L91, S23 L77 | Reuse        |
| R23  | `byte-offset-tech`       | byte offset       | 字节偏移                                                    | S19 L95          | Reuse        |
| R24  | `code-unit-tech`         | code unit         | 码元                                                        | S19 L148         | Reuse        |
| R25  | `graceful-shutdown-tech` | graceful shutdown | 正常有序关闭                                                | S20 L10          | Reuse        |
| R26  | `exit-status-tech`       | exit status       | 退出状态                                                    | S20 L533         | Update Notes |
| R27  | `traversal-tech`         | traversal         | 遍历                                                        | S22 L132         | Reuse        |
| R28  | `follow-up-workflow`     | follow-up         | 对先前事项的后续行动。                                      | S23 L30          | Reuse        |
| R29  | `type-assertion-tech`    | type assertion    | 类型断言                                                    | S24 L32          | Reuse        |
| R30  | `assignment-target-tech` | assignment target | 赋值目标                                                    | S24 L32          | Reuse        |
| R31  | `disclosure-workflow`    | disclosure        | 披露说明                                                    | S24 L543         | Reuse        |
| R32  | `coerce-tech`            | coerce            | 转换类型                                                    | S25 L38          | Reuse        |

### Exact updates

Convert the two scalar Notes values to literal blocks. Add the paragraph before the old provenance, retain the entire old line, then append the new source as a separate group. The following blocks show the two additions per card in order.

**R03 · collision-tech**

```text
把不同的消息都简化成同一个符号时，去重逻辑可能把第二条新消息当成重复内容。这就是表示冲突。

Source: tech/tech-frontend-20260711_v01.md.
```

**R26 · exit-status-tech**

```text
复现脚本可以启动另一个进程。报告退出状态时要说明观察的是脚本本身还是它启动的服务器，两者可能不同。

Source: tech/tech-typescript-20261021.md.
```

## Grouping and boundaries

- Introduce N13 `default-setting` before N14 `by-default-general`. The noun names the setting and the phrase describes what happens without an override. N13 is an editorial component drawn from the attested phrase. Do not present a standalone noun quotation.
- Use R05 `literal-programming` before N11 `template-literal-javascript`. R06 `literal-text` already covers the adjective in the same passage. Only N14 and N11 gain a one-element `prerequisites` list. These edges order introductions without checking mastery.
- N01 groups the commit type and the noun with the action explicitly used in S15. S01 and S02 provide terminology only. Discard advice about obscuring the substance of changes. N09 comes from a variable whose repeated use with pipe demonstrates a transferable concept. Omit the identifier spelling as an independent programming lesson.
- Keep capture group and template literal intact. S08 distinguishes substitution stages. The [MDN capturing group reference](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Regular_expressions/Capturing_group) supports the group terminology. File, static, template, group and capture do not need additional standalone cards in this batch. Treat Unix socket as an application of socket. Keep bundles, assets, dependencies and diagnostics under their singular forms. Group coercion with R32, which already names the related noun.
- Use S10 and S11 for local setup language. Exclude machine settings, exact versions, credentials, destructive cleanup recipes and personal paths. Skip opaque symbols, command flags, PR numbers, incidental examples, repeated prompts and commit hashes. Historical CI passes, failures and pending reviews stay historical. S14–S25 frequently recap earlier work. Reuse fixture, stale, prefilter, diagnostics, regression tests and type assertions once each. S19's byte offset and code unit already have a direct association.
- No runnable example is proposed. The distinction in N11 fits in prose. Avoid copying partial scripts and implementation-specific workarounds into Example TTS. No separate etymology, word formation or mnemonic edits are proposed. A useful contrast for recall is the two substitution stages already drafted in N11.
- No Tears of the Kingdom material was supplied. All 55 outcomes are gameplay-inapplicable (0 added, 0 gameplay claims reused, 55 inapplicable, 0 deferred). R14 has a Zelda tag but S14 uses reproduce for debugging. Leave its Notes intact.

## Separate relationship approval

These four optional pairs were checked in both directions. Each includes a new ID. If explicitly approved, declare the pair once on the left. Existing comparison-only IDs are outside the import totals. No mnemonic approval is implied.

1. `integrity-data` **integrity** (数据完整性) ↔ `integrity-general` **integrity** (正直、诚信). Distinguish file integrity from personal integrity. The same spelling could lead a learner to translate a file check as an ethical judgment.
2. `asset-frontend` **asset** (前端资源文件) ↔ `asset-finance` **asset** (具有经济价值的资产). A build manifest and a balance sheet use different senses. An asset filename does not describe an investment.
3. `stream-tech` **stream** (数据流) ↔ `steam-cooking` **steam** (蒸食物). Listen for /r/ after /t/ in stream. US /striːm/ in [Oxford, stream noun](https://www.oxfordlearnersdictionaries.com/us/definition/english/stream_1) versus US /stiːm/ in [Oxford, steam verb](https://www.oxfordlearnersdictionaries.com/us/definition/english/steam_3), accessed 2026-12-27. The existing cooking card retains its transcription and gameplay. This is a listening suggestion, with no evidence of a user pronunciation error.
4. `back-up-data` **back up** (备份以便恢复) ↔ `cache-tech` **cache** (缓存，暂存数据以供复用). Both can involve extra copies. Reusable cache contents do not guarantee recoverability. Keep the verb and noun roles clear.

## Evidence limits and open decisions

- N01 has a [programming definition](https://en.wiktionary.org/wiki/refactor) but no verified US or UK transcription from the checked headword pages. N06 has an [unlabelled English reading](https://en.wiktionary.org/wiki/webhook). Neither supports an accent-specific entry here. Leave both readings absent. No inferred compound pronunciation or audio substitution. The 23 new targets have 14 full readings, 7 partial hints and 2 unresolved readings.
- S05 describes forwarding messages to a webhook API. The example is a proposed application of the [event notification concept](https://docs.github.com/en/webhooks/about-webhooks). It makes no claim about a deployed service. S22 supplies the sequence sense of suffix. The [computing entry](https://en.wiktionary.org/wiki/suffix) illustrates the ending of a string.
- Prior local citations outside the supplied directory remain unverified and unchanged. R03 cites `reports/react-candidates.md` and R26 cites `typescript/typescript-1.md`. The short `AGENTS.md` citation on R31 is ambiguous. Do not resolve it to this checkout. Other existing historical citations are outside this inventory.
- The approval covered content and all four relationship numbers. Audio requires a separate request.

## Approved implementation procedure

1. Recheck [project instructions](../AGENTS.md), [the entry workflow](ADD_VOCABULARY_DURING_WORK.md), [schema](ENTRY_SCHEMA.md), [learning order](LEARNING_ORDER.md), [maintenance prompts](MAINTENANCE.prompt.md) and [commands](../README.md). Recheck Git status, IDs and filenames. Snapshot original entry bytes and media hashes and build a baseline export. Preserve unrelated changes. Resolve the two expected repeated English spellings, integrity and asset, by meaning.
2. Apply only approved rows. Preserve older dates, IPA, audio, examples, learning metadata and existing associations. Check that no prerequisite cycle or duplicate undirected pair was introduced. Do not generate media, modify tooling or edit dist manually.
3. Run these commands from the repository root only after approval. Use a scratch directory for the export copy.

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
scratch=$(mktemp -d)
cp dist/vocabulary.tsv "$scratch/first.tsv"
go run scripts/build/main.go
cmp "$scratch/first.tsv" dist/vocabulary.tsv
git diff --check
```

4. Inspect untracked YAML separately. Compare source bytes and media hashes with the baseline. Check each changed row by stable ID in the 19-column TSV. Verify reference order, escaped text, blank Pronunciation on hints, Example TTS separation and unchanged audio. Expect two existing Notes changes if both updates are approved. Allow derived StudyOrder changes throughout and RelatedWords changes only at approved endpoints. Verify both prerequisite ranks and reciprocal display of approved relationships. Report warnings, differences and untested live playback. Leave staging, commits, pushes and Anki to the user.
