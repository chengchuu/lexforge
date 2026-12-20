# English vocabulary from pull requests and investigations

**Approved and implemented on December 20, 2026.** The user approved all four card groups, both memory aids and all seven associations. The December 19 collection covers the local `server/docs/PR` tree. The additional path and audio option were placeholders. No second directory or audio generation was in scope.

The most useful additions concern how to assess evidence, describe a review decision and distinguish Git and compiler concepts. For example, a reviewer can address a concern without resolving it, and a hot path may still be slow.

## Decisions and counts

The four approved groups below contain one new English card per code. The original planning baseline and drafts are preserved for comparison. See the [implementation results](#implementation-results).

- [A — Triage and communication](#triage-and-communication) covers A01–A15, 15 cards.
- [B — Evidence and testing](#evidence-and-testing) covers B01–B18, 18 cards.
- [C — Git and pull requests](#git-and-pull-requests) covers C01–C08, 8 cards.
- [D — Compiler and runtime behavior](#compiler-and-runtime-behavior) covers D01–D11, 11 cards.
- [Memory aids](#memory-aids) M01–M02 and [associations](#associations) L01–L07 were approved and applied. Neither changed the meaning of an existing card.

LexForge was clean at `a01f8a4a`. The YAML inventory contained 3,148 distinct stable IDs, 2,765 English and 383 Japanese. The source checkout was at `d55c98ae` with no pending changes under `docs/PR`. The requested plan path was unused. Both revisions were unchanged at implementation. The plan was the only untracked file before the import.

- **73 files** included 71 readable Markdown documents and two excluded media files. The [inventory](#source-inventory) accounts for every file.
- **164 selected source mappings** include 52 new targets, 102 existing targets and ten additional occurrences mapped to those same targets. This counts selected passages, including useful components within longer expressions. Repeated uses beyond those selected are outside the count.
- **157 unique learning targets** include 52 new cards and 105 [unchanged cards](#reuse-without-edits). Three of the 105 are supporting foundations only. No existing entry needs an update. No new card is solely an inferred component. Three independently attested new targets also serve as prerequisites. The optional listening contrast uses one additional existing neighbor outside the import count.
- **25 direct prerequisite links** affect 22 new cards. **37 whole readings** include 36 US forms and one labeled UK fallback. Ten more cards have component hints. Five have neither. All 52 additions would bring the collection to 3,200 entries, including 2,817 English entries, if the baseline holds.
- **Seven optional pairs** use six new declaration endpoints, 13 unique endpoints in total and 14 directed displays. Two fields on two of the new cards are optional memory aids. These counts overlap the card totals.

## How to read the drafts

Follow the [entry schema](ENTRY_SCHEMA.md), [entry workflow](ADD_VOCABULARY_DURING_WORK.md#choose-a-learning-target) and [learning order](LEARNING_ORDER.md#model). All A–D rows are **new**. The filename for every row is `entries/<stable-id>.yml`. Use `language: en` and set the quoted `added_on` to the first actual collection day, for example `added_on: "2026-12-20"` if added that day. Never backdate from a PR or filename. Keep existing dates.

The first table in each group gives the exact headword, part of speech, meaning and primary location. The second gives the English example, learning_priority, tags and direct prerequisites. Priority 1 marks foundations, 2 marks applied vocabulary and 3 marks specialized material. Space-separated tags and IDs represent YAML lists. Omit empty fields shown as —. The example sentences are new practice material. The [Notes drafts](#notes-drafts) preserve the source forms and document each reading. Source locations use the document number and one-based line in the supplied snapshot. Keep those numbers out of cards.

These are English vocabulary cards drawn from project writing. No Zelda gameplay, code snippets, badges, recordings or images are proposed. The programming examples describe behavior in prose. No source commands, workflow instructions, reviewer statistics, issue states, benchmarks or historical test results become current claims.

## Triage and communication

| Code | Stable ID                   | Word             | Part of speech | Meaning                                          | Source   |
| :--- | :-------------------------- | :--------------- | :------------- | :----------------------------------------------- | :------- |
| A01  | `issue-workflow`            | issue            | noun           | 待跟踪的问题或任务。                             | S07 L3   |
| A02  | `backlog-workflow`          | backlog          | noun           | 积压的待办工作。                                 | S50 L11  |
| A03  | `contributor-workflow`      | contributor      | noun           | 贡献者，为共同项目提供代码、文档或其他成果的人。 | S56 L3   |
| A04  | `maintainer-workflow`       | maintainer       | noun           | 维护者，持续负责项目或某个模块日常维护的人。     | S05 L7   |
| A05  | `feedback-communication`    | feedback         | noun           | 反馈意见，帮助判断工作效果或改进做法的信息。     | S05 L6   |
| A06  | `address-workflow`          | address          | verb           | 着手处理某个问题或回应某项关切。                 | S42 L135 |
| A07  | `screen-workflow`           | screen           | verb           | 按条件初步筛选。                                 | S53 L9   |
| A08  | `shortlist-workflow`        | shortlist        | noun           | 入围名单，从较长名单中筛选出的少数候选项。       | S53 L9   |
| A09  | `take-on-workflow`          | take on          | phrasal verb   | 接手任务或承担责任。                             | S56 L3   |
| A10  | `narrow-general`            | narrow           | verb           | 缩小范围或限制适用条件。                         | S19 L43  |
| A11  | `out-of-scope-workflow`     | out of scope     | phrase         | 超出本次任务约定的范围。                         | S07 L157 |
| A12  | `unrelated-general`         | unrelated        | adjective      | 无关的，没有联系的。                             | S01 L27  |
| A13  | `follow-up-workflow`        | follow-up        | noun           | 对先前事项的后续行动。                           | S68 L29  |
| A14  | `work-in-progress-workflow` | work in progress | noun phrase    | 仍在进行、尚未完成的工作或作品。                 | S69 L16  |
| A15  | `supersede-workflow`        | supersede        | verb           | 取代旧的方案、版本或记录。                       | S07 L124 |

| Code | Example                                               | Priority | Tags                         | Prerequisites    |
| :--- | :---------------------------------------------------- | :------- | :--------------------------- | :--------------- |
| A01  | Open an issue to track the missing tests.             | 1        | tech devops noun             | —                |
| A02  | We picked a bug from the backlog.                     | 2        | tech devops noun             | —                |
| A03  | A contributor added a test for the crash.             | 1        | tech documentation noun      | —                |
| A04  | Ask the maintainer which versions to test.            | 2        | tech devops noun             | maintain-general |
| A05  | Thanks for the feedback on my patch.                  | 1        | general communication noun   | —                |
| A06  | This patch addresses only the first issue.            | 1        | general communication verb   | —                |
| A07  | Screen the issues before choosing one to investigate. | 2        | general devops verb          | —                |
| A08  | Only two issues made the shortlist.                   | 2        | general devops noun          | —                |
| A09  | Can you take on this issue?                           | 1        | general communication phrase | —                |
| A10  | Narrow the search to open issues.                     | 1        | general verb                 | —                |
| A11  | Changes to the parser are out of scope.               | 2        | tech devops phrase           | scope-workflow   |
| A12  | Leave unrelated files alone.                          | 1        | general adjective            | —                |
| A13  | I left the cleanup for a follow-up.                   | 2        | general communication noun   | —                |
| A14  | The draft is still a work in progress.                | 2        | general communication phrase | progress-general |
| A15  | The new proposal supersedes the earlier draft.        | 2        | general documentation verb   | —                |

## Evidence and testing

| Code | Stable ID               | Word          | Part of speech | Meaning                                                    | Source  |
| :--- | :---------------------- | :------------ | :------------- | :--------------------------------------------------------- | :------ |
| B01  | `plausible-general`     | plausible     | adjective      | 看似合理、值得相信的。                                     | S07 L29 |
| B02  | `symptom-general`       | symptom       | noun           | 症状或表象，提示背后可能有更深层的问题。                   | S49 L35 |
| B03  | `observable-general`    | observable    | adjective      | 可以观察到的。                                             | S48 L35 |
| B04  | `misleading-general`    | misleading    | adjective      | 容易使人得出错误结论的。                                   | S32 L16 |
| B05  | `faulty-general`        | faulty        | adjective      | 有缺陷或有错误的。                                         | S54 L3  |
| B06  | `intermittent-general`  | intermittent  | adjective      | 间歇性的，时有时无的。                                     | S62 L3  |
| B07  | `consecutive-general`   | consecutive   | adjective      | 连续的，中间没有间隔的。                                   | S31 L24 |
| B08  | `one-off-general`       | one-off       | adjective      | 一次性的，仅为某次需要安排的。                             | S49 L34 |
| B09  | `diverge-general`       | diverge       | verb           | 出现分歧或差异，逐渐偏离。                                 | S49 L38 |
| B10  | `reconsider-general`    | reconsider    | verb           | 重新考虑先前的决定或看法。                                 | S53 L3  |
| B11  | `unresolved-general`    | unresolved    | adjective      | 尚未解决或没有定论的。                                     | S01 L90 |
| B12  | `isolate-general`       | isolate       | verb           | 把某物从其他事物中分离出来。                               | S36 L8  |
| B13  | `in-isolation-general`  | in isolation  | phrase         | 单独地，脱离其他因素或上下文。                             | S42 L87 |
| B14  | `regardless-of-general` | regardless of | preposition    | 不论，不受某个条件影响。                                   | S07 L79 |
| B15  | `compatibility-tech`    | compatibility | noun           | 兼容性，不同系统或版本能按要求配合使用的性质。             | S57 L3  |
| B16  | `reproduction-testing`  | reproduction  | noun           | 复现，按照一定条件重现问题的过程，也可指能重现问题的示例。 | S64 L22 |
| B17  | `rerun-testing`         | rerun         | verb           | 重新运行已经执行过的程序或测试。                           | S07 L43 |
| B18  | `smoke-test-tech`       | smoke test    | noun           | 冒烟测试，在深入测试前快速检查基本功能能否运行。           | S68 L27 |

| Code | Example                                                     | Priority | Tags                     | Prerequisites                       |
| :--- | :---------------------------------------------------------- | :------- | :----------------------- | :---------------------------------- |
| B01  | The explanation sounds plausible, but we still need a test. | 1        | general adjective        | —                                   |
| B02  | The crash was a symptom of a larger problem.                | 1        | general noun             | —                                   |
| B03  | The change has no observable effect on the output.          | 2        | general adjective        | —                                   |
| B04  | The error message is misleading.                            | 1        | general adjective        | —                                   |
| B05  | A faulty test can hide a real bug.                          | 1        | general adjective        | —                                   |
| B06  | An intermittent failure can be hard to reproduce.           | 2        | general adjective        | —                                   |
| B07  | The test passed on three consecutive runs.                  | 1        | general adjective        | —                                   |
| B08  | We wrote a one-off script to compare the files.             | 2        | general adjective        | —                                   |
| B09  | The two implementations diverge on empty input.             | 2        | general verb             | —                                   |
| B10  | Reconsider the patch if the bug returns.                    | 2        | general verb             | prefix-re-again                     |
| B11  | One question remains unresolved.                            | 1        | general adjective        | prefix-un-negative resolve-workflow |
| B12  | Isolate each document's results to avoid mixing them up.    | 2        | general verb             | —                                   |
| B13  | The test passes in isolation but fails in the full suite.   | 2        | general phrase           | isolate-general                     |
| B14  | Keep the test regardless of the final patch size.           | 1        | general phrase           | —                                   |
| B15  | Check compatibility with older clients.                     | 2        | tech programming noun    | —                                   |
| B16  | The issue includes a minimal reproduction.                  | 2        | tech testing noun        | reproduce-tech                      |
| B17  | Rerun the test after the fix.                               | 1        | tech testing verb        | prefix-re-again                     |
| B18  | The smoke test checks that the app starts.                  | 2        | tech testing noun phrase | test-tech                           |

## Git and pull requests

| Code | Stable ID            | Word           | Part of speech | Meaning                                                          | Source  |
| :--- | :------------------- | :------------- | :------------- | :--------------------------------------------------------------- | :------ |
| C01  | `worktree-git`       | worktree       | noun           | Git 工作树，供检出和编辑文件的目录及其相关仓库状态。             | S04 L10 |
| C02  | `fork-git`           | fork           | noun           | 从另一个仓库派生、保留上游关系的独立仓库。                       | S04 L29 |
| C03  | `fetch-git`          | fetch          | verb           | 从另一个 Git 仓库取回对象，并按配置或参数更新相应引用。          | S07 L27 |
| C04  | `pull-request-git`   | pull request   | noun phrase    | 拉取请求，提出将一条分支上的改动合入目标分支，供他人讨论和审查。 | S19 L3  |
| C05  | `base-branch-git`    | base branch    | noun phrase    | 目标分支，拉取请求合并时接收改动的分支。                         | S05 L38 |
| C06  | `merge-base-git`     | merge base     | noun phrase    | 合并基点，Git 为两个提交选出的最佳共同祖先。                     | S07 L67 |
| C07  | `merge-conflict-git` | merge conflict | noun phrase    | 合并冲突，Git 无法自动协调两边改动、需要人决定如何合并的情况。   | S05 L49 |
| C08  | `reviewer-workflow`  | reviewer       | noun           | 审阅者，检查他人提交的内容并给出意见的人。                       | S06 L55 |

| Code | Example                                                 | Priority | Tags             | Prerequisites        |
| :--- | :------------------------------------------------------ | :------- | :--------------- | :------------------- |
| C01  | Use a second worktree to test the patch.                | 2        | tech git noun    | repository-git       |
| C02  | Push the branch to your fork.                           | 2        | tech git noun    | repository-git       |
| C03  | Fetch the latest changes before comparing the branches. | 2        | tech git verb    | repository-git       |
| C04  | Open a pull request for the fix.                        | 2        | tech git phrase  | branch-git           |
| C05  | Check the base branch before opening the pull request.  | 2        | tech git phrase  | branch-git           |
| C06  | Compare the branch tip with the merge base.             | 3        | tech git phrase  | commit-git merge-git |
| C07  | Resolve the merge conflict before running the tests.    | 2        | tech git phrase  | merge-git            |
| C08  | The reviewer asked for a smaller test case.             | 1        | tech devops noun | review-workflow      |

## Compiler and runtime behavior

| Code | Stable ID               | Word      | Part of speech | Meaning                                                                     | Source  |
| :--- | :---------------------- | :-------- | :------------- | :-------------------------------------------------------------------------- | :------ |
| D01  | `parser-tech`           | parser    | noun           | 语法分析器，根据语法规则识别输入结构的程序或模块。                          | S70 L24 |
| D02  | `lookahead-compiler`    | lookahead | noun           | 向前查看，解析时先查看后续输入，再决定当前采用哪条语法规则。                | S49 L38 |
| D03  | `shadow-programming`    | shadow    | verb           | 遮蔽，内层同名声明使当前作用域中的名字指向内层绑定。                        | S34 L8  |
| D04  | `suppress-tech`         | suppress  | verb           | 抑制，阻止某条信息显示或发出。                                              | S55 L13 |
| D05  | `exception-programming` | exception | noun           | 异常，程序执行时打断正常流程、可以由异常处理机制捕获的情况。                | S12 L72 |
| D06  | `throw-programming`     | throw     | verb           | 抛出异常，中断当前正常执行流程并转向异常处理。                              | S12 L25 |
| D07  | `iterator-programming`  | iterator  | noun           | 迭代器，逐次给出遍历结果并指示遍历是否结束的对象。                          | S58 L3  |
| D08  | `return-programming`    | return    | noun           | 返回，函数把控制权交还给调用方的动作。                                      | S34 L22 |
| D09  | `cache-hit-tech`        | cache hit | noun phrase    | 缓存命中，查找时在缓存中找到可复用的结果。                                  | S39 L18 |
| D10  | `hot-path-tech`         | hot path  | noun phrase    | 热点路径，程序频繁执行、对总耗时影响较大的代码路径。                        | S48 L36 |
| D11  | `receiver-javascript`   | receiver  | noun           | JavaScript 方法调用中的接收者，即调用普通未绑定方法时为 this 提供值的对象。 | S39 L8  |

| Code | Example                                                 | Priority | Tags                             | Prerequisites              |
| :--- | :------------------------------------------------------ | :------- | :------------------------------- | :------------------------- |
| D01  | The parser reads the closing tag as text.               | 2        | tech compiler noun               | syntax-tech                |
| D02  | The parser uses lookahead to distinguish the two forms. | 3        | tech compiler noun               | parser-tech                |
| D03  | A local variable can shadow an outer binding.           | 3        | tech compiler verb               | scope-lexical binding-tech |
| D04  | Suppress only the expected warning.                     | 2        | tech compiler verb               | —                          |
| D05  | The handler catches the exception.                      | 2        | tech programming noun            | —                          |
| D06  | The function can throw an exception.                    | 2        | tech programming verb            | exception-programming      |
| D07  | The iterator returns one result at a time.              | 3        | tech programming noun            | —                          |
| D08  | An early return can simplify a long function.           | 2        | tech programming noun            | —                          |
| D09  | A cache hit lets us reuse the previous result.          | 2        | tech programming phrase          | cache-tech                 |
| D10  | Measure the hot path before adding another check.       | 3        | tech compiler phrase             | —                          |
| D11  | The method reads the label from its receiver.           | 3        | tech javascript programming noun | —                          |

## Reuse without edits

Keep these IDs, meanings, examples, existing citations, dates, tags, audio and learning metadata intact. The last two columns identify evidence in this batch, not proposed changes to Notes. R036–R038 explain other cards without claiming independent occurrences. R039 is a component of A14.

| Code | Stable ID                     | Word                 | Current meaning                                                          | Source     | Source wording        |
| :--- | :---------------------------- | :------------------- | :----------------------------------------------------------------------- | :--------- | :-------------------- |
| R001 | `scope-workflow`              | scope                | 工作范围                                                                 | S01 L7     | scope                 |
| R002 | `review-workflow`             | review               | 审查；检查工作内容并给出判断或反馈。                                     | S05 L6     | review                |
| R003 | `approval-workflow`           | approval             | 批准；对某项提议或操作给予同意。                                         | S05 L7     | approval              |
| R004 | `actionable-tech`             | actionable           | 可据以采取行动的                                                         | S46 L12    | actionable            |
| R005 | `outstanding-tech`            | outstanding          | 尚未完成的                                                               | S05 L6     | outstanding           |
| R006 | `candidate-tech`              | candidate            | 候选项                                                                   | S02 L1     | candidates            |
| R007 | `pending-tech`                | pending              | 待处理的；待完成的                                                       | S45 L1     | pending               |
| R008 | `bug-tech`                    | bug                  | 程序缺陷；使软件偏离预期行为的问题。                                     | S53 L3     | bug                   |
| R009 | `patch-tech`                  | patch                | 补丁；用于修正或调整程序的一组改动。                                     | S57 L3     | patch                 |
| R010 | `evidence-tech`               | evidence             | 证据；依据                                                               | S47 L33    | evidence              |
| R011 | `justify-general`             | justify              | 证明合理；提供充分理由                                                   | S47 L33    | justify               |
| R012 | `verify-general`              | verify               | 核实，确认信息是否真实或结果是否正确。                                   | S07 L3     | verify                |
| R013 | `investigation-general`       | investigation        | 调查；为查明情况而搜集和核查信息                                         | S63 L1     | investigation         |
| R014 | `reported-behavior-workflow`  | reported behavior    | 报告中的行为                                                             | S50 L3     | reported behavior     |
| R015 | `reproduce-tech`              | reproduce            | 复现                                                                     | S70 L20    | reproduce             |
| R016 | `test-tech`                   | test                 | 测试；用规定的检查评估软件行为或属性。                                   | S49 L34    | test                  |
| R017 | `regression-test-tech`        | regression test      | 回归测试                                                                 | S31 L24    | regression tests      |
| R018 | `coverage-tech`               | coverage             | 覆盖范围                                                                 | S01 L94    | coverage              |
| R019 | `soundness-type-system`       | soundness            | 健全性；类型检查所接受的程序不会违反该系统承诺的类型安全性质。           | S51 L3     | soundness             |
| R020 | `tradeoff-general`            | tradeoff             | 取舍                                                                     | S51 L3     | tradeoffs             |
| R021 | `correctness-tech`            | correctness          | 正确性                                                                   | S52 L3     | correctness           |
| R022 | `recovery-tech`               | recovery             | 错误后的恢复                                                             | S55 L13    | recovery              |
| R023 | `incomplete-exploration`      | incomplete           | 未完成的；不完整的。                                                     | S62 L3     | incomplete            |
| R024 | `narrowing-typescript`        | narrowing            | 类型收窄，根据检查和控制流缩小可能的类型                                 | S60 L3     | narrowing             |
| R025 | `rule-out-communication`      | rule out             | 排除一种可能性。                                                         | S42 L87    | rule out              |
| R026 | `stale-tech`                  | stale                | 过时的；未更新的                                                         | S23 L18    | stale                 |
| R027 | `isolated-worktree-workflow`  | isolated worktree    | 隔离工作树                                                               | S47 L41    | isolated worktree     |
| R028 | `read-only-workflow`          | read-only            | 只读的                                                                   | S46 L11    | read-only             |
| R029 | `repository-git`              | repository           | 仓库；保存项目文件及其版本历史的集合。                                   | S04 L10    | repository            |
| R030 | `branch-git`                  | branch               | 分支；用于独立推进一条开发历史的引用。                                   | S04 L10    | branch                |
| R031 | `merge-git`                   | merge                | 合并；把不同开发历史的改动整合到一起。                                   | S04 L8     | Merge                 |
| R032 | `commit-git`                  | commit               | 提交；记录一次项目快照，也可指这次记录。                                 | S07 L3     | commits               |
| R033 | `upstream-git`                | upstream             | 上游的                                                                   | S05 L5     | upstream              |
| R034 | `resolve-workflow`            | resolve              | 解决；处理完毕                                                           | S05 L38    | Resolve               |
| R035 | `revision-git`                | revision             | 代码版本；提交版本                                                       | S18 L30    | revision              |
| R036 | `maintain-general`            | maintain             | 维护，使某物持续运作或维持良好状态。                                     | Foundation | —                     |
| R037 | `prefix-re-again`             | re-                  | 表示再次、重新做某事的前缀。                                             | Foundation | —                     |
| R038 | `prefix-un-negative`          | un-                  | 否定前缀，表示不具备某种性质或尚未处于某种状态。                         | Foundation | —                     |
| R039 | `progress-general`            | progress             | 进度；进展。                                                             | S69 L16    | progress              |
| R040 | `typo-general`                | typo                 | 笔误；打字错误                                                           | S08 L10    | typos                 |
| R041 | `wording-general`             | wording              | 措辞                                                                     | S08 L10    | wording               |
| R042 | `clarify-general`             | clarify              | 澄清；说清楚                                                             | S09 L10    | clarify               |
| R043 | `corresponding-general`       | corresponding        | 对应的                                                                   | S09 L10    | corresponding         |
| R044 | `toolchain-tech`              | toolchain            | 工具链                                                                   | S09 L16    | toolchain             |
| R045 | `callback-tech`               | callback             | 回调函数                                                                 | S09 L17    | callback              |
| R046 | `syntax-tech`                 | syntax               | 语法；规定语言符号如何组成合法结构的规则。                               | S10 L2     | syntax                |
| R047 | `variable-go`                 | variable             | 变量，具有类型且可以存储值的位置                                         | S10 L2     | variable              |
| R048 | `compiler-tech`               | compiler             | 编译器；执行程序编译的软件。                                             | S03 L3     | compiler              |
| R049 | `fixture-tech`                | fixture              | 测试或演示样例                                                           | S20 L16    | fixture               |
| R050 | `crash-tech`                  | crash                | 崩溃；程序因故障意外停止或无法继续正常执行。                             | S20 L8     | crash                 |
| R051 | `eligible-tech`               | eligible             | 符合条件的                                                               | S22 L16    | eligible              |
| R052 | `lockfile-tech`               | lockfile             | 依赖锁定文件                                                             | S23 L18    | lockfile              |
| R053 | `prefilter-tech`              | prefilter            | 预筛选器                                                                 | S24 L16    | prefilter             |
| R054 | `dynamic-gating-tech`         | dynamic gating       | 动态条件控制                                                             | S24 L8     | dynamic gating        |
| R055 | `identifier-tech`             | identifier           | 标识符                                                                   | S33 L8     | identifier            |
| R056 | `combining-mark-tech`         | combining mark       | 组合附加符号                                                             | S33 L16    | combining marks       |
| R057 | `diagnostic-tech`             | diagnostic           | 诊断信息                                                                 | S25 L18    | diagnostic            |
| R058 | `misalign-tech`               | misalign             | 使错位；未正确对齐                                                       | S25 L18    | misaligns             |
| R059 | `byte-offset-tech`            | byte offset          | 字节偏移                                                                 | S25 L18    | byte offsets          |
| R060 | `code-unit-tech`              | code unit            | 码元                                                                     | S17 L35    | code units            |
| R061 | `lone-surrogate-tech`         | lone surrogate       | 未配对的代理码元                                                         | S29 L18    | lone surrogate        |
| R062 | `escaped-backslash-tech`      | escaped backslash    | 转义后的反斜杠                                                           | S29 L18    | escaped backslash     |
| R063 | `literal-text`                | literal              | 按原样解释的；字面的                                                     | S35 L1     | literal               |
| R064 | `array-spread-tech`           | array spread         | 数组展开                                                                 | S12 L25    | array spread          |
| R065 | `catch-handler-tech`          | catch handler        | 异常捕获处理器                                                           | S12 L25    | catch handler         |
| R066 | `iterable-tech`               | iterable             | 可迭代的                                                                 | S12 L25    | iterable              |
| R067 | `guard-tech`                  | guard                | 保护性检查或机制                                                         | S13 L1     | guards                |
| R068 | `dispatcher-tech`             | dispatcher           | 分派器                                                                   | S30 L20    | dispatcher            |
| R069 | `counter-tech`                | counter              | 计数器；记录某事件发生次数或累计数量的状态。                             | S14 L60    | counter               |
| R070 | `unregister-tech`             | unregister           | 取消注册                                                                 | S14 L1     | unregister            |
| R071 | `effect-replay-tech`          | effect replay        | 副作用重放                                                               | S31 L18    | effect replay         |
| R072 | `signed-zero-tech`            | signed zero          | 带符号的零                                                               | S27 L8     | signed zero           |
| R073 | `constant-propagation-tech`   | constant propagation | 常量传播                                                                 | S27 L8     | constant propagation  |
| R074 | `code-generation-tech`        | code generation      | 代码生成                                                                 | S27 L8     | code generation       |
| R075 | `structural-check-tech`       | structural check     | 结构检查；此处指按约定比较值及其嵌套结构、报告差异的检查。               | S16 L1     | Structural checks     |
| R076 | `symbol-javascript`           | Symbol               | Symbol；用于表示独一且不可变标识值的 JavaScript 原始类型。               | S40 L18    | Symbol                |
| R077 | `binding-tech`                | binding              | 绑定                                                                     | S34 L18    | binding               |
| R078 | `scope-lexical`               | scope                | 作用域                                                                   | S19 L43    | scope                 |
| R079 | `own-property-javascript`     | own property         | 自有属性；直接属于对象自身、而非从原型链继承的属性。                     | S37 L16    | own property          |
| R080 | `prototype-setter-javascript` | prototype setter     | 原型设置语法；此处指对象字面量中用 __proto__: value 设置原型的特殊写法。 | S37 L16    | prototype setter      |
| R081 | `computed-key-tech`           | computed key         | 计算属性键                                                               | S37 L18    | computed key          |
| R082 | `initializer-tech`            | initializer          | 初始化表达式；在创建或声明值时给出初始值的表达式。                       | S38 L8     | initializer           |
| R083 | `server-rendering-react`      | server rendering     | 服务端渲染，在服务器上将组件输出生成为 HTML                              | S38 L16    | server rendering      |
| R084 | `method-tech`                 | method               | 方法；与对象、类或类型关联、用于执行行为的函数成员。                     | S39 L18    | method                |
| R085 | `cache-tech`                  | cache                | 缓存；暂存数据或计算结果以供后续复用的机制。                             | S39 L18    | cache                 |
| R086 | `fast-path-tech`              | fast path            | 快速处理路径                                                             | S48 L36    | fast path             |
| R087 | `threshold-general`           | threshold            | 阈值；门槛。                                                             | S49 L39    | threshold             |
| R088 | `variance-type-system`        | variance             | 型变；类型参数之间的子类型关系如何影响复合类型之间的关系。               | S63 L11    | variance              |
| R089 | `graceful-shutdown-tech`      | graceful shutdown    | 正常有序关闭                                                             | S64 L8     | graceful LSP shutdown |
| R090 | `exit-status-tech`            | exit status          | 退出状态                                                                 | S64 L8     | exit status           |
| R091 | `declaration-emit-tech`       | declaration emit     | 声明生成                                                                 | S66 L8     | declaration emit      |
| R092 | `heritage-type-tech`          | heritage type        | 继承或实现关系中的类型                                                   | S66 L8     | heritage types        |
| R093 | `inaccessible-tech`           | inaccessible         | 不可访问的                                                               | S66 L8     | inaccessible          |
| R094 | `assignment-target-tech`      | assignment target    | 赋值目标                                                                 | S67 L18    | assignment targets    |
| R095 | `type-assertion-tech`         | type assertion       | 类型断言                                                                 | S68 L1     | type assertions       |
| R096 | `overwrite-tech`              | overwrite            | 覆盖                                                                     | S69 L18    | overwrite             |
| R097 | `accessor-tech`               | accessor             | 属性访问器                                                               | S69 L18    | accessors             |
| R098 | `jsx-react`                   | JSX                  | 用于在 JavaScript 中编写类似标记内容的语法扩展                           | S70 L8     | JSX                   |
| R099 | `baseline-tech`               | baseline             | 基准输出                                                                 | S68 L29    | baseline              |
| R100 | `submission-workflow`         | submission           | 提交审查                                                                 | S43 L3     | submission            |
| R101 | `preserve-tech`               | preserve             | 保留；保持不变                                                           | S34 L8     | Preserve              |
| R102 | `overlap-tech`                | overlap              | 重叠                                                                     | S45 L7     | overlaps              |
| R103 | `reject-tech`                 | reject               | 拒绝接受                                                                 | S33 L16    | rejected              |
| R104 | `run-budget-workflow`         | run budget           | 任务预算                                                                 | S61 L3     | time budget           |
| R105 | `contribution-general`        | contribution         | 贡献                                                                     | S07 L67    | contribution          |

## Source inventory

Root on the source checkout is `server/docs/PR`. The table lists all 71 Markdown files read, relative to that directory. Each primary code points back to a line in the candidate tables. The additional matches show why another document needs no new card. S71 illustrates an identifier with the variable name `type`. Its text does not use the headword at that location.

| Doc  | File                                                         | Primary codes                                            | Additional match                |
| :--- | :----------------------------------------------------------- | :------------------------------------------------------- | :------------------------------ |
| S01  | `AGENTS.md`                                                  | A12, B11, R001, R018                                     | —                               |
| S02  | `PR_CANDIDATES.read.md`                                      | R006                                                     | —                               |
| S03  | `PR_CATEGORIES.read.md`                                      | R048                                                     | —                               |
| S04  | `PR_COMMANDS.read.md`                                        | C01, C02, R029, R030, R031                               | —                               |
| S05  | `PR_HEALTH.read.md`                                          | A04, A05, C05, C07, R002, R003, R005, R033, R034         | —                               |
| S06  | `PR_INVESTIGATIONS.read.md`                                  | C08                                                      | —                               |
| S07  | `PR_SOP.prompt.md`                                           | A01, A11, A15, B01, B14, B17, C03, C06, R012, R032, R105 | —                               |
| S08  | `go101/go101-267.md`                                         | R040, R041                                               | —                               |
| S09  | `go101/go101-321.md`                                         | R042, R043, R044, R045                                   | —                               |
| S10  | `go101/go101-323.md`                                         | R046, R047                                               | —                               |
| S11  | `golang101/golang101-153.md`                                 | —                                                        | R046 L2 · syntax                |
| S12  | `issues/react-compiler-array-spread-catch.md`                | D05, D06, R064, R065, R066                               | —                               |
| S13  | `issues/react-compiler-hook-guards.md`                       | R067                                                     | —                               |
| S14  | `issues/react-compiler-render-counters.md`                   | R069, R070                                               | —                               |
| S15  | `issues/react-compiler-signed-zero.md`                       | —                                                        | B14 L54 · regardless of         |
| S16  | `issues/react-compiler-structural-check-strings.md`          | R075                                                     | —                               |
| S17  | `issues/react-rust-compiler-surrogate-escape.md`             | R060                                                     | —                               |
| S18  | `issues/react-rust-compiler-unicode-diagnostic.md`           | R035                                                     | —                               |
| S19  | `react/maintainers/javache-compiler-review-profile.read.md`  | A10, C04, R078                                           | —                               |
| S20  | `react/react-37721-fixtures.md`                              | R049, R050                                               | —                               |
| S21  | `react/react-37757-ci-merged.md`                             | —                                                        | R049 L8 · fixture               |
| S22  | `react/react-37836-rust-compiler.md`                         | R051                                                     | —                               |
| S23  | `react/react-37859-fixtures-closed.md`                       | R026, R052                                               | —                               |
| S24  | `react/react-37871-rust-compiler.md`                         | R053, R054                                               | —                               |
| S25  | `react/react-37898-rust-compiler-merged.md`                  | R057, R058, R059                                         | —                               |
| S26  | `react/react-37953-devtools.md`                              | —                                                        | D06 L16 · throw                 |
| S27  | `react/react-37995-compiler-merged.md`                       | R072, R073, R074                                         | —                               |
| S28  | `react/react-38094-compiler.md`                              | —                                                        | R065 L8 · catch handlers        |
| S29  | `react/react-38130-rust-compiler.md`                         | R061, R062                                               | —                               |
| S30  | `react/react-38189-compiler.md`                              | R068                                                     | —                               |
| S31  | `react/react-38262-compiler.md`                              | B07, R017, R071                                          | —                               |
| S32  | `react/react-38302-compiler.md`                              | B04                                                      | —                               |
| S33  | `react/react-9-rust-compiler.md`                             | R055, R056, R103                                         | —                               |
| S34  | `react/react-a-compiler.md`                                  | D03, D08, R077, R101                                     | —                               |
| S35  | `react/react-b-rust-compiler-plan.md`                        | R063                                                     | —                               |
| S36  | `react/react-g-compiler.md`                                  | B12                                                      | —                               |
| S37  | `react/react-h-compiler.md`                                  | R079, R080, R081                                         | —                               |
| S38  | `react/react-i-compiler.md`                                  | R082, R083                                               | —                               |
| S39  | `react/react-j-compiler.md`                                  | D09, D11, R084, R085                                     | —                               |
| S40  | `react/react-k-compiler.md`                                  | R076                                                     | —                               |
| S41  | `react/react-l-compiler.md`                                  | —                                                        | D03 L22 · shadowed              |
| S42  | `react/reports/react-candidates-history.md`                  | A06, B13, R025                                           | —                               |
| S43  | `react/reports/react-candidates-implemented.md`              | R100                                                     | —                               |
| S44  | `react/reports/react-candidates-merged.md`                   | —                                                        | R031 L3 · merged                |
| S45  | `react/reports/react-candidates-pending.md`                  | R007, R102                                               | —                               |
| S46  | `schedulers/pr-health-check-daily-2am.read.md`               | R004, R028                                               | —                               |
| S47  | `schedulers/typescript-investigate-daily-1am.read.md`        | R010, R011, R027                                         | —                               |
| S48  | `typescript/maintainers/andrewbranch-review-profile.read.md` | B03, D10, R086                                           | —                               |
| S49  | `typescript/maintainers/jakebailey-review-profile.read.md`   | B02, B08, B09, D02, R016, R087                           | —                               |
| S50  | `typescript/reports/archives/typescript-20261028.md`         | A02, R014                                                | —                               |
| S51  | `typescript/reports/archives/typescript-20261029.md`         | R019, R020                                               | —                               |
| S52  | `typescript/reports/archives/typescript-20261106.md`         | R021                                                     | —                               |
| S53  | `typescript/reports/archives/typescript-20261107.md`         | A07, A08, B10, R008                                      | —                               |
| S54  | `typescript/reports/archives/typescript-20261108.md`         | B05                                                      | —                               |
| S55  | `typescript/reports/archives/typescript-20261110.md`         | D04, R022                                                | —                               |
| S56  | `typescript/reports/archives/typescript-20261113.md`         | A03, A09                                                 | —                               |
| S57  | `typescript/reports/archives/typescript-20261114.md`         | B15, R009                                                | —                               |
| S58  | `typescript/reports/archives/typescript-20261115.md`         | D07                                                      | —                               |
| S59  | `typescript/reports/archives/typescript-20261116.md`         | —                                                        | B15 L3 · compatibility          |
| S60  | `typescript/reports/archives/typescript-20261117.md`         | R024                                                     | —                               |
| S61  | `typescript/reports/archives/typescript-20261118.md`         | R104                                                     | —                               |
| S62  | `typescript/reports/archives/typescript-20261119.md`         | B06, R023                                                | —                               |
| S63  | `typescript/reports/typescript-investigations-history.md`    | R013, R088                                               | —                               |
| S64  | `typescript/typescript-1-lsp.md`                             | B16, R089, R090                                          | —                               |
| S65  | `typescript/typescript-64936-lsp-merged.md`                  | —                                                        | R086 L21 · fast path            |
| S66  | `typescript/typescript-64952-compiler-merged.md`             | R091, R092, R093                                         | —                               |
| S67  | `typescript/typescript-64965-compiler.md`                    | R094                                                     | —                               |
| S68  | `typescript/typescript-64965-compiler.read.md`               | A13, B18, R095, R099                                     | —                               |
| S69  | `typescript/typescript-a-compiler.md`                        | A14, R039, R096, R097                                    | —                               |
| S70  | `typescript/typescript-b-language-service.md`                | D01, R015, R098                                          | —                               |
| S71  | `typescript/typescript-c-parser.md`                          | —                                                        | R055 L8 · variable named `type` |

No unreadable files. Excluded `react/images/devtools-native-style-reset-15.gif` (screencast) and `react/images/reactnativeweb-style-w846.jpg` (illustration) because they accompany the prose and are outside the text collection. No OCR, image import or harvesting of external links from the documents.

### Existing provenance to leave unchanged

The supplied tree cannot resolve these 26 older parent/filename citations found on 266 existing cards, including 63 of the reuse rows. Counts apply to the matching PR directory names, not to unrelated source directories. A similar issue number, an archive move or a new filename does not prove identity. The source locations above independently establish the current matches. Keep the old Notes verbatim unless a separate history check verifies the original source and any rename.

| Unresolved parent and file                    | Cards | Reused here                                                |
| :-------------------------------------------- | :---- | :--------------------------------------------------------- |
| `react/react-37721.md`                        | 6     | R071, R101                                                 |
| `react/react-37757.md`                        | 1     | —                                                          |
| `react/react-37836.md`                        | 7     | R051, R067                                                 |
| `react/react-37859.md`                        | 5     | R035, R052                                                 |
| `react/react-37871.md`                        | 5     | R053                                                       |
| `react/react-37898.md`                        | 9     | R017, R058, R059, R060                                     |
| `react/react-37953.md`                        | 1     | —                                                          |
| `react/react-37995.md`                        | 10    | R072, R073, R074, R078                                     |
| `react/react-c-rust-compiler.md`              | 17    | R061, R062, R063                                           |
| `react/react-d-compiler.md`                   | 12    | R018, R022, R068                                           |
| `reports/react-b-plan.md`                     | 13    | —                                                          |
| `reports/react-candidates.md`                 | 33    | R004, R005, R026, R028, R031, R070, R076                   |
| `reports/typescript-20261027.md`              | 1     | —                                                          |
| `reports/typescript-20261028.md`              | 2     | —                                                          |
| `reports/typescript-20261029.md`              | 9     | R019, R088                                                 |
| `reports/typescript-20261030.md`              | 10    | R082                                                       |
| `reports/typescript-tueoct27.md`              | 12    | R105                                                       |
| `reports/typescript-wedoct28.md`              | 17    | R006, R007, R011, R014, R021                               |
| `schedulers/daily-1am-issue-investigation.md` | 50    | R001, R009, R010, R015, R027, R032, R034, R096, R100, R104 |
| `typescript/typescript-1.md`                  | 4     | R089, R090                                                 |
| `typescript/typescript-64936.md`              | 7     | R086                                                       |
| `typescript/typescript-64952-compiler.md`     | 1     | R050                                                       |
| `typescript/typescript-64952.md`              | 9     | R057, R091, R092, R093                                     |
| `typescript/typescript-64965.md`              | 11    | R077, R094, R095, R099                                     |
| `typescript/typescript-a-62854-compiler.md`   | 2     | R084                                                       |
| `typescript/typescript-a-62854.md`            | 12    | R081, R097, R102                                           |

Thirteen existing records have the ambiguous bare citation `Source: AGENTS.md.`. Do not assume that it names S01. They are `benchmark-tech`, `claim-general`, `concise-general`, `disclosure-workflow`, `generalize-general`, `imply-general`, `limitation-tech`, `material-tech`, `omit-tech`, `synthetic-tech`, `tradeoff-general`, `untracked-git`, `workload-tech`.

## Grouping and boundaries

- Use the established headword even when the source has a capitalized label, an inflection or a plural. Examples include Backlog → backlog, Screened → screen, superseded → supersede, smoke tests → smoke test and cache hits → cache hit. Keep the original form with its local source. The plural source supplies no evidence for plural IPA.
- Keep the fixed expressions take on, in isolation and regardless of. Use sentences such as “Open a pull request for the fix” for ordinary combinations. Retain the Git terms for the receiving branch and the comparison commit separately. Preserve the everyday sense of narrow in A10 alongside the TypeScript concept in R024.
- Reuse tradeoff-general for tradeoffs. Leave the existing trade-off-general untouched. R089 normalizes graceful LSP shutdown to the broader shutdown concept. R104 treats time budget as the time constraint on a run. R047 and R084 cover the general variable and method concepts only. Their Go examples do not establish JavaScript semantics.
- Distinguish screen-workflow from screen-display, fork-git from fork-session-tech, fetch-git from fetch-general and throw-programming from throw-general. D08 concerns function control flow, distinct from return-travel and return-finance. D11 concerns a JavaScript call, distinct from the receiver parameter in receiver-go.
- Use maintain, re- and un- only where they clarify the dependent word. Isolate, parser and exception have independent evidence and explain in isolation, lookahead and throw respectively. Avoid adding a Go-specific study dependency for D11. These are selective prerequisites, not a claim that every tag is a standalone deck.
- Keep corrected spellings such as toolchain and callback. Skip the errors they replaced, identifiers, file paths, flags, issue numbers, usernames, one-off commands and obsolete status text. Repeated reports of the same investigation support one target. No individual reviewer preference becomes a general requirement.

## Memory aids

Both fields were approved and applied independently of the pairs. Neither proposal asserts historical derivation.

- **M01** · A04 `maintainer-workflow` · `word_formation` — `可按 maintain（维护）和 -er（做这件事的人）理解 maintainer。` This links the project role to its prerequisite. [Wiktionary — maintainer](https://en.wiktionary.org/wiki/maintainer) supports this analysis. If approved, insert `Word formation source: [1]` before the Source paragraph, using the existing record once.
- **M02** · B07 `consecutive-general` · `mnemonic` — `助记画面：想象日历上紧挨着的三个日期都画了圈，中间没有漏掉一天。这只是记忆提示。` The circles cue the absence of gaps. [Cambridge Dictionary — consecutive](https://dictionary.cambridge.org/us/dictionary/english/consecutive) supports the definition. The image is original. No extra citation or Notes edit.

## Associations

All seven pairs were approved. Each left card declares the right ID once in `related_entries`. C02 declares two IDs. The exporter supplies the reverse displays. The pair approvals added no prerequisites, transitive links, custom display text or mnemonic rewrites.

| Pair | Declaring ID · word · meaning                                                          | Neighbor ID · word · meaning                                                  | Why link them                                                                   | Confusion risk                                                    |
| :--- | :------------------------------------------------------------------------------------- | :---------------------------------------------------------------------------- | :------------------------------------------------------------------------------ | :---------------------------------------------------------------- |
| L01  | `address-workflow` · address · 着手处理某个问题或回应某项关切。                        | `resolve-workflow` · resolve · 解决；处理完毕                                 | Acting on feedback can precede a final resolution.                              | Addressing a concern does not guarantee a fix.                    |
| L02  | `screen-workflow` · screen · 按条件初步筛选。                                          | `shortlist-workflow` · shortlist · 入围名单，从较长名单中筛选出的少数候选项。 | Screen is the selection step. A shortlist is a result.                          | A first pass can also reject every candidate.                     |
| L03  | `fork-git` · fork · 从另一个仓库派生、保留上游关系的独立仓库。                         | `branch-git` · branch · 分支；用于独立推进一条开发历史的引用。                | Identify where proposed work lives.                                             | A branch belongs to a repository. A fork is a repository.         |
| L04  | `base-branch-git` · base branch · 目标分支，拉取请求合并时接收改动的分支。             | `merge-base-git` · merge base · 合并基点，Git 为两个提交选出的最佳共同祖先。  | Read PR comparisons without confusing the destination and the comparison point. | A branch can advance. A particular merge base is a commit.        |
| L05  | `iterator-programming` · iterator · 迭代器，逐次给出遍历结果并指示遍历是否结束的对象。 | `iterable-tech` · iterable · 可迭代的                                         | Distinguish a source of iteration from an object that advances it.              | In JavaScript an object can play both roles.                      |
| L06  | `hot-path-tech` · hot path · 热点路径，程序频繁执行、对总耗时影响较大的代码路径。      | `fast-path-tech` · fast path · 快速处理路径                                   | Read performance reviews that discuss frequency and shortcuts together.         | A frequently executed path can be slow. A shortcut can be rare.   |
| L07  | `fork-git` · fork · 从另一个仓库派生、保留上游关系的独立仓库。                         | `pork-food` · pork · 猪肉                                                     | Hear the initial /f/ in fork and /p/ in pork.                                   | The shared rhyme implies no connection between software and food. |

L05 uses the [JavaScript iteration protocols](https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Iterators_and_generators). For L07, the US readings of [fork](https://en.wiktionary.org/wiki/fork) `/fɔɹk/` and [pork](https://www.collinsdictionary.com/dictionary/english/pork) `/pɔrk/` contrast initial /f/ and /p/. The dictionaries transcribe the rhotic consonant differently. Keep both published spellings. No card or recording change is requested for pork. Other spelling similarities alone do not justify a pair.

## Notes drafts

Each block is the exact proposed `notes` value before optional M01. The Pronunciation and Context labels sit outside Notes. Apply the [partial reading rules](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan). Lookups started with lowercase forms. A standalone component is evidence only for the marked component. Never concatenate those readings.

- A04 uses the labeled UK transcription because the lookup did not establish a complete accent-labeled American form for this role. This leaves open the possibility of a US reading. A14 and B14 have complete US phrase transcriptions.
- A09, A11, B13, B18, C04–C07, D09 and D10 have verified parts but no verified complete reading here. The hint belongs on the first line. The list of references follows the order of first citation.
- Omit the field and hint on C01 and D02 pending a sourced, accent-specific reading of the exact compound. For D05 and D07 the programming senses lacked a verified accent-specific transcription in the material inspected. For D11 do not transfer IPA from the Go card or an unrelated device sense. Unverified readings, inaccessible pages and automated pronunciations are insufficient evidence.

### A01 · issue

**Pronunciation** `/ˈɪʃ.uː/`

```text
GitHub 上的 issue 也可以用来讨论新功能或跟踪任务。 [1]

Source: PR/PR_SOP.prompt.md.

Pronunciation source: [2]

--- References ---
[1] GitHub Docs — About issues | https://docs.github.com/en/issues/tracking-your-work-with-issues/learning-about-issues/about-issues | accessed 2026-12-19
[2] Cambridge Dictionary — issue | https://dictionary.cambridge.org/us/dictionary/english/issue | US, accessed 2026-12-19
```

### A02 · backlog

**Pronunciation** `/ˈbæk.lɑːɡ/`

**Context** 从尚待处理的问题中挑选下一项。

```text
Source: archives/typescript-20261028.md. Source form: Backlog.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — backlog | https://dictionary.cambridge.org/us/dictionary/english/backlog | US, accessed 2026-12-19
```

### A03 · contributor

**Pronunciation** `/kənˈtrɪb.jə.t̬ɚ/`

```text
Source: archives/typescript-20261113.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — contributor | https://dictionary.cambridge.org/us/dictionary/english/contributor | US, accessed 2026-12-19
```

### A04 · maintainer

**Pronunciation** `UK /meɪnˈteɪnə/`

```text
Source: PR/PR_HEALTH.read.md.

Pronunciation source: [1]

--- References ---
[1] Wiktionary — maintainer | https://en.wiktionary.org/wiki/maintainer | UK, no accent-labeled American transcription verified for the project role, accessed 2026-12-20
```

### A05 · feedback

**Pronunciation** `/ˈfiːd.bæk/`

```text
Source: PR/PR_HEALTH.read.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — feedback | https://dictionary.cambridge.org/us/dictionary/english/feedback | US, accessed 2026-12-19
```

### A06 · address

**Pronunciation** `/əˈdres/`

```text
address an issue 侧重回应或处理。要明确问题已经解决，可用 resolve the issue。

Source: reports/react-candidates-history.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — address | https://dictionary.cambridge.org/us/dictionary/english/address | US, accessed 2026-12-19
```

### A07 · screen

**Pronunciation** `/skriːn/`

**Context** 先排除已有修复的候选问题。

```text
Source: archives/typescript-20261107.md. Source form: Screened.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — screen | https://dictionary.cambridge.org/dictionary/english/screen?q=screen_1 | US, accessed 2026-12-19
```

### A08 · shortlist

**Pronunciation** `/ˈʃɔːrt.lɪst/`

```text
make the shortlist 表示进入候选名单。

Source: archives/typescript-20261107.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — shortlist | https://dictionary.cambridge.org/us/dictionary/english/shortlist | US, accessed 2026-12-19
```

### A09 · take on

**Pronunciation** —

```text
发音提示：take /teɪk/ [1]；on /ɑːn/ [2]

Source: archives/typescript-20261113.md.

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — take something on (take) | https://dictionary.cambridge.org/dictionary/english/take-on | US, accessed 2026-12-19
[2] Cambridge Dictionary — on | https://dictionary.cambridge.org/us/pronunciation/english/on | US, accessed 2026-12-19
```

### A10 · narrow

**Pronunciation** `/ˈner.oʊ/`

```text
Source: maintainers/javache-compiler-review-profile.read.md. Source form: Narrow.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — narrow | https://dictionary.cambridge.org/us/dictionary/english/narrow | US, accessed 2026-12-19
```

### A11 · out of scope

**Pronunciation** —

```text
发音提示：out /aʊt/ [1]；of /əv/ [2]；scope /skoʊp/ [3]

Source: PR/PR_SOP.prompt.md.

Pronunciation source: [1] [2] [3]

--- References ---
[1] Cambridge Dictionary — out | https://dictionary.cambridge.org/us/dictionary/english/out | US, accessed 2026-12-19
[2] Cambridge Dictionary — of | https://dictionary.cambridge.org/us/pronunciation/english/of | US weak form, accessed 2026-12-19
[3] Cambridge Dictionary — scope | https://dictionary.cambridge.org/us/dictionary/english/scope | US, accessed 2026-12-19
```

### A12 · unrelated

**Pronunciation** `/ˌʌn.rɪˈleɪ.t̬ɪd/`

```text
Source: PR/AGENTS.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — unrelated | https://dictionary.cambridge.org/us/dictionary/english/unrelated | US, accessed 2026-12-19
```

### A13 · follow-up

**Pronunciation** `/ˈfɑː.loʊ.ʌp/`

```text
名词用 a follow-up。表示跟进某事时用动词短语 follow up on something。

Source: typescript/typescript-64965-compiler.read.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — follow-up | https://dictionary.cambridge.org/us/dictionary/english/follow-up | US, accessed 2026-12-19
```

### A14 · work in progress

**Pronunciation** `/ˌwɜːrk ɪn ˈprɑːɡres/`

```text
Source: typescript/typescript-a-compiler.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — work in progress | https://www.oxfordlearnersdictionaries.com/us/definition/english/work-in-progress | US, accessed 2026-12-20
```

### A15 · supersede

**Pronunciation** `/ˌsuː.pɚˈsiːd/`

```text
A is superseded by B 表示 B 取代了 A。

Source: PR/PR_SOP.prompt.md. Source form: superseded.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — supersede | https://dictionary.cambridge.org/us/dictionary/english/supersede | US, accessed 2026-12-19
```

### B01 · plausible

**Pronunciation** `/ˈplɔzəbəl/`

```text
Source: PR/PR_SOP.prompt.md.

Pronunciation source: [1]

--- References ---
[1] Collins Dictionary — plausible | https://www.collinsdictionary.com/us/dictionary/english/plausible | US, accessed 2026-12-19
```

### B02 · symptom

**Pronunciation** `/ˈsɪmp.təm/`

```text
Source: maintainers/jakebailey-review-profile.read.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — symptom | https://dictionary.cambridge.org/us/dictionary/english/symptom | US, accessed 2026-12-19
```

### B03 · observable

**Pronunciation** `/əbˈzɜrvəbəl/`

**Context** 从外部能看到行为变化。

```text
Source: maintainers/andrewbranch-review-profile.read.md.

Pronunciation source: [1]

--- References ---
[1] Collins Dictionary — observable | https://www.collinsdictionary.com/dictionary/english/observable | US, accessed 2026-12-19
```

### B04 · misleading

**Pronunciation** `/ˌmɪsˈliː.dɪŋ/`

```text
Source: react/react-38302-compiler.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — misleading | https://dictionary.cambridge.org/us/dictionary/english/misleading | US, accessed 2026-12-19
```

### B05 · faulty

**Pronunciation** `/ˈfɑːl.t̬i/`

```text
Source: archives/typescript-20261108.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — faulty | https://dictionary.cambridge.org/us/dictionary/english/faulty | US, accessed 2026-12-19
```

### B06 · intermittent

**Pronunciation** `/ˌɪntərˈmɪtnt/`

```text
Source: archives/typescript-20261119.md.

Pronunciation source: [1]

--- References ---
[1] Collins Dictionary — intermittent | https://www.collinsdictionary.com/dictionary/english/intermittent | US, accessed 2026-12-19
```

### B07 · consecutive

**Pronunciation** `/kənˈsek.jə.t̬ɪv/`

```text
Source: react/react-38262-compiler.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — consecutive | https://dictionary.cambridge.org/us/dictionary/english/consecutive | US, accessed 2026-12-19
```

### B08 · one-off

**Pronunciation** `/ˌwʌnˈɑːf/`

```text
Source: maintainers/jakebailey-review-profile.read.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — one-off | https://dictionary.cambridge.org/us/dictionary/english/one-off | US, accessed 2026-12-19
```

### B09 · diverge

**Pronunciation** `/dɪˈvɝːdʒ/`

```text
Source: maintainers/jakebailey-review-profile.read.md. Source form: diverged.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — diverge | https://dictionary.cambridge.org/us/dictionary/english/diverge | US, accessed 2026-12-19
```

### B10 · reconsider

**Pronunciation** `/ˌrikənˈsɪdər/`

```text
Source: archives/typescript-20261107.md. Source form: Reconsider.

Pronunciation source: [1]

--- References ---
[1] Collins Dictionary — reconsider | https://www.collinsdictionary.com/us/dictionary/english/reconsider | US, accessed 2026-12-19
```

### B11 · unresolved

**Pronunciation** `/ˌʌn.rɪˈzɑːlvd/`

```text
Source: PR/AGENTS.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — unresolved | https://dictionary.cambridge.org/us/dictionary/english/unresolved | US, accessed 2026-12-19
```

### B12 · isolate

**Pronunciation** `/ˈaɪ.sə.leɪt/`

**Context** 将不同文档的结果分开存放。

```text
Source: react/react-g-compiler.md. Source form: Isolate.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — isolate | https://dictionary.cambridge.org/dictionary/english/isolate | US, accessed 2026-12-19
```

### B13 · in isolation

**Pronunciation** —

```text
发音提示：in /ɪn/ [1]；isolation /ˌaɪsəˈleɪʃən/ [2]

Source: reports/react-candidates-history.md.

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — in | https://dictionary.cambridge.org/us/dictionary/english/in | US, accessed 2026-12-19
[2] Collins Dictionary — isolation | https://www.collinsdictionary.com/dictionary/english/isolation | US, accessed 2026-12-19
```

### B14 · regardless of

**Pronunciation** `/rɪˈɡɑːrdləs əv/`

```text
Source: PR/PR_SOP.prompt.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — regardless of | https://www.oxfordlearnersdictionaries.com/us/definition/english/regardless-of | US, accessed 2026-12-20
```

### B15 · compatibility

**Pronunciation** `/kəmˌpæt̬.əˈbɪl.ə.t̬i/`

```text
Source: archives/typescript-20261114.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — compatibility | https://dictionary.cambridge.org/us/dictionary/english/compatibility | US, accessed 2026-12-19
```

### B16 · reproduction

**Pronunciation** `/ˌriprəˈdʌkʃən/`

```text
a minimal reproduction 指尽可能精简、仍能触发问题的示例。

Source: typescript/typescript-1-lsp.md.

Pronunciation source: [1]

--- References ---
[1] Collins Dictionary — reproduction | https://www.collinsdictionary.com/us/dictionary/english/reproduction | US, accessed 2026-12-19
```

### B17 · rerun

**Pronunciation** `/ɹiˈɹʌn/`

```text
Source: PR/PR_SOP.prompt.md. Source form: Rerun.

Pronunciation source: [1]

--- References ---
[1] Wiktionary — rerun | https://en.wiktionary.org/wiki/rerun | US, accessed 2026-12-19
```

### B18 · smoke test

**Pronunciation** —

```text
发音提示：smoke /smoʊk/ [1]；test /test/ [2]

例如，先检查程序能否启动，再做详细测试。 [3]

Source: typescript/typescript-64965-compiler.read.md. Source form: smoke tests.

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — smoke | https://dictionary.cambridge.org/us/pronunciation/english/smoke | US, accessed 2026-12-20
[2] Cambridge Dictionary — test | https://dictionary.cambridge.org/us/dictionary/english/test | US, accessed 2026-12-19
[3] Cambridge Dictionary — smoke test | https://dictionary.cambridge.org/us/dictionary/english/smoke-test | accessed 2026-12-19
```

### C01 · worktree

**Pronunciation** —

```text
同一仓库可以有多个工作树，各自检出文件。分支指向提交，工作树容纳实际文件。 [1]

Source: PR/PR_COMMANDS.read.md.

--- References ---
[1] Git — gitglossary (worktree) | https://git-scm.com/docs/gitglossary.html | accessed 2026-12-19
```

### C02 · fork

**Pronunciation** `/fɔɹk/`

**Context** 在 GitHub 上向上游项目贡献代码。

```text
在 GitHub 上，fork 保留与原仓库的关联，可以在自己的仓库中提交改动。 [1]

Source: PR/PR_COMMANDS.read.md.

Pronunciation source: [2]

--- References ---
[1] GitHub Docs — About repositories | https://docs.github.com/en/repositories/creating-and-managing-repositories/about-repositories | accessed 2026-12-19
[2] Wiktionary — fork | https://en.wiktionary.org/wiki/fork | General American, accessed 2026-12-19
```

### C03 · fetch

**Pronunciation** `/fetʃ/`

```text
fetch 获取更新。要把更新整合进当前分支，还需另行操作。 [1]

Source: PR/PR_SOP.prompt.md.

Pronunciation source: [2]

--- References ---
[1] Git — git-fetch | https://git-scm.com/docs/git-fetch | accessed 2026-12-19
[2] Cambridge Dictionary — fetch | https://dictionary.cambridge.org/pronunciation/english/fetch | US, accessed 2026-12-19
```

### C04 · pull request

**Pronunciation** —

```text
发音提示：pull /pʊl/ [1]；request /rɪˈkwest/ [2]

PR 是 pull request 的缩写。发起请求后仍需决定是否合并。 [3]

Source: maintainers/javache-compiler-review-profile.read.md.

Pronunciation source: [1] [2]

--- References ---
[1] Wiktionary — pull | https://en.wiktionary.org/wiki/pull | General American, accessed 2026-12-20
[2] Cambridge Dictionary — request | https://dictionary.cambridge.org/us/dictionary/english/request | US, accessed 2026-12-19
[3] GitHub Docs — About pull requests | https://docs.github.com/en/pull-requests/get-started/about-pull-requests | accessed 2026-12-19
```

### C05 · base branch

**Pronunciation** —

```text
发音提示：base /beɪs/ [1]；branch /bræntʃ/ [2]

source branch 提供改动，base branch 接收改动。目标分支可以与默认分支不同。 [3]

Source: PR/PR_HEALTH.read.md.

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — base | https://dictionary.cambridge.org/us/dictionary/english/base | US, accessed 2026-12-19
[2] Cambridge Dictionary — branch | https://dictionary.cambridge.org/us/dictionary/english/branch | US, accessed 2026-12-19
[3] GitHub Docs — GitHub glossary (base branch) | https://docs.github.com/en/get-started/learning-about-github/github-glossary | accessed 2026-12-19
```

### C06 · merge base

**Pronunciation** —

```text
发音提示：merge /mɝːdʒ/ [1]；base /beɪs/ [2]

若一个共同祖先还有后代也是共同祖先，就优先选后代。可能存在多个同样合适的基点。 [3]

Source: PR/PR_SOP.prompt.md.

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — merge | https://dictionary.cambridge.org/us/pronunciation/english/merge | US, accessed 2026-12-19
[2] Cambridge Dictionary — base | https://dictionary.cambridge.org/us/dictionary/english/base | US, accessed 2026-12-19
[3] Git — git-merge-base | https://git-scm.com/docs/git-merge-base | accessed 2026-12-19
```

### C07 · merge conflict

**Pronunciation** —

```text
发音提示：merge /mɝːdʒ/ [1]；conflict /ˈkɑːn.flɪkt/ [2]

例如，一边删除文件，另一边修改同一文件。 [3]

Source: PR/PR_HEALTH.read.md.

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — merge | https://dictionary.cambridge.org/us/pronunciation/english/merge | US, accessed 2026-12-19
[2] Cambridge Dictionary — conflict | https://dictionary.cambridge.org/us/dictionary/english/conflict | US, accessed 2026-12-19
[3] GitHub Docs — GitHub glossary (merge conflict) | https://docs.github.com/en/get-started/learning-about-github/github-glossary | accessed 2026-12-19
```

### C08 · reviewer

**Pronunciation** `/rɪˈvjuər/`

```text
Source: PR/PR_INVESTIGATIONS.read.md.

Pronunciation source: [1]

--- References ---
[1] Collins Dictionary — reviewer | https://www.collinsdictionary.com/dictionary/english/reviewer | US, accessed 2026-12-19
```

### D01 · parser

**Pronunciation** `/ˈpɑɹ.sɚ/`

```text
Source: typescript/typescript-b-language-service.md.

Pronunciation source: [1]

--- References ---
[1] Wiktionary — parser | https://en.wiktionary.org/wiki/parser | General American, accessed 2026-12-20
```

### D02 · lookahead

**Pronunciation** —

```text
例如，分析器可以先看下一个词法单元，再决定当前如何归约。 [1]

Source: maintainers/jakebailey-review-profile.read.md.

--- References ---
[1] GNU Bison — The Bison Parser Algorithm, Lookahead Tokens | https://www.gnu.org/software/bison/manual/bison.pdf#page=120 | accessed 2026-12-19
```

### D03 · shadow

**Pronunciation** `/ˈʃædoʊ/`

```text
内层声明遮住同名的外层绑定，离开该作用域后外层绑定仍在。 [1]

Source: react/react-a-compiler.md. Source form: shadowed.

Pronunciation source: [2]

--- References ---
[1] TypeScript Handbook — Variable Declaration (shadowing) | https://www.typescriptlang.org/docs/handbook/variable-declarations.html | accessed 2026-12-19
[2] Wiktionary — shadow | https://en.wiktionary.org/wiki/shadow | US and Canada, accessed 2026-12-19
```

### D04 · suppress

**Pronunciation** `/səˈpres/`

**Context** 编译时不报告某条诊断。

```text
隐藏诊断后，触发诊断的问题仍可能存在。

Source: archives/typescript-20261110.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary — suppress | https://dictionary.cambridge.org/us/dictionary/english/suppress | US, accessed 2026-12-19
```

### D05 · exception

**Pronunciation** —

```text
在 JavaScript 中，抛出异常后，控制权会转到最近的适用 catch 子句。 [1]

Source: issues/react-compiler-array-spread-catch.md.

--- References ---
[1] MDN — throw | https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/throw | accessed 2026-12-20
```

### D06 · throw

**Pronunciation** `/θɹoʊ/`

```text
throw 发出异常，catch 负责捕获。 [1]

Source: issues/react-compiler-array-spread-catch.md.

Pronunciation source: [2]

--- References ---
[1] MDN — throw | https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/throw | accessed 2026-12-20
[2] Wiktionary — throw | https://en.wiktionary.org/wiki/throw | General American, accessed 2026-12-19
```

### D07 · iterator

**Pronunciation** —

**Context** 在 JavaScript 中通过 next 方法取得下一次迭代结果。

```text
JavaScript 迭代结果中的 done 表示是否已经遍历完毕。 [1]

Source: archives/typescript-20261115.md.

--- References ---
[1] MDN — Iterators and generators | https://developer.mozilla.org/en-US/docs/Web/JavaScript/Guide/Iterators_and_generators | accessed 2026-12-19
```

### D08 · return

**Pronunciation** `/ɹɪˈtɝn/`

```text
early return 强调执行时机，bare return 强调语句没有带表达式。一次返回可以同时符合这两种描述。 [1]

Source: react/react-a-compiler.md.

Pronunciation source: [2]

--- References ---
[1] MDN — return | https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Statements/return | accessed 2026-12-19
[2] Wiktionary — return | https://en.wiktionary.org/wiki/return | General American and Canada, accessed 2026-12-19
```

### D09 · cache hit

**Pronunciation** —

```text
发音提示：cache /kæʃ/ [1]；hit /hɪt/ [2]

例如，同一查询再次命中缓存时，可以跳过重新计算。 [3]

Source: react/react-j-compiler.md. Source form: cache hits.

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — cache | https://dictionary.cambridge.org/us/dictionary/english/cache | US, accessed 2026-12-19
[2] Cambridge Dictionary — hit | https://dictionary.cambridge.org/us/dictionary/english/hit | US, accessed 2026-12-19
[3] AWS Prescriptive Guidance — Caching mechanism | https://docs.aws.amazon.com/prescriptive-guidance/latest/automating-aws-infrastructure-documentation-generation-and-analysis/caching-mechanism.html | accessed 2026-12-19
```

### D10 · hot path

**Pronunciation** —

```text
发音提示：hot /hɑːt/ [1]；path /pæθ/ [2]

hot 关注执行频率和耗时，fast 关注特定条件下走更快的处理流程。 [3]

Source: maintainers/andrewbranch-review-profile.read.md.

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — hot | https://dictionary.cambridge.org/us/dictionary/english/hot | US, accessed 2026-12-19
[2] Cambridge Dictionary — path | https://dictionary.cambridge.org/pronunciation/english/path | US, accessed 2026-12-19
[3] Microsoft Learn — ASP.NET Core Best Practices (hot code paths) | https://learn.microsoft.com/en-us/aspnet/core/fundamentals/best-practices?view=aspnetcore-11.0 | accessed 2026-12-19
```

### D11 · receiver

**Pronunciation** —

**Context** 同一个函数通过不同对象调用，读取的属性值可能不同。

```text
这里讨论普通的直接方法调用。箭头函数从外层获取 this，绑定函数也有自己的绑定规则。 [1]

Source: react/react-j-compiler.md.

--- References ---
[1] MDN — this | https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Operators/this | accessed 2026-12-19
```

## Planning checks

The source passages, reuse meanings and stable IDs were compared with the current files. All proposed filenames were available at planning time. The prerequisite graph includes the 25 proposed edges without a cycle. No existing direct relationship duplicates a proposed pair. All cards declaring a pair are new. The file checks cover local links and anchors, table structure, counts and the order of Notes citations. They do not exercise the importer.

## Implementation after approval

1. Record the approved card codes, aids and pairs separately. Reread [AGENTS.md](../AGENTS.md), the [maintenance workflow](MAINTENANCE.prompt.md#add-vocabulary), the [README](../README.md) and current sources. Check Git status in both repositories, reconcile any changed lines or stable IDs and snapshot YAML contents, export bytes and media hashes. Stop on conflicting edits. Preserve unrelated work.
2. Recheck every selected word and sense against all current entries. Create only approved files, with the actual first collection date. For a partial selection, hold any dependent, aid or link missing its approved target. Preserve existing fields, references and recordings. No audio, schema, code, dependency, template, image or manual export edits. Do not stage, commit, push or change Anki.
3. Run these checks from LexForge only after implementation approval.

```bash
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

4. Review duplicate and locale warnings by stable ID. Check all new untracked files separately for whitespace, UTF-8 and exact values. Compare the approved field list, media hashes and old source bytes. Save the first generated TSV outside the project, repeat `go run scripts/build/main.go` without source edits and compare the bytes. Never edit `dist/vocabulary.tsv` manually.
5. Check the stable-ID set, row count, escaping and exact column order against the [exporter](../internal/vocabulary/export.go). Expect ID, Language, Word, Pronunciation, PartOfSpeech, Meaning, Context, Example, Notes, Audio, TTSLanguage, StudyOrder, Etymology, WordFormation, Mnemonic, RelatedWords, CodeExample, Image and Tags. Check English locale and language tags, blank media and code fields, all whole readings, hints with empty Pronunciation, reference links, optional aids and absence of unapproved data.
6. Recompute the expected zero-padded ranks with direct and indirect foundations promoted to the newest dependent batch. Within eligible cards check newest batch, then priority and ID. Check prerequisite closure for any standalone study filter. Verify all previous associations and each approved new pair in both directions, with direct neighbors only, sorted by ID. On preexisting rows allow only expected StudyOrder shifts and approved derived RelatedWords changes.
7. Report actual counts, failures and remaining gaps. Update this record only with observed results. Separate static and export checks from human listening and native Anki import, rendering or playback. None of those implementation checks is part of plan creation.

## Implementation results

On 2026-12-20, the import added A01–A15, B01–B18, C01–C08 and D01–D11 with that collection date. M01 includes the extra source marker on A04. M02 adds the mnemonic on B07. L01–L07 use six declaration lists and produce 14 directed displays across 13 cards. The collection now has 3,200 entries (2,817 English and 383 Japanese) and 327 direct pairs.

- Rechecked 164 mappings against the 71 Markdown documents and matched all 105 reuse rows to existing IDs and meanings. Kept the unresolved historical citations unchanged.
- Verified all 52 new YAML files against the approved values and checked their UTF-8 text and whitespace. All 3,148 earlier YAML files matched their original bytes. All 3,845 media files matched their original SHA-256 hashes.
- Go tests, vet, vocabulary validation and `git diff --check` passed. Six new repeated headwords have distinct senses. They are screen, fork, fetch, throw, return and receiver. No Example TTS locale warning appeared.
- Two complete builds produced identical TSV bytes. SHA-256 was `6cceb2fcaf7c87bede01fe0d40ddbf4244a3f49b3f4ab0585c1746aebdf8be2c`. Verified the 19 columns, IDs, escaped content, examples, Notes and links, tags, aids, English TTS locale and empty code and media fields on new rows.
- Independently checked every rank and direct association in both directions. The 25 new prerequisite links on 22 cards brought 17 existing foundations into the newest effective batch. Across earlier rows, only StudyOrder (3,148) and RelatedWords (5) changed.
- The Git, React, Codex CLI, agent harness and Zelda filters include their prerequisites. No new standalone deck was proposed. The new compiler and JavaScript cards include their foundations within their topic filters, though older entries in both filters have gaps. Some other tags also omit foundations. For example, filtering only by `testing` omits `prefix-re-again` for `rerun-testing`. The approved scope preserved existing tags.
- Verified 37 full transcriptions in the export and ten component hints with empty Pronunciation. C01, D02, D05, D07 and D11 remain without a verified reading. These checks compared the approved text with the export. No audio generation, human listening, live Anki import, rendering or playback was performed.
