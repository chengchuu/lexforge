# 第十三批英语音标审阅计划

**已批准并实施。** 规划基线为 2026-11-28。用户批准 B13-P01 至 B13-P04，2026-11-29 写入四项书面音标及 Notes 来源。读音规则为美式优先、英式其次，两者经合理查找仍无法核实时，接受来源明确标注的其他英语变体。[读音规范](ENTRY_SCHEMA.md#pronunciation) · [补音标流程](MAINTENANCE_PROMPTS.read.md#backfill-missing-pronunciation)

## 基线与范围

英语共 1,590 项，已有书面读音 1,040 项，缺失 550 项。日语共 243 项，均已有读音。本批记录 10 项有具体查证结果的词条。其中拟补 4 项，美式 3 项、英式 1 项。暂缓 6 项。其余 540 项未列入本批逐项决定。既往查证详情见[第十二批计划](EN_PRONUNCIATION_ENRICHMENT_BATCH_12_PLAN.md)和[《王国之泪》音标计划](TOTK_PRONUNCIATION_ENRICHMENT_PLAN.md)。

本批没有找到可采用的澳式、加拿大式或新西兰式转写。Oxford University Press 对这些变体提供发音模型说明。具体词条仍需有标注相应变体的 IPA，模型本身不提供本批词条的读音证据。[OED 世界英语发音模型](https://s3.eu-west-1.amazonaws.com/com.idmgroup.oed100.sounds.prod/wp-content/uploads/World-Englishes-pronunciation-in-the-OED.pdf)

## 已批准的音标

| 编号    | 词条                                                        | 词性与当前释义                                                     | 拟写入的 `pronunciation` |
|:--------|:------------------------------------------------------------|:-------------------------------------------------------------------|:-------------------------|
| B13-P01 | [accessor-tech](../entries/accessor-tech.yml)               | `noun`，属性访问器                                                 | `/əkˈsesər/`             |
| B13-P02 | [initializer-tech](../entries/initializer-tech.yml)         | `noun`，初始化表达式；在创建或声明值时给出初始值的表达式。         | `/ɪˈnɪʃəˌlaɪzər/`        |
| B13-P03 | [namespace-typescript](../entries/namespace-typescript.yml) | `noun`，命名空间；组织一组命名成员、通过限定名称访问的作用域结构。 | `UK /ˈneɪmspeɪs/`        |
| B13-P04 | [cooking-pot-cooking](../entries/cooking-pot-cooking.yml)   | `phrase`，烹饪锅                                                   | `/kʊkɪŋ pɑt/`            |

### 拟追加到 Notes 的原文

**B13-P01。** 有道词典正文列出计算机中的属性访问器义和标为美式的整词转写。采用该页所示的美式重音。

```text
Pronunciation source: Youdao Dictionary — accessor, computing noun. https://dict.youdao.com/result?lang=en&word=accessor (accent: US; accessed 2026-11-28).
```

**B13-P02。** 有道词典正文的编程名词义包含给出初始值的表达式，并列出完整的美式转写。

```text
Pronunciation source: Youdao Dictionary — initializer, programming noun. https://dict.youdao.com/result?lang=en&word=initializer (accent: US; accessed 2026-11-28).
```

**B13-P03。** 有道词典的计算机名词条目将书面转写标为英式。此次查到的 [Wiktionary 条目](https://en.wiktionary.org/wiki/namespace) 给出同样的书面转写，US 标签仅标在录音旁边。已查看的正文中未取得明确标为美式的书面 IPA，因此采用英式。

```text
Pronunciation source: Youdao Dictionary — namespace, computing noun. https://dict.youdao.com/w/namespace/ (accent: UK; accessed 2026-11-28). The inspected sources did not establish an explicitly US-labeled written transcription.
```

**B13-P04。** SpanishDictionary.com 在同一个完整短语页面提供 US 与 UK 的 IPA。将 US 栏的排版音节和词间空白写成一行，保留原音段。来源未标重音，本草案也不加重音。

```text
Pronunciation source: SpanishDictionary.com — cooking pot, English Pronunciation. https://www.spanishdict.com/pronunciation/cooking%20pot (accent: US; accessed 2026-11-28). The source does not mark stress.
```

## 本批暂缓

| 稳定 ID                                                         | 本轮证据及缺项                                                                                                                                                                                                                                               |
|:----------------------------------------------------------------|:-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| [ranged-combat](../entries/ranged-combat.yml)                   | Cambridge 显示的是动词原形 `range` 的转写。Collins 的整词转写对应建筑义，两处均未核实卡片中的远程战斗义。[Cambridge](https://dictionary.cambridge.org/dictionary/english/ranged) · [Collins](https://www.collinsdictionary.com/us/dictionary/english/ranged) |
| [greaves-clothing](../entries/greaves-clothing.yml)             | 有道的音标所在条目主要列脂渣和姓氏义，护胫出现在例句中。暂缺明确对应护胫复数义的可靠整词转写。[有道词典](https://dict.youdao.com/result?lang=en&word=greaves)                                                                                                |
| [year-over-year-finance](../entries/year-over-year-finance.yml) | Cambridge 收录对应财务义和英美音频。可读页面中未显示该词形的书面 IPA。[Cambridge](https://dictionary.cambridge.org/us/dictionary/english/year-over-year)                                                                                                     |
| [pre-market-finance](../entries/pre-market-finance.yml)         | Cambridge 收录对应盘前交易义。可读页面中未显示该词形的书面 IPA。[Cambridge](https://dictionary.cambridge.org/dictionary/english/pre-market)                                                                                                                  |
| [event-loop-javascript](../entries/event-loop-javascript.yml)   | Wiktionary 收录编程义和整短语 IPA，但未标注该转写的英语变体。Cambridge 发音页未取得可核对正文。[Wiktionary](https://en.wiktionary.org/wiki/event_loop)                                                                                                       |
| [arowana-general](../entries/arowana-general.yml)               | Cambridge 和 Collins 对应页面未取得可用正文。查到的部分明确标注转写属于其他语言，不能作为英语读音。[芬兰语词条示例](https://en.wiktionary.org/wiki/aravana)                                                                                                  |

## 批准后实施与验证

1. 重新核对批准的稳定 ID、当前读音、Notes 和录音。确认目标仍为空，记录变更前的 YAML、导出和媒体哈希。
2. 只填写批准的 `pronunciation`，原样追加对应 Notes 来源行。保留已有文本、音频及口音设置。若四项都批准且基线无变化，英语书面读音缺项将由 550 降至 546。
3. 运行 `go run scripts/validate/main.go`、`go run scripts/build/main.go` 和 `git diff --check`。比较两次构建结果，并确认 TSV 仅在批准的词条上变更 Pronunciation 和 Notes。核对现有录音、音频引用及 StudyOrder 保持原状。
4. 记录实际实施结果和剩余缺项。书面音标查证与真人听审、Anki 实机显示分别记录。

## 实施结果

四项音标与 Notes 均按批准文案写入。英语书面读音缺项从 550 降至 546，本批暂缓的 6 项仍未填写。

`go run scripts/validate/main.go`、`go run scripts/build/main.go` 和 `git diff --check` 通过。两次导出字节一致，包含 1,833 行、每行 19 列。与变更前导出相比，只有这四项的 Pronunciation 和 Notes 发生变化，音频引用和 StudyOrder 保持原样。媒体 SHA-256 均一致。

本次检查了 YAML 和 TSV 中的书面值。真人听审和 Anki 实机显示尚未验证。
