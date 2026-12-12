# 餐厅服务日语导入计划

状态: 已于 2026-12-12 实施。未生成音频，未提交，未改 Anki。

规划日期: 2026-12-01。规划时工作树干净，`HEAD` 为 `3247028d`。这个修订号和工作树状态是规划当时的观察，实施前要重新确认。

## 授权与范围

本文件只提出可审阅的导入计划。创建本文件不批准实施。实施前须另行明确批准。批准前不要新增或修改 `entries/`、`media/`、生成导出、实现、模板、依赖或配置，不要生成音频，不要提交，也不要操作 Anki。

范围来自本次学习目标：用本仓库学习在普通餐厅从进门到离开时和店员交谈。语言是日语。学习者是客人。少量店员套话只做听懂。不是居酒屋、旅馆餐厅或酒店礼宾的专用说法，也不收录菜单上的菜名。

依据 [AGENTS.md](../AGENTS.md)、[README](../README.md)、[词条规范](ENTRY_SCHEMA.md)、[学习顺序](LEARNING_ORDER.md) 和 [维护提示](MAINTENANCE.prompt.md)。没有本地语料文件。下面的词典和用法页面是读音与用法依据，不是词库里已有的来源文件。访问日期都是 2026-12-01。

| 编号 | 来源 | 用在本计划里的范围 |
| --- | --- | --- |
| S1 | [精選版 日本国語大辞典：いらっしゃいませ](https://kotobank.jp/word/%E3%81%84%E3%82%89%E3%81%A4%E3%81%97%E3%82%83%E3%81%84%E3%81%BE%E3%81%9B-206933) | 店员欢迎语。客人通常不回这句。 |
| S2 | [デジタル大辞泉：予約](https://kotobank.jp/word/%E4%BA%88%E7%B4%84-146506) | 读取 よやく。餐厅用语义 1，先约好席。语义 2 是法律契约，不作为本卡释义。 |
| S3 | [デジタル大辞泉：注文](https://kotobank.jp/word/%E6%B3%A8%E6%96%87-176961) | 读取 ちゅうもん。语义 1，指定物品请对方提供。 |
| S4 | [デジタル大辞泉：会計](https://kotobank.jp/word/%E4%BC%9A%E8%A8%88-42288) | 读取 かいけい。餐厅用语义 1，付账。语义 2 是会计制度，不作为本卡释义。 |
| S5 | [デジタル大辞泉：一人](https://kotobank.jp/word/%E4%B8%80%E4%BA%BA-433437) | 读取 ひとり。人数为一个。同页另有 いちにん 等读法，本卡不用。 |
| S6 | [デジタル大辞泉：二人](https://kotobank.jp/word/%E4%BA%8C%E4%BA%BA-592512) | 读取 ふたり。同页说明也可读 ににん。回答人数时用 ふたり。 |
| S7 | [デジタル大辞泉：以上](https://kotobank.jp/word/%E4%BB%A5%E4%B8%8A-432324) | 读取 いじょう。语义 4 是条目末尾的“结束”。点餐说完用这个意思。 |
| S8 | [デジタル大辞泉：水](https://kotobank.jp/word/%E6%B0%B4-138560) | 读取 みず。 |
| S9 | [デジタル大辞泉：現金](https://kotobank.jp/word/%E7%8F%BE%E9%87%91-491684) | 读取 げんきん。语义 1，当场交付的钱。 |
| S10 | [デジタル大辞泉：有り難う](https://kotobank.jp/word/%E6%9C%89%E9%9B%A3%E3%81%86-428222) | 读取 ありがとう。补说写明郑重时加 ございます。 |
| S11 | [デジタル大辞泉：此れ](https://kotobank.jp/word/%E6%AD%A4%E3%82%8C-505397) | 读取 これ。近称，说话人身边的东西。同形的呼唤感动词另见同站另一页，不并入本卡。 |
| S12 | [デジタル大辞泉：メニュー](https://kotobank.jp/word/%E3%82%81%E3%81%AB%E3%82%86%E3%83%BC-3172983) | 语义 1，菜品表。语义 3 是计算机菜单，不作为本卡释义。 |
| S13 | [デジタル大辞泉：レシート](https://kotobank.jp/word/%E3%82%8C%E3%81%97%E3%83%BC%E3%81%A8-3220759) | 收款凭条，尤其是收银机打出的纸片。 |
| S14 | [デジタル大辞泉：御冷や](https://kotobank.jp/word/%E5%BE%A1%E5%86%B7%E3%82%84-454075) | 读取 おひや。冷的饮用水。只写入水的 Notes，不单建卡片。 |
| S15 | [デジタル大辞泉：商業敬語](https://kotobank.jp/word/%E5%95%86%E6%A5%AD%E6%95%AC%E8%AA%9E-531127) | 收录“ご注文は以上でよろしかったでしょうか”作为过度敬语的例子。本批不把这句列为学习目标。 |
| S16 | [YOLO DISCOVER：餐厅短语](https://discover.yolo-japan.com/ja/column/phrase-01/) | 用法例：いらっしゃいませ、こちらへどうぞ、二人です、これお願いします、お会計お願いします。学习者专栏，不是词典。 |
| S17 | [Native Camp：餐厅点餐流程](https://ja.nativecamp.net/zh-tw/blog/20261013_konbini_restaurant_order_japanese/) | 用法例：何名様ですか、二人です、注文お願いします、お会計お願いします、別々でもいいですか、～でお願いします。学习者文章，不是词典。 |
| S18 | [コトハジメ：お願いします与ください](https://cotohajime.net/onegaishimasu-kudasai/) | 要物时两者常可换；要服务时用 お願いします。文中把“お会計、ください”标为不自然。 |

未核到整句词典条目的读音不写入草案的 `pronunciation`。见文末未决项。

审阅后确认：N01–N19 的 `meaning`、`context`、`word_formation`，以及 Notes 里 `--- References ---` 之前的讲解，用简单英语。例句、词典标题、URL 和参考文献块保持原样。T01–T09 的 Meaning、Context 和 Notes 不改。这是对本批「context 用中文」这一写法的例外。校验接受这些英文字符串。

## 流程与卡片的对应

客人要说的话和要听懂的话如下。自由拼出来的整段对话放在这里，不另建一张“整场脚本”卡。

| 时刻 | 谁说 | 说法 | 计划中的卡片 |
| --- | --- | --- | --- |
| 进门 | 店员 | いらっしゃいませ | N01，只听懂 |
| 问人数 | 店员 | 何名様ですか | N02，只听懂。读音未写入草案 |
| 回答人数 | 客人 | 一人です / 二人です | N04、N05 |
| 有没有预约 | 客人 | 予約しています / 予約していません | N06 的例句和 Notes，不拆成两张卡 |
| 带到座位 | 店员 | こちらへどうぞ | N03，只听懂 |
| 要菜单 | 客人 | メニューをください | N07 |
| 叫人 | 客人 | すみません | 复用 `sumimasen` |
| 开始点 | 客人 | 注文お願いします | N08、N09 |
| 店员催点 | 店员 | ご注文はお決まりですか | N19，只听懂。读音未写入草案 |
| 指着菜单 | 客人 | これお願いします | N10、N11 |
| 数量 | 客人 | 一つ / 二つ | 复用 `hitotsu`、`futatsu`，不改例句 |
| 问推荐 | 客人 | おすすめは何ですか | 复用 `osusume`，例句已经是这一句 |
| 点完 | 客人 | 以上です | N12 |
| 要水 | 客人 | お水ください | N13 |
| 开吃、吃完 | 客人 | いただきます / ごちそうさまでした | 复用 `itadakimasu`、`gochisousama-deshita`。先修 `gochisousama`、`gochisou` 也加标签 |
| 结账 | 客人 | お会計お願いします | N14、N15 |
| 付款方式 | 客人 | カードでお願いします | N16。现金说法放在 Notes |
| 要小票 | 客人 | レシートをください | N17 |
| 离开 | 客人 | ありがとうございました | N18 |
| 应答 | 客人 | はい | 复用 `hai` |

## 候选清单

稳定 ID 已在当前 `entries/` 中按 ID 搜索，没有冲突。同一规范语言内也没有同形词条。英语 `menu-ui`、`card-bootstrap` 和 `cash-finance` 是另一种语言、另一种意义，不复用。

| 编号 | 稳定 ID | Word | 拟定 Meaning | 优先级 | 先修 | 决定 |
| --- | --- | --- | --- | --- | --- | --- |
| N01 | irasshaimase | いらっしゃいませ | Welcome. | 1 | 无 | 新增。客人听懂，自己不说 |
| N02 | nanmei-sama-desu-ka | 何名様ですか | How many people? | 1 | 无 | 新增。读音暂缺 |
| N03 | kochira-e-douzo | こちらへどうぞ | This way, please. | 1 | 无 | 新增。客人听懂 |
| N04 | hitori | 一人 | One person. | 1 | 无 | 新增 |
| N05 | futari | 二人 | Two people. | 1 | 无 | 新增 |
| N06 | yoyaku | 予約 | A reservation. | 1 | 无 | 新增 |
| N07 | menyuu | メニュー | A menu. | 1 | 无 | 新增 |
| N08 | chuumon | 注文 | An order. | 1 | 无 | 新增 |
| N09 | chuumon-onegaishimasu | 注文お願いします | I'd like to order. | 1 | chuumon | 新增 |
| N10 | kore | これ | This. | 1 | 无 | 新增。指自己身边的东西 |
| N11 | kore-onegaishimasu | これお願いします | This one, please. | 1 | kore | 新增 |
| N12 | ijou-desu | 以上です | That is all. | 1 | 无 | 新增 |
| N13 | omizu-kudasai | お水ください | Water, please. | 1 | 无 | 新增 |
| N14 | okaikei | お会計 | The check. | 1 | 无 | 新增 |
| N15 | okaikei-onegaishimasu | お会計お願いします | The check, please. | 1 | okaikei | 新增 |
| N16 | de-onegaishimasu | ～でお願いします | By ~, please. | 2 | okaikei-onegaishimasu | 新增。覆盖付款方式 |
| N17 | reshiito | レシート | A receipt. | 2 | 无 | 新增 |
| N18 | arigatou-gozaimashita | ありがとうございました | Thank you. | 1 | 无 | 新增。事情已经做完 |
| N19 | gochuumon-wa-okimari-desu-ka | ご注文はお決まりですか | Are you ready to order? | 2 | chuumon | 新增。读音暂缺 |

N16 不另建「カード」和「現金」两张名词卡，避免把同一个「～でお願いします」拆成一组近义句。N13 不另建「水」或「お冷や」。N06 不另建肯定句和否定句。N07、N17 用词头加一句请求，不把「をください」再拆成第二张卡。N08 的例句是「注文をお願いします」；N09 才把较短的「注文お願いします」单独作为学习目标。

## 复用与只追加标签

下列词条只在 `tags` 末尾追加一次 `restaurant`。保留 ID、文件名、Word、Meaning、Notes、读音、录音、优先级、先修和已有关联。不改例句。

| 编号 | 稳定 ID | 文件 | Word | 当前 Meaning | 复用理由 |
| --- | --- | --- | --- | --- | --- |
| T01 | sumimasen | [sumimasen.yml](../entries/sumimasen.yml) | すみません | 对不起；劳驾；不好意思 | 叫店员。现有例句是问车站，仍然保留 |
| T02 | hai | [hai.yml](../entries/hai.yml) | はい | 是；好的 | 应答 |
| T03 | osusume | [osusume.yml](../entries/osusume.yml) | おすすめ | 推荐 | 例句已是「おすすめは何ですか。」不改 Meaning |
| T04 | hitotsu | [hitotsu.yml](../entries/hitotsu.yml) | 一つ | 一个 | 点一份。不改例句 |
| T05 | futatsu | [futatsu.yml](../entries/futatsu.yml) | 二つ | 两个 | 例句已是「りんごを二つください。」 |
| T06 | itadakimasu | [itadakimasu.yml](../entries/itadakimasu.yml) | いただきます | 我开动了 | 开吃 |
| T07 | gochisousama-deshita | [gochisousama-deshita.yml](../entries/gochisousama-deshita.yml) | ごちそうさまでした | 多谢款待；谢谢这顿饭 | 吃完 |
| T08 | gochisousama | [gochisousama.yml](../entries/gochisousama.yml) | ごちそうさま | 多谢款待 | T07 的先修。独立主题过滤必须带上 |
| T09 | gochisou | [gochisou.yml](../entries/gochisou.yml) | ごちそう | 盛宴；好饭菜；款待 | T08 的先修。独立主题过滤必须带上 |

T08 和 T09 不是因为本批要改写它们，而是因为带 `restaurant` 的 T07 依赖它们。过滤导出不会自动带上先修。

这些现有词不追加本主题标签：

- `yoroshiku-onegai-shimasu` 是「请多关照」，不是点餐的「お願いします」。
- `oikutsu` 是问年龄或问多少，不是回答几位。
- `kochira-wa-san-desu` 是介绍某人，不是「这边请」。
- `okane` 是钱。结账卡可以在 Notes 里提到它，但不把它列为本主题先修。
- `menu-ui`、`card-bootstrap`、`cash-finance` 不是餐厅说法。
- `nihongo-ga-hanasemasen` 是用日语聊天失败时的退路。它还有 `nihongo` 和 `hanasemasen` 两条先修。本批不把它拉进主题，避免把电话和语言基础整链带进来。
- `sore` 不追加标签。它和 N10 的关联单独等批准。

## 分组与排除

不建卡的说法：

- ウェイター、ウェイトレス。客人叫人用「すみません」，不叫这两个职称。
- 三名以上的人数。一人、二人够用，不按人数展开。
- 一名様です。店员用「名様」问，客人用「一人です」「二人です」答。
- 「予約しています」和「予約していません」分成两张卡。
- 「ご注文は以上でよろしかったでしょうか」。S15 把它列为过度敬语的例子。客人说「以上です」。
- お冷や单独成卡。读音和冷饮用水的意义放进 N13 的 Notes。S14 也有冷饭这一义，Notes 里写明餐厅听到的是冷水。
- 别々でもいいですか、アレルギーがあります、おかわり、おしぼり、禁烟席。有用，但不在本批进门到离开的最小说法里。
- 整段对话、每道菜、每种饮料。

新卡不把旧 ID 写成先修。这样 2026-10-29 那批的相对顺序不会因为本批被提前。代价是：独立的 `restaurant` 过滤里，新卡会排在旧的吃饭用语前面，学习顺序不等于进门到离开的时间顺序。时间顺序以上面的流程表为准。若批准时改成让 N18 先修 T07，T07、T08、T09 会继承 2026-12-01 这一批的排序，全局里这三张旧卡会提前。默认不这样做。

同一批、同一优先级内按稳定 ID 排序。因此在没有先修时，`futari` 会排在 `hitori` 前面。两人并不依赖一个人才能理解，所以草案不加这条先修。

## 新词草案

下面是审阅用草案，不是已经创建的文件。文件名是 `entries/<id>.yml`。省略 `audio`、`image` 和 `related_entries`。`added_on` 在实施当天若仍是 2026-12-01 就用这个日期；若实施日不同，改成实施日。已有词条的日期保持不动。

N02 和 N19 没有 `pronunciation`。不要在批准前把暂定读音填进词条。

### N01 いらっしゃいませ

```yaml
id: irasshaimase
language: ja
word: "いらっしゃいませ"
pronunciation: "いらっしゃいませ"
part_of_speech: phrase
meaning: "Welcome."
context: "Staff say this when you walk in. You do not say it back."
example: "いらっしゃいませ。"
notes: |-
  This is a hello from the staff. It is not your answer.

  Reading source: [1]

  --- References ---
  [1] 精選版 日本国語大辞典 — いらっしゃいませ | https://kotobank.jp/word/%E3%81%84%E3%82%89%E3%81%A4%E3%81%97%E3%82%83%E3%81%84%E3%81%BE%E3%81%9B-206933 | 语义 2，迎接时的问候; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - phrase
  - restaurant
```

### N02 何名様ですか

```yaml
id: nanmei-sama-desu-ka
language: ja
word: "何名様ですか"
part_of_speech: phrase
meaning: "How many people?"
context: "Staff ask how many people are with you. Say 一人です or 二人です. Do not say 一名様です."
example: "何名様ですか。"
notes: |-
  This plan has no dictionary reading for the whole line, so pronunciation is empty. The line comes from a lesson article, not a dictionary entry.

  Usage source: [1]

  --- References ---
  [1] Native Camp — 餐厅点餐流程 | https://ja.nativecamp.net/zh-tw/blog/20261013_konbini_restaurant_order_japanese/ | 进门时店员问「何名様ですか」; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - phrase
  - restaurant
```

### N03 こちらへどうぞ

```yaml
id: kochira-e-douzo
language: ja
word: "こちらへどうぞ"
pronunciation: "こちらへどうぞ"
part_of_speech: phrase
meaning: "This way, please."
context: "Staff say this to take you to your seat. Follow them. You do not repeat it."
example: "こちらへどうぞ。"
notes: |-
  The whole line is already in kana. It is not the same as こちらは～さんです, which introduces a person.

  Usage source: [1]

  --- References ---
  [1] YOLO DISCOVER — 餐厅短语 | https://discover.yolo-japan.com/ja/column/phrase-01/ | 店员说「こちらへどうぞ」; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - phrase
  - restaurant
```

### N04 一人

```yaml
id: hitori
language: ja
word: "一人"
pronunciation: "ひとり"
part_of_speech: noun
meaning: "One person."
context: "Say this when staff ask how many people. If you are alone, say 一人です."
example: "一人です。"
notes: |-
  The reading is ひとり. The dictionary also has いちにん. Do not use that reading for this answer.

  Reading source: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 一人 | https://kotobank.jp/word/%E4%B8%80%E4%BA%BA-433437 | 読み ひとり; 语义 1，人数为 1; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - noun
  - restaurant
```

### N05 二人

```yaml
id: futari
language: ja
word: "二人"
pronunciation: "ふたり"
part_of_speech: noun
meaning: "Two people."
context: "Say this when two of you come in and staff ask 何名様ですか."
example: "二人です。"
notes: |-
  For the number of people, read it ふたり. The dictionary also allows ににん. This card does not use that reading.

  Reading source: [1]
  Usage source: [2]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 二人 | https://kotobank.jp/word/%E4%BA%8C%E4%BA%BA-592512 | 読み ふたり; 补说亦可读 ににん; accessed 2026-12-01
  [2] YOLO DISCOVER — 餐厅短语 | https://discover.yolo-japan.com/ja/column/phrase-01/ | 客人说两人; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - noun
  - restaurant
```

### N06 予約

```yaml
id: yoyaku
language: ja
word: "予約"
pronunciation: "よやく"
part_of_speech: noun
meaning: "A reservation."
context: "Use this at the door to say if you booked a table."
example: "予約しています。"
notes: |-
  If you did not book, say 予約していません. This means a booked table. It is not the legal-contract sense in the dictionary.

  Reading source: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 予約 | https://kotobank.jp/word/%E4%BA%88%E7%B4%84-146506 | 読み よやく; 语义 1; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - noun
  - restaurant
```

### N07 メニュー

```yaml
id: menyuu
language: ja
word: "メニュー"
pronunciation: "メニュー"
part_of_speech: noun
meaning: "A menu."
context: "This is the list of food at a restaurant. Ask for it when you need it."
example: "メニューをください。"
notes: |-
  This is the food list. The English card menu-ui is a screen menu, not this card.

  Source for the reading and the sense: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— メニュー | https://kotobank.jp/word/%E3%82%81%E3%81%AB%E3%82%86%E3%83%BC-3172983 | 语义 1，料理的品目表; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - noun
  - restaurant
```

### N08 注文

```yaml
id: chuumon
language: ja
word: "注文"
pronunciation: "ちゅうもん"
part_of_speech: noun
meaning: "An order."
context: "You name the food and ask the shop to make or bring it. Staff often say ご注文."
example: "注文をお願いします。"
notes: |-
  Dictionary sense 1 is to name the kind and number and ask someone to make, send, or sell it. At a restaurant, use that sense.

  Reading source: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 注文 | https://kotobank.jp/word/%E6%B3%A8%E6%96%87-176961 | 読み ちゅうもん; 语义 1; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - noun
  - restaurant
```

### N09 注文お願いします

```yaml
id: chuumon-onegaishimasu
language: ja
word: "注文お願いします"
pronunciation: "ちゅうもんおねがいします"
part_of_speech: phrase
meaning: "I'd like to order."
context: "Say this to call the staff and start your order. Then point to the food."
example: "すみません、注文お願いします。"
word_formation: "注文 plus お願いします. You say that you are ready to order."
notes: |-
  This is not よろしくお願いします. That line asks someone to look after you, and it already has its own card.

  Reading source for 注文: [1]
  Usage source: [2]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 注文 | https://kotobank.jp/word/%E6%B3%A8%E6%96%87-176961 | 読み ちゅうもん; accessed 2026-12-01
  [2] Native Camp — 餐厅点餐流程 | https://ja.nativecamp.net/zh-tw/blog/20261013_konbini_restaurant_order_japanese/ | 「すみません、注文お願いします」; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
prerequisites:
  - chuumon
tags:
  - phrase
  - restaurant
```

### N10 これ

```yaml
id: kore
language: ja
word: "これ"
pronunciation: "これ"
part_of_speech: pronoun
meaning: "This."
context: "It points to something in your hand or next to you. Use it to point at one item on the menu."
example: "これは何ですか。"
notes: |-
  This is the word for something near you. The dictionary also has a calling word これ, close to 'hey'. Do not mix them up. For something near the other person, use the existing card それ.

  Reading source: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 此れ | https://kotobank.jp/word/%E6%AD%A4%E3%82%8C-505397 | 読み これ; 代词语义 1，说话人身边的物; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - pronoun
  - restaurant
```

### N11 これお願いします

```yaml
id: kore-onegaishimasu
language: ja
word: "これお願いします"
pronunciation: "これおねがいします"
part_of_speech: phrase
meaning: "This one, please."
context: "Say this while you point at one item on the menu."
example: "これお願いします。"
word_formation: "これ plus お願いします. これ is the item you are pointing at."
notes: |-
  Point so the staff can see it. For a dish or a drink, ください is also fine. For the check, do not say お会計ください.

  Reading source for これ: [1]
  Usage source: [2]
  ください and お願いします: [3]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 此れ | https://kotobank.jp/word/%E6%AD%A4%E3%82%8C-505397 | 読み これ; accessed 2026-12-01
  [2] YOLO DISCOVER — 餐厅短语 | https://discover.yolo-japan.com/ja/column/phrase-01/ | 指着菜单说「これお願いします」; accessed 2026-12-01
  [3] コトハジメ — お願いします与ください | https://cotohajime.net/onegaishimasu-kudasai/ | 要物时常可互换，要服务时用お願いします; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
prerequisites:
  - kore
tags:
  - phrase
  - restaurant
```

### N12 以上です

```yaml
id: ijou-desu
language: ja
word: "以上です"
pronunciation: "いじょうです"
part_of_speech: phrase
meaning: "That is all."
context: "Say this when you have finished ordering and want nothing more."
example: "以上です。"
notes: |-
  Here it means 'the end.' You say 以上です. Do not learn ご注文は以上でよろしかったでしょうか. That is an over-polite staff line.

  Reading source: [1]
  Staff line not used as a card: [2]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 以上 | https://kotobank.jp/word/%E4%BB%A5%E4%B8%8A-432324 | 読み いじょう; 语义 4，写在末尾表示结束; accessed 2026-12-01
  [2] 小学館『デジタル大辞泉』— 商業敬語 | https://kotobank.jp/word/%E5%95%86%E6%A5%AD%E6%95%AC%E8%AA%9E-531127 | 例：ご注文は以上でよろしかったでしょうか; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - phrase
  - restaurant
```

### N13 お水ください

```yaml
id: omizu-kudasai
language: ja
word: "お水ください"
pronunciation: "おみずください"
part_of_speech: phrase
meaning: "Water, please."
context: "Ask the staff for drinking water. They may call cold water お冷や. お水ください is enough."
example: "お水ください。"
word_formation: "お plus 水 plus ください. お is a polite prefix. 水 is read みず."
notes: |-
  お冷や (おひや) at a restaurant usually means cold drinking water. It began as a women's palace word. The same word can also mean cold rice. When staff say お冷や at the table, they mean cold water. It does not get its own card.

  Reading source for 水: [1]
  Reading source for お冷や: [2]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 水 | https://kotobank.jp/word/%E6%B0%B4-138560 | 訓 みず; accessed 2026-12-01
  [2] 小学館『デジタル大辞泉』— 御冷や | https://kotobank.jp/word/%E5%BE%A1%E5%86%B7%E3%82%84-454075 | 読み おひや; 语义 1，冷的饮用水; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - phrase
  - restaurant
```

### N14 お会計

```yaml
id: okaikei
language: ja
word: "お会計"
pronunciation: "おかいけい"
part_of_speech: noun
meaning: "The check."
context: "After the meal, this is the bill. The dictionary headword is 会計. In a restaurant you say お会計."
example: "お会計はどこですか。"
notes: |-
  The dictionary headword 会計 is read かいけい. Use sense 1, paying the bill, not sense 2, the accounting system. The お in front is a polite prefix. The existing card お金 means money. Do not change that card into 'the check.'

  Reading source: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 会計 | https://kotobank.jp/word/%E4%BC%9A%E8%A8%88-42288 | 読み かいけい; 语义 1，付账; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - noun
  - restaurant
```

### N15 お会計お願いします

```yaml
id: okaikei-onegaishimasu
language: ja
word: "お会計お願いします"
pronunciation: "おかいけいおねがいします"
part_of_speech: phrase
meaning: "The check, please."
context: "Say this when you have finished and want to pay."
example: "お会計お願いします。"
word_formation: "お会計 plus お願いします. You ask the staff to bring the check."
notes: |-
  The check is a service, so お会計ください sounds wrong. 注文お願いします starts the order. This line asks to pay after the meal.

  Reading source for 会計: [1]
  Usage source: [2]
  Why not ください: [3]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 会計 | https://kotobank.jp/word/%E4%BC%9A%E8%A8%88-42288 | 読み かいけい; 语义 1; accessed 2026-12-01
  [2] YOLO DISCOVER — 餐厅短语 | https://discover.yolo-japan.com/ja/column/phrase-01/ | 「お会計お願いします」; accessed 2026-12-01
  [3] コトハジメ — お願いします与ください | https://cotohajime.net/onegaishimasu-kudasai/ | 将「お会計、ください」标为不自然; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
prerequisites:
  - okaikei
tags:
  - phrase
  - restaurant
```

### N16 ～でお願いします

```yaml
id: de-onegaishimasu
language: ja
word: "～でお願いします"
pronunciation: "でおねがいします"
part_of_speech: phrase
meaning: "By ~, please."
context: "When you pay, put the method before で. For a card, say カードでお願いします."
example: "カードでお願いします。"
word_formation: "A method plus で plus お願いします. で names the way you pay."
notes: |-
  For cash, replace カード with 現金 (げんきん) and say 現金でお願いします. Do not add separate cards for カード and 現金. The dictionary excerpt seen for カード was mostly paper cards and playing cards. The payment-card sense was not checked on its own, so this batch does not add a カード headword. The reading of 現金 is checked.

  Reading source for 現金: [1]
  Usage source for the pattern: [2]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 現金 | https://kotobank.jp/word/%E7%8F%BE%E9%87%91-491684 | 読み げんきん; 语义 1，当场可以交付的钱; accessed 2026-12-01
  [2] Native Camp — 餐厅点餐流程 | https://ja.nativecamp.net/zh-tw/blog/20261013_konbini_restaurant_order_japanese/ | 「～でお願いします」用于点餐和付款方式; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 2
prerequisites:
  - okaikei-onegaishimasu
tags:
  - phrase
  - restaurant
```

### N17 レシート

```yaml
id: reshiito
language: ja
word: "レシート"
pronunciation: "レシート"
part_of_speech: noun
meaning: "A receipt."
context: "This is the paper from the register. After you pay, ask for it if you need it."
example: "レシートをください。"
notes: |-
  Source for the reading and the sense: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— レシート | https://kotobank.jp/word/%E3%82%8C%E3%81%97%E3%83%BC%E3%81%A8-3220759 | 尤其指收银机打印的纸片; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 2
tags:
  - noun
  - restaurant
```

### N18 ありがとうございました

```yaml
id: arigatou-gozaimashita
language: ja
word: "ありがとうございました"
pronunciation: "ありがとうございました"
part_of_speech: phrase
meaning: "Thank you."
context: "Say this to the staff when you leave. For the meal itself, use ごちそうさまでした."
example: "ありがとうございました。"
notes: |-
  The dictionary headword is ありがとう. It says to add ございます to be polite. The service is over when you leave, so use the past form ありがとうございました.

  Reading source: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 有り難う | https://kotobank.jp/word/%E6%9C%89%E9%9B%A3%E3%81%86-428222 | 読み ありがとう; 补说郑重时加ございます; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 1
tags:
  - phrase
  - restaurant
```

### N19 ご注文はお決まりですか

```yaml
id: gochuumon-wa-okimari-desu-ka
language: ja
word: "ご注文はお決まりですか"
part_of_speech: phrase
meaning: "Are you ready to order?"
context: "Staff ask this when you can order. You can say 注文お願いします, or point and say これお願いします."
example: "ご注文はお決まりですか。"
notes: |-
  This plan did not check お決まり as its own dictionary entry, so the whole line has no pronunciation. 注文 is read ちゅうもん. You only need to understand this line.

  Reading source for 注文: [1]

  --- References ---
  [1] 小学館『デジタル大辞泉』— 注文 | https://kotobank.jp/word/%E6%B3%A8%E6%96%87-176961 | 読み ちゅうもん; accessed 2026-12-01
added_on: "2026-12-01"
learning_priority: 2
prerequisites:
  - chuumon
tags:
  - phrase
  - restaurant
```

不新增 etymology 或 mnemonic。N13 里关于「お冷や」的来历写在 Notes，因为它解释的是未单独建卡的说法，不是「お水ください」本身的词源字段。

## 关联候选

以下各对已于 2026-12-12 批准。每对只在一端写入 `related_entries`；导出时两边都会显示，重复声明会去重。关联不改变学习顺序。已有词条那一端不改 Meaning，也不追加关联字段。

| 编号 | ID | 词与释义 | 价值 | 可能混同 |
| --- | --- | --- | --- | --- |
| R01 | kore / sore | これ, This. それ，那个；那件事 | 点自己指着的菜用これ，不用それ | 手指的位置和这两个词对不上 |
| R02 | hitori / futari | 一人, One person. 二人, Two people. | 回答人数时成对记 | 读音 ひとり 和 ふたり |
| R03 | nanmei-sama-desu-ka / hitori | 何名様ですか, How many people? 一人, One person. | 问句和其中一个回答放在一起 | 客人若回「一名様です」 |
| R04 | nanmei-sama-desu-ka / futari | 何名様ですか, How many people? 二人, Two people. | 同上，两个人的回答 | 同上 |
| R05 | chuumon-onegaishimasu / okaikei-onegaishimasu | 注文お願いします, I'd like to order. お会計お願いします, The check, please. | 同一句式，一个在上菜前，一个在吃完后 | 把结账说成点餐，或相反 |
| R06 | arigatou-gozaimashita / gochisousama-deshita | ありがとうございました, Thank you. ごちそうさまでした，多谢款待；谢谢这顿饭 | 离开时对人说谢谢，对这顿饭另有说法 | 只用其中一句打发两个对象 |
| R07 | menyuu / menu-ui | メニュー, A menu. menu，界面中的一组操作 | 写法都来自 menu，意义不同 | 把软件菜单和菜谱当成同一个词 |
| R08 | kochira-e-douzo / kochira-wa-san-desu | こちらへどうぞ, This way, please. こちらは～さんです，这位是…… | 都有「こちら」 | 店员带路时客人开始介绍别人 |
| R09 | okaikei / okane | お会計, The check. お金，钱 | 结账要用到钱，但词义不同 | 把「お金お願いします」当成标准结账句 |

R07 跨语言。R01、R06、R08、R09 的一端是已有词条，批准后只给本批允许改动的那一端或两端追加 ID，不改已有 Meaning。

## 音频

本批不生成、不引用、不替换录音。T01–T09 已有的 MP3 保持原文件和原 `audio` 字段。新草案不写 `audio`。

## 计数

| 项目 | 数量 |
| --- | --- |
| 本地语料文件 | 0。范围来自本次学习目标 |
| 流程表中的说话场景 | 20 行 |
| 新学习目标 | 19（N01–N19） |
| 其中读音留空 | 2（N02、N19） |
| 复用并只追加标签 | 9（T01–T09） |
| 改 Meaning、例句、读音或录音 | 0 |
| 为了短语而新增的独立成分 | 4：chuumon、kore、okaikei，以及人数用的 hitori 与 futari。menyuu 和 reshiito 本身就是要说的词，例句里带上请求 |
| 明确排除、不建卡的说法 | 见「分组与排除」 |
| 关联候选 | 9 对，已于 2026-12-12 批准，每对只写一端 |
| 音频 | 不生成 |

19 个场景不等于 19 张新卡再加 9 张旧卡的一一对应。叫人、推荐、数量和吃饭前后的客气话用旧卡。预约的两种说法、现金付款和冷水的另一种叫法放在 Notes 或例句里。

## 实施与验证

只有在明确批准本计划，并且决定是否补上 N02、N19 的读音、是否采纳任何关联之后，才做下面的事。

1. 按批准后的草案新增 19 个 YAML。复用项只在标签列表末尾加 `restaurant`。
2. 实施日如果不是 2026-12-01，只改新条目的 `added_on`。旧条目日期不动。
3. 不安装工具，不生成音频，不改 Anki。
4. 在仓库根目录运行：

```bash
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

5. 再运行一次 `go run scripts/build/main.go`，比较两次 `dist/vocabulary.tsv` 的字节。
6. 用 `restaurant` 过滤导出，确认 T07 的先修 T08、T09，以及 N09、N11、N15、N16、N19 的先修都在过滤结果里，并且先修排在依赖项前面。
7. 确认没有新条目把旧 ID 写成先修，除非批准时改了这个默认。确认同语言重复词只有警告、没有误合并。
8. 不提交。导入 Anki 和按 StudyOrder 重排新卡都要另一次授权。

新增一批带日期的条目后，全局 `StudyOrder` 会重排：新卡作为更新的一批排在旧卡前面，旧卡之间的相对顺序保持不变，但名次数字会整体后移。已有复习进度要等导入后才受影响；只重建导出不会改 Anki。

## 未决项

- N02「何名様ですか」和 N19「ご注文はお決まりですか」还没有整句词典读音。实施时先补来源；补不到就继续留空。
- N16 的「カード」没有把付款卡这一义从词典里核完。本批用它做例句，不建词头。
- 分账「別々でもいいですか」和过敏「アレルギーがあります」未纳入。需要的话作为下一批，不在实施时顺手加进去。
- 关联 R01–R09 已于 2026-12-12 批准并写入。每对只写在本批可改的一端。
- 普通餐厅是规划假设。若实际是居酒屋或旅馆餐厅，敬语和点餐方式要改过再实施。

## 实施结果

实施日是 2026-12-12，当时 `HEAD` 为 `98c97da0`，工作树干净。新词条的 `added_on` 用这一天。旧词条的日期没有改。

N02 和 N19 仍不写 `pronunciation`。实施时查过整句：何名的读音见于学习词典，不是「何名様ですか」的整句词典条目。コトバンク「御決（おきまり）」是“一向如此”的名词，不是这句问话。两条整句继续留空。

N01、N03、N18 在实施前已经存在，词和 Meaning 与草案相同，所以没有另建卡片。N01 只追加了 `restaurant`，Context、Notes、读音、录音、优先级和日期保持原样。N03 追加了 `restaurant`、餐厅座位的 Context，以及 `kochira-wa-san-desu`；原来的前台和去房间没有删。N18 追加了 `restaurant` 和 `gochisousama-deshita`，Notes 补上离开餐厅时对店员说、对这顿饭用「ごちそうさまでした」；原来的拜访说法还在。三张的录音、日期和优先级没动。

其余 16 张按草案新增。T01–T09 只在标签末尾加了 `restaurant`。没有把旧 ID 写成新卡先修。没有新的「カード」「現金」「お冷や」、分账或过敏卡。没有生成音频，没有提交，没有改 Anki。

R01–R09 已于同日批准。每对只写在一端：`kore` → `sore`，`hitori` → `futari`，`nanmei-sama-desu-ka` → `futari` 与 `hitori`，`chuumon-onegaishimasu` → `okaikei-onegaishimasu`，`arigatou-gozaimashita` → `gochisousama-deshita`，`menyuu` → `menu-ui`，`kochira-e-douzo` 在原有 `oheya-ni-goannai-shimasu` 之后追加 `kochira-wa-san-desu`，`okaikei` → `okane`。`sore`、`menu-ui`、`kochira-wa-san-desu`、`okane` 和 `gochisousama-deshita` 没有改关联字段，Meaning 也没改。

`go test ./...`、`go vet ./...` 和校验通过：3036 条。两次 `dist/vocabulary.tsv` 字节相同。`git diff --check` 通过。`restaurant` 过滤结果有 28 张：16 张新卡、3 张已有同义词卡、9 张只加标签的旧卡。T08、T09 在 T07 前面，N09、N11、N15、N16、N19 的先修也在依赖项前面。同语言重复词警告都是原有的英语词，这批日语词没有新警告。现场 Anki 没有核对。
