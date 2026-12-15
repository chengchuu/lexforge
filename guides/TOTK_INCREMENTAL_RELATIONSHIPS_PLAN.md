# 《王国之泪》增量 02、03、04、07 关联词与先修合并计划

2026-12-15 · 关联复核已汇总，先修 P07-01 至 P07-04 已全部获批并实施。本轮复核基线为 3,134 条词条，包含已实施但尚未提交的构词和关联变更。

## 管理总览

**83 对中73 对已关联，5 对仅保留搭配或辨析，5 对不新增关联。待批准和暂缓均为 0 对。** 原清单的 25 对已全部实施。没有需要重复写入的关联。下次复核从本页开始，旧导入记录中的“待审”保留为当时的状态。

| 来源 | 原清单 | 另列 | 已实施 | 原已有 K | 待批准 | 不新增 | 仅搭配或辨析 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| [增量 02 · 风之神殿](ZELDA_TOTK_WIND_TEMPLE_HEBRA_VOCABULARY_IMPORT_PLAN.md) | 8 | 0 | 8 | 0 | 0 | 0 | 0 |
| [增量 03 · Sonapan](ZELDA_TOTK_SONAPAN_RESOURCE_LOCATIONS_VOCABULARY_IMPORT_PLAN.md) | 4 | 0 | 4 | 0 | 0 | 0 | 0 |
| [增量 04 · 奥尔汀](ZELDA_TOTK_ELDIN_ENGLISH_CORRECTION_IMPORT_PLAN.md) | 2 | 56 | 47 | 1 | 0 | 5 | 5 |
| [增量 07 · 岩石烤肉与燧石](ZELDA_TOTK_ROCK_ROAST_FLINT_GAMBLE_IMPORT_PLAN.md) | 11 | 1 | 11 | 1 | 0 | 0 | 0 |
| 跨批补充 · 自动与手动存档 | 0 | 1 | 1 | 0 | 0 | 0 | 0 |
| 合计 | 25 | 58 | 71 | 2 | 0 | 5 | 5 |

前两列按来源统计，后五列按处理结果统计，各为 83 对。增量 04 的原清单只点名 recent 与 recently、bridle 与 reins。外部材料 `game-zelda-sources/20261208-lexforge-collect.md` 第 9.3 节共 57 对，其中第一对已点名，故另列 56 对。增量 07 的 K02 在导入时已有。R42 是复核时另提的对照。

本页沿用[构词与关联复核计划](WORD_FORMATION_AND_RELATED_ENTRIES_REVIEW_PLAN.md)的 R、K、D 编号。下表每对只出现一次。已实施和原已有的行由左端声明右端，导出双向直接邻居。未新增关联的行保留辨析或结案理由。以后变更时保留编号，移动到对应状态表并更新汇总。

## 2026-12-15 暂缓关联复核

按 3,134 个稳定 ID 检索词头和义项，复核例句、Notes、先修及双向声明。原 38 对不含已完成的 D02。22 对有两张卡，均未直接关联。其余 16 对缺少对应卡，词形仅见于例句或 Notes 时不视为已有词头。

- 已批准并实施 D01、D15、D16、D18、D19、D23、D25、D27、D28。仅在左端追加右端 ID，保留原列表。共 9 个声明端、18 个展示端、9 个反向显示。
- 当时暂缓的 13 对中，本次已获批并实施 3 对，其余 10 对中的 D26 在下一轮改提财务义，其余 9 对见下方最新复核。原 16 对缺卡项中，latest、decline、balance、integration、requirement 已独立建卡。D03、D13、D24、D31、D33 已获批并实施，保留原成员和先修。

## 已实施的先修

