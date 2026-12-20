# 多语言词汇纯文本导出计划

**状态：已批准并实施。** [使用说明](../README.md#export-a-plain-text-word-list)涵盖语言、标签和分隔符。

## 导出目标

为其他背词软件生成 UTF-8 纯文本文件 `dist/words.txt`。每项只保留所选语言的词头或完整短语，不输出标题、编号、音标、释义、标签或学习序号。

**沿用全库 StudyOrder。** 从同一批 YAML 生成的 TXT 应当与 Anki 导出中的词条相对顺序一致。即使某些词条被排除，也不能重新计算剩余词条的学习顺序。

## 命令设计

在仓库根目录运行以下命令。

| 参数 | 默认值 | 可选值 |
| --- | --- | --- |
| `--languages` | `en` | 单个主语言代码或英文逗号分隔的多个代码，如 `ja`、`en,ja,ko` |
| `--separator` | `newline` | `newline` 每行一项，`comma` 用英文逗号连接，不加空格 |
| `--include-tags` | 不限制 | 只保留命中任一指定标签的词条，多个标签用英文逗号分隔 |
| `--exclude-tags` | 不排除 | 一个标签或英文逗号分隔的多个标签 |

```bash
go run scripts/export-words/main.go
go run scripts/export-words/main.go --languages en
go run scripts/export-words/main.go --languages ja
go run scripts/export-words/main.go --languages ko
go run scripts/export-words/main.go --languages en,ja,ko --exclude-tags tech --separator comma
go run scripts/export-words/main.go --include-tags zelda-totk
go run scripts/export-words/main.go --include-tags zelda-totk,tech --separator comma
go run scripts/export-words/main.go --exclude-tags zelda-totk
go run scripts/export-words/main.go --exclude-tags zelda-totk,tech --separator comma
```

## 处理顺序

1. 从仓库根目录调用 [Load](../internal/vocabulary/entries.go) 读取并验证整个词库。保留现有警告。直接读取 YAML，无需预先构建 TSV。
2. 在 `internal/vocabulary` 内复用 [learningOrder](../internal/vocabulary/learning.go)，与 [Anki 导出](../internal/vocabulary/export.go) 使用同一套[学习顺序](LEARNING_ORDER.md#model)。先修优先，直接和间接先修继承需要它们的最新批次。可选词条按批次从新到旧、优先级从小到大排列，最后按稳定 ID 决定同序项。不要直接采用 Load 返回的 ID 顺序。
3. 按规范化后的 BCP 47 主语言筛选。省略 `--languages` 时只选英语，显式指定时用所选集合替换默认值。`en` 匹配 `en`、`en-US` 等。多选取并集，按全库顺序混排到同一文件，参数顺序不影响输出。所有语言均要求 `pronunciation` 非空，接受日语假名和带口音标记的英语音标。仅有 Notes 发音提示或 MP3 的词条不符合条件。无需自行解析 IPA。
4. 按 YAML 的 `tags` 精确匹配。使用 `--include-tags` 时，至少命中一个指定标签才保留；使用 `--exclude-tags` 时，命中任一指定标签即跳过。两者都省略时不按标签过滤。无标签词条在包含模式下跳过，在排除模式下保留。被排除的先修词也不强行补回。
5. 对通过筛选的 `word` 复用 `normalizedWord`，转小写、去掉首尾空白并合并连续空白。保留短语、连字符、缩写和其他标点。无大小写之分的文字保持原样，不转写为罗马字。跨语言按规范化结果统一去重，只在第一次符合条件时写入有序列表。不得按字母、数字或集合遍历顺序重新排列。
6. 按指定分隔符写出。命令行单独报告全库数量、各选中语言的匹配数量和有读音数量、标签筛选剔除数、去重数和最终输出数。

例如，假设学习顺序依次为带排除标签的 `Build`、符合条件的 `review`、符合条件的 `build`、符合条件的 `Review`。逗号模式应输出 `review,build`。第一个 Build 被过滤，不能提前占用 build 的位置。

## 边界与保护

- 语言参数使用 BCP 47 主语言代码，不限定为英日韩。去掉各项首尾空白，规范大小写并合并重复代码。显式空值、空列表项或无效代码报错。有效语言暂无词条时提示并继续处理其他所选语言。
- `--include-tags` 与 `--exclude-tags` 互斥。同时传入时，无论参数顺序、标签是否重叠或参数值是否为空，都在写文件前报错并保留原文件。
- 两种标签参数单独使用时规则相同。空字符串表示不过滤。去掉标签两端空白，合并重复标签。对照全库标签检查拼写，遇到未知标签、非空列表中的空项、无效分隔符或额外位置参数时明确报错。
- 逗号模式遇到词条内部含英文逗号时终止并提示改用换行，避免导入软件把一个词组拆成多个词。零结果时报错并保留旧文件。
- 先完整生成结果，再通过同目录临时文件原子替换目标。校验或写入失败时保留旧文件。确认生成的 TXT 不进入版本控制。
- 使用 Go 标准库和现有词库逻辑。只增加导出入口、必要的包内逻辑、回归测试和 [README](../README.md) 用法。保持现有 YAML、媒体、依赖、Anki TSV 格式、模板和调度不变。

## 默认英语模式试算基线

根据规划时的 `dist/vocabulary.tsv` 试算，全库 3,200 条，其中英语 2,817 条，具有完整书面读音字段的英语词条 1,825 条。下表是去重后的结果，用于检查筛选逻辑，词库变化后应重新计算。

| 排除标签 | 输出项数 |
| --- | ---: |
| 无 | 1,734 |
| `zelda-totk` | 719 |
| `tech` | 1,289 |
| `zelda-totk,tech` | 260 |

| 仅包含标签 | 输出项数 |
| --- | ---: |
| `zelda-totk` | 1,062 |
| `tech` | 491 |
| `zelda-totk,tech` | 1,495 |

同一个词可能同时有带标签和不带标签的不同词条。包含和排除模式各自筛选后再去重，两组数量相加可能超过未筛选的总数。

## 批准后的验收

- 覆盖新旧批次、间接先修、同批优先级和同序项。专门构造一个会被过滤的新词，它的旧先修仍应保留在全库排序提升后的位置。
- 验证省略语言与显式 `en` 输出一致。覆盖仅日语、仅韩语、英日韩混排、参数换序、跨语言同形词、无匹配语言和非法参数。
- 覆盖英语地区标签、空读音、仅 Notes 提示、非英语、同词不同义、大小写、短语、重复标签和包含和排除模式下的单标签与多标签、无标签词条和空值。验证先过滤再去重，多标签命中只输出一次。
- 同时指定两种标签参数时，覆盖参数顺序颠倒、标签不相交和一方为空的情况，均应失败且原文件不变。
- 验证默认换行和英文逗号两种输出、无效参数、文件写入失败和旧文件保护。重复执行同一命令应得到相同字节。
- 运行 `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go`、`go run scripts/build/main.go` 和 `git diff --check`。单独检查新增文件。
- 用同一份词库按 TSV 的 StudyOrder 独立核对上述七组结果，逐项比较内容和顺序。确认 TXT 导出不会改写 TSV。单独报告第三方软件实际导入是否经过验证。

## 验收结果

- Go 测试、静态检查、词库校验和空白检查通过。两次构建的 Anki TSV 均与原文件逐字节一致。
- 按 TSV 的 StudyOrder 独立筛选，以上七组英文结果的内容和顺序全部一致。默认 TXT 重复导出一致，共 1,734 项。
- 日语导出 383 项。英日韩混排共 2,117 项，交换语言参数顺序不影响结果。当前词库没有韩语词条，韩语单选的成功路径使用测试数据验证。
- 已验证参数冲突、无匹配结果、词条内含逗号以及替换失败时的输出保护。未测试第三方软件实际导入。
