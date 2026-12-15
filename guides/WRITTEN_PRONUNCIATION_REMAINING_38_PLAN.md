# 剩余 38 条英文书面读音复核

2026-12-15 · A01–A02、B01–B03、C01–C02 已全部批准并写入 Notes。D01–D31 按计划暂缓。依据 [词条规范](ENTRY_SCHEMA.md#pronunciation)。

实施前全库 3,148 条。英语 2,765 条中 1,788 条有完整字段，939 条仅有发音提示，38 条两者皆无。日语 383 条均有读音。逐项复核这 38 条（33 条游戏、4 条宠物食品、1 条软件），其余只统计覆盖。按小写和原拼写查询 Oxford Advanced Learner’s Dictionary，仅 Sonia 有同名人名结果。未命中只说明本轮证据不足。

没有一条可直接写入完整 pronunciation。A 组两条为品牌联想。B 组三条仅作拼写联想，C 组两条仅作同名对照，均不证明目标读法。其余 31 条暂缓。实施后无提示项为 31 条。完整字段缺口仍为 977 条。

## 写入约定

以下代码块依次给出 Notes 首行、来源标记、新增参考文献。首行后空一行，保留玩法和原正文。在最后一组 Source 后、已有配图和游戏文本标记前插入来源标记，无 Source 时放在正文末。文献放在唯一的 --- References --- 下，按首次出现编号。旧正文引用及对应文献编号同步增加新增文献数，原有链接、说明和顺序保留。已引用的品牌说明不重复添加。

## A 品牌说明明确关联的词

[Champion Petfoods 品牌介绍](https://distributororder.championpetfoods.com/)支持两个名称与下列词的联系。原卡分别已引为 [2] 和 [1]，调整后为 [4] 和 [2]。词典只支持地名或普通词读音。

### A01 · ACANA · [acana-pet-food](../entries/acana-pet-food.yml)

proper noun · 爱肯拿；销售猫粮和狗粮的宠物食品品牌。

```text
发音提示：品牌名关联的两个地名是 Alberta /ælˈbɜːrtə/ [1]、Canada /ˈkænədə/ [2]。这里只标地名读音，ACANA 的读法尚未核实。
Pronunciation source: [1] [2]
[1] Oxford Advanced Learner’s Dictionary — Alberta noun | https://www.oxfordlearnersdictionaries.com/definition/english/alberta | US, accessed 2026-12-15
[2] Oxford Advanced Learner’s Dictionary — Canada noun | https://www.oxfordlearnersdictionaries.com/definition/english/canada | US, accessed 2026-12-15
```

### A02 · ORIJEN · [orijen-pet-food](../entries/orijen-pet-food.yml)

proper noun · 原始猎食渴望（简称「渴望」）；销售猫粮和狗粮的宠物食品品牌。

```text
发音提示：品牌名关联的英语词 origin（起源）读 /ˈɔːrɪdʒɪn/ [1]。ORIJEN 的读法尚未核实。
Pronunciation source: [1]
[1] Oxford Advanced Learner’s Dictionary — origin noun | https://www.oxfordlearnersdictionaries.com/definition/english/origin | US, accessed 2026-12-15
```

## B 可选拼写联想

只对照可见字母，不推断官方构词或连读。B03 的词典条目列有矿物义，书面音标标为 General American 和 Received Pronunciation。

### B01 · Breezer · [breezer-zelda](../entries/breezer-zelda.yml)

proper noun · 乌玛纳利号；音乐家的马车名称。

```text
发音提示：Breezer 开头可联想 breeze（微风）/briːz/ [1]。仅作拼写联想，马车名读法未核实。
Pronunciation source: [1]
[1] Oxford Advanced Learner’s Dictionary — breeze noun | https://www.oxfordlearnersdictionaries.com/definition/english/breeze_1 | US, accessed 2026-12-15
```

### B02 · Wortsworth · [wortsworth-zelda](../entries/wortsworth-zelda.yml)

proper noun · 里德乌；古代石碑研究人员。

```text
发音提示：Wortsworth 末尾可联想 worth（值得的）/wɜːrθ/ [1]。仅作拼写联想，人名读法未核实。
Pronunciation source: [1]
[1] Oxford Advanced Learner’s Dictionary — worth adjective | https://www.oxfordlearnersdictionaries.com/definition/english/worth_1 | US, accessed 2026-12-15
```

### B03 · Zonaite · [zonaite-zelda](../entries/zonaite-zelda.yml)

noun · 左纳尼乌姆；用于左纳乌技术相关制作和交换的矿石材料。

```text
发音提示：Zonaite 末尾可联想矿物名中常见的 -ite /-aɪt/ [1]。仅作拼写联想，游戏矿石名读法未核实。
Pronunciation source: [1]
[1] Wiktionary — -ite (English, Etymology 1) | https://en.wiktionary.org/wiki/-ite | US, accessed 2026-12-15
```

## C 同名对照（已批准）

词典对象不同，容易误读为角色或软件的标准念法。仅在希望学习同名词时选用。

### C01 · Sonia · [sonia-zelda](../entries/sonia-zelda.yml)

noun · 索尼娅；古代海拉鲁的王后。

```text
发音提示：英语人名 Sonia 有 /ˈsəʊnjə/ [1] 这一读法。游戏中王后的读法尚未核实。
Pronunciation source: [1]
[1] Oxford Advanced Learner’s Dictionary — Sonia | https://www.oxfordlearnersdictionaries.com/definition/english/sonia | US, accessed 2026-12-15
```

### C02 · Hermes · [hermes-agent-ai](../entries/hermes-agent-ai.yml)

proper noun · 此处指 Nous Research 的 Hermes Agent，开源 AI 智能体项目。

```text
发音提示：希腊神话中的 Hermes 英语读作 /ˈhɝmiːz/ [1]。这里只对照同名神祇，Hermes Agent 的产品读法尚未核实。
Pronunciation source: [1]
[1] Wiktionary — Hermes (English, Greek mythology) | https://en.wiktionary.org/wiki/Hermes | US, accessed 2026-12-15
```

## D 暂缓写入

以下各项均未查到可匹配当前对象且标明口音的完整英文 IPA。日文名、配音、玩家拼读和搜索摘要均不用于推算。

| 编号 | ID | Word | 具体限制 |
| --- | --- | --- | --- |
| D01 | [chuchu-zelda](../entries/chuchu-zelda.yml) | Chuchu | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D02 | [draconification-zelda](../entries/draconification-zelda.yml) | draconification | -ification 的书面转写未注明口音，录音地域不能替代。 |
| D03 | [eustus-zelda](../entries/eustus-zelda.yml) | Eustus | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D04 | [fregate-pet-food](../entries/fregate-pet-food.yml) | Fregate | 不能从相似的外语普通词推定品牌读法。 |
| D05 | [frox-zelda](../entries/frox-zelda.yml) | Frox | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D06 | [genli-zelda](../entries/genli-zelda.yml) | Genli | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D07 | [gibdo-zelda](../entries/gibdo-zelda.yml) | Gibdo | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D08 | [gleeok-zelda](../entries/gleeok-zelda.yml) | Gleeok | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D09 | [horriblin-zelda](../entries/horriblin-zelda.yml) | Horriblin | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D10 | [hylian-zelda](../entries/hylian-zelda.yml) | Hylian | -ian 有多种读法，未能确定此处变体。 |
| D11 | [josha-zelda](../entries/josha-zelda.yml) | Josha | 不能套用 Joshua 的读音。 |
| D12 | [keese-zelda](../entries/keese-zelda.yml) | Keese | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D13 | [kilton-zelda](../entries/kilton-zelda.yml) | Kilton | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D14 | [koltin-zelda](../entries/koltin-zelda.yml) | Koltin | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D15 | [korok-zelda](../entries/korok-zelda.yml) | Korok | 其他语言同形词不能证明游戏族名读法。 |
| D16 | [lizalfos-zelda](../entries/lizalfos-zelda.yml) | Lizalfos | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D17 | [lynel-zelda](../entries/lynel-zelda.yml) | Lynel | 玩家拼读有分歧。 |
| D18 | [moblin-zelda](../entries/moblin-zelda.yml) | Moblin | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D19 | [moragia-zelda](../entries/moragia-zelda.yml) | Moragia | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D20 | [nutro-pet-food](../entries/nutro-pet-food.yml) | Nutro | 未核实品牌读法或可靠全称。 |
| D21 | [pelison-zelda](../entries/pelison-zelda.yml) | Pelison | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D22 | [poe-zelda](../entries/poe-zelda.yml) | Poe | 英语姓氏不能证明游戏中地底灵魂的读法。 |
| D23 | [purah-zelda](../entries/purah-zelda.yml) | Purah | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D24 | [rauru-zelda](../entries/rauru-zelda.yml) | Rauru | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D25 | [riju-zelda](../entries/riju-zelda.yml) | Riju | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D26 | [stalkoblin-zelda](../entries/stalkoblin-zelda.yml) | Stalkoblin | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D27 | [teba-zelda](../entries/teba-zelda.yml) | Teba | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D28 | [tulin-zelda](../entries/tulin-zelda.yml) | Tulin | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D29 | [yona-zelda](../entries/yona-zelda.yml) | Yona | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D30 | [yunobo-zelda](../entries/yunobo-zelda.yml) | Yunobo | 未核实该游戏专名的英文读法或可独立引用的构词成分。 |
| D31 | [zonai-zelda](../entries/zonai-zelda.yml) | Zonai | 族名不可由矿石名反推。 |

## 批准后的核验

重新检查 Git 状态和获批 ID，快照原 YAML、导出及媒体哈希。只改获批 Notes。遇到原文变化先核对。保留所有录音，不改工具、模板或 Anki。

```sh
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

按 ID 对比导出，仅获批 Notes 可变。检查引用目标、空 pronunciation、StudyOrder、音频引用和媒体哈希，复算剩余数量并回填结果。导出检查与人工听辨、Anki 真机验证分开记录。

## 实施结果

2026-12-15 已写入 7 条提示及 8 条词典引用。英语仅有提示的词条增至 946 条，31 条仍无提示。全库 YAML 对照快照仅 7 条 Notes 变化，媒体哈希相同。验证和构建均通过，3,148 行导出仅上述 7 行 Notes 变化，提示与来源链接已核对，完整读音、音频引用和 StudyOrder 不变。未做人工听辨或 Anki 真机测试。
