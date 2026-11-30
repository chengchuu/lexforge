# LexForge 全库构词与先修学习计划

首批 C01–C07、P01–P15 已获批并实施。规划基线覆盖当时所有词条，共 1,939 条英语和日语词条，其中英语 1,696 条，日语 243 条。本稿包含可审阅的首批候选和全库复核流程。

目标是优先学习能解释整词的独立成分和常用词缀。使用现有的 [词条字段](ENTRY_SCHEMA.md) 和 [学习顺序](LEARNING_ORDER.md)。后续批次按逐项复核结果另列候选。

## 全库检索与筛选

本轮已按稳定 ID 读取所有 YAML，统计出 198 条已有构词说明。其中 114 条未设置先修，英语 105 条，日语 9 条。英语有 577 条词目含空格或连字符。构词说明、表面词界及日语字形重合都可作为检索线索。首批候选已经核对具体义项。其余条目的构词判断仍待逐项复核。

后续扫描继续覆盖所有语言和主题，也包括构词字段为空的词条。按以下顺序推进。

1. 从 YAML 建立稳定 ID 台账，记录语言、Word、Meaning、词性、用例、现有构词、先修及主题标签。
2. 检查英语合写、连字符和分写形式，再检查已有词形说明中的前缀、后缀和词族。按同一构词成分归组，核对当前义项和词性。
3. 检查日语复合词、动词组合、常用接辞和可复用句型。用词典核对读音及义项，留意连浊、音便、送假名和熟字训。片假名词按日语用法审查。专名可解释可辨认的成分，命名来源需要独立证据。
4. 给每个稳定 ID 记录保留、复用、拟新增成分、仅补构词，或暂缓。台账可按组审阅。每组写明现有词义、候选原文、来源、整词覆盖和拟追加的先修。发现同形词时，按语言和义项去重。
5. 用词典确认现代构词和组合用法。由学习价值决定每批规模。历史构词和借词来源有明确证据时，可另提词源候选。来源不足的项目留在待核实台账中。