四项均来自[增量 07 先修审阅](ZELDA_TOTK_ROCK_ROAST_FLINT_GAMBLE_IMPORT_PLAN.md#先修审阅)。已按表中顺序将基础卡 ID 写入目标卡的 `prerequisites`。实施前四张目标卡均无先修。所有基础卡均已有 `zelda-totk` 标签。

| 编号 | 目标卡 | 先学的基础卡 | 理由与边界 |
| --- | --- | --- | --- |
| P07-01 | [`take-a-gamble`](../entries/take-a-gamble.yml) · take a gamble · 赌一把；冒一次险。 | [`gamble`](../entries/gamble.yml) · gamble · 结果难料的一次冒险；碰运气的事。 | 先理解一次冒险，再学 take a gamble 这一搭配。保留 gamble 与 risk 的辨析。 |
| P07-02 | [`tiring`](../entries/tiring.yml) · tiring · 累人的；令人疲倦的。 | [`tired`](../entries/tired.yml) · tired · 感到累的；疲倦的。 | 先学感到疲倦，再学导致疲倦。R12 保留双向显示，P07-02 让 tired 先于 tiring。 |
| P07-03 | [`health-bar-ui`](../entries/health-bar-ui.yml) · health bar · 显示生命值的长条；血条。 | [`health-survival`](../entries/health-survival.yml) · health · 健康状况；游戏中的生命值。 | 先学游戏中的生命值，再辨认显示数值的界面元素。避免把 health 直接等同于血条。 |
| P07-04 | [`seared-gourmet-steak-zelda`](../entries/seared-gourmet-steak-zelda.yml) · Seared Gourmet Steak · 游戏中的高级煎烤肉排。 | [`sear-cooking`](../entries/sear-cooking.yml) · sear · 以高温迅速煎烤食物表面。 [`gourmet-food`](../entries/gourmet-food.yml) · gourmet · 美食的；讲究精美饮食的。 [`steak`](../entries/steak.yml) · steak · 肉排；尤指牛排。 | 分别识别煎烤方式、品质描述和肉排。seared 是 sear 的变化形式，菜名本身不能推出具体肉类。 |

第 9.5 节另外两项维持原决定。`time-limit` 按整体学习，库中没有对应的独立 limit 卡。`circuit-puzzle` 已覆盖 electric circuit，避免自依赖。

## 原清单 25 对

### 原清单 · 已实施 25 对

| 增量 | 编号 | 左端 | 右端 | 辨析与处理依据 |
| --- | --- | --- | --- | --- |
| 02 | D01 | [`constructor-general`](../entries/constructor-general.yml) · constructor · 构造器；创建对象时负责初始化的程序结构 | [`construct-being-zelda`](../entries/construct-being-zelda.yml) · Construct · 魔像；本作中由左纳乌技术造出的人工生命体或机械实体。 | constructor 的 Notes 已明确对照两个词。注意大小写和 -or，避免把游戏魔像读成软件构造器。 |
| 02 | R01 | [`fourth-general`](../entries/fourth-general.yml) · fourth · 第四 | [`forth-general`](../entries/forth-general.yml) · forth · 向前；向外（常见于固定搭配或书面语） | 第四看次序，向前看方向。漏掉 u 会变成另一个词。 |
| 02 | R02 | [`along-the-way-navigation`](../entries/along-the-way-navigation.yml) · along the way · 沿途；顺路 | [`by-the-way-navigation`](../entries/by-the-way-navigation.yml) · by the way · 顺便提一句；引出新话题 | 沿途交代行程，顺便提一句切换话题。避免按中文的顺便互换。 |
| 02 | R03 | [`pronounce-general`](../entries/pronounce-general.yml) · pronounce · 发音；读出 | [`pronunciation-general`](../entries/pronunciation.yml) · pronunciation · 发音；读音 | 从动作找到名词，注意名词中没有动词里的 ou 组合。 |
| 02 | R04 | [`pin-navigation`](../entries/pin-navigation.yml) · pin · 图钉；导航标记 | [`stamp-navigation`](../entries/stamp-navigation.yml) · stamp · 图章；用图形标出的印记 | 图钉帮助导航，图章标注地点。别把两种图标的操作混用。 |
| 02 | R05 | [`passive-vocabulary-general`](../entries/passive-vocabulary-general.yml) · passive vocabulary · 被动词汇；能听懂或读懂，但还不熟于主动使用的词 | [`active-vocabulary-general`](../entries/active-vocabulary-general.yml) · active vocabulary · 主动词汇；说话或写作时能自行调用的词 | 理解输入与主动表达的差距，认得一个词不保证能说出来。 |
| 02 | R06 | [`dictation-general`](../entries/dictation-general.yml) · dictation · 口述输入；对着设备说话以录入文字 | [`text-to-speech-tech`](../entries/text-to-speech-tech.yml) · text-to-speech · 文本转语音；把书面文字合成为可听语音的技术。 | 对比语音转文字和文字转语音，防止颠倒输入输出。 |
| 02 | R07 | [`quest-marker-navigation`](../entries/quest-marker-navigation.yml) · quest marker · 任务标记；地图上与当前任务有关的位置提示 | [`objective-ui`](../entries/objective-ui.yml) · objective · 当前目标 | 对照去哪里和要做什么。标记位置不一定是最终目标。 |
| 03 | R08 | [`incremental-cost-equipment`](../entries/incremental-cost-equipment.yml) · incremental cost · 增量成本；额外成本。 | [`cumulative-cost-equipment`](../entries/cumulative-cost-equipment.yml) · cumulative cost · 累积成本。 | 辨认再升一级的花费和累计花费，避免把总额重复相加。 |
| 03 | R09 | [`projection-general`](../entries/projection-general.yml) · projection · 投影。 | [`cross-section-general`](../entries/cross-section-general.yml) · cross-section · 横截面；截面。 | 投影看投到平面上的形状，截面看切开处。两者轮廓可能不同。 |
| 03 | R10 | [`prerequisite-general`](../entries/prerequisite-general.yml) · prerequisite · 前置条件；先决条件。 | [`blocker-workflow`](../entries/blocker-workflow.yml) · blocker · 阻碍事项 | 必要条件与眼下的阻碍有别，已满足的先决条件不会阻塞进度。 |
| 03 | R11 | [`mayachin-shrine-zelda`](../entries/mayachin-shrine-zelda.yml) · Mayachin Shrine · 马亚奇诺乌神庙；挑战为 A Fixed Device（固定之物）。 | [`mayausiy-shrine-zelda`](../entries/mayausiy-shrine-zelda.yml) · Mayausiy Shrine · 马亚乌希尤神庙；挑战为 Building Blocks（排列组合）。 | 用击球和拼块挑战区分近似神庙名，避免看开头相同就选错地点。 |
| 04 | R22 | [`recent-recovery`](../entries/recent-recovery.yml) · recent · 最近的；近期的。 | [`recently-recovery`](../entries/recently-recovery.yml) · recently · 最近；不久前。 | 对照 recent save 和 recently saved，别用形容词修饰动作。 |
| 04 | R41 | [`bridle-travel`](../entries/bridle-travel.yml) · bridle · 马笼头；用于控制马匹的马具。 | [`reins-travel`](../entries/reins-travel.yml) · reins · 缰绳。 | 马笼头是整套头部马具，缰绳是手持部分。别把两者都译成缰绳。 |
| 07 | R12 | [`tired`](../entries/tired.yml) · tired · 感到累的；疲倦的。 | [`tiring`](../entries/tiring.yml) · tiring · 累人的；令人疲倦的。 | 感到疲倦和令人疲倦分属感受与成因，避免颠倒主语。 |
| 07 | R13 | [`gamble`](../entries/gamble.yml) · gamble · 结果难料的一次冒险；碰运气的事。 | [`risk-general`](../entries/risk-general.yml) · risk · 风险；发生损失的可能性。 | 冒险的选择与损失的可能性相关，二者在句中指代不同。 |
| 07 | D02 | [`gamble`](../entries/gamble.yml) · gamble · 结果难料的一次冒险；碰运气的事。 | [`pay-off-produce-results`](../entries/pay-off-produce-results.yml) · pay off · 取得成效；得到回报。 | 增量 07 全量批准后实施。用例句中的 didn’t pay off 区分冒险与结果，避免暗示必有回报。 |
| 07 | R14 | [`meat-food`](../entries/meat-food.yml) · meat · 肉；供食用的肉类。 | [`meet-communication`](../entries/meet-communication.yml) · meet · 遇见；见面。 | 同音时用食材名词与见面动词判断拼写。 |
| 07 | R15 | [`attach-general`](../entries/attach-general.yml) · attach · 连接、附加 | [`attack-combat`](../entries/attack-combat.yml) · attack · 攻击。 | 用连接和攻击辨别词尾，避免把 attach 写成 attack。 |
| 07 | R16 | [`cavern-architecture`](../entries/cavern-architecture.yml) · cavern · 大型洞穴 | [`chamber-architecture`](../entries/chamber-architecture.yml) · chamber · 房间、密室 | 区分大洞穴和内部房间，密室未必是天然洞穴。 |
| 07 | R17 | [`challenge-general`](../entries/challenge-general.yml) · challenge · 挑战；有难度的任务。 | [`competition-general`](../entries/competition-general.yml) · competition · 比赛；竞争。 | 难题可以独自完成，竞赛涉及竞争。避免把每次挑战都译为比赛。 |
| 07 | R18 | [`challenge-general`](../entries/challenge-general.yml) · challenge · 挑战；有难度的任务。 | [`attempt-general`](../entries/attempt-general.yml) · attempt · 一次尝试。 | 对照任务和一次尝试，同一挑战可能尝试多次。 |
| 07 | R19 | [`carry-travel`](../entries/carry-travel.yml) · carry · 携带；搬运；承载。 | [`deliver`](../entries/deliver.yml) · deliver · 运送到；交付。 | 搬运强调过程，交付强调送达。拿着物品不代表已经交付。 |
| 07 | R20 | [`trade-trading`](../entries/trade-trading.yml) · trade · 一笔交易；物品交换。 | [`deal-exploration`](../entries/deal-exploration.yml) · deal · 交易；协议。 | 交换物品与达成协议侧重点不同，交易语境有重叠。 |
| 07 | R21 | [`blood-general`](../entries/blood-general.yml) · blood · 血液。 | [`health-survival`](../entries/health-survival.yml) · health · 健康状况；游戏中的生命值。 | 区分血液和游戏生命值，避免把中文血量直译成 blood。 |

## 扩展清单 58 对

### 扩展 · 复核后已实施 3 对

2026-12-15 按 3,139 个稳定 ID 复核。实施前双向均无声明。D12、D21、D36 与 N12、N21、N36 均已获批并实施。

| 增量 | 编号 | 声明端 | 追加到 related_entries 的目标 | 学习价值与混淆风险 |
| --- | --- | --- | --- | --- |
| 04 | D12 | [`collect-communication`](../entries/collect-communication.yml) · collect · 收集。 | [`gather-survival`](../entries/gather-survival.yml) · gather · 收集；采集。 | 比较沿途捡到的物品与备齐食材两种场景。两词有重叠，避免把宾语类别当作硬性限制。 |
| 04 | D21 | [`disguise-trading`](../entries/disguise-trading.yml) · disguise · 伪装；伪装物。 | [`stealth-navigation`](../entries/stealth-navigation.yml) · stealth · 潜行；隐蔽行动。 | 比较外表身份与行动方式。保留 blend in，避免暗示戴面罩自动获得潜行效果。 |
| 04 | D36 | [`stage-motion`](../entries/stage-motion.yml) · stage · 阶段；关卡。 | [`phase-combat`](../entries/phase-combat.yml) · phase · 阶段 | 比较整关和同一场挑战中的阶段。两词都能表示阶段，不能把所有 stage 都翻成关卡。 |

D12 在现有列表末尾追加，保留 obtain 和 accumulate。D21 保留 blend in 并追加新 ID。D36 在左端新建单项列表。每对只声明一次，不改先修。导出自动生成两个方向的 RelatedWords。

#### 同批辨析文字已实施 3 条

以下原文依据两端现有释义、例句及玩法场景编写。每条仅在对应左端 Notes 的首个 `Source:` 组之前新增独立段落，与前后各空一行。保留玩法和紧随的引用、既有辨析、来源及编号。卡片正文只写第三列纯文本。

| 编号 | 目标 ID | 新增原文 |
| --- | --- | --- |
| N12 | `collect-communication` | collect 和 gather 都能表示收集。例句里的 collect three items 强调捡到了几件物品，gather ingredients 强调把做饭需要的食材凑齐。 |
| N21 | `disguise-trading` | 戴上怪物面罩改变外表，用 wear a disguise。悄悄行动以免被发现，用 move with stealth。前者看装扮，后者看行动方式。 |
| N36 | `stage-motion` | stage 和 phase 都可以表示阶段。说到游戏关卡，the last stage 可以指最后一关。同一场首领战进入第二阶段，可以说 the second phase of the fight。 |

仅修改 3 份 YAML 的 related_entries 和 notes。两次构建字节一致，全库直接关联从 294 增至 297 对。3,139 行中有 6 行 RelatedWords 变化，其中 3 行 Notes 同时变化。原有关联、其他列、学习顺序与 3,836 个媒体文件哈希不变。Go 测试、vet、词库验证和空白检查通过。未操作或验证 Anki。

### 扩展 · 新卡及关联已实施 9 对

2026-12-15 复查剩余 21 对。以当前 3,139 个 ID、297 对直接关联为基线。C 组批准建卡，D 组批准关联，N 组批准已有卡的用法补充。三组均已获批并实施。已核对原采集材料第 9.3 节。D26 的收录目标改为财务义，原 React 义明确排除。

| 增量 | 编号 | 声明端 | 新增目标卡 | 价值与误用风险 |
| --- | --- | --- | --- | --- |
| 04 | D09 | [`retrieve-general`](../entries/retrieve-general.yml) · retrieve · 取回；找回原先存放或遗失的东西 | [`retrieval-general`](../entries/retrieval-general.yml) · retrieval · 取回；找回物品的过程。 | 对照动词与过程名词，注意 retrieval 的正式语气。 |
| 04 | D10 | [`retrieve-general`](../entries/retrieve-general.yml) · retrieve · 取回；找回原先存放或遗失的东西 | [`fetch-general`](../entries/fetch-general.yml) · fetch · 去取来；去接来。 | 与取回寄存物比较，避免把日常 fetch 限定为 Git 操作。 |
| 04 | D14 | [`equivalent-general`](../entries/equivalent-general.yml) · equivalent · 等价的；相当的。 | [`equivalence-general`](../entries/equivalence-general.yml) · equivalence · 等价；在价值、数量或意义等方面相等的关系。 | 区分形容词与关系名词，等价只针对所比较的方面。 |
| 04 | D26 | [`ledger-rewards`](../entries/ledger-rewards.yml) · ledger · 账簿；分类账。 | [`reconciliation-finance`](../entries/reconciliation-finance.yml) · reconciliation · 对账；核对两份账目并处理差异的过程。 | 原候选 reconciliation-react 讲界面协调。新卡只讲财务对账，保留 React 卡不动。 |
| 04 | D29 | [`fabric-music`](../entries/fabric-music.yml) · fabric · 布料；织物。 | [`clothing-general`](../entries/clothing-general.yml) · clothing · 衣物；服装的总称。 | fabric 是制作衣物的材料。已有 clothes 是复数形式，不能代替 clothing 的不可数用法。 |
| 04 | D30 | [`fabric-music`](../entries/fabric-music.yml) · fabric · 布料；织物。 | [`textile-general`](../entries/textile-general.yml) · textile · 纺织品；机织或针织的布料。 | 比较材料与行业搭配。两词指布料时有重叠。 |
| 04 | D32 | [`integrate-general`](../entries/integrate-general.yml) · integrate · 整合；使融入。 | [`integrated-general`](../entries/integrated-general.yml) · integrated · 一体化的；各部分紧密结合、协同工作的。 | 只取定语形容词义，普通过去时和过去分词不另拆卡。 |
| 04 | D37 | [`stage-motion`](../entries/stage-motion.yml) · stage · 阶段；关卡。 | [`step-general`](../entries/step-general.yml) · step · 为完成某件事而采取的一个步骤。 | 对照过程层次，避免把迈步义或固定的大小关系带入所有场景。 |
| 04 | D38 | [`reach-communication`](../entries/reach-communication.yml) · reach · 到达。 | [`arrival-general`](../entries/arrival-general.yml) · arrival · 到达；抵达。 | 用相同地点比较两种句式，避免误认 arrival 是 reach 的派生词。 |

#### C 组新增词条

每行建一份 `entries/<id>.yml`，语言 en，日期为 "2026-12-15"。标签取末列主题和词性。下表及同号 Notes 为实际写入内容，例句为自拟。只收录通用或财务义，来源中的游戏场景由原卡承载。无新增游戏机制、先修、图片或录音。

| 编号 | 稳定 ID | 词头 · 词性 | Meaning | Example | Pronunciation | 优先级 · 主题 |
| --- | --- | --- | --- | --- | --- | --- |
| C09 | `retrieval-general` | retrieval · noun | 取回；找回物品的过程。 | The retrieval of the lost keys took an hour. | /rɪˈtriːvl/ | 2 · general |
| C10 | `fetch-general` | fetch · verb | 去取来；去接来。 | Could you fetch my bag from the car? | /fetʃ/ | 1 · daily |
| C14 | `equivalence-general` | equivalence · noun | 等价；在价值、数量或意义等方面相等的关系。 | The test checks the equivalence of the two expressions. | /ɪˈkwɪvələns/ | 2 · general |
| C26 | `reconciliation-finance` | reconciliation · noun | 对账；核对两份账目并处理差异的过程。 | The monthly reconciliation revealed a missing payment. | /ˌrekənsɪliˈeɪʃn/ | 2 · finance |
| C29 | `clothing-general` | clothing · noun | 衣物；服装的总称。 | Pack warm clothing for the trip. | /ˈkloʊðɪŋ/ | 1 · daily |
| C30 | `textile-general` | textile · noun | 纺织品；机织或针织的布料。 | The factory produces cotton textiles. | /ˈtekstaɪl/ | 2 · general |
| C32 | `integrated-general` | integrated · adjective | 一体化的；各部分紧密结合、协同工作的。 | The city has an integrated transport system. | /ˈɪntɪɡreɪtɪd/ | 2 · general |
| C37 | `step-general` | step · noun | 为完成某件事而采取的一个步骤。 | The first step is to check the file name. | /step/ | 1 · general |
| C38 | `arrival-general` | arrival · noun | 到达；抵达。 | We checked the map on arrival at the station. | /əˈraɪvl/ | 1 · general |

逐页核对 Oxford 的美式读音与义项。Cambridge 本次访问返回 520，未采用。C26 取 finance 义，C29 取美国版词典的不可数用法，C30 参照同义词辨析，C32 取形容词义，C37 取流程义。以下各段分别写入同号词条的 notes。

**C09**

```text
retrieve 描述动作，the retrieval of the keys 把取回钥匙这件事当作名词来讲。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: retrieval.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — retrieval noun | https://www.oxfordlearnersdictionaries.com/definition/english/retrieval | US, accessed 2026-12-15
```

**C10**

```text
fetch 强调去一趟再带回来。包可以是特意留在车里的。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: fetch.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — fetch verb | https://www.oxfordlearnersdictionaries.com/definition/english/fetch_1 | US, accessed 2026-12-15
```

**C14**

```text
比较 A 和 B 时，可以说 A and B are equivalent，也可以说 the equivalence between A and B。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: equivalence.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — equivalence noun | https://www.oxfordlearnersdictionaries.com/definition/english/equivalence | US, accessed 2026-12-15
```

**C26**

```text
ledger 记录交易，reconciliation 指核对账目、查找差异的过程。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: reconciliation.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — reconciliation noun | https://www.oxfordlearnersdictionaries.com/definition/english/reconciliation | US, accessed 2026-12-15
```

**C29**

```text
clothing 是不可数名词。说一件衣物可以用 an item of clothing。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: clothing.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced American Dictionary — clothing noun | https://www.oxfordlearnersdictionaries.com/definition/american_english/clothing | US, accessed 2026-12-15
```

**C30**

```text
说一块布料可以用 fabric。谈纺织行业时常用 textile，如 the textile industry。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: textile.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — textile noun | https://www.oxfordlearnersdictionaries.com/definition/english/textile | US, accessed 2026-12-15
```

**C32**

```text
integrate 描述整合的动作，integrated 在这里修饰 system，描述整合后的状态。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: integrated.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — integrated adjective | https://www.oxfordlearnersdictionaries.com/definition/english/integrated | US, accessed 2026-12-15
```

**C37**

```text
一个测试阶段可以包含好几个步骤。这里用 stage 表示阶段，用 step 表示其中一次具体操作。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: step.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — step noun | https://www.oxfordlearnersdictionaries.com/definition/english/step_1 | US, accessed 2026-12-15
```

**C38**

```text
reach the station 表示到达车站，on arrival at the station 表示到达车站时。arrival 对应的动词是 arrive。

Source: game-zelda-sources/20261208-lexforge-collect.md. Source form: arrival.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — arrival noun | https://www.oxfordlearnersdictionaries.com/definition/english/arrival | US, accessed 2026-12-15
```

#### 执行和验收

2026-12-15 已实施 C、D 两组的 09、10、14、26、29、30、32、37、38 和 N34-35。新增 9 张卡，向 7 张已有卡追加 9 对关联，另在 serve-as-general 补充用法。新卡未生成录音。新增的 reconciliation 同词警告已复核，财务对账与 React 协调各自保留。

Go 测试、vet、词库验证及空白检查通过。两次构建字节一致，共 3,148 行、19 列。全库 306 对关联双向显示正确，先修次序和独立主题覆盖检查通过。旧卡相对顺序不变，3,138 行 StudyOrder 更新，7 行 RelatedWords 更新，1 行 Notes 更新，其他列及 3,836 个媒体文件哈希未变。未操作 Anki 或验证真机显示和播放。

### 扩展 · 最后 9 对复核

2026-12-15 按 3,148 个稳定 ID 复核两端义项、例句、Notes、先修和双向邻居。最后 9 对已全部获批并结案。D07、D11 已关联，D06、D39 仅补用法。D04、D05、D08、D17、D20 维持原状。

D07 在 resume-workflow 的 related_entries 末尾追加 recover-story，保留 continue-communication 和 resumption-workflow。D11 在 retrieve-general 的同一列表末尾追加 load-recovery，保留 retrieval-general 和 fetch-general。右端均不写反向声明。

| 增量 | 编号 | 左端 | 右端 | 复核依据与混淆风险 |
| --- | --- | --- | --- | --- |
| 04 | D04 | [`save-game`](../entries/save-game.yml) · save · 存档；保存游戏进度 | [`autosave-recovery`](../entries/autosave-recovery.yml) · autosave · 自动保存；自动存档。 | 不新增关联，已结案。autosave 已先学 save，且与 manual save 直接对照。自动触发这一差异已有更具体的参照。 |
| 04 | D05 | [`save-game`](../entries/save-game.yml) · save · 存档；保存游戏进度 | [`manual-save-game`](../entries/manual-save-game.yml) · manual save · 手动存档；由玩家主动保存的进度 | 不新增关联，已结案。manual save 已先学 save，也有自动与快速存档对照。再加上位词会重复提示。 |
| 04 | D06 | [`save-game`](../entries/save-game.yml) · save · 存档；保存游戏进度 | [`reload-recovery`](../entries/reload-recovery.yml) · reload · 重新加载。 | 仅实施 N06。已有 save 与 load 的直接关联，reload 先学 load。用完整搭配解释 save 在例句中的名词用法，不再追加邻居。 |
| 04 | D07 | [`resume-workflow`](../entries/resume-workflow.yml) · resume · 恢复继续；在中断或暂停后继续进行。 | [`recover-story`](../entries/recover-story.yml) · recover · 找回、恢复 | 已关联。两者都可能译成“恢复”。resume 继续中断的活动，recover 在这张卡上指找回失物。仅比较当前义项，见 N07。 |
| 04 | D08 | [`resume-workflow`](../entries/resume-workflow.yml) · resume · 恢复继续；在中断或暂停后继续进行。 | [`checkpoint-tech`](../entries/checkpoint-tech.yml) · checkpoint · 检查点；用于检查进度或支持恢复的阶段性状态记录。 | 不新增关联，已结案。检查点卡已提示可恢复范围随工具变化。继续会话未必使用检查点，二者不宜暗示固定流程。 |
| 04 | D11 | [`retrieve-general`](../entries/retrieve-general.yml) · retrieve · 取回；找回原先存放或遗失的东西 | [`load-recovery`](../entries/load-recovery.yml) · load · 加载；读取。 | 已关联。用同一份配置对比从哪里取回和加载到哪里。动作可能重叠，勿当作必须分开的两个步骤，见 N11。 |
| 04 | D17 | [`schema-engineering`](../entries/schema-engineering.yml) · schema · 模式；对数据结构、字段和类型的定义。 | [`prototype-engineering`](../entries/prototype-engineering.yml) · prototype · 原型；样机。 | 不新增关联，已结案。schema 限定数据结构，prototype 的例句和 Notes 讲改进样机。两者缺少直接辨析场景。 |
| 04 | D20 | [`upstream-motion`](../entries/upstream-motion.yml) · upstream · 向上游；逆流方向。 | [`flow-motion`](../entries/flow-motion.yml) · flow · 流动；持续地移动。 | 不新增关联，已结案。flow 的例句描述熔岩持续流动，未涉及方向。D19 更直接解释逆流的参照物。 |
| 04 | D39 | [`reach-communication`](../entries/reach-communication.yml) · reach · 到达。 | [`destination-ui`](../entries/destination-ui.yml) · destination · 目的地 | 仅实施 N39。reach 已关联 arrive 和 arrival。目的地卡补一个完整搭配即可，避免把动词和普通宾语误当近义词。 |


#### 已实施的 4 条用法辨析

以下是基于两端现有词义的自拟例句和说明。分别插在目标卡首个 `Source:` 组前，作为独立段落，保留已有玩法、提示、引用及编号。N 组独立于 D 组，不互相授权。

| 编号 | 目标 ID | 新增 Notes 原文 |
| --- | --- | --- |
| N06 | [reload-recovery](../entries/reload-recovery.yml) | Reload the previous save. 这里的 save 是名词，指上一份存档。要说“再保存一次”，用 Save again. |
| N07 | [recover-story](../entries/recover-story.yml) | 找回丢失的背包，用 recover the lost bag。休息后继续旅程，用 resume the journey。选词时先看要找回的是物品，还是要继续一件中断的事。 |
| N11 | [load-recovery](../entries/load-recovery.yml) | 同一份配置，retrieve the configuration from the server 强调从服务器取回，load the configuration into memory 强调加载到内存。一次操作也可以同时做到这两件事。 |
| N39 | [destination-ui](../entries/destination-ui.yml) | We reached our destination before dark. 我们在天黑前到达了目的地。reach 后直接接 our destination，换成 arrive 时说 arrive at our destination。 |

共修改 6 份 YAML。全库直接关联从 306 增至 308 对，4 行 RelatedWords 和 4 行 Notes 变化，其中 recover-story、load-recovery 两列均变化。逐项核对了辨析原文、旧关联和双向显示，其他列含 StudyOrder 均未变化。3,836 个媒体文件哈希未变。Go 测试、vet、词库验证及空白检查通过，两次导出字节一致。未操作或验证 Anki。

### 扩展 · 仅保留搭配 3 对

D22 已有解释，不改动。D34、D35 合并为一条用法补充，不新增卡或关联。

| 增量 | 编号 | 左端 | 右端 | 复核依据与混淆风险 |
| --- | --- | --- | --- | --- |
| 04 | D22 | [`disguise-trading`](../entries/disguise-trading.yml) · disguise · 伪装；伪装物。 | avoid detection（缺对应卡） | disguise 的 Notes 已解释 avoid detection。保留原搭配，不以 detection 单词替代整个短语。 |
| 04 | D34 | [`serve-as-general`](../entries/serve-as-general.yml) · serve as · 充当；起到……的作用。 | act as（缺对应卡） | 沿用充当义，见 N34-35。 |
| 04 | D35 | [`serve-as-general`](../entries/serve-as-general.yml) · serve as · 充当；起到……的作用。 | function as（缺对应卡） | 沿用功能义，见 N34-35。 |

#### N34-35 · 已实施的用法补充

仅修改 serve-as-general。保留首行提示和玩法引用，在首个 Source 组之前空行插入下段。原 References 的两行及编号保持不变，在末尾追加下列两行。已查阅 Oxford 的 act 动词中表示承担角色的义项和 function as 短语条目。两个例子是搭配示范，语义有重叠。

```text
serve as 可以表示充当某个角色或起某种作用。说某人担任向导，可以用 act as a guide [3]。说箱子能当椅子用，可以用 The box can function as a chair. [4]
```

```text
[3] Oxford Advanced Learner’s Dictionary — act verb | https://www.oxfordlearnersdictionaries.com/definition/english/act_1 | act as something, accessed 2026-12-15
[4] Oxford Advanced Learner’s Dictionary — function as phrasal verb | https://www.oxfordlearnersdictionaries.com/definition/english/function-as | accessed 2026-12-15
```

### 扩展 · 已实施 32 对

| 增量 | 编号 | 左端 | 右端 | 辨析与处理依据 |
| --- | --- | --- | --- | --- |
| 04 | D03 | [`recent-recovery`](../entries/recent-recovery.yml) · recent · 最近的；近期的。 | [`latest-recovery`](../entries/latest-recovery.yml) · latest · 最新的；最近一次的。 | 比较 a recent save 和 the latest save，前者可能有多份，后者强调时间上的最后一次。 |
| 04 | D13 | [`accept-communication`](../entries/accept-communication.yml) · accept · 接受。 | [`decline-communication`](../entries/decline-communication.yml) · decline · 婉拒；礼貌地谢绝。 | 对照接受和婉拒同一邀请。仅取婉拒义，避开数值下降义。 |
| 04 | D15 | [`equivalent-general`](../entries/equivalent-general.yml) · equivalent · 等价的；相当的。 | [`conversion-general`](../entries/conversion-general.yml) · conversion · 转换；换算。 | equivalent 的 Notes 已用同单位换算比较资源价值。辨别相当这一关系和 conversion 这一过程，等价不要求实际交换。 |
| 04 | D16 | [`schema-engineering`](../entries/schema-engineering.yml) · schema · 模式；对数据结构、字段和类型的定义。 | [`blueprint-exploration`](../entries/blueprint-exploration.yml) · blueprint · 蓝图；设计方案。 | schema 的 Notes 已并列 schema、schematic、blueprint。补上直接对照，可避免把数据结构约束泛化成任意设计蓝图。 |
| 04 | D18 | [`sensor-interface`](../entries/sensor-interface.yml) · sensor · 传感器；感应器。 | [`detection-interface`](../entries/detection-interface.yml) · detection · 检测；探测。 | detection 的例句把 a sensor 和 motion detection 放在同一句。区分设备与检测过程，别把检测名词当成传感器名称。 |
| 04 | D19 | [`upstream-motion`](../entries/upstream-motion.yml) · upstream · 向上游；逆流方向。 | [`current-motion`](../entries/current-motion.yml) · current · 水流；朝某方向流动的水。 | 把 Travel upstream 与 Move against the current 对读，区分方向与水流本身。只取水流义，排除“当前的”和软件上游。 |
| 04 | D23 | [`harness-travel`](../entries/harness-travel.yml) · harness · 挽具；把拉力传给载具的一套马具。 | [`harness-tech`](../entries/harness-tech.yml) · harness · 测试驱动程序 | 马具卡的 Notes 已专门区分 test harness。用两端释义辨认同形词，避免把测试驱动程序当作实体挽具。此次不扩展到智能体义。 |
| 04 | D24 | [`ledger-rewards`](../entries/ledger-rewards.yml) · ledger · 账簿；分类账。 | [`balance-finance`](../entries/balance-finance.yml) · balance · 余额；账户中剩余的金额。 | 账簿记录收支，余额是结算结果。只对照账户语境，不把游戏积分当成现金。 |
| 04 | D25 | [`ledger-rewards`](../entries/ledger-rewards.yml) · ledger · 账簿；分类账。 | [`transaction-finance`](../entries/transaction-finance.yml) · transaction · 交易；涉及资金或资产往来的业务行为或记录。 | ledger 的 Notes 明确提到账户交易。用账簿和单笔交易区分记录载体与所记事项，避免把积分账簿等同于金融交易。 |
| 04 | D27 | [`redeem-equipment`](../entries/redeem-equipment.yml) · redeem · 兑换；兑现。 | [`reward-trading`](../entries/reward-trading.yml) · reward · 奖励；回报。 | redeem 的 Notes 已有 redeem points for a reward。用动作和所得物记住 for 的位置，保留直接收到奖励的可能。 |
| 04 | D28 | [`fabric-music`](../entries/fabric-music.yml) · fabric · 布料；织物。 | [`cosmetic-general`](../entries/cosmetic-general.yml) · cosmetic · 仅改变外观的；装饰性的。 | 两张卡都以滑翔帆换布为例。fabric 指更换的材料，cosmetic 描述这次改变只影响外观，不能推广到所有布料。 |
| 04 | D31 | [`integrate-general`](../entries/integrate-general.yml) · integrate · 整合；使融入。 | [`integration-general`](../entries/integration-general.yml) · integration · 整合；使多个部分协同工作的过程。 | 对照整合动作与过程名词。不要把所有整合都理解成集成测试。 |
| 04 | D33 | [`threshold-general`](../entries/threshold-general.yml) · threshold · 阈值；门槛。 | [`requirement-general`](../entries/requirement-general.yml) · requirement · 必须满足的条件；必要的要求。 | 门槛常表示必须达到的界限，要求也可以是非数值条件。避免把两词当成同义词。 |
| 04 | R23 | [`save-game`](../entries/save-game.yml) · save · 存档；保存游戏进度 | [`load-recovery`](../entries/load-recovery.yml) · load · 加载；读取。 | 对照保存和读取的方向，别把读入当成写回。 |
| 04 | R24 | [`resume-workflow`](../entries/resume-workflow.yml) · resume · 恢复继续；在中断或暂停后继续进行。 | [`continue-communication`](../entries/continue-communication.yml) · continue · 继续。 | 恢复强调曾中断，继续可用于未中断的进程。两者并非处处互换。 |
| 04 | R25 | [`collect-communication`](../entries/collect-communication.yml) · collect · 收集。 | [`obtain-general`](../entries/obtain-general.yml) · obtain · 获得；取得。 | 收集关注聚集过程，取得强调拿到。一次获得未必是收集。 |
| 04 | R26 | [`collect-communication`](../entries/collect-communication.yml) · collect · 收集。 | [`accumulate-general`](../entries/accumulate-general.yml) · accumulate · 积累；逐渐增加。 | 收集是主动动作，积累强调逐渐增多。不要把结果当成单次动作。 |
| 04 | R27 | [`accept-communication`](../entries/accept-communication.yml) · accept · 接受。 | [`receive-communication`](../entries/receive-communication.yml) · receive · 收到。 | 收到与接受区分到手和同意，收到邀请未必接受。 |
| 04 | R28 | [`refinery-architecture`](../entries/refinery-architecture.yml) · refinery · 精炼设施 | [`refine-engineering`](../entries/refine-engineering.yml) · refine · 提炼；改进；优化。 | 提炼动作与精炼设施形成词族。不要把改进设计也理解成加工设施。 |
| 04 | R29 | [`schema-engineering`](../entries/schema-engineering.yml) · schema · 模式；对数据结构、字段和类型的定义。 | [`schematic-exploration`](../entries/schematic-exploration.yml) · schematic · 设计图；示意图。 | 数据结构模式与装配示意图拼写接近，不能把数据约束当成图纸。 |
| 04 | R30 | [`sensor-interface`](../entries/sensor-interface.yml) · sensor · 传感器；感应器。 | [`detect-interface`](../entries/detect-interface.yml) · detect · 探测；检测；发现。 | 传感器是检测主体，detect 是动作。避免把普通设备名限定成专名 Sensor。 |
| 04 | R31 | [`upstream-motion`](../entries/upstream-motion.yml) · upstream · 向上游；逆流方向。 | [`downstream-motion`](../entries/downstream-motion.yml) · downstream · 向下游；顺流方向。 | 逆流与顺流方向相反，只用运动义，避开 Git 和 NGINX。 |
| 04 | R32 | [`solidify-motion`](../entries/solidify-motion.yml) · solidify · 凝固；固化。 | [`solid-puzzle`](../entries/solid-puzzle.yml) · solid · 实心的；固体的 | 凝固是变化，固体是状态。别把实心义一并套入。 |
| 04 | R33 | [`solidify-motion`](../entries/solidify-motion.yml) · solidify · 凝固；固化。 | [`melt-physical`](../entries/melt-physical.yml) · melt · 融化；使固体受热变成液体 | 凝固与融化方向相反，注意原例材料不同。 |
| 04 | R34 | [`disguise-trading`](../entries/disguise-trading.yml) · disguise · 伪装；伪装物。 | [`blend-in-trading`](../entries/blend-in-trading.yml) · blend in · 融入；不引人注意。 | 穿戴伪装是手段，融入周围是效果。伪装未必成功。 |
| 04 | R35 | [`harness-travel`](../entries/harness-travel.yml) · harness · 挽具；把拉力传给载具的一套马具。 | [`tow-travel`](../entries/tow-travel.yml) · tow · 牵引；拖曳。 | 挽具是装备，牵引是动作。避免把物品名当成动词指令。 |
| 04 | R36 | [`harness-travel`](../entries/harness-travel.yml) · harness · 挽具；把拉力传给载具的一套马具。 | [`hitch-travel`](../entries/hitch-travel.yml) · hitch · 拴住；连接牵引装置。 | 拴接是动作，挽具是用具。接上不等于已经拖动。 |
| 04 | R37 | [`redeem-equipment`](../entries/redeem-equipment.yml) · redeem · 兑换；兑现。 | [`redemption-trading`](../entries/redemption-trading.yml) · redemption · 兑换；领取过程。 | 对照兑换动作与兑换过程，注意 redemption 的拼写变化。 |
| 04 | R38 | [`customize-general`](../entries/customize-general.yml) · customize · 自定义；按需求调整。 | [`custom-interface`](../entries/custom-interface.yml) · custom · 自定义的；定制的。 | 对照自定义操作和定制属性，避免把形容词当成命令。 |
| 04 | R39 | [`customize-general`](../entries/customize-general.yml) · customize · 自定义；按需求调整。 | [`customization-general`](../entries/customization-general.yml) · customization · 自定义；个性化设置。 | 对照执行操作与设置项目，区分动词和名词。 |
| 04 | R40 | [`threshold-general`](../entries/threshold-general.yml) · threshold · 阈值；门槛。 | [`eligibility-general`](../entries/eligibility-general.yml) · eligibility · 资格；符合条件的状态。 | 门槛是需要达到的条件，资格是符合条件的状态。达到单项门槛未必满足全部条件。 |
| 补充 | R42 | [`autosave-recovery`](../entries/autosave-recovery.yml) · autosave · 自动保存；自动存档。 | [`manual-save-game`](../entries/manual-save-game.yml) · manual save · 手动存档；由玩家主动保存的进度 | 按保存由谁发起区分自动与手动，避免把自动存档误当作玩家主动保存。 |

### 扩展 · 已有 2 对

| 增量 | 编号 | 左端 | 右端 | 辨析与处理依据 |
| --- | --- | --- | --- | --- |
| 04 | K01 | [`arrive-communication`](../entries/arrive-communication.yml) · arrive · 到达。 | [`reach-communication`](../entries/reach-communication.yml) · reach · 到达。 | 到达目的地时比较 reach 与 arrive at 或 in，避免重复加介词。 |
| 07 | K02 | [`cave-architecture`](../entries/cave-architecture.yml) · cave · 洞穴 | [`cavern-architecture`](../entries/cavern-architecture.yml) · cavern · 大型洞穴 | 普通洞穴与大型洞穴有范围差异，保留原来的单向声明。 |

## 执行与复查

1. P07 和 D02 已实施。其余 D 组按本页最新复核结果管理。以后重启某对关联时先确认两端稳定 ID、当前义项、辨析价值和混淆风险，再单独批准。无需再次批准 R 或 K。
2. 获批后检查工作树，保存 YAML、媒体哈希和 TSV 基线。按稳定 ID 复核依赖、现有双向声明、循环和独立主题覆盖。仅追加获批先修，保留现有关联、标签、日期、优先级、录音与其他内容。
3. 按[学习顺序](LEARNING_ORDER.md)核对直接和间接先修。运行 `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go`、`go run scripts/build/main.go` 和 `git diff --check`。重复构建并比较字节。只实施先修时，已有行仅 StudyOrder 允许变化，检查全库和 zelda-totk 筛选内的次序。
4. 在本页记录批准编号、实际改动和验证结果。保留历史批次的实施记录。导出检查与真机 Anki 验证分开记录。

## 2026-12-15 实施结果

首次实施时，P07-01 至 P07-04 全部完成。对照实施前的 YAML 快照，仅修改四张目标卡的先修列表。R、K 组声明原样保留，未新增 D 组关联。3,825 个媒体文件的哈希均未变化。

| 编号 | 基础卡 StudyOrder | 目标卡 StudyOrder |
| --- | --- | --- |
| P07-01 | gamble 0020 | take a gamble 0075 |
| P07-02 | tired 0047 | tiring 0048 |
| P07-03 | health 0024 | health bar 0066 |
| P07-04 | sear 0073、gourmet 0021、steak 0074 | Seared Gourmet Steak 0082 |

Go 测试、vet、词库验证和空白检查通过。两次构建逐字节一致，导出 3,134 条数据，每条 19 列。按稳定 ID 比对，2,349 条的 StudyOrder 发生变化，其他列均未变化。全库 1,257 条直接先修及其间接依赖均排在目标之前，zelda-totk 筛选包含全部所需先修。未操作 Anki，未验证真机导入或显示。

后续按[增量 07 原计划](ZELDA_TOTK_ROCK_ROAST_FLINT_GAMBLE_IMPORT_PLAN.md#关联审阅)的完整批准范围补入 D02。已验证两端的 RelatedWords，先修顺序不变。

## 2026-12-15 关联与独立词条实施结果

在 3,134 条基线上新增 5 张英语卡，按 Oxford Advanced Learner’s Dictionary 的美式读音和对应义项录入，来源见各卡 Notes。另在 9 张已有卡上追加各一条关联。未新增先修或录音。

Go 测试、vet、词库验证和空白检查通过。两次导出逐字节一致，共 3,139 条数据，每行 19 列。按稳定 ID 比对，旧卡中 18 行 RelatedWords 变化，3,133 行 StudyOrder 因新卡加入而变化，其他列保持原值。已检查全库 289 对直接关联的双向显示、1,257 条直接先修及间接先修顺序。3,831 个媒体文件哈希未变。未操作 Anki，未验证真机显示与播放。

## 2026-12-15 新卡关联实施结果

D03、D13、D24、D31、D33 已按左端声明，5 张卡各追加 1 个 ID。全库 3,139 行中仅 10 行的 RelatedWords 变化，294 对关联均双向显示。StudyOrder、先修及 3,836 个媒体文件的哈希均未变。Go 测试、vet、词库验证、空白检查通过，两次导出字节一致。未操作或验证 Anki。
