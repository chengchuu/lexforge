# 构词复核与关联词审阅计划

2026-12-15 · P、C01–C06、R01–R42 已全部获批并实施。基线为 `367352bb` 工作树的 3,128 条 YAML（英语 2,745，日语 383）。以字段 ID 匹配，链接使用实际文件名。

## 审批摘要

| 组别 | 建议 | 范围 |
| --- | --- | --- |
| P | 复用现有基础卡 | 8 条先修，其中 6 张基础卡需同步追加主题标签。按 F 行审批 |
| C | 增加基础卡和对应先修 | C01–C06 共 6 张，覆盖 7 条先修。C02 服务两张卡 |
| R | 新增直接关联 | R01–R42 共 42 对。每对可单独选择，独立于 P 和 C |

其余 49 条保留原有构词说明。关联另有 39 对暂缓，2 对已有直接声明。本次实施涉及 62 份 YAML（含新增），按写入文件去重。R 组的 refinery-architecture 同时是 P 组目标。此前批次的批准记录保持原样。

## 构词队列

按[第二批余下优先复核队列](WORD_FORMATION_LEARNING_FOLLOWUP_PLAN.md#余下优先复核队列)原序逐项核对。59 条英语、5 条日语都已有 word_formation，当前都没有先修。只把能解释当前义项的成分置前。表中每个 P 或 C 目标在本行词条的 prerequisites 追加指定 ID。保留行无需改动。判断依据是链接卡的现有构词、语境与例句，未新增历史词源断言。

| 编号 | 当前词条与释义 | 决定及先修 ID | 学习价值与限制 |
| --- | --- | --- | --- |
| F01 | [`accessor-tech`](../entries/accessor-tech.yml) · accessor · 属性访问器 | 保留 | 原卡已讲清访问机制，缺少对应访问义的 access。单独学 -or 对当前接口理解帮助有限。 |
| F02 | [`adapter-tech`](../entries/adapter-tech.yml) · adapter · 适配器 | C01 · `adapt-general` | 先学为新用途作调整，再看适配器如何转换接口。 |
| F03 | [`airborne-combat`](../entries/airborne-combat.yml) · airborne · 空中的 | 保留 | 原卡已分辨 borne 和 born，承载义不能靠出生义代替。 |
| F04 | [`allowlist-tech`](../entries/allowlist-tech.yml) · allowlist · 允许列表 | C02 · `list-general` | 与 watchlist 共用清单义，先看清列出的是什么。 |
| F05 | [`asynchronous-tech`](../entries/asynchronous-tech.yml) · asynchronous · 异步的 | 保留 | 需要同步执行义的 synchronous，单独背 a- 容易泛化。 |
| F06 | [`backtracking-algorithm`](../entries/backtracking-algorithm.yml) · backtracking · 回溯；逐步尝试选择，撤销不合适的选择并继续搜索。 | P · [`backtrack-navigation`](../entries/backtrack-navigation.yml) | 先懂原路折返，再理解搜索中回到分支点。轨道义 track 不适合。 |
| F07 | [`baseline-tech`](../entries/baseline-tech.yml) · baseline · 基准输出 | 保留 | 保存的预期输出是整体技术义，拆成基础和线仍缺比较语境。 |
| F08 | [`blocker-workflow`](../entries/blocker-workflow.yml) · blocker · 阻碍事项 | 保留 | block-general 的格挡义与工作受阻有距离，原卡已说明阻碍作用。 |
| F09 | [`breadth-first-tech`](../entries/breadth-first-tech.yml) · breadth-first · 广度优先的 | 保留 | 逐层扩展是关键，普通 first 不能解释遍历顺序。 |
| F10 | [`callback-tech`](../entries/callback-tech.yml) · callback · 回调函数 | 保留 | 回调靠调用关系理解，back-body 的身体部位义会误导。 |
| F11 | [`cleanup-tech`](../entries/cleanup-tech.yml) · cleanup · 清理 | 保留 | 现有动词短语与名词对照已能解释资源清理。 |
| F12 | [`cold-resistant-general`](../entries/cold-resistant-general.yml) · cold-resistant · 耐寒的；能抵御低温影响的 | C03 · `resistant-general` | 先学 resistant to，再理解连字符形容词。保留原卡已有的组成词读音提示。 |
| F13 | [`correctness-tech`](../entries/correctness-tech.yml) · correctness · 正确性 | 保留 | 正确性由结果是否正确判断，原卡对 -ness 的作用已有说明。 |
| F14 | [`critical-hit-combat`](../entries/critical-hit-combat.yml) · critical hit · 暴击 | 保留 | 保留暴击整体术语，普通 critical 不足以推出游戏义。 |
| F15 | [`deduplicate-tech`](../entries/deduplicate-tech.yml) · deduplicate · 去重；识别重复项并按规则保留一份。 | 保留 | 保留移除重复项的解释，缺少重复项义的 duplicate。 |
| F16 | [`descendant-general`](../entries/descendant-general.yml) · descendant · 后裔 | 保留 | descend-general 只教下降，未教家系传承。 |
| F17 | [`disguised-combat`](../entries/disguised-combat.yml) · disguised · 伪装的 | 保留 | disguise-trading 教名词，原卡需要动词和过去分词的关系。 |
| F18 | [`dispense-general`](../entries/dispense-general.yml) · dispense · 分发；发放 | 保留 | 现有 dispenser-engineering 已依赖本卡，反向追加会成环。 |
| F19 | [`distance-control-combat`](../entries/distance-control-combat.yml) · distance control · 距离控制；用移动保持安全间隔并选择接近时机 | 保留 | control-general 教控制或操纵动作，缺少距离名词搭配，保留整体策略。 |
| F20 | [`fallback-tech`](../entries/fallback.yml) · fallback · 备用方案；回退方案 | 保留 | 备用义取决于 fall back 的整体用法，身体部位义不适用。 |
| F21 | [`handoff-workflow`](../entries/handoff-workflow.yml) · handoff · 交接 | 保留 | 移交看 hand off 的整体义，手的实体义收益有限。 |
| F22 | [`highlands-terrain`](../entries/highlands-terrain.yml) · highlands · 高地 | 保留 | land-motion 指着陆，不能用作土地义。 |
| F23 | [`homing-engineering`](../entries/homing-engineering.yml) · homing · 自动导引的；能自动追踪目标的。 | 保留 | 原卡已指出 home 的动词用法，住所义会干扰。 |
| F24 | [`identifier-tech`](../entries/identifier-tech.yml) · identifier · 标识符 | C04 · `identify-general` | 先学识别动作，再关注 y 变 i 及标识符用途。 |
| F25 | [`inaccessible-tech`](../entries/inaccessible-tech.yml) · inaccessible · 不可访问的 | P · [`accessible-navigation`](../entries/accessible-navigation.yml) | 原卡也有平台无法到达的例句，可用可达义引出否定，再过渡到类型访问限制。 |
| F26 | [`independently-tech`](../entries/independently-tech.yml) · independently · 独立地 | P · [`independent-general`](../entries/independent-general.yml) | 先理解独立这一性质，再看它怎样修饰复现或判断动作。 |
| F27 | [`interact-general`](../entries/interact-general.yml) · interact · 交互 | 保留 | 现有搭配 interact with 已能提示交互对象，单拆 act 信息不足。 |
| F28 | [`invalidate-tech`](../entries/invalidate-tech.yml) · invalidate · 使失效 | 保留 | 现有说明从动词引出名词，不倒置学习方向。 |
| F29 | [`kingdom-general`](../entries/kingdom-general.yml) · kingdom · 王国；由国王或女王统治的国家。 | P · [`king-general`](../entries/king-general.yml) | 先学统治者称谓，再理解统治领域。保留女王也可统治的说明。 |
| F30 | [`lifecycle-tech`](../entries/lifecycle-tech.yml) · lifecycle · 生命周期 | 保留 | 软件生命周期靠阶段顺序理解，拆分容易误以为过程一定循环。 |
| F31 | [`malformed-tech`](../entries/malformed-tech.yml) · malformed · 格式错误的 | 保留 | 保留格式错误的语境，缺少匹配的结构义 formed。 |
| F32 | [`misalign-tech`](../entries/misalign-tech.yml) · misalign · 使错位；未正确对齐 | P · [`align-puzzle`](../entries/align-puzzle.yml) | 从拼图对齐迁移到字符位置，再理解对齐出错。 |
| F33 | [`nonthrowing-tech`](../entries/nonthrowing-tech.yml) · nonthrowing · 不会抛出异常的 | 保留 | 需要抛出异常义，普通投掷义容易混淆。 |
| F34 | [`overwrite-tech`](../entries/overwrite-tech.yml) · overwrite · 覆盖 | 保留 | 保留覆盖写入的整体解释，单拆 over 无法确定写入效果。 |
| F35 | [`phenomenon-story`](../entries/phenomenon-story.yml) · phenomenon · 现象 | 保留 | 复数已在单数卡内说明，避免另设复数门槛。 |
| F36 | [`read-only-workflow`](../entries/read-only-workflow.yml) · read-only · 只读的 | 保留 | read-communication 侧重阅读文字，权限语境应保留整体讲解。 |
| F37 | [`refinery-architecture`](../entries/refinery-architecture.yml) · refinery · 精炼设施 | P · [`refine-engineering`](../entries/refine-engineering.yml) | refine 取提炼义，先学动作再学设施。保留向 Crystal Refinery 的既有先修链。 |
| F38 | [`resumption-workflow`](../entries/resumption-workflow.yml) · resumption · 恢复继续 | P · [`resume-workflow`](../entries/resume-workflow.yml) | 先学中断后继续，再识别名词的词干变化。已有双向关联不保证先后。 |
| F39 | [`ruthless-general`](../entries/ruthless-general.yml) · ruthless · 无情的 | P · [`suffix-less-without`](../entries/suffix-less-without.yml) | 复用表示缺少的后缀。低频 ruth 留在原卡。 |
| F40 | [`settlement-architecture`](../entries/settlement-architecture.yml) · settlement · 定居点、聚落 | 保留 | 需要定居义，避免误用结算或和解义。 |
| F41 | [`setup-tech`](../entries/setup-tech.yml) · setup · 初始化设置 | 保留 | 动词短语与初始化名词的差异已写清。 |
| F42 | [`sighting-general`](../entries/sighting-general.yml) · sighting · 目击；发现某人或某物的报告 | 保留 | 目击义已内联，缺少相应的 sight 动词卡。 |
| F43 | [`skilled-general`](../entries/skilled-general.yml) · skilled · 熟练的、有技巧的 | C05 · `skill-general` | 先掌握人的技能义，避免套用 skill-ai 的智能体专义。 |
| F44 | [`stabilizer-engineering`](../entries/stabilizer-engineering.yml) · stabilizer · 稳定器 | 保留 | 原卡已说明 stabilize 的拼写变化，缺少使稳定义的动词卡。 |
| F45 | [`staircase-architecture`](../entries/staircase-architecture.yml) · staircase · 楼梯 | 保留 | case 在这里指框架，避免引入案例或案件义。 |
| F46 | [`symlink-tech`](../entries/symlink-tech.yml) · symlink · 符号链接 | 保留 | 保留 symbolic link 全称，不能按普通音节拆词。 |
| F47 | [`toolchain-tech`](../entries/toolchain-tech.yml) · toolchain · 工具链 | 保留 | tool-tech 偏智能体调用能力，不能覆盖整套开发工具。 |
| F48 | [`tradeoff-general`](../entries/tradeoff-general.yml) · tradeoff · 取舍 | 保留 | 取舍依靠 trade off 的整体义，交易名词会干扰。 |
| F49 | [`traveler-general`](../entries/traveler-general.yml) · traveler · 旅行者；旅人。 | C06 · `travel-general` | 先学旅行，再看 -er 如何表示出行的人。Traveler’s Sword 也会间接受益。 |
| F50 | [`typo-general`](../entries/typo-general.yml) · typo · 笔误；打字错误 | 保留 | 保留全称与具体错误类型，避免将普通 error 视作等义。 |
| F51 | [`ultrahand-zelda`](../entries/ultrahand-zelda.yml) · Ultrahand · 究极手；可抓取、移动和粘接许多物体的能力。 | 保留 | 现有说明足以辅助辨认名称，不用手部名词限定专名理解。 |
| F52 | [`undead-combat`](../entries/undead-combat.yml) · undead · 不死的 | 保留 | 否定前缀不足以解释奇幻状态，尤其不要接解除义 un-。 |
| F53 | [`underground-general`](../entries/underground-general.yml) · underground · 地下的 | 保留 | 缺少地面义基础卡，现有说明足够。 |
| F54 | [`upstream-git`](../entries/upstream.yml) · upstream · 上游的 | 保留 | Git 来源方向用河流作类比，水流方向卡无需先学。 |
| F55 | [`waistguard-clothing`](../entries/waistguard-clothing.yml) · waistguard · 护腰 | 保留 | guard-combat 和 guard-tech 均不指护具实体。 |
| F56 | [`watchlist-finance`](../entries/watchlist-finance.yml) · watchlist · 自选列表；用于持续关注一组证券或其他标的的清单。 | C02 · `list-general` | 与 allowlist 共用清单义，关注与持有仍由原卡区分。 |
| F57 | [`wetlands-terrain`](../entries/wetlands-terrain.yml) · wetlands · 湿地 | 保留 | 缺少土地名词义，不用着陆动作替代。 |
| F58 | [`wind-up-combat`](../entries/wind-up-combat.yml) · wind-up · 出招前的准备动作；挥击前的蓄力动作 | 保留 | 保留准备动作的短语义，避开空气流动义的 wind。 |
| F59 | [`workload-tech`](../entries/workload-tech.yml) · workload · 工作负载 | 保留 | work-general 和 load-recovery 都是动词，不能充当此处工作量的两个名词。 |
| F60 | [`anime`](../entries/anime.yml) · アニメ · 动画 | 保留 | 保留片假名缩略说明，无需拆成独立音节。 |
| F61 | [`janai-grammar`](../entries/janai-grammar.yml) · ～じゃない · 不是…… | 保留 | 保留口语否定结构，礼貌表达可作对照，无需强制先学。 |
| F62 | [`made-grammar`](../entries/made-grammar.yml) · ～まで · 直到……；到……为止 | 保留 | 地点终点和时间界限共用助词，例句名词不作先修。 |
| F63 | [`nani-ga-da-rhetorical`](../entries/nani-ga-da-rhetorical.yml) · 何が～だ · 这算什么……；还谈什么…… | 保留 | 反问功能来自整个句式，不把可替换的正義设为门槛。 |
| F64 | [`te-miru-grammar`](../entries/te-miru-grammar.yml) · 〜てみる · 试着做…… | 保留 | 保留て形与で形的接续说明，避免把视觉义的見る设为先修。 |

### P 组随附标签

仅随对应先修一起批准。保留基础卡原有标签，使按相关主题独立筛选时也能看到基础卡。词性和通用分类不跟随传播。
- F06 给 `backtrack-navigation` 追加 `algorithm`、`tech`。
- F25 给 `accessible-navigation` 追加 `programming`、`tech`。
- F26 给 `independent-general` 追加 `programming`、`tech`。
- F32 给 `align-puzzle` 追加 `tech`、`unicode`。
- F37 给 `refine-engineering` 追加 `architecture`。
- F38 给 `resume-workflow` 追加 `devops`、`tech`。

### C 组新增基础卡

每张卡用稳定 ID 命名，语言 en，学习优先级 1，首次收录日期 `added_on` 取 "2026-12-15"。无其他先修。词典页面已查阅美式音标与相应义项。例句及 Notes 首段为编辑拟稿。skill-ai 保留智能体专义，C05 另教人的本领。

| 编号 | 稳定 ID | Word · 词性 | Meaning | Example | Pronunciation | tags | 依赖本卡 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| C01 | `adapt-general` | adapt · verb | 使适应；改造以适合新用途。 | We adapted the tool for smaller screens. | /əˈdæpt/ | general, tech, programming | F02 |
| C02 | `list-general` | list · noun | 清单；逐项列出的名称或事物。 | Check the list before you add another item. | /lɪst/ | general, tech, compiler, finance | F04、F56 |
| C03 | `resistant-general` | resistant · adjective | 有抵抗力的；能抵御某种影响的。 | This fabric is resistant to water. | /rɪˈzɪstənt/ | general, game, zelda-totk, equipment | F12 |
| C04 | `identify-general` | identify · verb | 辨认；使人能认出或区分。 | Each ID identifies one entry. | /aɪˈdentɪfaɪ/ | general, tech, unicode | F24 |
| C05 | `skill-general` | skill · noun | 技能；做某事的能力。 | Reading a map is a useful skill. | /skɪl/ | general, game, zelda-totk | F43 |
| C06 | `travel-general` | travel · verb | 旅行；从一地前往另一地。 | We traveled to the village on horseback. | /ˈtrævl/ | general, game, zelda-totk, travel | F49 |

以下各块为对应 Notes 全文。来源行同时支持释义和读音。

**C01 · adapt**

```text
adapt A for B 表示调整 A 以适合 B。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — adapt verb | https://www.oxfordlearnersdictionaries.com/definition/english/adapt | US, accessed 2026-12-15
```

**C02 · list**

```text
allowlist 按准入条件列项，watchlist 按关注对象列项。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — list noun | https://www.oxfordlearnersdictionaries.com/definition/english/list_1 | US, accessed 2026-12-15
```

**C03 · resistant**

```text
resistant to cold 和 cold-resistant 都可以描述耐寒的材料。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — resistant adjective | https://www.oxfordlearnersdictionaries.com/definition/english/resistant | US, accessed 2026-12-15
```

**C04 · identify**

```text
用 identify 表示识别动作，用 identifier 指帮助识别的名称。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — identify verb | https://www.oxfordlearnersdictionaries.com/definition/english/identify | US, accessed 2026-12-15
```

**C05 · skill**

```text
这里说的是人掌握的本领。形容一个人熟练可以用 skilled。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — skill noun | https://www.oxfordlearnersdictionaries.com/definition/english/skill | US, accessed 2026-12-15
```

**C06 · travel**

```text
travel 表示出行，traveler 指出行的人。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary — travel verb | https://www.oxfordlearnersdictionaries.com/definition/english/travel_1 | US, accessed 2026-12-15
```

## 关联复核

- W 为[风之神殿](ZELDA_TOTK_WIND_TEMPLE_HEBRA_VOCABULARY_IMPORT_PLAN.md)的 8 对，S 为[Sonapan](ZELDA_TOTK_SONAPAN_RESOURCE_LOCATIONS_VOCABULARY_IMPORT_PLAN.md)的 4 对，K 为[烤肉与打火石](ZELDA_TOTK_ROCK_ROAST_FLINT_GAMBLE_IMPORT_PLAN.md)的 12 对（含 1 对已有关联）。
- E 为[奥尔汀导入记录](ZELDA_TOTK_ELDIN_ENGLISH_CORRECTION_IMPORT_PLAN.md)和外部材料 `game-zelda-sources/20261208-lexforge-collect.md` §9.3。按逗号拆出 57 对，已含 recent 与 recently，另计记录中的 bridle 与 reins。前述 25 对待审例子全部包含在内。
- 合计 82 对历史候选，另提 1 对自动与手动存档（补）。两端均检查 related_entries。优先考虑能靠卡背词形和释义辨清的区别。关联与先修分别审批，包括 recent 与 recently，以及 refine 与 refinery。
- R 组按左列声明，向左端 related_entries 追加右端 ID 并保留原成员。42 对涉及 37 个声明端、79 个展示端，产生 42 个反向邻居显示，共 84 个方向。只由导出器生成直接双向 RelatedWords，不写自定义值，不传递、不改变排序。理由仅供审批。

### 建议新增

| 编号 | 来源 | 左端 · Word · Meaning | 右端 · Word · Meaning | 辨析价值或暂缓原因 |
| --- | --- | --- | --- | --- |
| R01 | W | [`fourth-general`](../entries/fourth-general.yml) · fourth · 第四 | [`forth-general`](../entries/forth-general.yml) · forth · 向前；向外（常见于固定搭配或书面语） | 第四看次序，向前看方向。漏掉 u 会变成另一个词。 |
| R02 | W | [`along-the-way-navigation`](../entries/along-the-way-navigation.yml) · along the way · 沿途；顺路 | [`by-the-way-navigation`](../entries/by-the-way-navigation.yml) · by the way · 顺便提一句；引出新话题 | 沿途交代行程，顺便提一句切换话题。避免按中文的顺便互换。 |
| R03 | W | [`pronounce-general`](../entries/pronounce-general.yml) · pronounce · 发音；读出 | [`pronunciation-general`](../entries/pronunciation.yml) · pronunciation · 发音；读音 | 从动作找到名词，注意名词中没有动词里的 ou 组合。 |
| R04 | W | [`pin-navigation`](../entries/pin-navigation.yml) · pin · 图钉；导航标记 | [`stamp-navigation`](../entries/stamp-navigation.yml) · stamp · 图章；用图形标出的印记 | 图钉帮助导航，图章标注地点。别把两种图标的操作混用。 |
| R05 | W | [`passive-vocabulary-general`](../entries/passive-vocabulary-general.yml) · passive vocabulary · 被动词汇；能听懂或读懂，但还不熟于主动使用的词 | [`active-vocabulary-general`](../entries/active-vocabulary-general.yml) · active vocabulary · 主动词汇；说话或写作时能自行调用的词 | 理解输入与主动表达的差距，认得一个词不保证能说出来。 |
| R06 | W | [`dictation-general`](../entries/dictation-general.yml) · dictation · 口述输入；对着设备说话以录入文字 | [`text-to-speech-tech`](../entries/text-to-speech-tech.yml) · text-to-speech · 文本转语音；把书面文字合成为可听语音的技术。 | 对比语音转文字和文字转语音，防止颠倒输入输出。 |
| R07 | W | [`quest-marker-navigation`](../entries/quest-marker-navigation.yml) · quest marker · 任务标记；地图上与当前任务有关的位置提示 | [`objective-ui`](../entries/objective-ui.yml) · objective · 当前目标 | 对照去哪里和要做什么。标记位置不一定是最终目标。 |
| R08 | S | [`incremental-cost-equipment`](../entries/incremental-cost-equipment.yml) · incremental cost · 增量成本；额外成本。 | [`cumulative-cost-equipment`](../entries/cumulative-cost-equipment.yml) · cumulative cost · 累积成本。 | 辨认再升一级的花费和累计花费，避免把总额重复相加。 |
| R09 | S | [`projection-general`](../entries/projection-general.yml) · projection · 投影。 | [`cross-section-general`](../entries/cross-section-general.yml) · cross-section · 横截面；截面。 | 投影看投到平面上的形状，截面看切开处。两者轮廓可能不同。 |
| R10 | S | [`prerequisite-general`](../entries/prerequisite-general.yml) · prerequisite · 前置条件；先决条件。 | [`blocker-workflow`](../entries/blocker-workflow.yml) · blocker · 阻碍事项 | 必要条件与眼下的阻碍有别，已满足的先决条件不会阻塞进度。 |
| R11 | S | [`mayachin-shrine-zelda`](../entries/mayachin-shrine-zelda.yml) · Mayachin Shrine · 马亚奇诺乌神庙；挑战为 A Fixed Device（固定之物）。 | [`mayausiy-shrine-zelda`](../entries/mayausiy-shrine-zelda.yml) · Mayausiy Shrine · 马亚乌希尤神庙；挑战为 Building Blocks（排列组合）。 | 用击球和拼块挑战区分近似神庙名，避免看开头相同就选错地点。 |
| R12 | K | [`tired`](../entries/tired.yml) · tired · 感到累的；疲倦的。 | [`tiring`](../entries/tiring.yml) · tiring · 累人的；令人疲倦的。 | 感到疲倦和令人疲倦分属感受与成因，避免颠倒主语。 |
| R13 | K | [`gamble`](../entries/gamble.yml) · gamble · 结果难料的一次冒险；碰运气的事。 | [`risk-general`](../entries/risk-general.yml) · risk · 风险；发生损失的可能性。 | 冒险的选择与损失的可能性相关，二者在句中指代不同。 |
| R14 | K | [`meat-food`](../entries/meat-food.yml) · meat · 肉；供食用的肉类。 | [`meet-communication`](../entries/meet-communication.yml) · meet · 遇见；见面。 | 同音时用食材名词与见面动词判断拼写。 |
| R15 | K | [`attach-general`](../entries/attach-general.yml) · attach · 连接、附加 | [`attack-combat`](../entries/attack-combat.yml) · attack · 攻击。 | 用连接和攻击辨别词尾，避免把 attach 写成 attack。 |
| R16 | K | [`cavern-architecture`](../entries/cavern-architecture.yml) · cavern · 大型洞穴 | [`chamber-architecture`](../entries/chamber-architecture.yml) · chamber · 房间、密室 | 区分大洞穴和内部房间，密室未必是天然洞穴。 |
| R17 | K | [`challenge-general`](../entries/challenge-general.yml) · challenge · 挑战；有难度的任务。 | [`competition-general`](../entries/competition-general.yml) · competition · 比赛；竞争。 | 难题可以独自完成，竞赛涉及竞争。避免把每次挑战都译为比赛。 |
| R18 | K | [`challenge-general`](../entries/challenge-general.yml) · challenge · 挑战；有难度的任务。 | [`attempt-general`](../entries/attempt-general.yml) · attempt · 一次尝试。 | 对照任务和一次尝试，同一挑战可能尝试多次。 |
| R19 | K | [`carry-travel`](../entries/carry-travel.yml) · carry · 携带；搬运；承载。 | [`deliver`](../entries/deliver.yml) · deliver · 运送到；交付。 | 搬运强调过程，交付强调送达。拿着物品不代表已经交付。 |
| R20 | K | [`trade-trading`](../entries/trade-trading.yml) · trade · 一笔交易；物品交换。 | [`deal-exploration`](../entries/deal-exploration.yml) · deal · 交易；协议。 | 交换物品与达成协议侧重点不同，交易语境有重叠。 |
| R21 | K | [`blood-general`](../entries/blood-general.yml) · blood · 血液。 | [`health-survival`](../entries/health-survival.yml) · health · 健康状况；游戏中的生命值。 | 区分血液和游戏生命值，避免把中文血量直译成 blood。 |
| R22 | E | [`recent-recovery`](../entries/recent-recovery.yml) · recent · 最近的；近期的。 | [`recently-recovery`](../entries/recently-recovery.yml) · recently · 最近；不久前。 | 对照 recent save 和 recently saved，别用形容词修饰动作。 |
| R23 | E | [`save-game`](../entries/save-game.yml) · save · 存档；保存游戏进度 | [`load-recovery`](../entries/load-recovery.yml) · load · 加载；读取。 | 对照保存和读取的方向，别把读入当成写回。 |
| R24 | E | [`resume-workflow`](../entries/resume-workflow.yml) · resume · 恢复继续；在中断或暂停后继续进行。 | [`continue-communication`](../entries/continue-communication.yml) · continue · 继续。 | 恢复强调曾中断，继续可用于未中断的进程。两者并非处处互换。 |
| R25 | E | [`collect-communication`](../entries/collect-communication.yml) · collect · 收集。 | [`obtain-general`](../entries/obtain-general.yml) · obtain · 获得；取得。 | 收集关注聚集过程，取得强调拿到。一次获得未必是收集。 |
| R26 | E | [`collect-communication`](../entries/collect-communication.yml) · collect · 收集。 | [`accumulate-general`](../entries/accumulate-general.yml) · accumulate · 积累；逐渐增加。 | 收集是主动动作，积累强调逐渐增多。不要把结果当成单次动作。 |
| R27 | E | [`accept-communication`](../entries/accept-communication.yml) · accept · 接受。 | [`receive-communication`](../entries/receive-communication.yml) · receive · 收到。 | 收到与接受区分到手和同意，收到邀请未必接受。 |
| R28 | E | [`refinery-architecture`](../entries/refinery-architecture.yml) · refinery · 精炼设施 | [`refine-engineering`](../entries/refine-engineering.yml) · refine · 提炼；改进；优化。 | 提炼动作与精炼设施形成词族。不要把改进设计也理解成加工设施。 |
| R29 | E | [`schema-engineering`](../entries/schema-engineering.yml) · schema · 模式；对数据结构、字段和类型的定义。 | [`schematic-exploration`](../entries/schematic-exploration.yml) · schematic · 设计图；示意图。 | 数据结构模式与装配示意图拼写接近，不能把数据约束当成图纸。 |
| R30 | E | [`sensor-interface`](../entries/sensor-interface.yml) · sensor · 传感器；感应器。 | [`detect-interface`](../entries/detect-interface.yml) · detect · 探测；检测；发现。 | 传感器是检测主体，detect 是动作。避免把普通设备名限定成专名 Sensor。 |
| R31 | E | [`upstream-motion`](../entries/upstream-motion.yml) · upstream · 向上游；逆流方向。 | [`downstream-motion`](../entries/downstream-motion.yml) · downstream · 向下游；顺流方向。 | 逆流与顺流方向相反，只用运动义，避开 Git 和 NGINX。 |
| R32 | E | [`solidify-motion`](../entries/solidify-motion.yml) · solidify · 凝固；固化。 | [`solid-puzzle`](../entries/solid-puzzle.yml) · solid · 实心的；固体的 | 凝固是变化，固体是状态。别把实心义一并套入。 |
| R33 | E | [`solidify-motion`](../entries/solidify-motion.yml) · solidify · 凝固；固化。 | [`melt-physical`](../entries/melt-physical.yml) · melt · 融化；使固体受热变成液体 | 凝固与融化方向相反，注意原例材料不同。 |
| R34 | E | [`disguise-trading`](../entries/disguise-trading.yml) · disguise · 伪装；伪装物。 | [`blend-in-trading`](../entries/blend-in-trading.yml) · blend in · 融入；不引人注意。 | 穿戴伪装是手段，融入周围是效果。伪装未必成功。 |
| R35 | E | [`harness-travel`](../entries/harness-travel.yml) · harness · 挽具；把拉力传给载具的一套马具。 | [`tow-travel`](../entries/tow-travel.yml) · tow · 牵引；拖曳。 | 挽具是装备，牵引是动作。避免把物品名当成动词指令。 |
| R36 | E | [`harness-travel`](../entries/harness-travel.yml) · harness · 挽具；把拉力传给载具的一套马具。 | [`hitch-travel`](../entries/hitch-travel.yml) · hitch · 拴住；连接牵引装置。 | 拴接是动作，挽具是用具。接上不等于已经拖动。 |
| R37 | E | [`redeem-equipment`](../entries/redeem-equipment.yml) · redeem · 兑换；兑现。 | [`redemption-trading`](../entries/redemption-trading.yml) · redemption · 兑换；领取过程。 | 对照兑换动作与兑换过程，注意 redemption 的拼写变化。 |
| R38 | E | [`customize-general`](../entries/customize-general.yml) · customize · 自定义；按需求调整。 | [`custom-interface`](../entries/custom-interface.yml) · custom · 自定义的；定制的。 | 对照自定义操作和定制属性，避免把形容词当成命令。 |
| R39 | E | [`customize-general`](../entries/customize-general.yml) · customize · 自定义；按需求调整。 | [`customization-general`](../entries/customization-general.yml) · customization · 自定义；个性化设置。 | 对照执行操作与设置项目，区分动词和名词。 |
| R40 | E | [`threshold-general`](../entries/threshold-general.yml) · threshold · 阈值；门槛。 | [`eligibility-general`](../entries/eligibility-general.yml) · eligibility · 资格；符合条件的状态。 | 门槛是需要达到的条件，资格是符合条件的状态。达到单项门槛未必满足全部条件。 |
| R41 | E | [`bridle-travel`](../entries/bridle-travel.yml) · bridle · 马笼头；用于控制马匹的马具。 | [`reins-travel`](../entries/reins-travel.yml) · reins · 缰绳。 | 马笼头是整套头部马具，缰绳是手持部分。别把两者都译成缰绳。 |
| R42 | 补 | [`autosave-recovery`](../entries/autosave-recovery.yml) · autosave · 自动保存；自动存档。 | [`manual-save-game`](../entries/manual-save-game.yml) · manual save · 手动存档；由玩家主动保存的进度 | 按保存由谁发起区分自动与手动，避免把自动存档误当作玩家主动保存。 |

### 保留已有声明

下表按已声明的方向列出，不反向补写。

| 编号 | 来源 | 左端 · Word · Meaning | 右端 · Word · Meaning | 辨析价值或暂缓原因 |
| --- | --- | --- | --- | --- |
| K01 | E | [`arrive-communication`](../entries/arrive-communication.yml) · arrive · 到达。 | [`reach-communication`](../entries/reach-communication.yml) · reach · 到达。 | 到达目的地时比较 reach 与 arrive at 或 in，避免重复加介词。 |
| K02 | K | [`cave-architecture`](../entries/cave-architecture.yml) · cave · 洞穴 | [`cavern-architecture`](../entries/cavern-architecture.yml) · cavern · 大型洞穴 | 普通洞穴与大型洞穴有范围差异，保留原来的单向声明。 |

### 暂缓

空缺端显示原始检索词。存在同形异义时展示被排除的卡。E 的 test harness 对照当前测试义 harness。暂缓不授权新增卡。

| 编号 | 来源 | 左端 · Word · Meaning | 右端 · Word · Meaning | 辨析价值或暂缓原因 |
| --- | --- | --- | --- | --- |
| D01 | W | [`constructor-general`](../entries/constructor-general.yml) · constructor · 构造器；创建对象时负责初始化的程序结构 | [`construct-being-zelda`](../entries/construct-being-zelda.yml) · Construct · 魔像；本作中由左纳乌技术造出的人工生命体或机械实体。 | 仅共享部分拼写，跨领域并列可能误导学习者把魔像理解成软件对象。 |
| D02 | K | [`gamble`](../entries/gamble.yml) · gamble · 结果难料的一次冒险；碰运气的事。 | [`pay-off-produce-results`](../entries/pay-off-produce-results.yml) · pay off · 取得成效；得到回报。 | 回报只是可能结果，单列容易暗示冒险必有收益。 |
| D03 | E | [`recent-recovery`](../entries/recent-recovery.yml) · recent · 最近的；近期的。 | latest（缺对应卡） | 缺少 latest 的最近一次义，recent 也未必指最后一次。 |
| D04 | E | [`save-game`](../entries/save-game.yml) · save · 存档；保存游戏进度 | [`autosave-recovery`](../entries/autosave-recovery.yml) · autosave · 自动保存；自动存档。 | 留给先修排序，自动与手动互作对照比两者都连到 save 更有辨识度。 |
| D05 | E | [`save-game`](../entries/save-game.yml) · save · 存档；保存游戏进度 | [`manual-save-game`](../entries/manual-save-game.yml) · manual save · 手动存档；由玩家主动保存的进度 | 已有先修保留，建议直接比较自动和手动两种存档。 |
| D06 | E | [`save-game`](../entries/save-game.yml) · save · 存档；保存游戏进度 | [`reload-recovery`](../entries/reload-recovery.yml) · reload · 重新加载。 | 已有保存与读取对照候选，重新读取还包含重复义，暂不重复连接。 |
| D07 | E | [`resume-workflow`](../entries/resume-workflow.yml) · resume · 恢复继续；在中断或暂停后继续进行。 | [`recover-story`](../entries/recover-story.yml) · recover · 找回、恢复 | 现有 recover 例句是找回物品，Go 卡又是专义，均与继续任务距离较远。 |
| D08 | E | [`resume-workflow`](../entries/resume-workflow.yml) · resume · 恢复继续；在中断或暂停后继续进行。 | [`checkpoint-tech`](../entries/checkpoint-tech.yml) · checkpoint · 检查点；用于检查进度或支持恢复的阶段性状态记录。 | 检查点可辅助恢复，但并非每次继续都需要检查点。 |
| D09 | E | [`retrieve-general`](../entries/retrieve-general.yml) · retrieve · 取回；找回原先存放或遗失的东西 | retrieval（缺对应卡） | 缺少取回义的名词。 |
| D10 | E | [`retrieve-general`](../entries/retrieve-general.yml) · retrieve · 取回；找回原先存放或遗失的东西 | fetch（缺对应卡） | 缺少相应的取回动词卡。 |
| D11 | E | [`retrieve-general`](../entries/retrieve-general.yml) · retrieve · 取回；找回原先存放或遗失的东西 | [`load-recovery`](../entries/load-recovery.yml) · load · 加载；读取。 | 从驿站取回马与读取配置对象不同，近似译文不足以关联。 |
| D12 | E | [`collect-communication`](../entries/collect-communication.yml) · collect · 收集。 | [`gather-survival`](../entries/gather-survival.yml) · gather · 收集；采集。 | 原例都是收集物品，卡背并列难以呈现稳定差异。 |
| D13 | E | [`accept-communication`](../entries/accept-communication.yml) · accept · 接受。 | decline（缺对应卡） | 缺少拒绝义的 decline。 |
| D14 | E | [`equivalent-general`](../entries/equivalent-general.yml) · equivalent · 等价的；相当的。 | equivalence（缺对应卡） | 缺少表示等价关系的名词。 |
| D15 | E | [`equivalent-general`](../entries/equivalent-general.yml) · equivalent · 等价的；相当的。 | [`conversion-general`](../entries/conversion-general.yml) · conversion · 转换；换算。 | 等价关系不要求发生换算，当前例句缺少共同场景。 |
| D16 | E | [`schema-engineering`](../entries/schema-engineering.yml) · schema · 模式；对数据结构、字段和类型的定义。 | [`blueprint-exploration`](../entries/blueprint-exploration.yml) · blueprint · 蓝图；设计方案。 | 蓝图的比喻范围宽，容易淡化当前数据模式的限定。 |
| D17 | E | [`schema-engineering`](../entries/schema-engineering.yml) · schema · 模式；对数据结构、字段和类型的定义。 | [`prototype-engineering`](../entries/prototype-engineering.yml) · prototype · 原型；样机。 | 样机是原型，和数据模式没有直接的词形或使用对照。 |
| D18 | E | [`sensor-interface`](../entries/sensor-interface.yml) · sensor · 传感器；感应器。 | [`detection-interface`](../entries/detection-interface.yml) · detection · 检测；探测。 | 已选设备与动作，检测名词暂不再连到设备。 |
| D19 | E | [`upstream-motion`](../entries/upstream-motion.yml) · upstream · 向上游；逆流方向。 | [`current-motion`](../entries/current-motion.yml) · current · 水流；朝某方向流动的水。 | 水流是方向参照，已有更直接的上下游对照。 |
| D20 | E | [`upstream-motion`](../entries/upstream-motion.yml) · upstream · 向上游；逆流方向。 | [`flow-motion`](../entries/flow-motion.yml) · flow · 流动；持续地移动。 | 流动动作无法单独表明朝向。 |
| D21 | E | [`disguise-trading`](../entries/disguise-trading.yml) · disguise · 伪装；伪装物。 | [`stealth-navigation`](../entries/stealth-navigation.yml) · stealth · 潜行；隐蔽行动。 | 伪装和潜行是不同策略，当前优先关联融入这一效果。 |
| D22 | E | [`disguise-trading`](../entries/disguise-trading.yml) · disguise · 伪装；伪装物。 | avoid detection（缺对应卡） | 缺少整个表达，单个 detection 不代表避免被发现。 |
| D23 | E | [`harness-travel`](../entries/harness-travel.yml) · harness · 挽具；把拉力传给载具的一套马具。 | [`harness-tech`](../entries/harness-tech.yml) · harness · 测试驱动程序 | 测试驱动程序卡能解释技术义，但与马具同形跨域，卡背缺少限定语。 |
| D24 | E | [`ledger-rewards`](../entries/ledger-rewards.yml) · ledger · 账簿；分类账。 | balance（缺对应卡） | 缺少余额义，负载均衡不可代用。 |
| D25 | E | [`ledger-rewards`](../entries/ledger-rewards.yml) · ledger · 账簿；分类账。 | [`transaction-finance`](../entries/transaction-finance.yml) · transaction · 交易；涉及资金或资产往来的业务行为或记录。 | 积分账簿和金融交易分属不同场景，现有例句没有共同账目。 |
| D26 | E | [`ledger-rewards`](../entries/ledger-rewards.yml) · ledger · 账簿；分类账。 | [`reconciliation-react`](../entries/reconciliation-react.yml) · reconciliation · React 协调；比较界面描述并确定更新与状态保留。 | 仅有 React 协调义，没有财务对账义。 |
| D27 | E | [`redeem-equipment`](../entries/redeem-equipment.yml) · redeem · 兑换；兑现。 | [`reward-trading`](../entries/reward-trading.yml) · reward · 奖励；回报。 | 奖励可以直接取得，容易误以为一定要兑换。 |
| D28 | E | [`fabric-music`](../entries/fabric-music.yml) · fabric · 布料；织物。 | [`cosmetic-general`](../entries/cosmetic-general.yml) · cosmetic · 仅改变外观的；装饰性的。 | 材料与外观属性只在特定场景相遇，不能推出所有布料只改变外观。 |
| D29 | E | [`fabric-music`](../entries/fabric-music.yml) · fabric · 布料；织物。 | clothing（缺对应卡） | 缺少衣物总称，单件服装覆盖不了类别。 |
| D30 | E | [`fabric-music`](../entries/fabric-music.yml) · fabric · 布料；织物。 | textile（缺对应卡） | 缺少纺织品义的独立卡。 |
| D31 | E | [`integrate-general`](../entries/integrate-general.yml) · integrate · 整合；使融入。 | integration（缺对应卡） | 只有集成测试等专门表达，缺少整合过程的独立名词。 |
| D32 | E | [`integrate-general`](../entries/integrate-general.yml) · integrate · 整合；使融入。 | integrated（缺对应卡） | 缺少整合后的形容词义。 |
| D33 | E | [`threshold-general`](../entries/threshold-general.yml) · threshold · 阈值；门槛。 | requirement（缺对应卡） | 只有满足要求这一短语，未覆盖独立名词。 |
| D34 | E | [`serve-as-general`](../entries/serve-as-general.yml) · serve as · 充当；起到……的作用。 | act as（缺对应卡） | 没有对应的完整充当表达。 |
| D35 | E | [`serve-as-general`](../entries/serve-as-general.yml) · serve as · 充当；起到……的作用。 | function as（缺对应卡） | 没有对应的完整发挥作用表达。 |
| D36 | E | [`stage-motion`](../entries/stage-motion.yml) · stage · 阶段；关卡。 | [`phase-combat`](../entries/phase-combat.yml) · phase · 阶段 | 现有两例都表示阶段，卡背难以交代关卡和过程分期的界限。 |
| D37 | E | [`stage-motion`](../entries/stage-motion.yml) · stage · 阶段；关卡。 | step（缺对应卡） | 没有步骤义的独立卡。 |
| D38 | E | [`reach-communication`](../entries/reach-communication.yml) · reach · 到达。 | arrival（缺对应卡） | 缺少到达这一名词卡。 |
| D39 | E | [`reach-communication`](../entries/reach-communication.yml) · reach · 到达。 | [`destination-ui`](../entries/destination-ui.yml) · destination · 目的地 | 目的地只是动作的可能宾语，保留现有到达动词对照。 |

## 实施与验证

以下为获批时的实施和核验步骤。

1. 明确批准的编号，重读[词条规范](ENTRY_SCHEMA.md)和[学习顺序](LEARNING_ORDER.md)。检查 Git 工作树、重复词义、实际 ID、两端声明和主题标签。保存原 YAML、导出和媒体哈希。
2. 仅实施批准的组或行。C 的先修随基础卡一起生效。复核 skill 的重复词警告。保留现有 ID、日期、优先级、读音、例句、Notes、构词和媒体。无需生成录音。
3. 运行 `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go`、`go run scripts/build/main.go` 和 `git diff --check`。单独检查新增文件，两次构建比较字节。
4. 按 ID 核对行数、19 列、直接和间接先修次序、独立主题覆盖及原有和新增的双向直接邻居。仅批准 R 时 StudyOrder 应保持不变。批准 P 或 C 后按全库重新核对排序。核对实际变更范围和媒体哈希，记录结果。保留 Anki 导入、真机显示与试听的验证边界。

### 2026-12-15 实施结果

- 已按批准范围新增 6 张基础卡，修改 56 张现有卡。新增 15 条先修，在 6 张基础卡上追加 11 个主题标签，向 37 张卡追加 42 对关联声明。49 条构词保留决定、K01–K02 和 D01–D39 均未触发额外写入。
- 按稳定 ID 对比实施前后的 YAML，字段与批准稿一致。已复核重复词警告，skill-general 表示人的技能，skill-ai 表示智能体使用的技能包。3,825 个媒体文件的哈希均未变化，未生成新录音。
- Go 测试、vet、词库验证、两次构建和空白检查通过。两份 TSV 逐字节一致，共 3,134 行数据，每行 19 列。新卡占前 6 位。原有 3,128 行的 StudyOrder 均变化，另有 79 行 RelatedWords 和 6 行 Tags 变化，其他列保持原值。
- 逐行核对批次、优先级和排序，检查全库 1,251 条直接先修及其间接依赖、279 对直接关联的双向显示。新增先修的对应主题均覆盖基础卡。zelda-totk、react、codex-cli、agent-harness 四个筛选均包含全部直接与间接先修。
- 未操作 Anki，未验证真机导入、显示、播放或人工听辨。