英语优先复核透明的复合词、高复用词缀和常用派生词族。日语优先复核能单独使用的成分和已见于多个词的词缀或句型。屈折变化、少见古词根和透明度较低的专名，优先考虑在整词卡内解释。单个字形重合需要结合义项和读音验证。关于可复用构词成分的教学次序，参见 [Bauer 与 Nation 的构词学习资料](https://www.wgtn.ac.nz/lals/resources/paul-nations-resources/word-parts)。

## 卡片写法与收录原则

独立成分按实际义项学习，用词目和中文释义说明其普通用法。已有同义词条时，复用其稳定 ID。词缀可以作为概念卡，Word 保留连字符或适用语言的附着标记，Meaning 先给核心功能，Notes 再列常见组合。独立同形词有常用义项时，可在词缀卡上用一句话辨析。使用完整组合写例句，便于理解和朗读。

**示范用例 `-ward`**。可用的 Meaning 为"方向后缀，表示朝某个方向或地点"。Notes 可先说明独立名词 `ward` 常指病房或病区，再解释 `back + -ward` 表示向后。还可列 `upward`（向上）、`downward`（向下）和 `homeward`（朝家的方向）。例句可用 `She took a step backward.`。当前词库没有 `backward` 或其他以 `-ward(s)` 结尾的词目，因此本稿保留这张示范。若将来有实际用例，再评估是否单独收录。 [Collins《backward》](https://www.collinsdictionary.com/dictionary/english/backward) · [Collins《ward / -ward》](https://www.collinsdictionary.com/dictionary/english/ward)

## 首批新增成分草案

以下 7 项拟设为优先级 1。英文卡使用 `en`，日文卡使用 `ja`。词缀卡复用现有词条的 `prefix` 词性写法。标签列列出拟使用的完整源标签。两张词缀卡通过完整单词练习，首批省略词缀的独立读音。

| 编号 | 拟用稳定 ID        | Word  | 词性   | Meaning                                    | Notes 文案                                                                                                                   | Example                                 | Pronunciation | Tags                              | 来源                                                                               |
| :--- | :----------------- | :---- | :----- | :----------------------------------------- | :--------------------------------------------------------------------------------------------------------------------------- | :-------------------------------------- | :------------ | :-------------------------------- | :--------------------------------------------------------------------------------- |
| C01  | prefix-re-again    | `re-` | prefix | 表示再次、重新做某事的前缀。               | 常见组合有 retry（重试）、reuse（重复利用）、recharge（重新充电）和 reattach（重新连接）。                                   | Please retry the operation.             | 省略          | `prefix`、`general`、`zelda-totk` | [Collins《re-》](https://www.collinsdictionary.com/dictionary/english/re)          |
| C02  | prefix-un-reversal | `un-` | prefix | 接在部分动词前，表示解除或逆转先前的动作。 | 常见组合有 unlock（解锁）、unregister（取消注册）、unmount（卸载、卸下）和 unfuse（解除融合）。形容词中的 un- 还可表示否定。 | Please unlock the door.                 | 省略          | `prefix`、`general`、`zelda-totk` | [Collins《un-》](https://www.collinsdictionary.com/dictionary/english/un)          |
| C03  | shot-firing        | shot  | noun   | 一次射击。                                 | 在 headshot 中表示一次射击，head 指命中部位。                                                                                | Her first shot hit the target.          | `/ʃɑt/`       | `noun`、`combat`、`zelda-totk`    | [Collins《shot》](https://www.collinsdictionary.com/dictionary/english/shot)       |
| C04  | trail-path         | trail | noun   | 步道，常指山林或野外可步行的小路。         | trailhead 指这条步道的入口。另一张卡 trail-story 学习踪迹和线索的用法。                                                      | Follow the trail to the lake.           | `/treɪl/`     | `noun`、`terrain`、`zelda-totk`   | [Collins《trail》](https://www.collinsdictionary.com/dictionary/english/trail)     |
| C05  | try-general        | try   | verb   | 尝试，试着做某事。                         | retry 表示失败后再试一次。                                                                                                   | Try again after a short break.          | `/traɪ/`      | `verb`、`general`                 | [Collins《try》](https://www.collinsdictionary.com/dictionary/english/try)         |
| C06  | use-general        | use   | verb   | 使用，利用某物实现目的。                   | reuse 表示同一件东西可以再次使用。                                                                                           | We can use this box to carry the tools. | `/juz/`       | `verb`、`general`、`zelda-totk`   | [Collins《use》](https://www.collinsdictionary.com/dictionary/english/use)         |
| C07  | sekai              | 世界  | noun   | 世界，人们生活的天地或特定的领域。         | 新世界中的世界读せかい，指所谈论的世界。                                                                                     | 世界にはいろいろな言語がある。          | `せかい`      | `noun`、`daily`                   | [小学馆《数字大辞泉》「世界」](https://kotobank.jp/word/%E4%B8%96%E7%95%8C-546855) |

英文普通词的读音引用采用字典美式区段，日语读音采用假名。按 [Notes 引用格式](ENTRY_SCHEMA.md#notes-references) 记录表列字典和 URL。为 IPA 新增出处时写明美式和查阅日期 2026-11-30。每条 Notes 按首次引用顺序编号。示例句为复习用例。`re-` 与 `un-` 的拼写和词缀类型沿用词典用法。

## 首批先修草案

方向为成分在前，整词在后。下表的 19 条边均为拟追加项，涉及 15 个整词。保留这些整词当前的学习优先级和已有先修。词缀或成分已经能在构词栏解释清楚时，可保留原文。

| 编号 | 现有整词                                                  | 追加的先修 ID                                                       | 学习理由                                  |
| :--- | :-------------------------------------------------------- | :------------------------------------------------------------------ | :---------------------------------------- |
| P01  | [`retry-workflow`](../entries/retry-workflow.yml)         | `prefix-re-again`、`try-general`                                    | 区分尝试和再次尝试。                      |
| P02  | [`reuse-general`](../entries/reuse-general.yml)           | `prefix-re-again`、`use-general`                                    | 区分一次使用与再次利用。                  |
| P03  | [`recharge-general`](../entries/recharge-general.yml)     | `prefix-re-again`                                                   | 再次充能。                                |
| P04  | [`rerender-react`](../entries/rerender-react.yml)         | `prefix-re-again`                                                   | 保留 render-react，补足重新执行的含义。   |
| P05  | [`reattach-general`](../entries/reattach-general.yml)     | `prefix-re-again`                                                   | 保留 attach-general，补足再次连接的含义。 |
| P06  | [`re-entry-tech`](../entries/re-entry-tech.yml)           | `prefix-re-again`                                                   | 识别再次进入的含义。                      |
| P07  | [`unlock-general`](../entries/unlock-general.yml)         | `prefix-un-reversal`                                                | 理解解除锁定。                            |
| P08  | [`unregister-tech`](../entries/unregister-tech.yml)       | `prefix-un-reversal`                                                | 保留 register-tech，补足取消登记的含义。  |
| P09  | [`unmount-tech`](../entries/unmount-tech.yml)             | `prefix-un-reversal`                                                | 保留 mount-tech，补足撤销挂载的含义。     |
| P10  | [`unfuse-general`](../entries/unfuse-general.yml)         | `prefix-un-reversal`、[`fuse-general`](../entries/fuse-general.yml) | 先学融合及解除动作的构词功能。            |
| P11  | [`headshot-combat`](../entries/headshot-combat.yml)       | [`head-general`](../entries/head-general.yml)、`shot-firing`        | 分别理解头部和一次射击。                  |
| P12  | [`trailhead-terrain`](../entries/trailhead-terrain.yml)   | `trail-path`                                                        | 先理解路线本身及其入口的区别。            |
| P13  | [`shinsekai`](../entries/shinsekai.yml)                   | `sekai`                                                             | 先理解世界义，再学习新世界。              |
| P14  | [`reaction-general`](../entries/reaction-general.yml)     | [`react-general`](../entries/react-general.yml)                     | 由普通动词用法理解对应名词。              |
| P15  | [`resistance-general`](../entries/resistance-general.yml) | [`resist-general`](../entries/resist-general.yml)                   | 由抵抗动作理解对应名词。                  |

已存在的学习关系包括 `durable-general → durability-equipment`、`daigaku → daigakusei`，以及 `gaikoku` 和 `jin-nationality-suffix` 到 `gaikokujin` 的关系。保留这些边，避免重复添加。日语 `世界 → 新世界` 只加直接先修。现有句子已经依赖 `shinsekai`，可沿这条链获得同样的学习顺序。

## 暂缓项与误拆风险

- `trail-story` 的当前义项是踪迹和线索。步道义另设候选。 `head-general` 的头部义可解释 `headshot`。 `trailhead` 中 `head` 表示起点，继续在该整词的构词说明中解释。
- `charge-electricity` 是名词电荷或存储的电量。 `recharge` 的动词基础是给设备充电。首批只提议它依赖 `re-`，待全库复核后再决定充电义是否值得建卡。
- `un-` 可表达否定，也可表达解除等方向。首批词缀卡只练解除动作。 `untracked`、`unstaged`、`unclaimed` 等保留现有说明，待核对其实际用法后再判断是否值得独立学习。
- `react-general` 是普通动词，`react-library` 是产品名称。 `reaction` 对应普通动词。拼写重合不足以建立 React 产品与这个词族的先修。
- 原词已充分解释意义时，继续保留原卡。增加过多先修会推迟常见整词。专名、历史词根和容易误判的拼写组合逐项查证。

## 获批后的实施与验证

1. 重新核对审阅批次、稳定 ID、词义和工作树。记录词条、媒体哈希和生成导出基线，保留在途改动。新增条目使用表列 ID 和对应的 `entries/<id>.yml`。
2. 只写获批的成分卡、构词说明及先修边。已有内容按原字段保留。关系对照卡需要另行批准。词缀和独立成分的录音单独处理。
3. 检查新增边的方向、重复、缺失 ID 和循环。首先验证当前独立学习的 `zelda-totk` 主题包含新先修的直接和间接依赖。其他独立主题如需调整，列出缺口和拟加标签供审阅，避免顺手扩张标签范围。
4. 运行 `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go`、`go run scripts/build/main.go` 和 `git diff --check`。单独读取新文件做格式检查。重复构建并比较字节。
5. 核对所有获批成分在全库及适用主题过滤后排在整词之前，确认未批准的字段与媒体哈希保持一致。记录新增卡、先修边及 `StudyOrder` 的变化。Anki 中的新卡顺序依照 [现有导入和重排步骤](LEARNING_ORDER.md#apply-the-order-in-anki) 应用。真实导入、显示及播放另行记录。

## 首批实施结果

- 已新增 7 张优先级为 1 的成分卡，并为 15 个现有词追加 19 条先修。已有先修、优先级和其他字段均已核对。未生成新媒体，2,446 个现有媒体文件的哈希均一致。
- Go 测试、`go vet`、词库验证和 `git diff --check` 均通过。已单独检查新增文件的格式。两次正式构建与临时构建的 TSV 字节一致，导出共 1,946 条记录、19 列。已有条目的导出差异只涉及 `StudyOrder`。
- 19 条新增边都通过了全库导出顺序核对。`zelda-totk` 筛选保留 724 条，252 条直接先修均在对应整词之前。已检查该筛选范围内的间接先修。
- 单独筛选 `codex-cli` 或 `agent-harness` 时，`retry-workflow` 的两个新先修缺席。可考虑给 `prefix-re-again` 和 `try-general` 补相应主题标签。单独筛选 `react` 时，`rerender-react` 缺 `prefix-re-again`，`unmount-tech` 缺 `prefix-un-reversal`，可考虑给两个词缀补 `react` 标签。审查修正已为三张基础卡补齐主题标签，并核对了筛选后的先修顺序。
- 已保留其他在途改动。真实 Anki 导入、重排和播放尚未验证。全库后续候选仍待逐项复核。
