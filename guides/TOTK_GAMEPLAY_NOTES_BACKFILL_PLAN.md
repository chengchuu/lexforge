# 《王国之泪》玩法笔记补充计划

**状态：已获批准，清单审查完成，暂缓项保留。** 2026-12-14 以 `6b87e95e` 的工作树为实施基线。复查 873 条，另 7 条沿用历史暂缓结论。880 个 ID 均有结论，待审 0 条。原快照与验收约定保留在下方。

## 2026-12-15 暂缓项复核

**60 条已全部获批并实施。** 下方标有“12 月 15 日复核”的 60 行对应本次批准范围。确认时已逐条核对现有 Notes 与导出，未重复追加。

原 76 条中，`sear-cooking` 已在后续收录时补充，本次沿用原引用。其余 75 条新增 60 条玩法笔记，15 条保留暂缓。下表与逐条结论已更新，分母仍为最初的 880 个 ID。早期实施记录中的数量仅描述当时的结果。

游戏文本使用 TotKText 英文版 1.2.1，按文件和键定位。攻略按对应神庙、任务或地图位置核对。部分卡片用人物对白、档案和物品说明练习辨认词义，角色的比喻和评价仅代表对白含义。已有的 sear 引用沿用原记录。

Go 测试、vet、词库验证和差异空白检查通过。验证前后的 94 条警告相同。两次构建字节一致，3,139 行的 ID、顺序和 19 列结构均保持不变，仅 60 行的 Notes 有变化。逐条核对了 17 条首行发音提示、原文与旧引用、玩法段落与导出链接。3,831 个媒体文件的 SHA-256 均未变。未逐项实机重演，未在 Anki 中验证。

## 实施与验收记录

以下记录及首轮统计对应 2026-12-14。分组表体现复核后的累计结果。

- 快照后有 402 个词条文件发生过变化，实施前重新解析当前 YAML。标签与缺标记清单仍与原 880 个 ID 一致。新增 723 条玩法引用，现有标记从 731 增至 1,454 / 1,611。其余 81 条不适用，76 条暂缓（含原 7 条）。标记统计不代表逐条重审了先前的 731 条。
- 逐条结果见 A01–G01。按[证据索引](#证据索引)可查 96 个页面。来源包括任天堂说明、游戏文本、专题攻略和玩家记录。对照具体任务步骤，未在游戏中逐条重演。已有语言例句和来源说明保留。
- 313 条变更保留了首行发音提示。多词项都有整词读音或首行提示。下列单词或专名的完整读音和首行提示仍均为空，另留读音任务核实，本轮未填入推测读音。

  `breezer-zelda`、`eustus-zelda`、`kilton-zelda`、`koltin-zelda`、`poe-zelda`、`moragia-zelda`、`wortsworth-zelda`、`genli-zelda`、`stalkoblin-zelda`。
- 使用同一实施前快照按组逐 ID 验收，所有组共用整库测试与两次构建。Go 测试、vet、词库验证及差异空白检查通过。89 条同词警告与基线相同，未合并不同义项。两次构建字节一致。3,053 行顺序、ID 和 19 列结构保持不变，只有批准范围内 723 行的第 9 列 Notes 变化。已比对全部原引用内容和导出链接目标，检查新增段落位置、换行与编号。3,747 个媒体文件 SHA-256 未变。
- 未导入 Anki，未做真机渲染、播放或人工听音。未验证的机制保留在清单中，待有对应版本、地点或操作记录后再审。

| 批次 | 审查 | 已补充 | 已覆盖 | 不适用 | 暂缓 |
| --- | ---: | ---: | ---: | ---: | ---: |
| A01 | 15 | 14 | 0 | 1 | 0 |
| B01 | 50 | 47 | 0 | 2 | 1 |
| B02 | 30 | 25 | 0 | 5 | 0 |
| C01 | 50 | 44 | 0 | 6 | 0 |
| C02 | 50 | 46 | 0 | 4 | 0 |
| C03 | 50 | 44 | 0 | 6 | 0 |
| C04 | 50 | 46 | 0 | 3 | 1 |
| C05 | 10 | 10 | 0 | 0 | 0 |
| D01 | 50 | 45 | 0 | 5 | 0 |
| D02 | 50 | 47 | 0 | 3 | 0 |
| D03 | 50 | 45 | 0 | 5 | 0 |
| D04 | 50 | 46 | 0 | 4 | 0 |
| D05 | 50 | 44 | 0 | 6 | 0 |
| D06 | 3 | 3 | 0 | 0 | 0 |
| E01 | 50 | 48 | 0 | 1 | 1 |
| E02 | 50 | 46 | 0 | 3 | 1 |
| E03 | 50 | 46 | 0 | 2 | 2 |
| E04 | 50 | 41 | 0 | 7 | 2 |
| E05 | 50 | 45 | 0 | 3 | 2 |
| E06 | 50 | 47 | 0 | 2 | 1 |
| E07 | 2 | 2 | 0 | 0 | 0 |
| F01 | 13 | 0 | 0 | 13 | 0 |
| G01 | 7 | 2 | 1 | 0 | 4 |
| 合计 | 880 | 783 | 1 | 81 | 15 |

## 范围与计数更正

2026-12-14 在 `df317812` 上扫描了 `entries/` 下的 3,053 个 YAML 文件。按解析后的 `tags` 是否包含完整标签 `zelda-totk` 筛选，再检查 `notes` 中是否包含 `玩法来源`，按稳定 ID 去重。日期取自 `added_on`，与游玩日期和 Git 提交日期可能不同。

上次汇总把 11 月及以前的缺口从 20 条误计为 24 条，导致总数多出 4 条。12 月的 860 条保持不变。可定位的候选共 **880 条**，其中 873 条待审，7 条沿用历史暂缓结论。没有另外四个可对应的 ID。仅有 Switch 硬件标签的词条不在本次范围内。

| 收录日期 | 标签词条 | 已有玩法引用 | 候选 | 处理顺序 |
| --- | ---: | ---: | ---: | --- |
| 2026-12-12 | 15 | 0 | 15 | [A 火之神殿与地图标记](#batch-a) |
| 2026-12-09 | 80 | 0 | 80 | [B 死亡之山与莫拉吉亚](#batch-b) |
| 2026-12-08 | 210 | 0 | 210 | [C 奥尔汀及相关词汇](#batch-c) |
| 2026-12-05 | 255 | 2 | 253 | [D 资源采集及相关词汇](#batch-d) |
| 2026-12-03 | 302 | 0 | 302 | [E 海布拉及相关词汇](#batch-e) |
| 2026-11-30 及以前 | 749 | 729 | 20 | [F 早期共享词义 13 条](#batch-f) 与 [G 历史暂缓 7 条](#batch-g) |
| 合计 | 1,611 | 731 | 880 | 每条只计一次 |

12 月 5 日的 Sonapan Shrine 和 Rocket Shield 已有玩法引用，排除在清单外。筛选只识别引用标记。缺少标记的卡片可能已经有可用的玩法描述，已有标记也不代表本次重新验证过来源。

## 每批如何处理

1. 按下方清单定位文件，核对当前 ID、义项、例句和完整 Notes。先检查自快照以来的改动。已由其他工作补齐的条目标为“已覆盖”，保留原文。同一词有多个义项时分别判断。
2. 优先审查与游戏直接相关的地点、神庙、道具、素材、任务和机制，再看动作及通用词。以玩家能在游戏中观察或执行的具体步骤为准。例如审查地图标记时，先区分图章、图钉和任务标记。不要把单次游玩经历写成通用规则。
3. 优先查阅任天堂资料、可核对的本作游戏文本和实机记录，必要时查阅具体攻略页。打开原文，确认游戏版本、地点、条件和结果。只有名称或图片的页面不能证明操作或效果。排除其他作品的机制。记录页名、直接链接、证据位置及所支持的事实。来源有冲突或证据不足时暂缓。
4. 有可靠证据时，用简短中文说明场景、操作及结果。已有合适段落时仅补证据或修正必要内容。通用词必须符合词条现有义项。无法自然关联的语法、工作流或技术用语标为“不适用”，说明原因，不编造玩法。
5. 每次完成一组就更新对应行的结论。批次内按稳定 ID 排序，分组仅用于断点续查，不限制可补充的数量。结论使用“已补充”“已覆盖”“不适用”或“暂缓”。已补充和已覆盖项登记来源编号与核实依据，其余登记具体原因和重审条件。G 组仅在出现新证据时重审，保留[原始暂缓理由](TOTK_VOCABULARY_IMPORT.md#deferred-gameplay-notes)。

## Notes 与变更边界

遵循[仓库约定](../AGENTS.md)、[维护提示](MAINTENANCE.prompt.md)和[引用格式](ENTRY_SCHEMA.md#notes-references)。按以下顺序组织内容。

1. 已有的发音提示放在首行。缺少完整读音的多词条按[部分发音提示规则](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan)核对，缺失或无法核实的读音单独登记，不猜读音。
2. 玩法段落放在其余学习正文之前。每段下一行紧跟 `玩法来源：[n]`，实际编号按首次引用顺序确定。多段玩法逐段对应，保留原有段落顺序。
3. 保留英语辨析、记忆提示及其他正文。随后保留 `Source:` 组和发音、图片、游戏文本等来源信息。末尾空一行放 `--- References ---`，同一 URL 复用编号。重新编号时同步检查所有旧引用。
4. 实施时仅编辑获批词条的 `notes` 和计划进度。保持 ID、义项、例句、学习顺序、关联、音频及图片不变。不得手改导出、操作 Anki 或提交推送。新词条另行登记，不改变本次快照的分母。

## 每批验收

实施前保存词条、媒体哈希及基线导出。实施后从仓库根目录运行以下检查，第二次构建前将首次结果复制到临时目录。

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
check_dir=$(mktemp -d)
cp dist/vocabulary.tsv "$check_dir/first.tsv"
go run scripts/build/main.go
cmp "$check_dir/first.tsv" dist/vocabulary.tsv
git diff --check
```

- 按 ID 对照基线。核对两次导出字节一致、19 列结构和行序不变，只有获批行第 9 列 Notes 可变化。核对媒体哈希，检查重复词和其他警告。
- 检查导出中的换行、中文标点、引用序号、链接去向及原有引用含义。抽查有发音提示、多来源、共享词义及未改动的卡片。区分静态检查和真机结果。
- 每批报告各结论数量、涉及 ID、未决证据和验证结果。所有批次合计应为 880 个不同 ID，待审为零方可关闭审查。暂缓项继续保留，不计为已补充。

## Batch A

### A01 · 15 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-12 | [at-a-time-general](../entries/at-a-time-general.yml) | at a time | 已补充 · 卡内 `[2]` · S21 · 在材料栏选择手持，一次最多拿五份食材，放进下方有火的锅里煮成一份料理。 |
| 2026-12-12 | [at-the-same-time-general](../entries/at-the-same-time-general.yml) | at the same time | 已补充 · 卡内 `[3]` · S02 · 从鼓隆城接上矿车旁的委托人，送他到总部，可以同时推进主线行程和矿车支线。 |
| 2026-12-12 | [clear-general](../entries/clear-general.yml) | clear | 已补充 · 卡内 `[1]` · S01 · 在火之神殿前往二层时，让阿沅撞碎轨道上的红岩，矿车就能继续前进。 |
| 2026-12-12 | [come-back-communication](../entries/come-back-communication.yml) | come back | 已补充 · 卡内 `[3]` · S01 · 敲响北侧高处的锣后，可以滑翔回三层中央平台，再换乘西南线的矿车。 |
| 2026-12-12 | [die-general](../entries/die-general.yml) | die | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S97 · 从高处跳下时及时打开滑翔帆。落差太大时，林克可能直接摔死。 |
| 2026-12-12 | [end-with-communication](../entries/end-with-communication.yml) | end with | 不适用 · 练习标题、句子或对话表达，待有对应任务对话需要实际选择时再审。 |
| 2026-12-12 | [enough-general](../entries/enough-general.yml) | enough | 已补充 · 卡内 `[1]` · S02 · 进阿沅队本部旁的高温洞穴，穿上一件耐火石铠就够了。买好后记得在物品栏里装备。 |
| 2026-12-12 | [every-time-general](../entries/every-time-general.yml) | every time | 已补充 · 卡内 `[2]` · S21 · 每次下锅前都先看锅底有没有火，点着火的锅才能把手里的食材煮成料理。 |
| 2026-12-12 | [floor-architecture](../entries/floor-architecture.yml) | floor | 已补充 · 卡内 `[1]` · S01 · 火之神殿有两面锣都在一层。找最后那座封闭塔里的锣时，除了楼层还要看房间。 |
| 2026-12-12 | [food-general](../entries/food-general.yml) | food | 已补充 · 卡内 `[1]` · S21 · 用暖暖草果做出的食物能暂时御寒。在寒冷地区出发前先吃一份，留意效果是否还在。 |
| 2026-12-12 | [immediately-communication](../entries/immediately-communication.yml) | immediately | 已补充 · 卡内 `[1]` · S02 · 死亡之山顶的飞行器启动后，马上操作中央的操纵杆，才能及时控制飞行方向。 |
| 2026-12-12 | [look-for-general](../entries/look-for-general.yml) | look for | 已补充 · 卡内 `[2]` · S07 · 在高处寻找神庙时，发现目标就按下右摇杆打开望远镜，按 A 放置图钉，地图上也会显示。 |
| 2026-12-12 | [mark-navigation](../entries/mark-navigation.yml) | mark | 已补充 · 卡内 `[1]` · S07 · 按下右摇杆打开望远镜，对准远处地点按 A 放图钉，再打开地图就能找到同一标记。 |
| 2026-12-12 | [mineral-general](../entries/mineral-general.yml) | mineral | 已补充 · 卡内 `[1]` · S49 · 打碎黑色矿床后，留意地上的闪光物。可能捡到琥珀、红宝石或燧石。 |
| 2026-12-12 | [start-with-communication](../entries/start-with-communication.yml) | start with | 已补充 · 卡内 `[2]` · S01 · 火之神殿的五面锣没有固定顺序，可以从一层南侧开始，让阿沅撞响第一面。 |

## Batch B

### B01 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-09 | [abandon-general](../entries/abandon-general.yml) | abandon | 已补充 · 卡内 `[1]` · S95 · 在死亡之山西边的隧道里，别丢下断轨对面的工人。用究极手把矿车放上轨道，请他上车，再让阿沅从车后推动矿车越过缺口。 |
| 2026-12-09 | [accept-communication](../entries/accept-communication.yml) | accept | 已补充 · 卡内 `[1]` · S02 · 在鼓隆城东北出口和轨道旁的委托人交谈，接下送他去总部的任务，再请他上车。 |
| 2026-12-09 | [alive-general](../entries/alive-general.yml) | alive | 已补充 · 卡内 `[1]` · S07 · 遇到难缠的强敌或被多只怪物包围时，可以先撤离，保住性命再回来。 |
| 2026-12-09 | [ally-combat](../entries/ally-combat.yml) | ally | 已补充 · 卡内 `[1]` · S02 · 打碎阿沅的面具后，他会成为同伴。让他撞碎洞里的红岩就能继续前进。 |
| 2026-12-09 | [arrive-communication](../entries/arrive-communication.yml) | arrive | 已补充 · 卡内 `[1]` · S02 · 离开鼓隆城去阿沅队本部时，把风扇矿车放在东北出口的左轨。沿这条线坐到终点就到了。 |
| 2026-12-09 | [as-a-reward-communication](../entries/as-a-reward-communication.yml) | as a reward | 已补充 · 卡内 `[2]` · S02 · 完成鼓隆城的阿沅主线后，会得到他的盟约作为奖励，之后可以召唤分身帮忙碎岩。 |
| 2026-12-09 | [attack-combat](../entries/attack-combat.yml) | attack | 已补充 · 卡内 `[1]` · S02 · 戴面具的阿沅发动滚动攻击时，朝侧方移动，让他从身边滚过，撞墙后就会短暂晕眩。 |
| 2026-12-09 | [beat-combat](../entries/beat-combat.yml) | beat | 已补充 · 卡内 `[1]` · S02 · 在死亡之山上空操纵翼，让阿沅分别撞中伊尔巴基亚的三个头，就能击败它。 |
| 2026-12-09 | [broken-general](../entries/broken-general.yml) | broken | 已补充 · 卡内 `[1]` · S01 · 火之神殿三层西南侧的铁轨断了，可以给矿车装上火箭越过断口。 |
| 2026-12-09 | [button-interface](../entries/button-interface.yml) | button | 已补充 · 卡内 `[1]` · S07 · 悄悄绕到野马身后，按 A 骑上去。马挣扎时连续按 L 安抚。 |
| 2026-12-09 | [buy-general](../entries/buy-general.yml) | buy | 已补充 · 卡内 `[1]` · S02 · 进阿沅所在的高温洞穴前，可以在鼓隆城防具店购买耐火石铠，穿上再进洞。 |
| 2026-12-09 | [card-general](../entries/card-general.yml) | card | 已补充 · 卡内 `[1]` · S06 · 在驿站登记马匹后，点数会记在 Pony Points Card 上。想领奖要去柜台旁查账本。 |
| 2026-12-09 | [charge-combat](../entries/charge-combat.yml) | charge | 已补充 · 卡内 `[1]` · S02 · 阿沅恢复正常后，和他互动再选定方向，让他冲向堵路的红岩，就能把岩石撞碎。 |
| 2026-12-09 | [come-out-of-communication](../entries/come-out-of-communication.yml) | come out of | 已补充 · 卡内 `[2]` · S04 · 从洞中最后一处营火旁的人身后出洞，往北上山，找山顶那棵孤零零的雪松，就能遇到丘栗。 |
| 2026-12-09 | [conserve-general](../entries/conserve-general.yml) | conserve | 已补充 · 卡内 `[1]` · S07 · 不想损失组合素材时，可以去一始村付费拆分。物品栏里的直接销毁选项会消耗素材。 |
| 2026-12-09 | [continue-communication](../entries/continue-communication.yml) | continue | 已补充 · 卡内 `[1]` · S02 · 登山途中风扇停转时，等电量恢复再启动，就能继续乘矿车上山。 |
| 2026-12-09 | [control-general](../entries/control-general.yml) | control | 已补充 · 卡内 `[1]` · S02 · 在死亡之山顶启动翼上的风扇，握住中央的操纵杆，用左摇杆控制飞行方向。 |
| 2026-12-09 | [cost-general](../entries/cost-general.yml) | cost | 已补充 · 卡内 `[1]` · S02 · 总部洞口附近出售的耐火石铠要价 700 卢比。进高温洞穴前买一件穿上即可。 |
| 2026-12-09 | [crash-general](../entries/crash-general.yml) | crash | 已补充 · 卡内 `[1]` · S02 · 戴面具的阿沅滚来时往侧面让开。他撞上墙后会暂时晕眩。 |
| 2026-12-09 | [cross-navigation](../entries/cross-navigation.yml) | cross | 已补充 · 卡内 `[1]` · S05 · 在双子驿站帮乐团找回鼓手后，可以用带风扇和操纵杆的木筏把乐团的车运过河，去见可秋拉。 |
| 2026-12-09 | [curl-up-combat](../entries/curl-up-combat.yml) | curl up | 已补充 · 卡内 `[2]` · S02 · 看到戴面具的阿沅蜷成球，就往侧面跑，让他滚过去撞墙。 |
| 2026-12-09 | [dealer-general](../entries/dealer-general.yml) | dealer | 已补充 · 卡内 `[1]` · S78 · 鼓隆城的宝石商 Ramella 要一次收十块琥珀。凑齐再交给她，任务日志就会从收购邀约变成交易完成的记录。 |
| 2026-12-09 | [defend-combat](../entries/defend-combat.yml) | defend | 已补充 · 卡内 `[1]` · S07 · 敌人的攻击即将碰到盾时按 A，成功防反能让对方短暂失去行动能力，留下反击机会。 |
| 2026-12-09 | [drive-general](../entries/drive-general.yml) | drive | 已补充 · 卡内 `[1]` · S05 · 在平原外围的驿站找回吹笛手后，补好大轮车，载着乐团沿破损的路上坡去见西莎。 |
| 2026-12-09 | [ember-general](../entries/ember-general.yml) | ember | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S98 · 读到旅人说自己心里的余烬快凉了，再看他打算睡一觉把火重新燃旺。这里把疲倦比作火烧到只剩 embers。 |
| 2026-12-09 | [empty-general](../entries/empty-general.yml) | empty | 已补充 · 卡内 `[1]` · S02 · 在鼓隆城东北口把空矿车放上左轨，请委托人上车后再出发，就能顺路送他到总部。 |
| 2026-12-09 | [envelope-general](../entries/envelope-general.yml) | envelope | 暂缓 · 尚无证据表明例句中的物件可单独交互并触发结果。需可定位场景及前后状态。 |
| 2026-12-09 | [fight-combat](../entries/fight-combat.yml) | fight | 已补充 · 卡内 `[1]` · S02 · 在总部洞穴与阿沅交战时，等他撞墙晕眩再打面具。面具碎掉，战斗就结束了。 |
| 2026-12-09 | [finally-communication](../entries/finally-communication.yml) | finally | 已补充 · 卡内 `[1]` · S09 · 在地底找不到洛贝利时，从第一处发光的破魔之根沿营火向西走，到下一处树根旁就能见到他。 |
| 2026-12-09 | [finish-communication](../entries/finish-communication.yml) | finish | 已补充 · 卡内 `[1]` · S03 · 要完成风之神殿的开锁步骤，吹动第五处涡轮后还得回甲板操作终端，舱口才会打开。 |
| 2026-12-09 | [gap-general](../entries/gap-general.yml) | gap | 已补充 · 卡内 `[1]` · S01 · 坐矿车从三层西南侧出发前，先找轨道中间的缺口。在车上装火箭可以帮你越过去。 |
| 2026-12-09 | [get-into-communication](../entries/get-into-communication.yml) | get into | 已补充 · 卡内 `[2]` · S02 · 先把装好风扇的矿车放到登山轨道上，再坐进车里启动风扇，就能沿轨道上山。 |
| 2026-12-09 | [give-communication](../entries/give-communication.yml) | give | 已补充 · 卡内 `[1]` · S19 · 柯尔天要的是魔犹伊的遗失物。把第一份交给他，他就会把波克布林面罩给你。 |
| 2026-12-09 | [glue-general](../entries/glue-general.yml) | glue | 不适用 · 现实物品义，不能把究极手粘接或地图图章当作该工具。出现对应实物操作再审。 |
| 2026-12-09 | [guide-communication](../entries/guide-communication.yml) | guide | 已补充 · 卡内 `[1]` · S65 · 从海布拉登山口小屋外爬上崖壁，沿山路找大篝火，就能找到海布拉山南岳的洞窟入口。 |
| 2026-12-09 | [halfway-navigation](../entries/halfway-navigation.yml) | halfway | 已补充 · 卡内 `[1]` · S02 · 乘矿车上死亡之山，半路有个平台可以停车。电量用尽时也可以等恢复后再走。 |
| 2026-12-09 | [have-to-communication](../entries/have-to-communication.yml) | have to | 已补充 · 卡内 `[1]` · S03 · 风之神殿的锁可以任选顺序，但要打开舱口，必须先让五处涡轮全部转起来，再调查中央终端。 |
| 2026-12-09 | [horse-general](../entries/horse-general.yml) | horse | 已补充 · 卡内 `[1]` · S07 · 从野马身后潜行靠近，骑上后连续按 L 安抚，同时留意精力。 |
| 2026-12-09 | [hot-spring-terrain](../entries/hot-spring-terrain.yml) | hot spring | 已补充 · 卡内 `[2]` · S16 · 解读秘密温泉的宝藏线索时，在地图上找出 Sturnida、Goflam’s 和 Sherfin’s 三处温泉，再去三者之间找洞口。 |
| 2026-12-09 | [house-general](../entries/house-general.yml) | house | 已补充 · 卡内 `[1]` · S79 · 进行 Reede’s Secret 时，先找到村长的住宅。要调查的是旁边上锁的小屋，可以从屋后的井下去绕到下方。 |
| 2026-12-09 | [instead-communication](../entries/instead-communication.yml) | instead | 已补充 · 卡内 `[1]` · S02 · 从鼓隆城去阿沅队本部，没准备矿车也可以改走陆路，绕过沿路的怪物。 |
| 2026-12-09 | [introduce-communication](../entries/introduce-communication.yml) | introduce | 不适用 · 练习标题、句子或对话表达，待有对应任务对话需要实际选择时再审。 |
| 2026-12-09 | [joystick-engineering](../entries/joystick-engineering.yml) | joystick | 已补充 · 卡内 `[1]` · S02 · 驾驶山顶的翼时，用手柄左摇杆改变方向。翼上供林克操作的是 Steering Stick。 |
| 2026-12-09 | [key-general](../entries/key-general.yml) | key | 已补充 · 卡内 `[1]` · S01 · 去火之神殿五层的关键一步是让落下的方块倒转。站在上面就能随它升高。 |
| 2026-12-09 | [laborer-general](../entries/laborer-general.yml) | laborer | 已补充 · 卡内 `[1]` · S95 · 在死亡之山西边的隧道里，别丢下断轨对面的工人。用究极手把矿车放上轨道，请他上车，再让阿沅从车后推动矿车越过缺口。 |
| 2026-12-09 | [left-general](../entries/left-general.yml) | left | 已补充 · 卡内 `[1]` · S86 · 如果只剩一颗克洛格的果实，可以用来第一次扩充弓袋。若弓袋已经扩过一次，下一格就要两颗。 |
| 2026-12-09 | [line-up-general](../entries/line-up-general.yml) | line up | 已补充 · 卡内 `[2]` · S02 · 在鼓隆城东北口，用究极手把矿车对准左边的轨道放好，再启动风扇前往总部。 |
| 2026-12-09 | [make-it-across-navigation](../entries/make-it-across-navigation.yml) | make it across | 已补充 · 卡内 `[2]` · S01 · 要渡过火之神殿北侧的熔岩，可以把冷却的石板拼成桥，走到对岸。 |
| 2026-12-09 | [meet-communication](../entries/meet-communication.yml) | meet | 已补充 · 卡内 `[1]` · S09 · 在地底找不到洛贝利时，从第一处发光的破魔之根沿营火向西走，到下一处树根旁就能见到他。 |
| 2026-12-09 | [monster-general](../entries/monster-general.yml) | monster | 已补充 · 卡内 `[1]` · S07 · 给怪物拍照收录进海拉鲁图鉴，查看对应条目就能查到它会掉落哪些素材。 |

### B02 · 30 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-09 | [mount-travel](../entries/mount-travel.yml) | mount | 已补充 · 卡内 `[1]` · S07 · 悄悄绕到野马身后，按 A 骑上去。马挣扎时连续按 L 安抚。 |
| 2026-12-09 | [natural-communication](../entries/natural-communication.yml) | natural | 不适用 · 练习标题、句子或对话表达，待有对应任务对话需要实际选择时再审。 |
| 2026-12-09 | [nearby-navigation](../entries/nearby-navigation.yml) | nearby | 已补充 · 卡内 `[1]` · S02 · 死亡之山轨道尽头附近有座 Sitsum Shrine。可以先去开启传送点，再回到登山路上。 |
| 2026-12-09 | [nothing-happened-communication](../entries/nothing-happened-communication.yml) | nothing happened | 已补充 · 卡内 `[2]` · S19 · 白天到柯尔天的摊位却没动静，先别认定任务出了问题。等到夜里再找发亮的气球。 |
| 2026-12-09 | [process-general](../entries/process-general.yml) | process | 已补充 · 卡内 `[1]` · S02 · 坐矿车登山时，风扇停下后要等电量恢复。充电过程中车可能后滑，电量恢复再启动就能继续上山。 |
| 2026-12-09 | [progress-general](../entries/progress-general.yml) | progress | 已补充 · 卡内 `[1]` · S48 · 游戏会陆续覆盖较早的自动存档。想保留当前进度时，按加号进入系统菜单，选择手动保存。 |
| 2026-12-09 | [railway-engineering](../entries/railway-engineering.yml) | railway | 已补充 · 卡内 `[1]` · S02 · 从鼓隆城东北口搭矿车去总部时，先看铁路通往哪里，再把车放在左侧那条线上。 |
| 2026-12-09 | [reading-communication](../entries/reading-communication.yml) | reading | 已补充 · 卡内 `[1]` · S90 · 忘了任务进行到哪一步时，按减号打开菜单，再切换到冒险日志，先读当前任务的提示。仍然卡住再按任务名查攻略。 |
| 2026-12-09 | [ready-communication](../entries/ready-communication.yml) | ready | 已补充 · 卡内 `[1]` · S21 · 苹果放在火上冒烟后，烤苹果就做好了。及时捡起来，留在火里太久会烧没。 |
| 2026-12-09 | [receive-communication](../entries/receive-communication.yml) | receive | 已补充 · 卡内 `[1]` · S18 · 到驿站柜台右侧调查账本，点数足够时选择领奖，还能查下一个奖励差多少点。 |
| 2026-12-09 | [remove-general](../entries/remove-general.yml) | remove | 已补充 · 卡内 `[1]` · S07 · 不想损失组合素材时，可以去一始村付费拆分。物品栏里的直接销毁选项会消耗素材。 |
| 2026-12-09 | [rescue-general](../entries/rescue-general.yml) | rescue | 已补充 · 卡内 `[1]` · S15 · 余福尔连人带车困在坑里。给车顶装上带火源的热气球，车尾装风扇，请他上车后一起升出坑。 |
| 2026-12-09 | [restart-recovery](../entries/restart-recovery.yml) | restart | 已补充 · 卡内 `[1]` · S02 · 登山矿车的风扇耗尽电量停转后，等电量回满再敲一下风扇，就能重新启动。 |
| 2026-12-09 | [ride-general](../entries/ride-general.yml) | ride | 已补充 · 卡内 `[1]` · S02 · 乘矿车登死亡之山时可以在半山平台停靠，也可以一路坐到轨道尽头。 |
| 2026-12-09 | [say-communication](../entries/say-communication.yml) | say | 不适用 · 练习标题、句子或对话表达，待有对应任务对话需要实际选择时再审。 |
| 2026-12-09 | [see-communication](../entries/see-communication.yml) | see | 已补充 · 卡内 `[1]` · S07 · 看见想稍后再去的地方，可以直接在地图上盖图章。即使图钉用完也能这样记下位置。 |
| 2026-12-09 | [sentence-communication](../entries/sentence-communication.yml) | sentence | 不适用 · 练习标题、句子或对话表达，待有对应任务对话需要实际选择时再审。 |
| 2026-12-09 | [share-communication](../entries/share-communication.yml) | share | 不适用 · 练习标题、句子或对话表达，待有对应任务对话需要实际选择时再审。 |
| 2026-12-09 | [simple-communication](../entries/simple-communication.yml) | simple | 不适用 · 练习标题、句子或对话表达，待有对应任务对话需要实际选择时再审。 |
| 2026-12-09 | [spend-general](../entries/spend-general.yml) | spend | 已补充 · 卡内 `[1]` · S02 · 进总部旁的高温洞穴前，可以花 700 卢比买耐火石铠。这里说的是玩家花了多少钱。 |
| 2026-12-09 | [spot-general](../entries/spot-general.yml) | spot | 已补充 · 卡内 `[1]` · S07 · 在高处寻找神庙时，发现目标就按下右摇杆打开望远镜，按 A 放置图钉，地图上也会显示。 |
| 2026-12-09 | [start-over-communication](../entries/start-over-communication.yml) | start over | 已补充 · 卡内 `[2]` · S02 · 在伊尔巴基亚战中从飞行器上摔下去可能得重来。起飞后先抓稳操纵杆再转向。 |
| 2026-12-09 | [sticky-general](../entries/sticky-general.yml) | sticky | 已补充 · 卡内 `[1]` · S21 · 雨天爬湿墙容易滑落，喝黏黏药能减少打滑，但仍可能滑下来。 |
| 2026-12-09 | [stranded-general](../entries/stranded-general.yml) | stranded | 已补充 · 卡内 `[1]` · S15 · 余福尔连人带车困在坑里。给车顶装上带火源的热气球，车尾装风扇，请他上车后一起升出坑。 |
| 2026-12-09 | [track-engineering](../entries/track-engineering.yml) | track | 已补充 · 卡内 `[1]` · S01 · 在火之神殿乘矿车时，让阿沅撞击绿色靶子就能切换轨道，改变行进路线。 |
| 2026-12-09 | [trapped-general](../entries/trapped-general.yml) | trapped | 已补充 · 卡内 `[2]` · S15 · 圆号手被困在坑里，想连车一起出来。把热气球和风扇装在车上，请他坐好再启动，就能越过坑沿。 |
| 2026-12-09 | [tunnel-architecture](../entries/tunnel-architecture.yml) | tunnel | 已补充 · 卡内 `[1]` · S24 · 在监视堡垒的避难壕听洁琳说起怪声后，从墙上开口进入通道，找到发声的雕像再回来报告。 |
| 2026-12-09 | [update-general](../entries/update-general.yml) | update | 已补充 · 卡内 `[1]` · S78 · 鼓隆城的宝石商 Ramella 要一次收十块琥珀。凑齐再交给她，任务日志就会从收购邀约变成交易完成的记录。 |
| 2026-12-09 | [vehicle-engineering](../entries/vehicle-engineering.yml) | vehicle | 已补充 · 卡内 `[1]` · S05 · 在平原外围的驿站找回吹笛手后，补好大轮车，载着乐团沿破损的路上坡去见西莎。 |
| 2026-12-09 | [win-communication](../entries/win-communication.yml) | win | 已补充 · 卡内 `[1]` · S02 · 要赢下死亡之山顶的战斗，让阿沅依次撞中三个不同的头，每个头命中一次即可。 |

## Batch C

### C01 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [aboard-travel](../entries/aboard-travel.yml) | aboard | 已补充 · 卡内 `[1]` · S05 · 在森林驿站修好车轮，把车辕接到马的牵引挽具上。等乐团上车再拉到大妖精泉。 |
| 2026-12-08 | [accommodation-rewards](../entries/accommodation-rewards.yml) | accommodation | 已补充 · 卡内 `[1]` · S18 · 到驿站付费住一晚可以得到一点。若用住宿券免费过夜，这次住宿就不加点。 |
| 2026-12-08 | [accumulate-general](../entries/accumulate-general.yml) | accumulate | 已补充 · 卡内 `[1]` · S07 · 在驿站累积至少三点后就能领取牵引挽具，用它把车连到马上。 |
| 2026-12-08 | [accumulation-general](../entries/accumulation-general.yml) | accumulation | 已补充 · 卡内 `[1]` · S06 · 每次登记马匹或在驿站过夜都能攒点，累积到领奖条件后去柜台旁查账本。 |
| 2026-12-08 | [administrator-rewards](../entries/administrator-rewards.yml) | administrator | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-08 | [alcove-motion](../entries/alcove-motion.yml) | alcove | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S99 · 帮 Anche 制冰时，把冰块调到和放冰的凹槽一样宽，再放进去交差。英文任务日志用 alcove 指这个位置，简中日志称它为「架子」。 |
| 2026-12-08 | [all-set-rewards](../entries/all-set-rewards.yml) | all set | 已补充 · 卡内 `[2]` · S05 · 等车轮都修好、座位也空出来，再告诉米洛央准备好了，请乐团上车。 |
| 2026-12-08 | [amber-zelda](../entries/amber-zelda.yml) | Amber | 已补充 · 卡内 `[1]` · S49 · 打碎黑色矿床后，留意地上的闪光物。可能捡到琥珀、红宝石或燧石。 |
| 2026-12-08 | [at-least-communication](../entries/at-least-communication.yml) | at least | 已补充 · 卡内 `[2]` · S07 · 在驿站累积至少三点后就能领取牵引挽具，用它把车连到马上。 |
| 2026-12-08 | [autosave-recovery](../entries/autosave-recovery.yml) | autosave | 已补充 · 卡内 `[2]` · S48 · 游戏会陆续覆盖较早的自动存档。想保留当前进度时，按加号进入系统菜单，选择手动保存。 |
| 2026-12-08 | [bargain-trading](../entries/bargain-trading.yml) | bargain | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S18 · 驿站点数累计到 40 点后，在大型驿站的点数账本领取奖励，即可享受驿站费用半价。用原价的一半享受同样的服务，就可以说是 a bargain。 |
| 2026-12-08 | [bargainer-statue-zelda](../entries/bargainer-statue-zelda.yml) | Bargainer Statue | 已补充 · 卡内 `[3]` · S08 · 从地底带回一个魄，交给监视堡垒的魔人像。它会送你暗之块，并开启交易。 |
| 2026-12-08 | [bargainer-trading](../entries/bargainer-trading.yml) | bargainer | 不适用 · 这里是普通名词。不能从魔人像或传送标记器的英文名推出该义项，另有实物或角色行为证据再审。 |
| 2026-12-08 | [basic-general](../entries/basic-general.yml) | basic | 已补充 · 卡内 `[1]` · S21 · 批量做料理时，把食材分成每锅最多五份，逐锅放进点着火的料理锅。 |
| 2026-12-08 | [birth-of-the-demon-king-zelda](../entries/birth-of-the-demon-king-zelda.yml) | Birth of the Demon King | 已补充 · 卡内 `[3]` · S44 · 调查第八处龙之泪可以解锁第十段回忆 Birth of the Demon King。查进度时留意两套编号。 |
| 2026-12-08 | [blend-in-trading](../entries/blend-in-trading.yml) | blend in | 已补充 · 卡内 `[2]` · S77 · 想混在波克布林中间时，戴上柯尔天给的波克布林面罩。这个伪装针对波克布林，别把它当成通用的隐身效果。 |
| 2026-12-08 | [blitz-communication](../entries/blitz-communication.yml) | blitz | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-08 | [bokoblin-mask-zelda](../entries/bokoblin-mask-zelda.yml) | Bokoblin Mask | 已补充 · 卡内 `[2]` · S19 · 把第一份魔犹伊的遗失物交给柯尔天，他会回赠波克布林面罩。 |
| 2026-12-08 | [breezer-zelda](../entries/breezer-zelda.yml) | Breezer | 已补充 · 卡内 `[1]` · S61 · 森林驿站舞台上的乐手会提到出事故的马车 Breezer。修好这辆车，备好马，就能载他们去演奏。 |
| 2026-12-08 | [bridle-travel](../entries/bridle-travel.yml) | bridle | 已补充 · 卡内 `[1]` · S18 · 累积到 13 点后查看驿站账本，可以一起领取旅人马笼头和旅人马鞍。 |
| 2026-12-08 | [bubbul-gem-zelda](../entries/bubbul-gem-zelda.yml) | Bubbul Gem | 已补充 · 卡内 `[2]` · S19 · 在洞窟里找到并打败魔犹伊，捡起它掉落的遗失物，就能拿去和柯尔天交换。 |
| 2026-12-08 | [bubbulfrog-zelda](../entries/bubbulfrog-zelda.yml) | Bubbulfrog | 已补充 · 卡内 `[2]` · S19 · 在洞窟里找到并打败魔犹伊，捡起它掉落的遗失物，就能拿去和柯尔天交换。 |
| 2026-12-08 | [carriage-travel](../entries/carriage-travel.yml) | carriage | 已补充 · 卡内 `[1]` · S05 · 想用马车接送森林驿站的乐团，先修好车轮，再把车接上马的牵引挽具。 |
| 2026-12-08 | [carry-travel](../entries/carry-travel.yml) | carry | 已补充 · 卡内 `[1]` · S07 · 帮完伯库林后，可以交出克洛格的果实，选择增加武器、弓或盾的携带栏位。 |
| 2026-12-08 | [catalog-interface](../entries/catalog-interface.yml) | catalog | 已补充 · 卡内 `[1]` · S07 · 给怪物拍照收录进海拉鲁图鉴，查看对应条目就能查到它会掉落哪些素材。 |
| 2026-12-08 | [central-hub-general](../entries/central-hub-general.yml) | central hub | 已补充 · 卡内 `[2]` · S07 · 落到地表后，先去监视堡垒找普尔亚。调查海拉鲁城堡的异变后再回这里汇报，就能领到滑翔帆。 |
| 2026-12-08 | [chop-down-equipment](../entries/chop-down-equipment.yml) | chop down | 已补充 · 卡内 `[2]` · S92 · 在利特村修桥时，木工低估了用料，还差二十捆木柴。砍倒树后再把原木劈成木柴，凑齐交给他。 |
| 2026-12-08 | [clerk-rewards](../entries/clerk-rewards.yml) | clerk | 已补充 · 卡内 `[1]` · S07 · 在驿站解锁新的马具后，找工作人员选择 Customise horse，就能给马换装。 |
| 2026-12-08 | [coating-communication](../entries/coating-communication.yml) | coating | 不适用 · 材质或形成过程，采矿掉落物不能说明成因。有本作加工或观察证据再审。 |
| 2026-12-08 | [collect-communication](../entries/collect-communication.yml) | collect | 已补充 · 卡内 `[1]` · S19 · 在洞窟里找到并打败魔犹伊，捡起它掉落的遗失物，就能拿去和柯尔天交换。 |
| 2026-12-08 | [conductor-music](../entries/conductor-music.yml) | conductor | 已补充 · 卡内 `[2]` · S61 · 把乐手送到大妖精泉后，米洛央负责指挥，碧欧兰拉小提琴。听到演奏，大妖精就会现身。 |
| 2026-12-08 | [conversion-general](../entries/conversion-general.yml) | conversion | 已补充 · 卡内 `[1]` · S20 · 在地底找制炼魔像，交出 3 个左纳尼乌姆换 1 个普通能源结晶。凑齐 100 个结晶可扩充一格电池。 |
| 2026-12-08 | [conversion-rate-general](../entries/conversion-rate-general.yml) | conversion rate | 已补充 · 卡内 `[2]` · S20 · 在地底找制炼魔像，交出 3 个左纳尼乌姆换 1 个普通能源结晶。凑齐 100 个结晶可扩充一格电池。 |
| 2026-12-08 | [cosmetic-general](../entries/cosmetic-general.yml) | cosmetic | 已补充 · 卡内 `[1]` · S22 · 想给滑翔帆换个样子，可以到哈特诺村染坊付 20 卢比换布料。变化只在外观，滑翔性能不变。 |
| 2026-12-08 | [counsel-communication](../entries/counsel-communication.yml) | counsel | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-08 | [crystallization-engineering](../entries/crystallization-engineering.yml) | crystallization | 不适用 · 材质或形成过程，采矿掉落物不能说明成因。有本作加工或观察证据再审。 |
| 2026-12-08 | [current-motion](../entries/current-motion.yml) | current | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S36 · 去格鲁德高地鸟望台时，进入塔北面的 Meadela’s Mantle Cave，沿水流往下游走，从瀑布落下后，就能在水里找到木板。 |
| 2026-12-08 | [custom-interface](../entries/custom-interface.yml) | custom | 已补充 · 卡内 `[1]` · S39 · 解锁传送标记器后，在想回访的地方从重要物品栏放下它，就能设一个自选的传送点。 |
| 2026-12-08 | [customization-general](../entries/customization-general.yml) | customization | 已补充 · 卡内 `[1]` · S07 · 解锁马匹定制服务后，找驿站工作人员选择定制马匹，就能换上已取得的马具。 |
| 2026-12-08 | [customize-general](../entries/customize-general.yml) | customize | 已补充 · 卡内 `[2]` · S07 · 解锁马匹定制服务后，找驿站工作人员选择定制马匹，就能换上已取得的马具。 |
| 2026-12-08 | [dark-clump-zelda](../entries/dark-clump-zelda.yml) | Dark Clump | 已补充 · 卡内 `[2]` · S08 · 从地底带回一个魄，交给监视堡垒的魔人像。它会送你暗之块，并开启交易。 |
| 2026-12-08 | [dark-tunic-zelda](../entries/dark-tunic-zelda.yml) | Dark Tunic | 已补充 · 卡内 `[2]` · S08 · 找到第一座魔人像后，可以用 150 个魄换黑暗外衣。 |
| 2026-12-08 | [death-penalty-recovery](../entries/death-penalty-recovery.yml) | death penalty | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S100 · 在 Game Over 画面选 Continue，会从最近一次存档继续。上次存档之后没保存的进度要重做，这就是这里说的 death penalty。 |
| 2026-12-08 | [defeat-equipment](../entries/defeat-equipment.yml) | defeat | 已补充 · 卡内 `[1]` · S58 · 夜里遇到骷髅波克布林，骨架散开时还要留意头骨。头骨完好，它就能重新拼起来继续战斗。 |
| 2026-12-08 | [detect-interface](../entries/detect-interface.yml) | detect | 已补充 · 卡内 `[1]` · S47 · 解锁 Sensor + 后，在地图上按 Y，选择从图鉴指定目标。要找的对象须已登记在图鉴中。 |
| 2026-12-08 | [detection-interface](../entries/detection-interface.yml) | detection | 已补充 · 卡内 `[1]` · S47 · 解锁 Sensor + 后，在地图上按 Y，选择从图鉴指定目标。要找的对象须已登记在图鉴中。 |
| 2026-12-08 | [disguise-trading](../entries/disguise-trading.yml) | disguise | 已补充 · 卡内 `[1]` · S77 · 想混在波克布林中间时，戴上柯尔天给的波克布林面罩。这个伪装针对波克布林，别把它当成通用的隐身效果。 |
| 2026-12-08 | [downhill-travel](../entries/downhill-travel.yml) | downhill | 已补充 · 卡内 `[1]` · S02 · 登山矿车突然开始往下滑时，先看电量。若风扇已停，等电量恢复再启动。 |
| 2026-12-08 | [downstream-motion](../entries/downstream-motion.yml) | downstream | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S101 · 读格鲁德高地鸟望台的施工日记时，留意第三天的 downstream。施工队顺水往洞里走，听见了敲打声，到第六天的记录里就能确认洞穴通到塔下。 |
| 2026-12-08 | [dramatic-music](../entries/dramatic-music.yml) | dramatic | 已补充 · 卡内 `[1]` · S15 · 圆号手的脱困方式很有戏剧性。给马车装上热气球和风扇，等他坐好，连人带车一起飞出坑。 |

### C02 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [drift-motion](../entries/drift-motion.yml) | drift | 已补充 · 卡内 `[1]` · S81 · 在初始空岛把两根原木和帆接好后，先把筏放在岸边，慢慢推入水中并立即登筏，免得它随风漂走。 |
| 2026-12-08 | [dueling-peaks-stable-zelda](../entries/dueling-peaks-stable-zelda.yml) | Dueling Peaks Stable | 已补充 · 卡内 `[2]` · S05 · 在双子驿站帮乐团找回鼓手后，可以用带风扇和操纵杆的木筏把乐团的车运过河，去见可秋拉。 |
| 2026-12-08 | [eligibility-general](../entries/eligibility-general.yml) | eligibility | 已补充 · 卡内 `[2]` · S05 · 在森林驿站找乐团却接不到委托时，先确认是否已在白诘报社接下调查，再回去和沛恩、米洛央交谈。 |
| 2026-12-08 | [energy-storage-engineering](../entries/energy-storage-engineering.yml) | energy storage | 已补充 · 卡内 `[3]` · S20 · 在初始空岛或监视堡垒北侧的电池制造点交出 100 个能源结晶，电池容量就会永久增加一格。 |
| 2026-12-08 | [equivalent-general](../entries/equivalent-general.yml) | equivalent | 已补充 · 卡内 `[1]` · S08 · 在地底捡到大魄相当于收集了 5 个普通魄，特大魄则抵 20 个。和魔人像交易时看总数。 |
| 2026-12-08 | [escape-music](../entries/escape-music.yml) | escape | 已补充 · 卡内 `[1]` · S15 · 在圆号手的脱困任务里，要把人和车一起运出坑。先把热气球装在火源上方，再让他上车。 |
| 2026-12-08 | [eustus-zelda](../entries/eustus-zelda.yml) | Eustus | 已补充 · 卡内 `[1]` · S15 · 余福尔连人带车困在坑里。给车顶装上带火源的热气球，车尾装风扇，请他上车后一起升出坑。 |
| 2026-12-08 | [fabric-music](../entries/fabric-music.yml) | fabric | 已补充 · 卡内 `[1]` · S22 · 到哈特诺村的染坊找店主，选好已有的滑翔帆布料，付 20 卢比就能换上。 |
| 2026-12-08 | [fabrication-engineering](../entries/fabrication-engineering.yml) | fabrication | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-08 | [fanplane-zelda](../entries/fanplane-zelda.yml) | Fanplane | 已补充 · 卡内 `[3]` · S10 · 在地底打败可盖大人后，和附近的魔像交谈领取设计图石板。打开蓝图列表，就能找到 Fanplane。 |
| 2026-12-08 | [firefly-music](../entries/firefly-music.yml) | firefly | 已补充 · 卡内 `[1]` · S14 · 帮菲伊收集十只静静萤火虫，再在夜里带女孩去见他，就能看到发光的树。 |
| 2026-12-08 | [flow-motion](../entries/flow-motion.yml) | flow | 已补充 · 卡内 `[1]` · S16 · 清掉秘密温泉宝藏洞内墙上三处大石堆，水就会流进洞底。积水足够后，隐藏通道会打开。 |
| 2026-12-08 | [flute-music](../entries/flute-music.yml) | flute | 已补充 · 卡内 `[1]` · S14 · 接下献给西莎的小夜曲后，去高原驿站北边的树上找吹笛手，和他交谈接下委托。 |
| 2026-12-08 | [fly-communication](../entries/fly-communication.yml) | fly | 已补充 · 卡内 `[1]` · S02 · 在死亡之山顶，把带风扇的翼放到边缘，启动后飞到伊尔巴基亚的头部附近。 |
| 2026-12-08 | [focal-point-motion](../entries/focal-point-motion.yml) | focal point | 已补充 · 卡内 `[1]` · S10 · 看乔舒亚拼好的壁画，留意一尊尊雕像的朝向。沿这条线索寻找尽头的神殿状建筑，在里面调查绿色装置可获得蓝图能力。 |
| 2026-12-08 | [forge-construct-zelda](../entries/forge-construct-zelda.yml) | Forge Construct | 已补充 · 卡内 `[3]` · S20 · 在地底找制炼魔像，交出 3 个左纳尼乌姆换 1 个普通能源结晶。凑齐 100 个结晶可扩充一格电池。 |
| 2026-12-08 | [forge-engineering](../entries/forge-engineering.yml) | forge | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S102 · 查看 Zonaite Helm 的说明，找到 forged of zonaite，就能读出这顶头盔是用左纳尼乌姆锻造的。这里描述成品的制作方式。 |
| 2026-12-08 | [fork-in-the-road-travel](../entries/fork-in-the-road-travel.yml) | fork in the road | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S103 · 从 Highland Stable 出发去找 Ishokin Shrine，沿路向西走。遇到岔路时略过向南的支路，过河后就到了 Pappetto Grove 东侧。 |
| 2026-12-08 | [fossilized-equipment](../entries/fossilized-equipment.yml) | fossilized | 不适用 · 材质或形成过程，采矿掉落物不能说明成因。有本作加工或观察证据再审。 |
| 2026-12-08 | [foundational-general](../entries/foundational-general.yml) | foundational | 不适用 · 学习重点是用法、时间或抽象关系。出现能直接体现该义项的操作再审。 |
| 2026-12-08 | [fuse-attack-power-equipment](../entries/fuse-attack-power-equipment.yml) | Fuse Attack Power | 已补充 · 卡内 `[4]` · S66 · 打败蓝色莫力布林后，捡起它掉落的犄角。在材料栏查看这件素材，余料建造攻击力为 13。 |
| 2026-12-08 | [gadget-communication](../entries/gadget-communication.yml) | gadget | 已补充 · 卡内 `[1]` · S07 · 把左纳乌能源投入装置制造机可以换取装置。用过后还能从地图查看这台机器的出货种类。 |
| 2026-12-08 | [glow-equipment](../entries/glow-equipment.yml) | glow | 已补充 · 卡内 `[1]` · S14 · 帮菲伊收集十只静静萤火虫，再在夜里带女孩去见他，就能看到发光的树。 |
| 2026-12-08 | [grand-poe-zelda](../entries/grand-poe-zelda.yml) | Grand Poe | 已补充 · 卡内 `[2]` · S08 · 在地底捡到大魄相当于收集了 5 个普通魄，特大魄则抵 20 个。和魔人像交易时看总数。 |
| 2026-12-08 | [great-fairy-cotera-zelda](../entries/great-fairy-cotera-zelda.yml) | Great Fairy Cotera | 已补充 · 卡内 `[3]` · S05 · 在双子驿站帮乐团找回鼓手后，可以用带风扇和操纵杆的木筏把乐团的车运过河，去见可秋拉。 |
| 2026-12-08 | [great-fairy-kaysa-zelda](../entries/great-fairy-kaysa-zelda.yml) | Great Fairy Kaysa | 已补充 · 卡内 `[3]` · S05 · 在平原外围的驿站找回吹笛手后，补好大轮车，载着乐团沿破损的路上坡去见西莎。 |
| 2026-12-08 | [great-fairy-mija-zelda](../entries/great-fairy-mija-zelda.yml) | Great Fairy Mija | 已补充 · 卡内 `[3]` · S05 · 找回圆号手后，在雪原驿站给乐团的车加上车顶，再拉着他们穿过雪地去见弥佳。 |
| 2026-12-08 | [groundwork-general](../entries/groundwork-general.yml) | groundwork | 已补充 · 卡内 `[1]` · S05 · 想让乐团为第一位大妖精演奏，先到白诘报社接下调查。无需先做完所有报道。 |
| 2026-12-08 | [harness-travel](../entries/harness-travel.yml) | harness | 已补充 · 卡内 `[1]` · S07 · 在驿站累积至少三点后就能领取牵引挽具，用它把车连到马上。 |
| 2026-12-08 | [hateno-village-research-lab-zelda](../entries/hateno-village-research-lab-zelda.yml) | Hateno Village Research Lab | 已补充 · 卡内 `[2]` · S39 · 在阿卡莱研究所一楼右侧的宝箱里取出传送标记器原型，带回哈特诺村研究所交给洛贝利安装。 |
| 2026-12-08 | [hero-s-path-mode-zelda](../entries/hero-s-path-mode-zelda.yml) | Hero's Path Mode | 已补充 · 卡内 `[3]` · S57 · 完成哈特诺村研究所任务后，找洛贝利询问足迹模式。收集至少十五座神庙的数据后就能解锁，在地图上回看走过的路线。 |
| 2026-12-08 | [highland-stable-zelda](../entries/highland-stable-zelda.yml) | Highland Stable | 已补充 · 卡内 `[2]` · S14 · 在高原驿站找吹笛手时，别只看柜台。接到西莎的委托后，爬上驿站北边最近的树就能找到他。 |
| 2026-12-08 | [hitch-travel](../entries/hitch-travel.yml) | hitch | 已补充 · 卡内 `[1]` · S05 · 在森林驿站给马装上牵引挽具，再把乐团马车的车辕接到挽具上，就能拖着车走。 |
| 2026-12-08 | [hollow-motion](../entries/hollow-motion.yml) | hollow | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S104 · 查看卡卡利科村的特色菜 Meat-Stuffed Pumpkin。南瓜中间挖空才装得下肉馅，hollow 描述的就是这个空腔。 |
| 2026-12-08 | [hornist-music](../entries/hornist-music.yml) | hornist | 已补充 · 卡内 `[1]` · S15 · 想让圆号手归队，先帮他把马车弄出坑。给车顶装热气球、车后装风扇，等他坐好再启动。 |
| 2026-12-08 | [horse-drawn-travel](../entries/horse-drawn-travel.yml) | horse-drawn | 已补充 · 卡内 `[1]` · S05 · 森林驿站的乐团要坐马拉的车去演奏。给登记过且能牵引的马装上挽具，接好车辕再出发。 |
| 2026-12-08 | [horse-god-fabric-zelda](../entries/horse-god-fabric-zelda.yml) | Horse-God Fabric | 已补充 · 卡内 `[2]` · S18 · 驿站点数累计达到 5 点，调查柜台上的账本即可领取马神大人的布料。 |
| 2026-12-08 | [huge-crystallized-charge-zelda](../entries/huge-crystallized-charge-zelda.yml) | Huge Crystallized Charge | 已补充 · 卡内 `[4]` · S20 · 一枚能源特大结晶抵 100 枚普通结晶，够扩充一格电池。换成每枚抵 20 的大结晶就需要五枚。 |
| 2026-12-08 | [hunt-for-trading](../entries/hunt-for-trading.yml) | hunt for | 已补充 · 卡内 `[2]` · S19 · 在洞窟里找到并打败魔犹伊，捡起它掉落的遗失物，就能拿去和柯尔天交换。 |
| 2026-12-08 | [incline-motion](../entries/incline-motion.yml) | incline | 已补充 · 卡内 `[1]` · S41 · 在雷恩伊杰神庙，把板子斜架在缺口前，再敲黄色柱子放球。调整坡面，让球飞越缺口落进对面球槽。 |
| 2026-12-08 | [integrate-general](../entries/integrate-general.yml) | integrate | 不适用 · 学习重点是用法、时间或抽象关系。出现能直接体现该义项的操作再审。 |
| 2026-12-08 | [jam-recovery](../entries/jam-recovery.yml) | jam | 已补充 · 卡内 `[1]` · S36 · 奥尔汀峡谷鸟望台的门被落石卡住时，可以搭倒转的落石升空，从塔顶开口进去，再从里面打开门。 |
| 2026-12-08 | [jammed-recovery](../entries/jammed-recovery.yml) | jammed | 已补充 · 卡内 `[2]` · S36 · 奥尔汀峡谷鸟望台的门被落石卡住时，可以搭倒转的落石升空，从塔顶开口进去，再从里面打开门。 |
| 2026-12-08 | [kadaunar-shrine-zelda](../entries/kadaunar-shrine-zelda.yml) | Kadaunar Shrine | 已补充 · 卡内 `[2]` · S29 · 在卡达乌纳里神庙启动水龙头，往熔岩上浇水做出落脚点。往左边继续浇水还能搭出台阶去拿宝箱。 |
| 2026-12-08 | [keep-doing-something-communication](../entries/keep-doing-something-communication.yml) | keep doing something | 已补充 · 卡内 `[2]` · S07 · 驯马时，野马如果还在挣扎，就连续按 L 安抚，并留意剩余精力。 |
| 2026-12-08 | [kilton-zelda](../entries/kilton-zelda.yml) | Kilton | 已补充 · 卡内 `[1]` · S19 · 在鲁皮湖洞口附近找气球车，和吉尔顿、柯尔天交谈，就能接到寻找遗失物的任务。 |
| 2026-12-08 | [kochi-dye-shop-zelda](../entries/kochi-dye-shop-zelda.yml) | Kochi Dye Shop | 已补充 · 卡内 `[2]` · S22 · 到哈特诺村的染坊找店主，选好已有的滑翔帆布料，付 20 卢比就能换上。 |
| 2026-12-08 | [koltin-zelda](../entries/koltin-zelda.yml) | Koltin | 已补充 · 卡内 `[1]` · S19 · 把第一份魔犹伊的遗失物交给柯尔天，他会回赠波克布林面罩。 |
| 2026-12-08 | [laboratory-interface](../entries/laboratory-interface.yml) | laboratory | 已补充 · 卡内 `[1]` · S39 · 在阿卡莱研究所一楼右侧的宝箱里取出传送标记器原型，带回哈特诺村研究所交给洛贝利安装。 |
| 2026-12-08 | [large-crystallized-charge-zelda](../entries/large-crystallized-charge-zelda.yml) | Large Crystallized Charge | 已补充 · 卡内 `[4]` · S20 · 一枚能源特大结晶抵 100 枚普通结晶，够扩充一格电池。换成每枚抵 20 的大结晶就需要五枚。 |

### C03 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [large-poe-zelda](../entries/large-poe-zelda.yml) | Large Poe | 已补充 · 卡内 `[2]` · S08 · 在地底捡到大魄相当于收集了 5 个普通魄，特大魄则抵 20 个。和魔人像交易时看总数。 |
| 2026-12-08 | [large-zonaite-zelda](../entries/large-zonaite-zelda.yml) | Large Zonaite | 已补充 · 卡内 `[2]` · S20 · 找制炼魔像交出 3 个大的左纳尼乌姆，可以换到 1 枚能源大结晶，折合 20 枚普通结晶。 |
| 2026-12-08 | [lay-the-groundwork-general](../entries/lay-the-groundwork-general.yml) | lay the groundwork | 已补充 · 卡内 `[2]` · S05 · 想让乐团为第一位大妖精演奏，先到白诘报社接下调查。无需先做完所有报道。 |
| 2026-12-08 | [ledger-rewards](../entries/ledger-rewards.yml) | ledger | 已补充 · 卡内 `[1]` · S18 · 到驿站柜台右侧调查账本，点数足够时选择领奖，还能查下一个奖励差多少点。 |
| 2026-12-08 | [lid-recovery](../entries/lid-recovery.yml) | lid | 已补充 · 卡内 `[1]` · S68 · 捡到的锅盖也会出现在盾牌栏里。看它的盾防御力，数值是 1，比生锈的盾低。 |
| 2026-12-08 | [load-recovery](../entries/load-recovery.yml) | load | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-08 | [lodging-rewards](../entries/lodging-rewards.yml) | lodging | 已补充 · 卡内 `[1]` · S18 · 在驿站付费住宿能攒点。换成价格更高的马泷的床，过一晚得到的仍是一点。 |
| 2026-12-08 | [lover-communication](../entries/lover-communication.yml) | lover | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S105 · 遇到喜欢马的 Baddek，带巨马给他看就能换到水晶。任务日志称他为 horse-lover，lover 在这里指爱好者。 |
| 2026-12-08 | [low-level-equipment](../entries/low-level-equipment.yml) | low-level | 已补充 · 卡内 `[1]` · S68 · 想比较低防御的盾牌时，可以看锅盖和生锈的盾。前者盾防御力为 1，后者为 3。 |
| 2026-12-08 | [loyalty-card-rewards](../entries/loyalty-card-rewards.yml) | loyalty card | 已补充 · 卡内 `[1]` · S06 · 每次登记马匹或在驿站过夜都能攒点，累积到领奖条件后去柜台旁查账本。 |
| 2026-12-08 | [loyalty-program-rewards](../entries/loyalty-program-rewards.yml) | loyalty program | 已补充 · 卡内 `[2]` · S06 · 驿站的积分计划把登记马匹、付费住宿等行为记在同一张卡上。调查柜台旁的账本就能查到可领的奖励。 |
| 2026-12-08 | [loyalty-rewards](../entries/loyalty-rewards.yml) | loyalty | 不适用 · 学习重点是用法、时间或抽象关系。出现能直接体现该义项的操作再审。 |
| 2026-12-08 | [lucky-clover-gazette-fabric-zelda](../entries/lucky-clover-gazette-fabric-zelda.yml) | Lucky Clover Gazette Fabric | 已补充 · 卡内 `[3]` · S22 · 完成两次白诘报社的支线冒险后，可以从沛恩那里拿到报社图案的滑翔帆布料。 |
| 2026-12-08 | [malanya-bed-zelda](../entries/malanya-bed-zelda.yml) | Malanya bed | 已补充 · 卡内 `[2]` · S18 · 累计达到 7 点可解锁马泷的床。选择这种床过夜，醒来时可获得额外的心和精力。 |
| 2026-12-08 | [malfunction-recovery](../entries/malfunction-recovery.yml) | malfunction | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S36 · Popla Foothills Skyview Tower 的控制台出了故障。到塔南侧下方的洞里踩下牢门前的踏板，救出维修员，再回塔就能启动控制台。 |
| 2026-12-08 | [mane-travel](../entries/mane-travel.yml) | mane | 已补充 · 卡内 `[1]` · S18 · 驿站点数累计达到 16 点后，可以解锁给马换鬃毛造型的服务。 |
| 2026-12-08 | [master-kohga-of-the-yiga-clan-zelda](../entries/master-kohga-of-the-yiga-clan-zelda.yml) | Master Kohga of the Yiga Clan | 已补充 · 卡内 `[3]` · S10 · 在地底修车后打败可盖大人，会触发追踪他的任务。和附近的魔像交谈还能拿到飞机设计图石板。 |
| 2026-12-08 | [mastro-zelda](../entries/mastro-zelda.yml) | Mastro | 已补充 · 卡内 `[3]` · S61 · 把米洛央和碧欧兰送到大妖精泉后，米洛央会指挥演奏，碧欧兰负责拉小提琴。 |
| 2026-12-08 | [medallion-interface](../entries/medallion-interface.yml) | medallion | 不适用 · 这里是普通名词。不能从魔人像或传送标记器的英文名推出该义项，另有实物或角色行为证据再审。 |
| 2026-12-08 | [merchant-trading](../entries/merchant-trading.yml) | merchant | 已补充 · 卡内 `[1]` · S19 · 完成第一次交换后，可以去一始村找吉尔顿打听弟弟的行踪。夜里再找柯尔天的气球摊。 |
| 2026-12-08 | [mineru-s-counsel-zelda](../entries/mineru-s-counsel-zelda.yml) | Mineru's Counsel | 已补充 · 卡内 `[2]` · S44 · 调查第三处龙之泪可以看到第五段回忆 Mineru’s Counsel。回看时按回忆编号查找。 |
| 2026-12-08 | [moderate-general](../entries/moderate-general.yml) | moderate | 已补充 · 卡内 `[1]` · S80 · 在 Kiuyoyou Shrine 让冰块短暂接触火焰，缩小到能放进对面的按钮槽就移开，压下按钮开门。 |
| 2026-12-08 | [muddle-bud-zelda](../entries/muddle-bud-zelda.yml) | Muddle Bud | 已补充 · 卡内 `[3]` · S07 · 把混乱花扔向首领波克布林，它会暂时转而攻击自己的部下。 |
| 2026-12-08 | [musician-music](../entries/musician-music.yml) | musician | 已补充 · 卡内 `[1]` · S05 · 森林驿站的乐手需要搭车去演奏。修好车轮并用马把他们送到泉边，就能开启防具强化。 |
| 2026-12-08 | [obtain-general](../entries/obtain-general.yml) | obtain | 已补充 · 卡内 `[1]` · S07 · 把左纳乌能源投入装置制造机可以换取装置。用过后还能从地图查看这台机器的出货种类。 |
| 2026-12-08 | [on-board-travel](../entries/on-board-travel.yml) | on board | 已补充 · 卡内 `[2]` · S05 · 在森林驿站修好车轮，把车辕接到马的牵引挽具上。等乐团上车再拉到大妖精泉。 |
| 2026-12-08 | [once-i-ve-done-x-i-ll-do-y-communication](../entries/once-i-ve-done-x-i-ll-do-y-communication.yml) | once I’ve done X, I’ll do Y | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-08 | [opening-recovery](../entries/opening-recovery.yml) | opening | 已补充 · 卡内 `[1]` · S24 · 在监视堡垒的避难壕听洁琳说起怪声后，从墙上开口进入通道，找到发声的雕像再回来报告。 |
| 2026-12-08 | [outskirt-stable-zelda](../entries/outskirt-stable-zelda.yml) | Outskirt Stable | 已补充 · 卡内 `[2]` · S05 · 到平原外围的驿站找乐团，确认吹笛手已经归队，再补好大轮车送他们上坡。 |
| 2026-12-08 | [pace-general](../entries/pace-general.yml) | pace | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S106 · 骑马时逐步加速，观察马从慢步到小跑，再到跑得更快时步态的变化。这里的 pace 指马前进的快慢。 |
| 2026-12-08 | [passenger-travel](../entries/passenger-travel.yml) | passenger | 已补充 · 卡内 `[1]` · S05 · 修乐团的车时，把两个轮子装正，留出乘客的位置，再告诉米洛央可以上车。 |
| 2026-12-08 | [permanent-general](../entries/permanent-general.yml) | permanent | 已补充 · 卡内 `[1]` · S20 · 在初始空岛或监视堡垒北侧的电池制造点交出 100 个能源结晶，电池容量就会永久增加一格。 |
| 2026-12-08 | [pico-pond-cave-zelda](../entries/pico-pond-cave-zelda.yml) | Pico Pond Cave | 已补充 · 卡内 `[3]` · S54 · 在鲁皮湖东北侧找洞口，和吉尔顿交谈触发委托。手头没有魔犹伊的遗失物时，可以进洞找一份。 |
| 2026-12-08 | [pico-pond-zelda](../entries/pico-pond-zelda.yml) | Pico Pond | 已补充 · 卡内 `[2]` · S19 · 在鲁皮湖洞口附近找气球车，和吉尔顿、柯尔天交谈，就能接到寻找遗失物的任务。 |
| 2026-12-08 | [poe-zelda](../entries/poe-zelda.yml) | Poe | 已补充 · 卡内 `[1]` · S08 · 从地底带回一个魄，交给监视堡垒的魔人像。它会送你暗之块，并开启交易。 |
| 2026-12-08 | [pony-points-card-zelda](../entries/pony-points-card-zelda.yml) | Pony Points Card | 已补充 · 卡内 `[4]` · S06 · 去新驿站拜访或登记马匹时，所得点数会累积到驿站点数卡上。领奖要查的是柜台旁的账本。 |
| 2026-12-08 | [pony-points-ledger-zelda](../entries/pony-points-ledger-zelda.yml) | Pony Points Ledger | 已补充 · 卡内 `[2]` · S18 · 到驿站柜台右侧调查账本，点数足够时选择领奖，还能查下一个奖励差多少点。 |
| 2026-12-08 | [pony-points-zelda](../entries/pony-points-zelda.yml) | Pony Points | 已补充 · 卡内 `[3]` · S06 · 首次到访驿站或登记马匹可获得点数，累计在 Pony Points Card 上，领奖则去查柜台的账本。 |
| 2026-12-08 | [pot-lid-zelda](../entries/pot-lid-zelda.yml) | Pot Lid | 已补充 · 卡内 `[3]` · S68 · 在物品栏比较锅盖和生锈的盾，前者的盾防御力为 1，后者为 3。这个数字表示防御力，不能当成剩余耐久。 |
| 2026-12-08 | [prototype-engineering](../entries/prototype-engineering.yml) | prototype | 已补充 · 卡内 `[1]` · S39 · 在阿卡莱研究所一楼右侧的宝箱里取出传送标记器原型，带回哈特诺村研究所交给洛贝利安装。 |
| 2026-12-08 | [pyper-zelda](../entries/pyper-zelda.yml) | Pyper | 已补充 · 卡内 `[3]` · S14 · 帮菲伊收集十只静静萤火虫，再在夜里带女孩去见他，就能看到发光的树。 |
| 2026-12-08 | [reach-communication](../entries/reach-communication.yml) | reach | 已补充 · 卡内 `[1]` · S04 · 拿回丘栗的弓后，朝新标记爬上海布拉山山顶，再借丘栗的风滑向更高的浮空平台。 |
| 2026-12-08 | [read-communication](../entries/read-communication.yml) | read | 已补充 · 卡内 `[1]` · S60 · 从海拉鲁平原的深穴落到地底后，往南找欧尼希欧吉之根。旁边桌上可以读到洛贝利留下的黑暗警告。 |
| 2026-12-08 | [recent-recovery](../entries/recent-recovery.yml) | recent | 已补充 · 卡内 `[1]` · S48 · 游戏会陆续覆盖较早的自动存档。想保留当前进度时，按加号进入系统菜单，选择手动保存。 |
| 2026-12-08 | [recently-recovery](../entries/recently-recovery.yml) | recently | 不适用 · 学习重点是用法、时间或抽象关系。出现能直接体现该义项的操作再审。 |
| 2026-12-08 | [redemption-trading](../entries/redemption-trading.yml) | redemption | 已补充 · 卡内 `[1]` · S18 · 到驿站柜台右侧调查账本，点数足够时选择领奖，还能查下一个奖励差多少点。 |
| 2026-12-08 | [refine-engineering](../entries/refine-engineering.yml) | refine | 已补充 · 卡内 `[1]` · S50 · 卡邦达松手时如果招牌倒了，可以调整支架后再请他试一次。能独自站稳就说明这个设计可行。 |
| 2026-12-08 | [regular-rewards](../entries/regular-rewards.yml) | regular | 已补充 · 卡内 `[1]` · S18 · 还没拿到住宿折扣时，驿站的普通床位一晚 20 卢比。选普通床也能得到一点驿站点数。 |
| 2026-12-08 | [reinforcement-music](../entries/reinforcement-music.yml) | reinforcement | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-08 | [reins-travel](../entries/reins-travel.yml) | reins | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S107 · 参加运货赛马时，用缰绳稳住马匹，别只顾加速。比赛中还得让货物留在车上。 |

### C04 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [reload-recovery](../entries/reload-recovery.yml) | reload | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S108 · 在水之神殿尝试触发旋转塔里的开关时，如果箭用完了，可以重新载入最近的自动存档，从保存时的状态重试。 |
| 2026-12-08 | [ren-iz-shrine-zelda](../entries/ren-iz-shrine-zelda.yml) | Ren-iz Shrine | 已补充 · 卡内 `[2]` · S41 · 在雷恩伊杰神庙，把板子斜架在缺口前，再敲黄色柱子放球。调整坡面，让球飞越缺口落进对面球槽。 |
| 2026-12-08 | [resin-equipment](../entries/resin-equipment.yml) | resin | 不适用 · 材质或形成过程，采矿掉落物不能说明成因。有本作加工或观察证据再审。 |
| 2026-12-08 | [resupply-equipment](../entries/resupply-equipment.yml) | resupply | 已补充 · 卡内 `[1]` · S63 · 到萨托利山的 Sonapan Shrine 前找大片苹果树。先开启神庙传送点，下次缺食材就能直接回来补给。 |
| 2026-12-08 | [retroactively-general](../entries/retroactively-general.yml) | retroactively | 不适用 · 学习重点是用法、时间或抽象关系。出现能直接体现该义项的操作再审。 |
| 2026-12-08 | [reunion-travel](../entries/reunion-travel.yml) | reunion | 已补充 · 卡内 `[1]` · S91 · 看到背大背包、和朋友分开的克洛格，可以帮它们重聚。送到朋友身边能拿到两颗克洛格的果实。 |
| 2026-12-08 | [reverse-motion](../entries/reverse-motion.yml) | reverse | 已补充 · 卡内 `[1]` · S01 · 在火之神殿坐到轨道尽头，可以用究极手把矿车掉转方向，再沿原路返回。 |
| 2026-12-08 | [reward-trading](../entries/reward-trading.yml) | reward | 已补充 · 卡内 `[1]` · S18 · 累计 3 点可领牵引挽具，累计 5 点可领马神大人的布料。查账本就能知道离下一档还差多少。 |
| 2026-12-08 | [rewind-motion](../entries/rewind-motion.yml) | rewind | 已补充 · 卡内 `[1]` · S01 · 在火之神殿让阿沅撞碎天花板上的红岩，站上掉下来的方块，对它使用倒转乾坤就能升到五层。 |
| 2026-12-08 | [rise-motion](../entries/rise-motion.yml) | rise | 已补充 · 卡内 `[1]` · S01 · 火之神殿里，从天花板掉下的方块可以倒转。趁它上升时搭它去五层。 |
| 2026-12-08 | [riverbank-equipment](../entries/riverbank-equipment.yml) | riverbank | 已补充 · 卡内 `[1]` · S81 · 在初始空岛把两根原木和帆接好后，先把筏放在岸边，慢慢推入水中并立即登筏，免得它随风漂走。 |
| 2026-12-08 | [royal-bridle-zelda](../entries/royal-bridle-zelda.yml) | Royal Bridle | 已补充 · 卡内 `[3]` · S43 · 把塞尔达的黄金马带回雪原驿站，完成支线后可同时获得王族缰绳和王族马鞍。 |
| 2026-12-08 | [royal-saddle-zelda](../entries/royal-saddle-zelda.yml) | Royal Saddle | 已补充 · 卡内 `[3]` · S43 · 把塞尔达的黄金马带回雪原驿站，完成支线后可同时获得王族缰绳和王族马鞍。 |
| 2026-12-08 | [ruby-gem](../entries/ruby-gem.yml) | ruby | 已补充 · 卡内 `[1]` · S03 · 在风之神殿地下一层穿过激光走廊，尽头的宝箱里有一颗红宝石。 |
| 2026-12-08 | [saddle-travel](../entries/saddle-travel.yml) | saddle | 已补充 · 卡内 `[1]` · S18 · 累积到 13 点后查看驿站账本，可以一起领取旅人马笼头和旅人马鞍。 |
| 2026-12-08 | [save-file-recovery](../entries/save-file-recovery.yml) | save file | 已补充 · 卡内 `[2]` · S48 · 游戏会陆续覆盖较早的自动存档。想保留当前进度时，按加号进入系统菜单，选择手动保存。 |
| 2026-12-08 | [schema-engineering](../entries/schema-engineering.yml) | schema | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-08 | [schema-stone-zelda](../entries/schema-stone-zelda.yml) | Schema Stone | 已补充 · 卡内 `[3]` · S10 · 在地底修车后打败可盖大人，会触发追踪他的任务。和附近的魔像交谈还能拿到飞机设计图石板。 |
| 2026-12-08 | [sensor-interface](../entries/sensor-interface.yml) | sensor | 已补充 · 卡内 `[1]` · S47 · 解锁 Sensor + 后，在地图上按 Y，选择从图鉴指定目标。要找的对象须已登记在图鉴中。 |
| 2026-12-08 | [sensor-plus-zelda](../entries/sensor-plus-zelda.yml) | Sensor + | 已补充 · 卡内 `[2]` · S47 · 解锁 Sensor + 后，在地图上按 Y，选择从图鉴指定目标。要找的对象须已登记在图鉴中。 |
| 2026-12-08 | [sensor-zelda](../entries/sensor-zelda.yml) | Sensor | 已补充 · 卡内 `[1]` · S47 · 想重新寻找神庙时，在地图上按 Y，把图鉴目标切换回神庙感应器。 |
| 2026-12-08 | [sepapa-shrine-zelda](../entries/sepapa-shrine-zelda.yml) | Sepapa Shrine | 已补充 · 卡内 `[2]` · S40 · 在世帕帕神庙搭木筏过水，回程用倒转乾坤让木筏原路返回。途中点燃火把，再点亮门边两座灯台。 |
| 2026-12-08 | [serenade-to-kaysa-zelda](../entries/serenade-to-kaysa-zelda.yml) | Serenade to Kaysa | 已补充 · 卡内 `[2]` · S05 · 在平原外围的驿站找回吹笛手后，补好大轮车，载着乐团沿破损的路上坡去见西莎。 |
| 2026-12-08 | [serenade-to-mija-zelda](../entries/serenade-to-mija-zelda.yml) | Serenade to Mija | 已补充 · 卡内 `[2]` · S05 · 找回圆号手后，在雪原驿站给乐团的车加上车顶，再拉着他们穿过雪地去见弥佳。 |
| 2026-12-08 | [serve-as-general](../entries/serve-as-general.yml) | serve as | 已补充 · 卡内 `[2]` · S03 · 风之神殿一层右侧的拉杆断了。用究极手把冰柱装到底座上充当把手，扳动它就能开门。 |
| 2026-12-08 | [shield-guard-equipment](../entries/shield-guard-equipment.yml) | Shield Guard | 已补充 · 卡内 `[3]` · S68 · 在物品栏比较锅盖和生锈的盾，前者的盾防御力为 1，后者为 3。这个数字表示防御力，不能当成剩余耐久。 |
| 2026-12-08 | [shine-communication](../entries/shine-communication.yml) | shine | 已补充 · 卡内 `[1]` · S02 · 从死亡之山降到地底时，先找发黄光的破魔之根。调查后周围会亮起来，附近也能找到阿沅。 |
| 2026-12-08 | [slab-motion](../entries/slab-motion.yml) | slab | 已补充 · 卡内 `[1]` · S01 · 在火之神殿用水龙头冷却熔岩，再用究极手把生成的石板连成桥。 |
| 2026-12-08 | [solidify-motion](../entries/solidify-motion.yml) | solidify | 已补充 · 卡内 `[1]` · S01 · 用水龙头往火之神殿的熔岩上喷水，熔岩会凝固成能踩上去的石板。 |
| 2026-12-08 | [soul-trading](../entries/soul-trading.yml) | soul | 已补充 · 卡内 `[1]` · S08 · 把地底拾到的魄交给监视堡垒的魔人像，它会解释自己把迷失的灵魂送回了彼岸，并开始接受交易。 |
| 2026-12-08 | [stable-trotters-zelda](../entries/stable-trotters-zelda.yml) | Stable Trotters | 已补充 · 卡内 `[2]` · S05 · 森林驿站的乐手需要搭车去演奏。修好车轮并用马把他们送到泉边，就能开启防具强化。 |
| 2026-12-08 | [stage-communication](../entries/stage-communication.yml) | stage | 已补充 · 卡内 `[1]` · S61 · 在森林驿站外的舞台找米洛央和碧欧兰，了解他们的马车乌玛纳利号为什么坏了。接下报社调查后再来交谈，就能接到修车送乐手的委托。 |
| 2026-12-08 | [stage-motion](../entries/stage-motion.yml) | stage | 已补充 · 卡内 `[1]` · S35 · 在欧亚米欧神庙摘下树上的火焰果，投向高台上的魔像。第一次命中后，第二轮要瞄准移动中的目标。 |
| 2026-12-08 | [stanza-communication](../entries/stanza-communication.yml) | stanza | 暂缓 · 尚未核对分节的原诗与解谜提示，需本作分节文本。 |
| 2026-12-08 | [steward-construct-zelda](../entries/steward-construct-zelda.yml) | Steward Construct | 已补充 · 卡内 `[3]` · S53 · 打败地底神殿附近的可盖大人后，和管家魔像交谈，可以拿到设计图石板。 |
| 2026-12-08 | [sturdy-thick-stick-zelda](../entries/sturdy-thick-stick-zelda.yml) | Sturdy Thick Stick | 已补充 · 卡内 `[3]` · S69 · 在物品栏看到 Sturdy Thick Stick 时，留意说明里的高耐久。外观看似普通，却比外形给人的印象更耐用。 |
| 2026-12-08 | [substitution-engineering](../entries/substitution-engineering.yml) | substitution | 已补充 · 卡内 `[1]` · S03 · 在风之神殿塌顶房间上方，把石板接在垂下的杆上当叶片。让丘栗吹动它，趁轴还在转时穿过门。 |
| 2026-12-08 | [sunset-firefly-zelda](../entries/sunset-firefly-zelda.yml) | Sunset Firefly | 已补充 · 卡内 `[3]` · S14 · 帮菲伊收集十只静静萤火虫，再在夜里带女孩去见他，就能看到发光的树。 |
| 2026-12-08 | [sunset-music](../entries/sunset-music.yml) | sunset | 已补充 · 卡内 `[1]` · S14 · 接到菲伊的委托后，等日落入夜再去北边的树林。沿路看到绿色光点时，蹲下慢慢靠近就能捉萤火虫。 |
| 2026-12-08 | [tame-travel](../entries/tame-travel.yml) | tame | 已补充 · 卡内 `[1]` · S07 · 从野马身后潜行靠近，骑上后连续按 L 安抚，同时留意精力。 |
| 2026-12-08 | [temporary-general](../entries/temporary-general.yml) | temporary | 已补充 · 卡内 `[1]` · S07 · 对首领波克布林使用混乱花，它会暂时攻击自己的部下。趁这段时间重新拉开距离。 |
| 2026-12-08 | [the-flute-player-s-plan-zelda](../entries/the-flute-player-s-plan-zelda.yml) | The Flute Player's Plan | 已补充 · 卡内 `[3]` · S14 · 帮菲伊收集十只静静萤火虫，再在夜里带女孩去见他，就能看到发光的树。 |
| 2026-12-08 | [the-hornist-s-dramatic-escape-zelda](../entries/the-hornist-s-dramatic-escape-zelda.yml) | The Hornist's Dramatic Escape | 已补充 · 卡内 `[3]` · S15 · 余福尔连人带车困在坑里。给车顶装上带火源的热气球，车尾装风扇，请他上车后一起升出坑。 |
| 2026-12-08 | [the-hunt-for-bubbul-gems-zelda](../entries/the-hunt-for-bubbul-gems-zelda.yml) | The Hunt for Bubbul Gems! | 已补充 · 卡内 `[2]` · S19 · 在鲁皮湖洞口附近找气球车，和吉尔顿、柯尔天交谈，就能接到寻找遗失物的任务。 |
| 2026-12-08 | [the-search-for-koltin-zelda](../entries/the-search-for-koltin-zelda.yml) | The Search for Koltin | 已补充 · 卡内 `[2]` · S19 · 完成第一次交换后，可以去一始村找吉尔顿打听弟弟的行踪。夜里再找柯尔天的气球摊。 |
| 2026-12-08 | [threshold-general](../entries/threshold-general.yml) | threshold | 已补充 · 卡内 `[1]` · S18 · 累计 3 点可领牵引挽具，累计 5 点可领马神大人的布料。查账本就能知道离下一档还差多少。 |
| 2026-12-08 | [tier-communication](../entries/tier-communication.yml) | tier | 已补充 · 卡内 `[1]` · S05 · 先从森林驿站送乐团去为蒂拉演奏，开启防具强化。之后每唤醒一位大妖精就能再提升一档。 |
| 2026-12-08 | [tow-travel](../entries/tow-travel.yml) | tow | 已补充 · 卡内 `[1]` · S05 · 在森林驿站修好车轮，把车辕接到马的牵引挽具上。等乐团上车再拉到大妖精泉。 |
| 2026-12-08 | [towing-harness-zelda](../entries/towing-harness-zelda.yml) | Towing Harness | 已补充 · 卡内 `[2]` · S07 · 在驿站累积至少三点后就能领取牵引挽具，用它把车连到马上。 |
| 2026-12-08 | [tracking-interface](../entries/tracking-interface.yml) | tracking | 已补充 · 卡内 `[1]` · S57 · 解锁足迹模式后，在地图上调出走过的路线，就能循着记录回找刚才经过的地点。 |

### C05 · 10 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [transport-travel](../entries/transport-travel.yml) | transport | 已补充 · 卡内 `[1]` · S15 · 在圆号手的脱困任务里，要把人和车一起运出坑。先把热气球装在火源上方，再让他上车。 |
| 2026-12-08 | [travel-medallion-zelda](../entries/travel-medallion-zelda.yml) | Travel Medallion | 已补充 · 卡内 `[2]` · S39 · 解锁传送标记器后，从重要物品中选择它并放在脚下。以后可以从地图传送回这个位置。 |
| 2026-12-08 | [troupe-music](../entries/troupe-music.yml) | troupe | 已补充 · 卡内 `[1]` · S05 · 森林驿站的乐手需要搭车去演奏。修好车轮并用马把他们送到泉边，就能开启防具强化。 |
| 2026-12-08 | [tunic-of-the-depths-zelda](../entries/tunic-of-the-depths-zelda.yml) | Tunic of the Depths | 已补充 · 卡内 `[3]` · S08 · 找到第二座魔人像后，交易列表会增加暗黑服，可用 150 个魄兑换。 |
| 2026-12-08 | [uphill-travel](../entries/uphill-travel.yml) | uphill | 已补充 · 卡内 `[1]` · S02 · 乘矿车上坡时留意电量。风扇停转后车可能往回滑，等电量恢复再启动。 |
| 2026-12-08 | [upstream-motion](../entries/upstream-motion.yml) | upstream | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S109 · 从 Ralis Channel 搬运水晶时，沿水流的反方向往上游走。把水晶献到目的地，就能进入神庙。 |
| 2026-12-08 | [violinist-music](../entries/violinist-music.yml) | violinist | 已补充 · 卡内 `[1]` · S61 · 把乐手送到大妖精泉后，米洛央负责指挥，碧欧兰拉小提琴。听到演奏，大妖精就会现身。 |
| 2026-12-08 | [violynne-zelda](../entries/violynne-zelda.yml) | Violynne | 已补充 · 卡内 `[3]` · S61 · 把乐手送到大妖精泉后，米洛央负责指挥，碧欧兰拉小提琴。听到演奏，大妖精就会现身。 |
| 2026-12-08 | [wagon-travel](../entries/wagon-travel.yml) | wagon | 已补充 · 卡内 `[1]` · S05 · 在森林驿站修好车轮，把车辕接到马的牵引挽具上。等乐团上车再拉到大妖精泉。 |
| 2026-12-08 | [yamiyo-shrine-zelda](../entries/yamiyo-shrine-zelda.yml) | Yamiyo Shrine | 已补充 · 卡内 `[2]` · S35 · 在欧亚米欧神庙摘下树上的火焰果，投向高台上的魔像。第一次命中后，第二轮要瞄准移动中的目标。 |

## Batch D

### D01 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [a-deal-with-the-statue-zelda](../entries/a-deal-with-the-statue-zelda.yml) | A Deal With the Statue | 已补充 · 卡内 `[3]` · S11 · 在监视堡垒地下进入王族的密道，和长角的恶魔像交谈。它取走一颗心后，再交谈就能取回。 |
| 2026-12-05 | [a-mystery-in-the-depths-zelda](../entries/a-mystery-in-the-depths-zelda.yml) | A Mystery in the Depths | 已补充 · 卡内 `[3]` · S10 · 看乔舒亚拼好的壁画，留意一尊尊雕像的朝向。沿这条线索寻找尽头的神殿状建筑，在里面调查绿色装置可获得蓝图能力。 |
| 2026-12-05 | [accessible-navigation](../entries/accessible-navigation.yml) | accessible | 已补充 · 卡内 `[1]` · S90 · 精力不够、到不了远处的平台时，可以先准备恢复精力的料理，途中补充精力再继续。 |
| 2026-12-05 | [aerial-navigation](../entries/aerial-navigation.yml) | aerial | 已补充 · 卡内 `[1]` · S03 · 从风暴上方往中央平静处俯冲，落到风之神殿甲板后调查终端，就能开通传送点。 |
| 2026-12-05 | [aid-zelda](../entries/aid-zelda.yml) | aid | 已补充 · 卡内 `[1]` · S50 · 用附近的建材撑住卡邦达手里的招牌，再请他松手。牌子不倒就能领奖，倒了还可以调整支撑再试。 |
| 2026-12-05 | [allocate-general](../entries/allocate-general.yml) | allocate | 已补充 · 卡内 `[1]` · S07 · 找伯库林扩充物品栏时，先看武器、弓、盾哪一栏最缺空位，再把克洛格的果实用在那一栏。 |
| 2026-12-05 | [allocation-general](../entries/allocation-general.yml) | allocation | 已补充 · 卡内 `[1]` · S07 · 找伯库林扩充物品栏时，先看武器、弓、盾哪一栏最缺空位，再把克洛格的果实用在那一栏。 |
| 2026-12-05 | [alternative-general](../entries/alternative-general.yml) | alternative | 已补充 · 卡内 `[1]` · S36 · 从海布拉山高处可以滑翔到茨茨齐齐雪原鸟望台。若从山下走，可以用木板接长悬着的断桥。 |
| 2026-12-05 | [angular-momentum-puzzle](../entries/angular-momentum-puzzle.yml) | angular momentum | 不适用 · 物理或几何概念，机关运动不足以证明具体受力或内部模型。可在有可复现实验时重审。 |
| 2026-12-05 | [archaeological-history](../entries/archaeological-history.yml) | archaeological | 已补充 · 卡内 `[1]` · S12 · 在监视堡垒调查刻有古代文字的石板，再到卡卡利科村找里德乌。接下来的考古调查要靠你拍下各地的碑文。 |
| 2026-12-05 | [archaeology-history](../entries/archaeology-history.yml) | archaeology | 已补充 · 卡内 `[1]` · S12 · 把空岛上刻有古文字的石碑拍下来，回卡卡利科村逐张给里德乌看。照片就是他研究古代遗物的记录。 |
| 2026-12-05 | [artifact-history](../entries/artifact-history.yml) | artifact | 已补充 · 卡内 `[2]` · S12 · 在监视堡垒找到从天空坠落的石板。上面刻着古代文字，和研究它的里德乌交谈就能接下调查。 |
| 2026-12-05 | [assembly-puzzle](../entries/assembly-puzzle.yml) | assembly | 已补充 · 卡内 `[2]` · S10 · 用究极手把轮子装回第一辆车，再用蓝图能力重复刚才的组装过程，把第二辆也修好。 |
| 2026-12-05 | [assignment-general](../entries/assignment-general.yml) | assignment | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-05 | [attribute-general](../entries/attribute-general.yml) | attribute | 已补充 · 卡内 `[1]` · S43 · 登记马匹时查看属性星级。想让马多冲刺几次，就重点比较精力那一项。 |
| 2026-12-05 | [barricade-navigation](../entries/barricade-navigation.yml) | barricade | 已补充 · 卡内 `[1]` · S36 · 从监视堡垒往南到海拉鲁平原鸟望台，沿外围东边的木楼梯上山，可以绕过木刺围栏到达塔门。 |
| 2026-12-05 | [baseball-puzzle](../entries/baseball-puzzle.yml) | baseball | 已补充 · 卡内 `[1]` · S25 · 马亚奇诺乌神庙的机关像打棒球。把长杆装到转轴上，等滚球靠近再敲开关，让杆挥动把球打向靶子。 |
| 2026-12-05 | [bat-puzzle](../entries/bat-puzzle.yml) | bat | 已补充 · 卡内 `[1]` · S25 · 在马亚奇诺乌神庙，把长杆装在旋转机关上当球棒。击打水晶开关让杆转半圈，把滚球打向靶子。没打中就再敲一次复位。 |
| 2026-12-05 | [battle-talus-game](../entries/battle-talus-game.yml) | Battle Talus | 已补充 · 卡内 `[2]` · S38 · 先击中岩家巨人的弱点，趁它倒下时跑到它下方，用通天术登上顶部。 |
| 2026-12-05 | [be-worth-doing-communication](../entries/be-worth-doing-communication.yml) | be worth doing | 已补充 · 卡内 `[2]` · S07 · 如果组合素材很珍贵，可以权衡拆分费用与素材价值。直接销毁会失去素材，去一始村付费拆分则能保住它。 |
| 2026-12-05 | [blood-moon-game](../entries/blood-moon-game.yml) | Blood Moon | 已补充 · 卡内 `[3]` · S42 · 血月出现后，先前打败的怪物会复活。再次经过清理过的营地时，先观察有没有敌人重新出现。 |
| 2026-12-05 | [blue-moblin-game](../entries/blue-moblin-game.yml) | Blue Moblin | 已补充 · 卡内 `[2]` · S66 · 打败蓝色莫力布林后，捡起它掉落的犄角。在材料栏查看这件素材，余料建造攻击力为 13。 |
| 2026-12-05 | [blue-moblin-horn-game](../entries/blue-moblin-horn-game.yml) | Blue Moblin Horn | 已补充 · 卡内 `[2]` · S66 · 打败蓝色莫力布林后，捡起它掉落的犄角。在材料栏查看这件素材，余料建造攻击力为 13。 |
| 2026-12-05 | [blueprint-exploration](../entries/blueprint-exploration.yml) | blueprint | 已补充 · 卡内 `[1]` · S10 · 获得蓝图能力后，先用究极手修好第一辆车，再用蓝图修第二辆。修好第二辆才会触发接下来的对话和战斗。 |
| 2026-12-05 | [bottleneck-general](../entries/bottleneck-general.yml) | bottleneck | 已补充 · 卡内 `[1]` · S90 · 精力不够、到不了远处的平台时，可以先准备恢复精力的料理，途中补充精力再继续。 |
| 2026-12-05 | [boundary-navigation](../entries/boundary-navigation.yml) | boundary | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S110 · 改建房屋时，以围绳为界。把不用的房间移到绳外，施工结束后就会有人收走。 |
| 2026-12-05 | [brute-force-puzzle](../entries/brute-force-puzzle.yml) | brute force | 已补充 · 卡内 `[1]` · S25 · 在马亚奇诺乌神庙，长杆装好后要看球的位置再敲开关。没打中就复位调整时机，光靠反复猛敲很难对准。 |
| 2026-12-05 | [building-block-zelda](../entries/building-block-zelda.yml) | building block | 已补充 · 卡内 `[1]` · S81 · 初始空岛遇到断桥时，可以用究极手把三根原木首尾相接，横跨断口铺出一条能走的路。 |
| 2026-12-05 | [bullseye-puzzle](../entries/bullseye-puzzle.yml) | bullseye | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S25 · 在 Mayachin Shrine 调整击球时机时，可以盯着左边靶子的中心判断球偏向哪边。没打中就再敲一下水晶复位。bullseye 指靶心，这里只把它当作瞄准的参照。 |
| 2026-12-05 | [cado-zelda](../entries/cado-zelda.yml) | Cado | 已补充 · 卡内 `[3]` · S13 · 在龙之泪任务中，跟着地图上的黄色标记滑翔到峡谷里的忘却神殿，进入上层找博嘉多交谈。 |
| 2026-12-05 | [camera-work-in-the-depths-zelda](../entries/camera-work-in-the-depths-zelda.yml) | Camera Work in the Depths | 已补充 · 卡内 `[6]` · S09 · 在地底与洛贝利交谈解锁照相机，把雕像拍进画面，确认保存后再回去交任务。 |
| 2026-12-05 | [camera-zelda](../entries/camera-zelda.yml) | Camera | 已补充 · 卡内 `[1]` · S09 · 在地底与洛贝利交谈解锁照相机，把雕像拍进画面，确认保存后再回去交任务。 |
| 2026-12-05 | [capacity-equipment](../entries/capacity-equipment.yml) | capacity | 已补充 · 卡内 `[1]` · S20 · 在初始空岛或监视堡垒北侧的电池制造点交出 100 个能源结晶，电池容量就会永久增加一格。 |
| 2026-12-05 | [catch-survival](../entries/catch-survival.yml) | catch | 已补充 · 卡内 `[1]` · S17 · 在利特村和报社之间的小岛池塘里捉一条精力鲈鱼，就能交给庚珂完成委托。池塘还结冰时先推进主线。 |
| 2026-12-05 | [cheese-game](../entries/cheese-game.yml) | cheese | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S111 · 在 Kadaunar Shrine，带着进神庙前就准备好的火箭盾，可以跳过大段熔岩路。玩家说 cheese 这道谜题，就是指这样取巧过关。 |
| 2026-12-05 | [chronological-history](../entries/chronological-history.yml) | chronological | 已补充 · 卡内 `[1]` · S88 · 想按故事时间顺序看龙之泪，先在忘却神殿深处记下墙上十一幅图的排列，再对照地面地图逐个找。探索时发现的顺序可能不同。 |
| 2026-12-05 | [chronological-order-history](../entries/chronological-order-history.yml) | chronological order | 已补充 · 卡内 `[3]` · S88 · 想按故事时间顺序看龙之泪，先在忘却神殿深处记下墙上十一幅图的排列，再对照地面地图逐个找。探索时发现的顺序可能不同。 |
| 2026-12-05 | [chronology-history](../entries/chronology-history.yml) | chronology | 已补充 · 卡内 `[1]` · S88 · 想按故事时间顺序看龙之泪，先在忘却神殿深处记下墙上十一幅图的排列，再对照地面地图逐个找。探索时发现的顺序可能不同。 |
| 2026-12-05 | [clockwise-puzzle](../entries/clockwise-puzzle.yml) | clockwise | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S112 · 在 Sikukuu Shrine 第二间，把右侧曲柄顺时针转几圈，再对大齿轮用倒转乾坤，搭齿轮上到出口。 |
| 2026-12-05 | [combat-readiness-equipment](../entries/combat-readiness-equipment.yml) | combat readiness | 已补充 · 卡内 `[2]` · S02 · 进阿沅队本部的高温洞穴前，先检查身上是否穿好了防火装备。只把防具放在物品栏里还不够。 |
| 2026-12-05 | [community-made-navigation](../entries/community-made-navigation.yml) | community-made | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [completion-general](../entries/completion-general.yml) | completion | 已补充 · 卡内 `[1]` · S23 · 把监视堡垒南口马厩屋顶缺的那块木板补好，等桂达完工后，就能在这里寄马。 |
| 2026-12-05 | [conditional-general](../entries/conditional-general.yml) | conditional | 已补充 · 卡内 `[2]` · S92 · 修利特村大桥有个前提。若监视堡垒的马厩分站还没修好，先修马厩，再请桂达去修桥。 |
| 2026-12-05 | [constraint-general](../entries/constraint-general.yml) | constraint | 已补充 · 卡内 `[1]` · S86 · 同一类袋子每次只多一格，头三次却分别要 1、2、3 颗果实。手头果实有限时，先比较不同袋子下一格的价格。 |
| 2026-12-05 | [contact-surface-general](../entries/contact-surface-general.yml) | contact surface | 不适用 · 物理或几何概念，机关运动不足以证明具体受力或内部模型。可在有可复现实验时重审。 |
| 2026-12-05 | [conventional-general](../entries/conventional-general.yml) | conventional | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [conveyor-belt-puzzle](../entries/conveyor-belt-puzzle.yml) | conveyor belt | 已补充 · 卡内 `[1]` · S32 · 在斯斯亚伊神庙，把平台缺的两个轮子装好，站上车启动轮子，就能逆着传送带的方向到达对面。 |
| 2026-12-05 | [conveyor-puzzle](../entries/conveyor-puzzle.yml) | conveyor | 已补充 · 卡内 `[2]` · S32 · 在斯斯亚伊神庙，把平台缺的两个轮子装好，站上车启动轮子，就能逆着传送带的方向到达对面。 |
| 2026-12-05 | [cost-someone-something-communication](../entries/cost-someone-something-communication.yml) | cost someone something | 已补充 · 卡内 `[4]` · S11 · 在恶魔像处卖出一份容器得到 100 卢比，再花 120 卢比换回另一种。这样在心和精力之间调整一次净花费 20 卢比。 |
| 2026-12-05 | [counterclockwise-puzzle](../entries/counterclockwise-puzzle.yml) | counterclockwise | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S112 · 在 Sikukuu Shrine 第二间，把右侧曲柄逆时针转几圈，再对大齿轮用倒转乾坤。站进齿轮，就能下到放宝箱的那一层。 |

### D02 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [cross-section-general](../entries/cross-section-general.yml) | cross-section | 不适用 · 物理或几何概念，机关运动不足以证明具体受力或内部模型。可在有可复现实验时重审。 |
| 2026-12-05 | [crystal-switch-puzzle](../entries/crystal-switch-puzzle.yml) | crystal switch | 已补充 · 卡内 `[3]` · S25 · 在马亚奇诺乌神庙，把长杆装在旋转机关上当球棒。击打水晶开关让杆转半圈，把滚球打向靶子。没打中就再敲一次复位。 |
| 2026-12-05 | [cumulative-cost-equipment](../entries/cumulative-cost-equipment.yml) | cumulative cost | 已补充 · 卡内 `[3]` · S86 · 同一类袋子头三次扩充分别要 1、2、3 颗克洛格的果实。第三次单独要付 3 颗，前三次合计花 6 颗。 |
| 2026-12-05 | [cumulative-equipment](../entries/cumulative-equipment.yml) | cumulative | 已补充 · 卡内 `[1]` · S86 · 同一类袋子头三次扩充分别要 1、2、3 颗克洛格的果实。第三次单独要付 3 颗，前三次合计花 6 颗。 |
| 2026-12-05 | [cylinder-puzzle](../entries/cylinder-puzzle.yml) | cylinder | 已补充 · 卡内 `[1]` · S25 · 在马亚奇诺乌神庙，将两段圆柱形长杆装到转动机关上，延长击球的一端，等球滚近再启动。 |
| 2026-12-05 | [cylindrical-puzzle](../entries/cylindrical-puzzle.yml) | cylindrical | 已补充 · 卡内 `[1]` · S25 · 在马亚奇诺乌神庙，将两段圆柱形长杆装到转动机关上，延长击球的一端，等球滚近再启动。 |
| 2026-12-05 | [deal-exploration](../entries/deal-exploration.yml) | deal | 已补充 · 卡内 `[1]` · S11 · 在恶魔像处卖出一份容器得到 100 卢比，再花 120 卢比换回另一种。这样在心和精力之间调整一次净花费 20 卢比。 |
| 2026-12-05 | [decipher-history](../entries/decipher-history.yml) | decipher | 已补充 · 卡内 `[1]` · S12 · 里德乌会在卡卡利科村比对古文献来破译碑文。把拍好的石碑照片带给他，逐张出示就能推进调查。 |
| 2026-12-05 | [deliberate-general](../entries/deliberate-general.yml) | deliberate | 已补充 · 卡内 `[1]` · S33 · 在欧罗奇乌姆神庙通过第二组门、清掉魔像后，故意碰这里的激光，让地板打开。落到下层后再避开光束去拿小钥匙。 |
| 2026-12-05 | [deliberately-general](../entries/deliberately-general.yml) | deliberately | 已补充 · 卡内 `[1]` · S33 · 在欧罗奇乌姆神庙通过第二组门、清掉魔像后，故意碰这里的激光，让地板打开。落到下层后再避开光束去拿小钥匙。 |
| 2026-12-05 | [dependency-general](../entries/dependency-general.yml) | dependency | 已补充 · 卡内 `[2]` · S92 · 要请桂达去修利特村的桥，先把监视堡垒的马厩分站修完。若他还不能出发，就暂缓修桥，先回去补屋顶。 |
| 2026-12-05 | [deposit-terrain](../entries/deposit-terrain.yml) | deposit | 已补充 · 卡内 `[1]` · S49 · 打碎黑色矿床后，留意地上的闪光物。可能捡到琥珀、红宝石或燧石。 |
| 2026-12-05 | [dialogue-exploration](../entries/dialogue-exploration.yml) | dialogue | 已补充 · 卡内 `[1]` · S04 · 取回丘栗的弓、听完同伴的对话后，地图上会出现新的目标点。朝海布拉山山顶上方的标记走。 |
| 2026-12-05 | [diamond-shaped-puzzle](../entries/diamond-shaped-puzzle.yml) | diamond-shaped | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S113 · 在 Keys Born of Water 任务中，找魔像旁的三个菱形凹槽。把冰块融到合适的大小，逐个嵌进凹槽。 |
| 2026-12-05 | [diminishing-returns-general](../entries/diminishing-returns-general.yml) | diminishing returns | 已补充 · 卡内 `[1]` · S86 · 同一类袋子每次只多一格，头三次却分别要 1、2、3 颗果实。手头果实有限时，先比较不同袋子下一格的价格。 |
| 2026-12-05 | [disambiguate-general](../entries/disambiguate-general.yml) | disambiguate | 不适用 · 学习重点是用法、时间或抽象关系。出现能直接体现该义项的操作再审。 |
| 2026-12-05 | [documentation-history](../entries/documentation-history.yml) | documentation | 已补充 · 卡内 `[2]` · S12 · 拍好古代石碑后，回卡卡利科村把照片逐张给里德乌看。交齐十二份影像记录就能完成调查。 |
| 2026-12-05 | [eerie-exploration](../entries/eerie-exploration.yml) | eerie | 已补充 · 卡内 `[1]` · S24 · 在监视堡垒的避难壕听洁琳说起怪声后，从墙上开口进入通道，找到发声的雕像再回来报告。 |
| 2026-12-05 | [ekochiu-shrine-zelda](../entries/ekochiu-shrine-zelda.yml) | Ekochiu Shrine | 已补充 · 卡内 `[2]` · S27 · 在艾可奇乌神庙先踩按钮让方块沿轨道直线弹出。等它回来，站上去用倒转乾坤，就能搭到对面。 |
| 2026-12-05 | [eldin-canyon-skyview-tower-zelda](../entries/eldin-canyon-skyview-tower-zelda.yml) | Eldin Canyon Skyview Tower | 已补充 · 卡内 `[3]` · S36 · 奥尔汀峡谷鸟望台的门被堵住时，到塔东侧找刚掉落的碎石。站上去用倒转乾坤，就能从上方进塔。 |
| 2026-12-05 | [emergency-shelter-zelda](../entries/emergency-shelter-zelda.yml) | Emergency Shelter | 已补充 · 卡内 `[2]` · S24 · 在监视堡垒的避难壕听洁琳说起怪声后，从墙上开口进入通道，找到发声的雕像再回来报告。 |
| 2026-12-05 | [encampment-navigation](../entries/encampment-navigation.yml) | encampment | 已补充 · 卡内 `[1]` · S65 · 从海布拉山南岳的洞窟出来，往波克布林营地北边的山顶走。夏利巴山上那棵孤树就是找丘栗的地标。 |
| 2026-12-05 | [end-to-end-communication](../entries/end-to-end-communication.yml) | end to end | 已补充 · 卡内 `[2]` · S26 · 在马拉克古奇神庙，用究极手拉起断桥较长的一端，和另一端接在一起，就能走到对面。 |
| 2026-12-05 | [engrave-history](../entries/engrave-history.yml) | engrave | 已补充 · 卡内 `[1]` · S12 · 监视堡垒里有块从天空落下的石板。留意刻在石面上的古代文字，找旁边的里德乌交谈接任务。 |
| 2026-12-05 | [engraving-history](../entries/engraving-history.yml) | engraving | 已补充 · 卡内 `[1]` · S12 · 调查队要看的是石碑上的刻字。拍照时让刻字的一面入镜，再把照片带给里德乌。 |
| 2026-12-05 | [era-history](../entries/era-history.yml) | era | 已补充 · 卡内 `[1]` · S12 · 要追查古代海拉鲁留下的信息，可以从监视堡垒的石板入手，跟随里德乌的线索到卡卡利科村。 |
| 2026-12-05 | [essence-equipment](../entries/essence-equipment.yml) | essence | 已补充 · 卡内 `[2]` · S11 · 恶魔像说的 essence 可以对应心或精力。取回最初被拿走的心后，可以卖出一份，再加 20 卢比买回另一种。 |
| 2026-12-05 | [essential-general](../entries/essential-general.yml) | essential | 已补充 · 卡内 `[1]` · S76 · 利特村断桥旁的营火能帮你升空。把海拉鲁松果丢进火里，张开滑翔帆借风过桥，这条路线不必准备火箭盾。 |
| 2026-12-05 | [expand-equipment](../entries/expand-equipment.yml) | expand | 已补充 · 卡内 `[1]` · S07 · 帮完伯库林后，可以交出克洛格的果实，选择增加武器、弓或盾的携带栏位。 |
| 2026-12-05 | [expansion-equipment](../entries/expansion-equipment.yml) | expansion | 已补充 · 卡内 `[1]` · S07 · 帮完伯库林后，可以交出克洛格的果实，选择增加武器、弓或盾的携带栏位。 |
| 2026-12-05 | [exploit-game](../entries/exploit-game.yml) | exploit | 已补充 · 卡内 `[1]` · S38 · 趁岩家巨人倒下时，利用通天术从下方穿到它背上。这里借用的是正常的穿越机制。 |
| 2026-12-05 | [fast-travel-point-navigation](../entries/fast-travel-point-navigation.yml) | fast travel point | 已补充 · 卡内 `[4]` · S02 · 登上死亡之山后，可以先去轨道尽头附近的 Sitsum Shrine 开传送点，方便以后返回。 |
| 2026-12-05 | [feasibility-general](../entries/feasibility-general.yml) | feasibility | 已补充 · 卡内 `[1]` · S50 · 卡邦达松手时如果招牌倒了，可以调整支架后再请他试一次。能独自站稳就说明这个设计可行。 |
| 2026-12-05 | [feasible-general](../entries/feasible-general.yml) | feasible | 已补充 · 卡内 `[1]` · S50 · 可以把浮游石放在卡邦达的招牌下方支撑它。只要松手后牌子能立住，就不用搭复杂的架子。 |
| 2026-12-05 | [figure-something-out-communication](../entries/figure-something-out-communication.yml) | figure something out | 已补充 · 卡内 `[2]` · S64 · 在 Jiosin Shrine，先从墙洞正面看方块的投影。把它转到与洞口的 X 形重合，就能把它送到另一边。 |
| 2026-12-05 | [fin-survival](../entries/fin-survival.yml) | fin | 不适用 · 现有义项涉及形态、材料或声光性质。外形、音效或游戏命名无法证明，需明确的本作描述。 |
| 2026-12-05 | [flame-guard-terrain](../entries/flame-guard-terrain.yml) | Flame Guard | 已补充 · 卡内 `[3]` · S02 · 阿沅队本部旁的洞穴温度很高。进洞前穿上耐火石铠，利用防火效果通过。 |
| 2026-12-05 | [flameproof-terrain](../entries/flameproof-terrain.yml) | flameproof | 已补充 · 卡内 `[1]` · S83 · 把耐火蜥蜴和怪物素材一起煮成防火药，进火山高温区前喝下。它提供的是 Flame Guard，不能当成完全免疫火焰的效果。 |
| 2026-12-05 | [floor-switch-puzzle](../entries/floor-switch-puzzle.yml) | floor switch | 已补充 · 卡内 `[3]` · S25 · 踩下马亚奇诺乌神庙中央平台的地面开关，左边的墙会翻转，露出要击中的靶子。 |
| 2026-12-05 | [focus-on-doing-something-communication](../entries/focus-on-doing-something-communication.yml) | focus on doing something | 已补充 · 卡内 `[3]` · S07 · 想集中探索神庙时，用内置的地图图章记下沿途看到的神庙，之后可以按标记逐个回访。 |
| 2026-12-05 | [food-supply-survival](../entries/food-supply-survival.yml) | food supply | 已补充 · 卡内 `[2]` · S21 · 进寒冷地区前，可以把暖暖草果煮成料理。吃下去能暂时御寒。 |
| 2026-12-05 | [force-transmission-general](../entries/force-transmission-general.yml) | force transmission | 已补充 · 卡内 `[2]` · S03 · 在风之神殿地下一层，把冰柱横接在两组齿轮之间。转动的一端会带动原本静止的另一端，打开闸门。 |
| 2026-12-05 | [forgotten-history](../entries/forgotten-history.yml) | forgotten | 已补充 · 卡内 `[1]` · S13 · 在龙之泪任务中，跟着地图上的黄色标记滑翔到峡谷里的忘却神殿，进入上层找博嘉多交谈。 |
| 2026-12-05 | [friction-puzzle](../entries/friction-puzzle.yml) | friction | 已补充 · 卡内 `[1]` · S72 · 左纳乌台车的轮子摩擦小，但车本身不会主动前进。装上风扇，螺旋桨吹出的风就能推动车辆。 |
| 2026-12-05 | [gather-survival](../entries/gather-survival.yml) | gather | 已补充 · 卡内 `[1]` · S63 · 用究极手移动原木，碰落萨托利山果树上的苹果，再集中捡起地上的果子，省去逐棵爬树的工夫。 |
| 2026-12-05 | [get-back-on-track-communication](../entries/get-back-on-track-communication.yml) | get back on track | 已补充 · 卡内 `[3]` · S90 · 忘了任务进行到哪一步时，按减号打开菜单，再切换到冒险日志，先读当前任务的提示。仍然卡住再按任务名查攻略。 |
| 2026-12-05 | [get-past-communication](../entries/get-past-communication.yml) | get past | 已补充 · 卡内 `[3]` · S28 · 在萨喜罗瓦神庙，跳过低处光束，蹲下穿过较高的光束。遇到三道并排的光束就从右边台阶跳过去。 |
| 2026-12-05 | [gliding-range-navigation](../entries/gliding-range-navigation.yml) | gliding range | 已补充 · 卡内 `[2]` · S03 · 从天鸟船侧面滑到船底，回身寻找船体下方的小房间。滑翔距离不够时让丘栗送一阵风。 |
| 2026-12-05 | [great-fairy-tera-zelda](../entries/great-fairy-tera-zelda.yml) | Great Fairy Tera | 已补充 · 卡内 `[3]` · S05 · 先从森林驿站送乐团去为蒂拉演奏，开启防具强化。之后每唤醒一位大妖精就能再提升一档。 |
| 2026-12-05 | [great-fairy-zelda](../entries/great-fairy-zelda.yml) | Great Fairy | 已补充 · 卡内 `[3]` · S05 · 先从森林驿站送乐团去为蒂拉演奏，开启防具强化。之后每唤醒一位大妖精就能再提升一档。 |

### D03 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [hand-something-over-communication](../entries/hand-something-over-communication.yml) | hand something over | 已补充 · 卡内 `[2]` · S17 · 丘栗的主线结束后，庚珂想做鱼肉派。把一条精力鲈鱼交给她，得到的回礼是炖水果。 |
| 2026-12-05 | [harvest-survival](../entries/harvest-survival.yml) | harvest | 已补充 · 卡内 `[1]` · S63 · 用究极手移动原木，碰落萨托利山果树上的苹果，再集中捡起地上的果子，省去逐棵爬树的工夫。 |
| 2026-12-05 | [have-never-done-something-communication](../entries/have-never-done-something-communication.yml) | have never done something | 不适用 · 学习重点是用法、时间或抽象关系。出现能直接体现该义项的操作再审。 |
| 2026-12-05 | [have-something-left-communication](../entries/have-something-left-communication.yml) | have something left | 已补充 · 卡内 `[2]` · S86 · 只剩一颗克洛格的果实时，看看还有哪类袋子没扩过。各类第一次扩充只要一颗，第二次要两颗。 |
| 2026-12-05 | [horned-exploration](../entries/horned-exploration.yml) | horned | 已补充 · 卡内 `[1]` · S11 · 在监视堡垒地下进入王族的密道，和长角的恶魔像交谈。它取走一颗心后，再交谈就能取回。 |
| 2026-12-05 | [horned-statue-zelda](../entries/horned-statue-zelda.yml) | Horned Statue | 已补充 · 卡内 `[3]` · S11 · 在监视堡垒地下进入王族的密道，和长角的恶魔像交谈。它取走一颗心后，再交谈就能取回。 |
| 2026-12-05 | [hyrule-field-chasm-zelda](../entries/hyrule-field-chasm-zelda.yml) | Hyrule Field Chasm | 已补充 · 卡内 `[2]` · S09 · 从监视堡垒往南找到红色深穴。跳下去后在落地前打开滑翔帆，避免直接摔到地上。 |
| 2026-12-05 | [hyrule-field-skyview-tower-zelda](../entries/hyrule-field-skyview-tower-zelda.yml) | Hyrule Field Skyview Tower | 已补充 · 卡内 `[2]` · S36 · 从监视堡垒往南到海拉鲁平原鸟望台，沿外围东边的木楼梯上山，可以绕过木刺围栏到达塔门。 |
| 2026-12-05 | [iayusus-lightroot-zelda](../entries/iayusus-lightroot-zelda.yml) | Iayusus Lightroot | 已补充 · 卡内 `[3]` · S53 · 接下乔舒亚的地底调查后，传送到伊亚斯斯之根，沿附近雕像面朝的方向去找下一尊。 |
| 2026-12-05 | [illumination-exploration](../entries/illumination-exploration.yml) | illumination | 已补充 · 卡内 `[1]` · S09 · 在地底找到像发光蘑菇一样的树根，调查后能照亮周围，还会开启传送点。 |
| 2026-12-05 | [impractical-general](../entries/impractical-general.yml) | impractical | 已补充 · 卡内 `[1]` · S04 · 只靠滑翔帆够不到下一座浮岛时，别硬飞。先让丘栗向前送风，再借风滑过去。 |
| 2026-12-05 | [impracticality-general](../entries/impracticality-general.yml) | impracticality | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [in-parallel-communication](../entries/in-parallel-communication.yml) | in parallel | 已补充 · 卡内 `[2]` · S02 · 在鼓隆城东北口接下送人去总部的支线，让委托人先坐进矿车。去总部推进主线的途中就能顺便完成这趟护送。 |
| 2026-12-05 | [in-the-long-term-communication](../entries/in-the-long-term-communication.yml) | in the long term | 已补充 · 卡内 `[3]` · S07 · 物品栏经常装满时，找伯库林交出克洛格的果实，扩充常用的一栏，以后就能多带一件装备。 |
| 2026-12-05 | [incomplete-exploration](../entries/incomplete-exploration.yml) | incomplete | 已补充 · 卡内 `[1]` · S23 · 监视堡垒的马厩还没建好时，绕到背后看屋顶。用究极手把旁边的木板装进缺口，就能让桂达完工。 |
| 2026-12-05 | [incremental-cost-equipment](../entries/incremental-cost-equipment.yml) | incremental cost | 已补充 · 卡内 `[3]` · S86 · 同一类袋子头三次扩充分别要 1、2、3 颗克洛格的果实。第三次单独要付 3 颗，前三次合计花 6 颗。 |
| 2026-12-05 | [incremental-equipment](../entries/incremental-equipment.yml) | incremental | 已补充 · 卡内 `[1]` · S86 · 同一类袋子头三次扩充分别要 1、2、3 颗克洛格的果实。第三次单独要付 3 颗，前三次合计花 6 颗。 |
| 2026-12-05 | [independent-general](../entries/independent-general.yml) | independent | 已补充 · 卡内 `[1]` · S86 · 武器、弓和盾的扩充价格各自计算。果实不多时，某一栏再扩一格太贵，可以先查另外两栏。 |
| 2026-12-05 | [infeasible-general](../entries/infeasible-general.yml) | infeasible | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [inscription-history](../entries/inscription-history.yml) | inscription | 已补充 · 卡内 `[1]` · S12 · 在空岛找到石碑后，对准碑文拍照，回卡卡利科村交给里德乌。每张照片都要单独给他看。 |
| 2026-12-05 | [intended-general](../entries/intended-general.yml) | intended | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [interactive-map-navigation](../entries/interactive-map-navigation.yml) | interactive map | 已补充 · 卡内 `[3]` · S87 · 在攻略的交互地图里切到地底，找树根时对照地表神庙的位置。到了树根处调查，就能照亮周围。 |
| 2026-12-05 | [jerrin-zelda](../entries/jerrin-zelda.yml) | Jerrin | 已补充 · 卡内 `[3]` · S24 · 在监视堡垒的避难壕听洁琳说起怪声后，从墙上开口进入通道，找到发声的雕像再回来报告。 |
| 2026-12-05 | [jiosin-shrine-zelda](../entries/jiosin-shrine-zelda.yml) | Jiosin Shrine | 已补充 · 卡内 `[2]` · S64 · 在吉欧希尼欧神庙先看墙洞的轮廓，再旋转方块，让它从正面看呈相同的形状。穿过墙洞后还可以把它铺成桥。 |
| 2026-12-05 | [karson-zelda](../entries/karson-zelda.yml) | Karson | 已补充 · 卡内 `[1]` · S23 · 找到监视堡垒南边还没盖完的马厩，用究极手把木板补到屋顶。桂达会接手做完剩下的工程。 |
| 2026-12-05 | [leave-something-alone-communication](../entries/leave-something-alone-communication.yml) | leave something alone | 已补充 · 卡内 `[3]` · S63 · 在萨托利山采苹果时，有敌人会混在树丛里伪装成树。只想采果的话，可以不招惹它们，绕开继续捡。 |
| 2026-12-05 | [linear-motion-puzzle](../entries/linear-motion-puzzle.yml) | linear motion | 已补充 · 卡内 `[3]` · S27 · 在艾可奇乌神庙先踩按钮让方块沿轨道直线弹出。等它回来，站上去用倒转乾坤，就能搭到对面。 |
| 2026-12-05 | [linear-puzzle](../entries/linear-puzzle.yml) | linear | 已补充 · 卡内 `[1]` · S53 · 从伊亚斯斯之根附近出发，沿一排雕像依次前进。每尊都朝向下一尊，沿线就能找到废矿。 |
| 2026-12-05 | [loadout-equipment](../entries/loadout-equipment.yml) | loadout | 已补充 · 卡内 `[2]` · S02 · 进阿沅队本部的高温洞穴前，先检查身上是否穿好了防火装备。只把防具放在物品栏里还不够。 |
| 2026-12-05 | [log-puzzle](../entries/log-puzzle.yml) | log | 已补充 · 卡内 `[1]` · S30 · 在欧修扎恩乌神庙，把长原木接到墙上的滑块，再装上火箭。启动后滑块会带着原木冲向靶子。 |
| 2026-12-05 | [low-value-game](../entries/low-value-game.yml) | low-value | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [make-contact-with-communication](../entries/make-contact-with-communication.yml) | make contact with | 已补充 · 卡内 `[2]` · S80 · 在 Kiuyoyou Shrine 让冰块短暂接触火焰，缩小到能放进对面的按钮槽就移开，压下按钮开门。 |
| 2026-12-05 | [mallet-puzzle](../entries/mallet-puzzle.yml) | mallet | 已补充 · 卡内 `[1]` · S30 · 在欧修扎恩乌神庙的第二个靶子旁，把原木接到齿轮上。火箭带动齿轮旋转时，长木就像大槌一样敲中靶子。 |
| 2026-12-05 | [marakuguc-shrine-zelda](../entries/marakuguc-shrine-zelda.yml) | Marakuguc Shrine | 已补充 · 卡内 `[2]` · S26 · 在马拉克古奇神庙，用究极手拉起断桥较长的一端，和另一端接在一起，就能走到对面。 |
| 2026-12-05 | [mayachin-shrine-zelda](../entries/mayachin-shrine-zelda.yml) | Mayachin Shrine | 已补充 · 卡内 `[2]` · S25 · 在马亚奇诺乌神庙，把长杆装在旋转机关上当球棒。击打水晶开关让杆转半圈，把滚球打向靶子。没打中就再敲一次复位。 |
| 2026-12-05 | [mayausiy-shrine-zelda](../entries/mayausiy-shrine-zelda.yml) | Mayausiy Shrine | 已补充 · 卡内 `[2]` · S31 · 走到忘却神殿后部，穿过墙洞，从突出的平台向下看，就能滑翔到马亚乌希尤神庙。 |
| 2026-12-05 | [meet-the-requirements-communication](../entries/meet-the-requirements-communication.yml) | meet the requirements | 已补充 · 卡内 `[2]` · S57 · 完成哈特诺村研究所任务后，找洛贝利询问足迹模式。收集至少十五座神庙的数据后就能解锁，在地图上回看走过的路线。 |
| 2026-12-05 | [messages-from-an-ancient-era-zelda](../entries/messages-from-an-ancient-era-zelda.yml) | Messages from an Ancient Era | 已补充 · 卡内 `[3]` · S12 · 在监视堡垒找到刻有古代文字的石板，和里德乌交谈，再去卡卡利科村的调查队据点找他，继续解读碑文。 |
| 2026-12-05 | [mini-stable-zelda](../entries/mini-stable-zelda.yml) | Mini Stable | 已补充 · 卡内 `[2]` · S23 · 在监视堡垒南口接下修马厩的委托，用究极手转动地上的木板，嵌进屋顶缺口。修好后就能寄马。 |
| 2026-12-05 | [moragia-zelda](../entries/moragia-zelda.yml) | Moragia | 已补充 · 卡内 `[1]` · S02 · 在死亡之山顶驾驶带风扇的翼靠近伊尔巴基亚，让阿沅撞中三个头各一次即可取胜。 |
| 2026-12-05 | [mural-history](../entries/mural-history.yml) | mural | 已补充 · 卡内 `[1]` · S10 · 看乔舒亚拼好的壁画，留意一尊尊雕像的朝向。沿这条线索寻找尽头的神殿状建筑，在里面调查绿色装置可获得蓝图能力。 |
| 2026-12-05 | [nisoij-lightroot-zelda](../entries/nisoij-lightroot-zelda.yml) | Nisoij Lightroot | 已补充 · 卡内 `[3]` · S60 · 从海拉鲁平原的深穴落到地底后，往南找欧尼希欧吉之根。旁边桌上可以读到洛贝利留下的黑暗警告。 |
| 2026-12-05 | [north-tabantha-snowfield-zelda](../entries/north-tabantha-snowfield-zelda.yml) | North Tabantha Snowfield | 已补充 · 卡内 `[3]` · S82 · 从雪原驿站往北，经过冰雪古栗欧克所在的区域，在北塔邦挞雪原找到黄金马。驯服后骑回驿站交任务。 |
| 2026-12-05 | [npc-exploration](../entries/npc-exploration.yml) | NPC | 已补充 · 卡内 `[1]` · S04 · 找丘栗时，沿山路寻找洞口的大篝火。进洞向里面的人打听，就能知道丘栗往洞穴深处去了。 |
| 2026-12-05 | [on-foot-navigation](../entries/on-foot-navigation.yml) | on foot | 已补充 · 卡内 `[2]` · S02 · 从鼓隆城到阿沅队本部可以步行前往，沿路绕开怪物即可，不必等矿车。 |
| 2026-12-05 | [on-my-own-communication](../entries/on-my-own-communication.yml) | on my own | 已补充 · 卡内 `[2]` · S90 · 想自己解谜又忘了线索时，按减号打开菜单，再切换到冒险日志。先看任务给的提示，再决定是否查攻略。 |
| 2026-12-05 | [ongoing-general](../entries/ongoing-general.yml) | ongoing | 已补充 · 卡内 `[1]` · S90 · 忘了任务进行到哪一步时，按减号打开菜单，再切换到冒险日志，先读当前任务的提示。仍然卡住再按任务名查攻略。 |
| 2026-12-05 | [opportunity-cost-general](../entries/opportunity-cost-general.yml) | opportunity cost | 已补充 · 卡内 `[1]` · S07 · 如果组合素材很珍贵，可以权衡拆分费用与素材价值。直接销毁会失去素材，去一始村付费拆分则能保住它。 |
| 2026-12-05 | [orchard-survival](../entries/orchard-survival.yml) | orchard | 已补充 · 卡内 `[1]` · S63 · 到萨托利山的 Sonapan Shrine 前找大片苹果树。先开启神庙传送点，下次缺食材就能直接回来补给。 |
| 2026-12-05 | [ore-terrain](../entries/ore-terrain.yml) | ore | 已补充 · 卡内 `[1]` · S49 · 打碎黑色矿床后，留意地上的闪光物。可能捡到琥珀、红宝石或燧石。 |

### D04 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [orochium-shrine-zelda](../entries/orochium-shrine-zelda.yml) | Orochium Shrine | 已补充 · 卡内 `[2]` · S33 · 在欧罗奇乌姆神庙通过第二组门、清掉魔像后，故意碰这里的激光，让地板打开。落到下层后再避开光束去拿小钥匙。 |
| 2026-12-05 | [oshozan-u-shrine-zelda](../entries/oshozan-u-shrine-zelda.yml) | Oshozan-u Shrine | 已补充 · 卡内 `[2]` · S30 · 在欧修扎恩乌神庙，把长原木接到墙上的滑块，再装上火箭。启动后滑块会带着原木冲向靶子。 |
| 2026-12-05 | [outskirts-navigation](../entries/outskirts-navigation.yml) | outskirts | 已补充 · 卡内 `[2]` · S36 · 从监视堡垒往南到海拉鲁平原鸟望台，沿外围东边的木楼梯上山，可以绕过木刺围栏到达塔门。 |
| 2026-12-05 | [overestimate-general](../entries/overestimate-general.yml) | overestimate | 已补充 · 卡内 `[1]` · S04 · 如果估计滑不到下一座浮岛，先让丘栗送风，再开伞乘风飞过去。 |
| 2026-12-05 | [overhang-puzzle](../entries/overhang-puzzle.yml) | overhang | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S114 · 攀岩时先抬头看岩壁。遇到向外翻出的悬岩就绕开，继续往悬岩底面爬会抓不住而掉下去。 |
| 2026-12-05 | [parallel-general](../entries/parallel-general.yml) | parallel | 已补充 · 卡内 `[1]` · S02 · 去阿沅队本部的主线和矿车护送支线可以一起推进。请委托人上车，走鼓隆城东北口的左轨到总部。 |
| 2026-12-05 | [particularly-general](../entries/particularly-general.yml) | particularly | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [pathway-zelda](../entries/pathway-zelda.yml) | pathway | 已补充 · 卡内 `[1]` · S81 · 初始空岛遇到断桥时，可以用究极手把三根原木首尾相接，横跨断口铺出一条能走的路。 |
| 2026-12-05 | [photograph-history](../entries/photograph-history.yml) | photograph | 已补充 · 卡内 `[1]` · S09 · 在地底与洛贝利交谈解锁照相机，把雕像拍进画面，确认保存后再回去交任务。 |
| 2026-12-05 | [photography-history](../entries/photography-history.yml) | photography | 已补充 · 卡内 `[1]` · S22 · 拍下十二块古代石碑，给里德乌看完全部照片，就能领到左纳乌调查队的布料。 |
| 2026-12-05 | [pinpoint-navigation](../entries/pinpoint-navigation.yml) | pinpoint | 已补充 · 卡内 `[1]` · S07 · 路上偶然发现想回头探索的地点，就用望远镜对准它按 A。地图上会留下图钉，方便折返。 |
| 2026-12-05 | [pitch-dark-exploration](../entries/pitch-dark-exploration.yml) | pitch-dark | 已补充 · 卡内 `[2]` · S09 · 从监视堡垒往南找到红色深穴。跳下去后在落地前打开滑翔帆，避免直接摔到地上。 |
| 2026-12-05 | [pivot-puzzle](../entries/pivot-puzzle.yml) | pivot | 已补充 · 卡内 `[1]` · S25 · 在马亚奇诺乌神庙，把长杆装在旋转机关上当球棒。击打水晶开关让杆转半圈，把滚球打向靶子。没打中就再敲一次复位。 |
| 2026-12-05 | [plank-exploration](../entries/plank-exploration.yml) | plank | 已补充 · 卡内 `[1]` · S23 · 在监视堡垒未完工的马厩旁找地上的木板，转到和屋顶缺口相同的角度，再把它装上去。 |
| 2026-12-05 | [pole-puzzle](../entries/pole-puzzle.yml) | pole | 已补充 · 卡内 `[1]` · S25 · 在马亚奇诺乌神庙，将两段圆柱形长杆装到转动机关上，延长击球的一端，等球滚近再启动。 |
| 2026-12-05 | [postpone-general](../entries/postpone-general.yml) | postpone | 已补充 · 卡内 `[1]` · S92 · 要请桂达去修利特村的桥，先把监视堡垒的马厩分站修完。若他还不能出发，就暂缓修桥，先回去补屋顶。 |
| 2026-12-05 | [practical-general](../entries/practical-general.yml) | practical | 已补充 · 卡内 `[1]` · S50 · 可以把浮游石放在卡邦达的招牌下方支撑它。只要松手后牌子能立住，就不用搭复杂的架子。 |
| 2026-12-05 | [practicality-general](../entries/practicality-general.yml) | practicality | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [prerequisite-general](../entries/prerequisite-general.yml) | prerequisite | 已补充 · 卡内 `[1]` · S05 · 想让乐团为第一位大妖精演奏，先到白诘报社接下调查。无需先做完所有报道。 |
| 2026-12-05 | [present-perfect-communication](../entries/present-perfect-communication.yml) | present perfect | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-05 | [prioritize-general](../entries/prioritize-general.yml) | prioritize | 已补充 · 卡内 `[1]` · S02 · 进阿沅队本部的高温洞穴前，先检查身上是否穿好了防火装备。只把防具放在物品栏里还不够。 |
| 2026-12-05 | [priority-general](../entries/priority-general.yml) | priority | 已补充 · 卡内 `[1]` · S02 · 进阿沅队本部的高温洞穴前，先检查身上是否穿好了防火装备。只把防具放在物品栏里还不够。 |
| 2026-12-05 | [proceed-with-communication](../entries/proceed-with-communication.yml) | proceed with | 已补充 · 卡内 `[2]` · S90 · 忘了任务进行到哪一步时，按减号打开菜单，再切换到冒险日志，先读当前任务的提示。仍然卡住再按任务名查攻略。 |
| 2026-12-05 | [projection-general](../entries/projection-general.yml) | projection | 已补充 · 卡内 `[2]` · S64 · 在 Jiosin Shrine，先从墙洞正面看方块的投影。把它转到与洞口的 X 形重合，就能把它送到另一边。 |
| 2026-12-05 | [proofread-general](../entries/proofread-general.yml) | proofread | 不适用 · 工作、专业语境或语法例句。仅在游戏中有同义的实际步骤时重审。 |
| 2026-12-05 | [put-something-on-hold-communication](../entries/put-something-on-hold-communication.yml) | put something on hold | 已补充 · 卡内 `[2]` · S92 · 要请桂达去修利特村的桥，先把监视堡垒的马厩分站修完。若他还不能出发，就暂缓修桥，先回去补屋顶。 |
| 2026-12-05 | [quest-objective-exploration](../entries/quest-objective-exploration.yml) | quest objective | 已补充 · 卡内 `[3]` · S10 · 打败可盖大人后，别漏掉回监视堡垒向乔舒亚报告这一步。她会给你热气球的设计图石板。 |
| 2026-12-05 | [quest-state-exploration](../entries/quest-state-exploration.yml) | quest state | 已补充 · 卡内 `[3]` · S10 · 获得蓝图能力后，先用究极手修好第一辆车，再用蓝图修第二辆。修好第二辆才会触发接下来的对话和战斗。 |
| 2026-12-05 | [reallocate-general](../entries/reallocate-general.yml) | reallocate | 已补充 · 卡内 `[1]` · S11 · 在恶魔像处卖出一份容器得到 100 卢比，再花 120 卢比换回另一种。这样在心和精力之间调整一次净花费 20 卢比。 |
| 2026-12-05 | [reassemble-puzzle](../entries/reassemble-puzzle.yml) | reassemble | 已补充 · 卡内 `[1]` · S01 · 火之神殿通往五层的路上，用究极手把断桥重新接好，就能让阿沅沿桥冲向上方的红岩。 |
| 2026-12-05 | [recurring-general](../entries/recurring-general.yml) | recurring | 已补充 · 卡内 `[1]` · S42 · 血月出现后，先前打败的怪物会复活。再次经过清理过的营地时，先观察有没有敌人重新出现。 |
| 2026-12-05 | [redeem-equipment](../entries/redeem-equipment.yml) | redeem | 已补充 · 卡内 `[1]` · S18 · 到驿站柜台右侧调查账本，点数足够时选择领奖，还能查下一个奖励差多少点。 |
| 2026-12-05 | [renewable-resource-survival](../entries/renewable-resource-survival.yml) | renewable resource | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S115 · 收完 Uma 田里的第一茬作物，再找她谈谈，还能换种别的作物。这块田能反复提供收成，可以用来理解 renewable resource。 |
| 2026-12-05 | [renewable-survival](../entries/renewable-survival.yml) | renewable | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S116 · 在 Uma 的田里等作物长成再收获，收完还可以找她轮种。renewable 强调下一茬还能长出来。 |
| 2026-12-05 | [replenishable-general](../entries/replenishable-general.yml) | replenishable | 已补充 · 卡内 `[2]` · S08 · 混乱花用完后，既可以在地底重新采集，也能找魔人像用魄换取。想攒魄买防具时可以优先自己找。 |
| 2026-12-05 | [replenishment-survival](../entries/replenishment-survival.yml) | replenishment | 已补充 · 卡内 `[1]` · S90 · 精力不够、到不了远处的平台时，可以先准备恢复精力的料理，途中补充精力再继续。 |
| 2026-12-05 | [replicate-puzzle](../entries/replicate-puzzle.yml) | replicate | 已补充 · 卡内 `[1]` · S10 · 用究极手把轮子装回第一辆车，再用蓝图能力重复刚才的组装过程，把第二辆也修好。 |
| 2026-12-05 | [report-back-to-communication](../entries/report-back-to-communication.yml) | report back to | 已补充 · 卡内 `[2]` · S09 · 拍好地底的雕像后，可以传送回监视堡垒找乔舒亚和洛贝利汇报，领取五个左纳尼乌姆。 |
| 2026-12-05 | [resource-allocation-equipment](../entries/resource-allocation-equipment.yml) | resource allocation | 已补充 · 卡内 `[2]` · S07 · 找伯库林扩充物品栏时，先看武器、弓、盾哪一栏最缺空位，再把克洛格的果实用在那一栏。 |
| 2026-12-05 | [resource-efficiency-survival](../entries/resource-efficiency-survival.yml) | resource efficiency | 已补充 · 卡内 `[3]` · S63 · 用究极手移动原木，碰落萨托利山果树上的苹果，再集中捡起地上的果子，省去逐棵爬树的工夫。 |
| 2026-12-05 | [resource-farming-survival](../entries/resource-farming-survival.yml) | resource farming | 已补充 · 卡内 `[3]` · S63 · 用究极手移动原木，碰落萨托利山果树上的苹果，再集中捡起地上的果子，省去逐棵爬树的工夫。 |
| 2026-12-05 | [resource-gathering-survival](../entries/resource-gathering-survival.yml) | resource gathering | 已补充 · 卡内 `[3]` · S63 · 用究极手移动原木，碰落萨托利山果树上的苹果，再集中捡起地上的果子，省去逐棵爬树的工夫。 |
| 2026-12-05 | [respec-equipment](../entries/respec-equipment.yml) | respec | 已补充 · 卡内 `[2]` · S11 · 在恶魔像处卖出一份容器得到 100 卢比，再花 120 卢比换回另一种。这样在心和精力之间调整一次净花费 20 卢比。 |
| 2026-12-05 | [rise-and-fall-zelda](../entries/rise-and-fall-zelda.yml) | rise and fall | 已补充 · 卡内 `[3]` · S27 · 在艾可奇乌神庙等方块从高处落入水中，爬上方块再用倒转乾坤，就能随它升回高台。 |
| 2026-12-05 | [rist-peninsula-zelda](../entries/rist-peninsula-zelda.yml) | Rist Peninsula | 已补充 · 卡内 `[2]` · S62 · 找齐地上图画中的龙之泪后，再到马秋兹半岛调查最后落下的那滴泪，就能看到第十七段回忆。 |
| 2026-12-05 | [roof-exploration](../entries/roof-exploration.yml) | roof | 已补充 · 卡内 `[1]` · S05 · 找回圆号手后，在雪原驿站给乐团的车加上车顶，再拉着他们穿过雪地去见弥佳。 |
| 2026-12-05 | [rotation-axis-puzzle](../entries/rotation-axis-puzzle.yml) | rotation axis | 已补充 · 卡内 `[2]` · S03 · 在风之神殿塌顶房间上方，把石板接在垂下的杆上当叶片。让丘栗吹动它，趁轴还在转时穿过门。 |
| 2026-12-05 | [rotational-motion-puzzle](../entries/rotational-motion-puzzle.yml) | rotational motion | 已补充 · 卡内 `[2]` · S25 · 在马亚奇诺乌神庙敲水晶开关，转轴会带着长杆转半圈。等球滚近再敲，让杆把球击向靶子。 |
| 2026-12-05 | [rotational-puzzle](../entries/rotational-puzzle.yml) | rotational | 已补充 · 卡内 `[1]` · S03 · 在风之神殿塌顶房间上方，用究极手转动顶部的杆，再用倒转乾坤延续旋转，趁门开着通过。 |
| 2026-12-05 | [royal-hidden-passage-zelda](../entries/royal-hidden-passage-zelda.yml) | Royal Hidden Passage | 已补充 · 卡内 `[4]` · S11 · 在监视堡垒地下进入王族的密道，和长角的恶魔像交谈。它取走一颗心后，再交谈就能取回。 |

### D05 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [rule-out-communication](../entries/rule-out-communication.yml) | rule out | 已补充 · 卡内 `[2]` · S19 · 白天没找到柯尔天的气球摊，先等到夜里再来，排除到得太早的可能。 |
| 2026-12-05 | [sahirow-shrine-zelda](../entries/sahirow-shrine-zelda.yml) | Sahirow Shrine | 已补充 · 卡内 `[2]` · S28 · 在萨喜罗瓦神庙，跳过低处光束，蹲下穿过较高的光束。遇到三道并排的光束就从右边台阶跳过去。 |
| 2026-12-05 | [satori-mountain-zelda](../entries/satori-mountain-zelda.yml) | Satori Mountain | 已补充 · 卡内 `[2]` · S63 · 到萨托利山的 Sonapan Shrine 前找大片苹果树。先开启神庙传送点，下次缺食材就能直接回来补给。 |
| 2026-12-05 | [scarcity-general](../entries/scarcity-general.yml) | scarcity | 已补充 · 卡内 `[1]` · S86 · 武器、弓和盾的扩充价格各自计算。果实不多时，某一栏再扩一格太贵，可以先查另外两栏。 |
| 2026-12-05 | [schematic-exploration](../entries/schematic-exploration.yml) | schematic | 已补充 · 卡内 `[1]` · S10 · 在地底修车后打败可盖大人，会触发追踪他的任务。和附近的魔像交谈还能拿到飞机设计图石板。 |
| 2026-12-05 | [scholar-history](../entries/scholar-history.yml) | scholar | 已补充 · 卡内 `[1]` · S12 · 在监视堡垒找研究古代文字的学者里德乌。接下调查后，再到卡卡利科村的调查队据点找他。 |
| 2026-12-05 | [serenade-history](../entries/serenade-history.yml) | serenade | 已补充 · 卡内 `[1]` · S05 · 先从森林驿站送乐团去为蒂拉演奏，开启防具强化。之后每唤醒一位大妖精就能再提升一档。 |
| 2026-12-05 | [serenade-to-a-great-fairy-zelda](../entries/serenade-to-a-great-fairy-zelda.yml) | Serenade to a Great Fairy | 已补充 · 卡内 `[2]` · S05 · 先从森林驿站送乐团去为蒂拉演奏，开启防具强化。之后每唤醒一位大妖精就能再提升一档。 |
| 2026-12-05 | [shallow-water-survival](../entries/shallow-water-survival.yml) | shallow water | 已补充 · 卡内 `[2]` · S72 · 在浅水和崎岖地面之间行驶时，可以给车装大轮胎。它能通过浅水，小轮胎更适合平地。 |
| 2026-12-05 | [shelter-exploration](../entries/shelter-exploration.yml) | shelter | 已补充 · 卡内 `[1]` · S24 · 监视堡垒广场下方的避难壕里有人听见怪声。顺着她们看的方向进入墙洞，就能调查声音的来处。 |
| 2026-12-05 | [shortcut-navigation](../entries/shortcut-navigation.yml) | shortcut | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S117 · 在 Jiosin Shrine 最后把方块移过墙后，可以抄近路。蹲到较高的方块下面，用通天术穿上去，就省去了把方块摆成楼梯的步骤。 |
| 2026-12-05 | [silhouette-puzzle](../entries/silhouette-puzzle.yml) | silhouette | 已补充 · 卡内 `[1]` · S64 · 在吉欧希尼欧神庙先看墙洞的轮廓，再旋转方块，让它从正面看呈相同的形状。穿过墙洞后还可以把它铺成桥。 |
| 2026-12-05 | [skip-game](../entries/skip-game.yml) | skip | 已补充 · 卡内 `[1]` · S02 · 从鼓隆城前往总部的路上会经过 Marakuguc Shrine。想先推进主线，可以先经过神庙，沿矿车线前往总部。 |
| 2026-12-05 | [smash-puzzle](../entries/smash-puzzle.yml) | smash | 已补充 · 卡内 `[1]` · S49 · 打碎黑色矿床后，留意地上的闪光物。可能捡到琥珀、红宝石或燧石。 |
| 2026-12-05 | [sneak-navigation](../entries/sneak-navigation.yml) | sneak | 已补充 · 卡内 `[1]` · S07 · 从野马身后潜行靠近，骑上后连续按 L 安抚，同时留意精力。 |
| 2026-12-05 | [spare-equipment](../entries/spare-equipment.yml) | spare | 已补充 · 卡内 `[1]` · S49 · 敲矿床会消耗装备耐久。准备连续采矿时，可以先留一件备用装备，以免中途损坏。 |
| 2026-12-05 | [state-transition-exploration](../entries/state-transition-exploration.yml) | state transition | 已补充 · 卡内 `[3]` · S10 · 给第二辆车用蓝图补上车轮，会触发对话并进入战斗。修车成功就是这段任务从解谜转入战斗的条件。 |
| 2026-12-05 | [stealth-navigation](../entries/stealth-navigation.yml) | stealth | 已补充 · 卡内 `[1]` · S21 · 把静静萤火虫和怪物素材一起煮成潜行药，喝下后能暂时提升潜行效果。 |
| 2026-12-05 | [stick-to-a-plan-communication](../entries/stick-to-a-plan-communication.yml) | stick to a plan | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |
| 2026-12-05 | [structural-support-puzzle](../entries/structural-support-puzzle.yml) | structural support | 已补充 · 卡内 `[3]` · S50 · 用附近的建材撑住卡邦达手里的招牌，再请他松手。牌子不倒就能领奖，倒了还可以调整支撑再试。 |
| 2026-12-05 | [supply-point-survival](../entries/supply-point-survival.yml) | supply point | 已补充 · 卡内 `[2]` · S63 · 到萨托利山的 Sonapan Shrine 前找大片苹果树。先开启神庙传送点，下次缺食材就能直接回来补给。 |
| 2026-12-05 | [support-puzzle](../entries/support-puzzle.yml) | support | 已补充 · 卡内 `[2]` · S50 · 用附近的建材撑住卡邦达手里的招牌，再请他松手。牌子不倒就能领奖，倒了还可以调整支撑再试。 |
| 2026-12-05 | [surprisingly-general](../entries/surprisingly-general.yml) | surprisingly | 已补充 · 卡内 `[1]` · S86 · 第一次扩充某一类袋子只花一颗克洛格的果实。即使另一栏的价格已经涨了，没扩过的那一栏仍可从一颗开始。 |
| 2026-12-05 | [suspension-puzzle](../entries/suspension-puzzle.yml) | suspension | 已补充 · 卡内 `[2]` · S32 · 在斯斯亚伊神庙末段，把轮子安在悬挂平台上方的弧形架内，重新架到轨道上。轮面接触轨道后，启动轮子就能带动平台。 |
| 2026-12-05 | [susuyai-shrine-zelda](../entries/susuyai-shrine-zelda.yml) | Susuyai Shrine | 已补充 · 卡内 `[2]` · S32 · 在斯斯亚伊神庙，把平台缺的两个轮子装好，站上车启动轮子，就能逆着传送带的方向到达对面。 |
| 2026-12-05 | [tablet-history](../entries/tablet-history.yml) | tablet | 已补充 · 卡内 `[1]` · S12 · 从空中掉到监视堡垒的石板是任务线索。先和里德乌交谈，再去卡卡利科村调查队据点了解后续工作。 |
| 2026-12-05 | [take-a-picture-of-communication](../entries/take-a-picture-of-communication.yml) | take a picture of | 已补充 · 卡内 `[3]` · S09 · 在地底与洛贝利交谈解锁照相机，把雕像拍进画面，确认保存后再回去交任务。 |
| 2026-12-05 | [tangential-force-puzzle](../entries/tangential-force-puzzle.yml) | tangential force | 不适用 · 物理或几何概念，机关运动不足以证明具体受力或内部模型。可在有可复现实验时重审。 |
| 2026-12-05 | [tangential-puzzle](../entries/tangential-puzzle.yml) | tangential | 不适用 · 物理或几何概念，机关运动不足以证明具体受力或内部模型。可在有可复现实验时重审。 |
| 2026-12-05 | [the-dragon-s-tears-zelda](../entries/the-dragon-s-tears-zelda.yml) | The Dragon's Tears | 已补充 · 卡内 `[2]` · S13 · 在龙之泪任务中，跟着地图上的黄色标记滑翔到峡谷里的忘却神殿，进入上层找博嘉多交谈。 |
| 2026-12-05 | [the-incomplete-stable-zelda](../entries/the-incomplete-stable-zelda.yml) | The Incomplete Stable | 已补充 · 卡内 `[3]` · S23 · 在监视堡垒南口接下修马厩的委托，用究极手转动地上的木板，嵌进屋顶缺口。修好后就能寄马。 |
| 2026-12-05 | [torque-puzzle](../entries/torque-puzzle.yml) | torque | 不适用 · 物理或几何概念，机关运动不足以证明具体受力或内部模型。可在有可复现实验时重审。 |
| 2026-12-05 | [traction-puzzle](../entries/traction-puzzle.yml) | traction | 已补充 · 卡内 `[1]` · S32 · 在斯斯亚伊神庙末段，把轮子安在悬挂平台上方的弧形架内，重新架到轨道上。轮面接触轨道后，启动轮子就能带动平台。 |
| 2026-12-05 | [trade-off-general](../entries/trade-off-general.yml) | trade-off | 已补充 · 卡内 `[1]` · S07 · 如果组合素材很珍贵，可以权衡拆分费用与素材价值。直接销毁会失去素材，去一始村付费拆分则能保住它。 |
| 2026-12-05 | [traversal-navigation](../entries/traversal-navigation.yml) | traversal | 已补充 · 卡内 `[2]` · S81 · 初始空岛遇到断桥时，可以用究极手把三根原木首尾相接，横跨断口铺出一条能走的路。 |
| 2026-12-05 | [trigger-exploration](../entries/trigger-exploration.yml) | trigger | 已补充 · 卡内 `[1]` · S10 · 用蓝图修好第二辆车会触发对话和战斗。战胜可盖大人后，还会触发追踪他的支线。 |
| 2026-12-05 | [troubleshoot-general](../entries/troubleshoot-general.yml) | troubleshoot | 已补充 · 卡内 `[1]` · S02 · 登山矿车突然开始往下滑时，先看电量。若风扇已停，等电量恢复再启动。 |
| 2026-12-05 | [uncover-history](../entries/uncover-history.yml) | uncover | 已补充 · 卡内 `[1]` · S88 · 想按故事时间顺序看龙之泪，先在忘却神殿深处记下墙上十一幅图的排列，再对照地面地图逐个找。探索时发现的顺序可能不同。 |
| 2026-12-05 | [underestimate-general](../entries/underestimate-general.yml) | underestimate | 已补充 · 卡内 `[1]` · S92 · 在利特村修桥时，木工低估了用料，还差二十捆木柴。砍倒树后再把原木劈成木柴，凑齐交给他。 |
| 2026-12-05 | [underlying-general](../entries/underlying-general.yml) | underlying | 不适用 · 学习重点是用法、时间或抽象关系。出现能直接体现该义项的操作再审。 |
| 2026-12-05 | [underneath-puzzle](../entries/underneath-puzzle.yml) | underneath | 已补充 · 卡内 `[1]` · S38 · 先击中岩家巨人的弱点，趁它倒下时跑到它下方，用通天术登上顶部。 |
| 2026-12-05 | [unnecessary-general](../entries/unnecessary-general.yml) | unnecessary | 已补充 · 卡内 `[1]` · S50 · 可以把浮游石放在卡邦达的招牌下方支撑它。只要松手后牌子能立住，就不用搭复杂的架子。 |
| 2026-12-05 | [vah-rudania-divine-helm-zelda](../entries/vah-rudania-divine-helm-zelda.yml) | Vah Rudania Divine Helm | 已补充 · 卡内 `[2]` · S37 · 完成鼓隆城的阿沅主线后，到死亡之山北侧两座蜥蜴形湖泊之间，打开被岩石封住的入口，就能进洞寻找神兽兵装·鲁达尼亚。 |
| 2026-12-05 | [vertical-mobility-navigation](../entries/vertical-mobility-navigation.yml) | vertical mobility | 已补充 · 卡内 `[2]` · S27 · 在艾可奇乌神庙等方块从高处落入水中，爬上方块再用倒转乾坤，就能随它升回高台。 |
| 2026-12-05 | [volcano-terrain](../entries/volcano-terrain.yml) | volcano | 已补充 · 卡内 `[1]` · S02 · 打败伊尔巴基亚后，从死亡之山的火山口跳下去。接近地面时开伞，避开熔岩落地。 |
| 2026-12-05 | [vow-of-yunobo-sage-of-fire-zelda](../entries/vow-of-yunobo-sage-of-fire-zelda.yml) | Vow of Yunobo, Sage of Fire | 已补充 · 卡内 `[4]` · S02 · 完成鼓隆城的阿沅主线取得盟约后，可以召唤阿沅的分身来撞碎挡路的岩石。 |
| 2026-12-05 | [who-goes-there-zelda](../entries/who-goes-there-zelda.yml) | Who Goes There? | 已补充 · 卡内 `[2]` · S24 · 在监视堡垒的避难壕听洁琳说起怪声后，从墙上开口进入通道，找到发声的雕像再回来报告。 |
| 2026-12-05 | [woodland-stable-zelda](../entries/woodland-stable-zelda.yml) | Woodland Stable | 已补充 · 卡内 `[2]` · S05 · 先从森林驿站送乐团去为蒂拉演奏，开启防具强化。之后每唤醒一位大妖精就能再提升一档。 |
| 2026-12-05 | [wortsworth-zelda](../entries/wortsworth-zelda.yml) | Wortsworth | 已补充 · 卡内 `[1]` · S12 · 若在监视堡垒接过调查却找不到里德乌，去卡卡利科村的左纳乌调查队据点找他，把碑文照片逐张给他看。 |
| 2026-12-05 | [would-rather-communication](../entries/would-rather-communication.yml) | would rather | 不适用 · 路线选择或评价表达，暂不把个人偏好写成游戏规则。出现可比较条件时重审。 |

### D06 · 3 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [yunobo-of-goron-city-zelda](../entries/yunobo-of-goron-city-zelda.yml) | Yunobo of Goron City | 已补充 · 卡内 `[2]` · S02 · 到鼓隆城和长老交谈后，从东北出口沿矿车轨道去找阿沅，推进这段主线。 |
| 2026-12-05 | [yunoboco-hq-zelda](../entries/yunoboco-hq-zelda.yml) | YunoboCo HQ | 已补充 · 卡内 `[2]` · S02 · 从鼓隆城东北出口搭上左轨的风扇矿车，终点就是 YunoboCo HQ。 |
| 2026-12-05 | [zonai-survey-team-fabric-zelda](../entries/zonai-survey-team-fabric-zelda.yml) | Zonai Survey Team Fabric | 已补充 · 卡内 `[3]` · S22 · 拍下十二块古代石碑，给里德乌看完全部照片，就能领到左纳乌调查队的布料。 |

## Batch E

### E01 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [a-long-way-to-go-navigation](../entries/a-long-way-to-go-navigation.yml) | a long way to go | 已补充 · 卡内 `[3]` · S04 · 到 Mayaumekis Shrine 后，离风暴上方还有很长一段路。先开传送点，再借飞船的帆继续往上跳。 |
| 2026-12-03 | [addison-zelda](../entries/addison-zelda.yml) | Addison | 已补充 · 卡内 `[1]` · S50 · 用附近的建材撑住卡邦达手里的招牌，再请他松手。牌子不倒就能领奖，倒了还可以调整支撑再试。 |
| 2026-12-03 | [air-current-puzzle](../entries/air-current-puzzle.yml) | air current | 已补充 · 卡内 `[2]` · S04 · 在寻找丘栗的洞窟里，遇到向上的气流就打开滑翔帆，升到高处后落在洞壁开口。 |
| 2026-12-03 | [align-puzzle](../entries/align-puzzle.yml) | align | 已补充 · 卡内 `[1]` · S05 · 修乐团的车时，把两个轮子装正，留出乘客的位置，再告诉米洛央可以上车。 |
| 2026-12-03 | [along-the-way-navigation](../entries/along-the-way-navigation.yml) | along the way | 已补充 · 卡内 `[2]` · S02 · 乘矿车上死亡之山时，沿途可以让阿沅冲向敌人，顺便收集掉落的材料。 |
| 2026-12-03 | [ammunition-equipment](../entries/ammunition-equipment.yml) | ammunition | 已补充 · 卡内 `[1]` · S89 · 箭快用完时，检查附近的木箱。打碎后有机会捡到成捆的箭，不必每次都回商店。 |
| 2026-12-03 | [amplify-equipment](../entries/amplify-equipment.yml) | amplify | 已补充 · 卡内 `[1]` · S83 · 把 Bladed Rhino Beetle 和怪物素材煮成攻击药，喝下后趁效果仍在挑战强敌，可以提高造成的伤害。 |
| 2026-12-03 | [archway-navigation](../entries/archway-navigation.yml) | archway | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S118 · 参加沙漠竞赛时，先穿过离起点近的那座拱门，再按顺序穿过其余拱门，最后前往终点。 |
| 2026-12-03 | [ark-general](../entries/ark-general.yml) | ark | 已补充 · 卡内 `[1]` · S03 · 降落在天鸟船后先调查甲板上的终端，查看五把锁。让丘栗吹动五处涡轮，再调查终端打开中央舱口。 |
| 2026-12-03 | [attack-bonus-equipment](../entries/attack-bonus-equipment.yml) | attack bonus | 已补充 · 卡内 `[2]` · S56 · 查看左纳尼乌姆之枪的特性，再给它组合左纳乌装置。除了素材本身的作用，枪的特性还会带来额外的攻击力加成。 |
| 2026-12-03 | [attack-pattern-combat](../entries/attack-pattern-combat.yml) | attack pattern | 已补充 · 卡内 `[2]` · S03 · 急冻盖拉进入第二阶段后会放出龙卷风。留意它从下方出现的时机，用丘栗的风避开攻击。 |
| 2026-12-03 | [attack-range-combat](../entries/attack-range-combat.yml) | attack range | 已补充 · 12 月 15 日复核 · 卡内 `[3]` · S119 · 在洞里碰到 Like Like 时，留意它能把林克吞进去的范围。靠得太近还可能丢失装备，所以先保持距离。 |
| 2026-12-03 | [avatar-general](../entries/avatar-general.yml) | avatar | 已补充 · 卡内 `[1]` · S04 · 完成利特村的丘栗主线后，使用盟约召唤丘栗的分身，就能在滑翔时借他的风前进。 |
| 2026-12-03 | [axle-puzzle](../entries/axle-puzzle.yml) | axle | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S120 · 在 Turakamik Shrine 的最后一道门前，把带电的球接到第一根导电杆上，再拆下连接两个小齿轮的长金属轴，横搭在两杆之间，接通电路开门。 |
| 2026-12-03 | [backtrack-navigation](../entries/backtrack-navigation.yml) | backtrack | 已补充 · 卡内 `[1]` · S07 · 路上偶然发现想回头探索的地点，就用望远镜对准它按 A。地图上会留下图钉，方便折返。 |
| 2026-12-03 | [barrel-equipment](../entries/barrel-equipment.yml) | barrel | 已补充 · 卡内 `[1]` · S36 · 桥上的刺球滚向爆炸桶时，先跳到下一层避开连锁爆炸，等路面安全了再上去。 |
| 2026-12-03 | [base-attack-equipment](../entries/base-attack-equipment.yml) | base attack | 暂缓 · 缺对应该物品的属性或动作说明，需核对具体物品栏、姿势或操作前提。 |
| 2026-12-03 | [batch-cooking-survival](../entries/batch-cooking-survival.yml) | batch cooking | 已补充 · 卡内 `[2]` · S21 · 批量做料理时，把食材分成每锅最多五份，逐锅放进点着火的料理锅。 |
| 2026-12-03 | [batch-general](../entries/batch-general.yml) | batch | 已补充 · 卡内 `[1]` · S21 · 在材料栏选择手持，一次最多拿五份食材，放进下方有火的锅里煮成一份料理。 |
| 2026-12-03 | [beacon-navigation](../entries/beacon-navigation.yml) | beacon | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S121 · 暴风雪里看不清路时，找为迷路旅人持续燃着的篝火。火光在这里就像信标，能帮你辨认方向。 |
| 2026-12-03 | [blast-radius-equipment](../entries/blast-radius-equipment.yml) | blast radius | 已补充 · 12 月 15 日复核 · 卡内 `[3]` · S97 · 丘丘受击时会爆开。遇到它先拉开距离，留意爆开时能波及多远，这段距离就是 blast radius。 |
| 2026-12-03 | [blind-spot-general](../entries/blind-spot-general.yml) | blind spot | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S119 · 听旅人讲在洞里遇到 Like Like 的经历，他没看到藏在视野死角里的怪物，突然就被袭击了。进洞时记得转动视角查看四周。 |
| 2026-12-03 | [bokoblin-arm-zelda](../entries/bokoblin-arm-zelda.yml) | Bokoblin Arm | 已补充 · 卡内 `[2]` · S70 · 捡到波克布林之骨时留意它很容易损坏，基础耐久只有 5。长途探索别只留这一件。 |
| 2026-12-03 | [bonfire-general](../entries/bonfire-general.yml) | bonfire | 已补充 · 卡内 `[1]` · S04 · 找丘栗时，沿山路寻找洞口的大篝火。进洞向里面的人打听，就能知道丘栗往洞穴深处去了。 |
| 2026-12-03 | [bounce-puzzle](../entries/bounce-puzzle.yml) | bounce | 已补充 · 卡内 `[1]` · S04 · 在通往天空的岛链上跳到飞船的帆上，借反弹升高，再开伞滑向 Mayaumekis Shrine，激活传送点。 |
| 2026-12-03 | [break-through-navigation](../entries/break-through-navigation.yml) | break through | 已补充 · 卡内 `[2]` · S03 · 从天鸟船东侧滑向地下一层，打碎堵在入口的冰柱，就能进入齿轮走廊。 |
| 2026-12-03 | [brittle-puzzle](../entries/brittle-puzzle.yml) | brittle | 已补充 · 卡内 `[1]` · S70 · 捡到波克布林之骨时留意它很容易损坏，基础耐久只有 5。长途探索别只留这一件。 |
| 2026-12-03 | [built-in-navigation](../entries/built-in-navigation.yml) | built-in | 已补充 · 卡内 `[1]` · S07 · 想集中探索神庙时，用内置的地图图章记下沿途看到的神庙，之后可以按标记逐个回访。 |
| 2026-12-03 | [bypass-travel](../entries/bypass-travel.yml) | bypass | 已补充 · 卡内 `[1]` · S36 · 奥尔汀峡谷鸟望台的门被落石卡住时，可以搭倒转的落石升空，从塔顶开口进去，再从里面打开门。 |
| 2026-12-03 | [catapult-puzzle](../entries/catapult-puzzle.yml) | catapult | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S122 · 在 Makasura Shrine，把带碗的平台和装有不倒翁的板子纵向接起来，朝向出口。站进碗里启动不倒翁，整套弹射器就会把林克抛过缺口。 |
| 2026-12-03 | [cedar-navigation](../entries/cedar-navigation.yml) | cedar | 已补充 · 卡内 `[1]` · S04 · 从洞中最后一处营火旁的人身后出洞，往北上山，找山顶那棵孤零零的雪松，就能遇到丘栗。 |
| 2026-12-03 | [chain-reaction-equipment](../entries/chain-reaction-equipment.yml) | chain reaction | 已补充 · 卡内 `[1]` · S72 · 左纳乌定时炸弹启动后会延迟爆炸。爆炸还能触发附近的其他装置，摆放时要留意连锁反应。 |
| 2026-12-03 | [cliff-face-navigation](../entries/cliff-face-navigation.yml) | cliff face | 已补充 · 卡内 `[2]` · S65 · 从海布拉登山口小屋外爬上崖壁，沿山路找大篝火，就能找到海布拉山南岳的洞窟入口。 |
| 2026-12-03 | [close-in-combat](../entries/close-in-combat.yml) | close in | 已补充 · 卡内 `[2]` · S07 · 成功防反会让敌人短暂失去行动能力。趁它还没恢复，靠近反击。 |
| 2026-12-03 | [clutter-navigation](../entries/clutter-navigation.yml) | clutter | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [come-across-navigation](../entries/come-across-navigation.yml) | come across | 已补充 · 卡内 `[2]` · S07 · 路上偶然发现想回头探索的地点，就用望远镜对准它按 A。地图上会留下图钉，方便折返。 |
| 2026-12-03 | [companion-general](../entries/companion-general.yml) | companion | 已补充 · 卡内 `[1]` · S04 · 找回丘栗的弓时，让丘栗向前送风，趁风还在打开滑翔帆，就能飞到怪物下方的平台。 |
| 2026-12-03 | [compartment-puzzle](../entries/compartment-puzzle.yml) | compartment | 已补充 · 卡内 `[1]` · S03 · 从船侧滑到船底，找下方独立的小舱室。进入后让丘栗吹动里面的涡轮，就能解开一把锁。 |
| 2026-12-03 | [compatible-equipment](../entries/compatible-equipment.yml) | compatible | 已补充 · 卡内 `[1]` · S05 · 给能装牵引挽具的已登记马匹配好挽具，接上乐团的车辕，才能用马把车拉走。 |
| 2026-12-03 | [completionist-navigation](../entries/completionist-navigation.yml) | completionist | 已补充 · 卡内 `[2]` · S96 · 如果错过了只出现一次的首领，通关后再去哈特诺村研究所找洛贝利，购买精英敌人的图鉴照片。 |
| 2026-12-03 | [concealed-puzzle](../entries/concealed-puzzle.yml) | concealed | 已补充 · 卡内 `[1]` · S16 · 到三处秘泉之间的山腰寻找巨大的冰块，把冰融掉，藏在后面的洞口就会露出来。 |
| 2026-12-03 | [consumable-equipment](../entries/consumable-equipment.yml) | consumable | 已补充 · 卡内 `[1]` · S72 · 便携锅是消耗品，做完一道料理就会消失。下锅前先确认手里拿的是这次要用的食材。 |
| 2026-12-03 | [cooldown-survival](../entries/cooldown-survival.yml) | cooldown | 已补充 · 卡内 `[2]` · S52 · 滑翔时用丘栗的风加速后，要等能力冷却才能再用。跨越下一段空隙前先确认能力已恢复。 |
| 2026-12-03 | [cost-effective-general](../entries/cost-effective-general.yml) | cost-effective | 已补充 · 卡内 `[1]` · S72 · 一次向装置制造机投入五个普通左纳乌能源，能得到十二个胶囊。分五次各投一个总共只有五个。 |
| 2026-12-03 | [counterattack-combat](../entries/counterattack-combat.yml) | counterattack | 已补充 · 卡内 `[2]` · S07 · 敌人的攻击即将碰到盾时按 A，成功防反能让对方短暂失去行动能力，留下反击机会。 |
| 2026-12-03 | [counterintuitive-navigation](../entries/counterintuitive-navigation.yml) | counterintuitive | 已补充 · 卡内 `[2]` · S33 · 在欧罗奇乌姆神庙通过第二组门、清掉魔像后，故意碰这里的激光，让地板打开。落到下层后再避开光束去拿小钥匙。 |
| 2026-12-03 | [crack-puzzle](../entries/crack-puzzle.yml) | crack | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S111 · 在 Kadaunar Shrine 越过第一片熔岩后，找石墙表面的裂缝。顺着裂纹就能认出挡在主路上、可以打破的那面墙。 |
| 2026-12-03 | [crank-puzzle](../entries/crank-puzzle.yml) | crank | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S112 · 在 Sikukuu Shrine 第二间，用究极手转动大齿轮右侧的曲柄。改变曲柄的转向，大齿轮也会跟着换方向。 |
| 2026-12-03 | [crate-puzzle](../entries/crate-puzzle.yml) | crate | 已补充 · 卡内 `[1]` · S89 · 箭快用完时，检查附近的木箱。打碎后有机会捡到成捆的箭，不必每次都回商店。 |
| 2026-12-03 | [critter-equipment](../entries/critter-equipment.yml) | critter | 已补充 · 卡内 `[1]` · S21 · 把静静萤火虫和怪物素材一起煮成潜行药，喝下后能暂时提升潜行效果。 |

### E02 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [crowd-control-combat](../entries/crowd-control-combat.yml) | crowd control | 已补充 · 卡内 `[2]` · S07 · 把混乱花扔向首领波克布林，它会暂时转而攻击自己的部下。 |
| 2026-12-03 | [crumble-navigation](../entries/crumble-navigation.yml) | crumble | 已补充 · 卡内 `[1]` · S58 · 夜里遇到骷髅波克布林，骨架散开时还要留意头骨。头骨完好，它就能重新拼起来继续战斗。 |
| 2026-12-03 | [cube-puzzle](../entries/cube-puzzle.yml) | cube | 已补充 · 卡内 `[1]` · S27 · 在艾可奇乌神庙先踩按钮让方块沿轨道直线弹出。等它回来，站上去用倒转乾坤，就能搭到对面。 |
| 2026-12-03 | [culinary-survival](../entries/culinary-survival.yml) | culinary | 已补充 · 卡内 `[1]` · S17 · 丘栗的主线结束后，庚珂想做鱼肉派。把一条精力鲈鱼交给她，得到的回礼是炖水果。 |
| 2026-12-03 | [cursor-ui](../entries/cursor-ui.yml) | cursor | 已补充 · 12 月 15 日复核 · 卡内 `[1] [2]` · S123、S137 · 在地图上把光标移到左纳乌装置制造机的图标上，就能查看你从这台机器拿到过哪些装置胶囊。 |
| 2026-12-03 | [damage-output-equipment](../entries/damage-output-equipment.yml) | damage output | 已补充 · 卡内 `[2]` · S83 · 把 Bladed Rhino Beetle 和怪物素材煮成攻击药，喝下后趁效果仍在挑战强敌，可以提高造成的伤害。 |
| 2026-12-03 | [debris-puzzle](../entries/debris-puzzle.yml) | debris | 已补充 · 卡内 `[1]` · S36 · 奥尔汀峡谷鸟望台的门被堵住时，到塔东侧找刚掉落的碎石。站上去用倒转乾坤，就能从上方进塔。 |
| 2026-12-03 | [deck-general](../entries/deck-general.yml) | deck | 已补充 · 卡内 `[1]` · S03 · 从风暴上方往中央平静处俯冲，落到风之神殿甲板后调查终端，就能开通传送点。 |
| 2026-12-03 | [deflect-general](../entries/deflect-general.yml) | deflect | 已补充 · 卡内 `[1]` · S34 · 在伊乔欧神庙用石板盾挡开喷来的火焰，穿过通道。下一间还能借火箭盾升空，滑到终点。 |
| 2026-12-03 | [deplete-survival](../entries/deplete-survival.yml) | deplete | 已补充 · 卡内 `[1]` · S02 · 矿车上山途中电量耗尽，风扇就会停转。等电量恢复再启动即可。 |
| 2026-12-03 | [detonate-equipment](../entries/detonate-equipment.yml) | detonate | 已补充 · 卡内 `[1]` · S72 · 左纳乌定时炸弹启动后会延迟爆炸。爆炸还能触发附近的其他装置，摆放时要留意连锁反应。 |
| 2026-12-03 | [disarm-combat](../entries/disarm-combat.yml) | disarm | 已补充 · 卡内 `[1]` · S07 · 向附近的怪物投掷闪耀果，强光能让受影响的怪物暂时看不见并丢下手里的装备。 |
| 2026-12-03 | [dismiss-general](../entries/dismiss-general.yml) | dismiss | 已补充 · 卡内 `[1]` · S73 · 要暂时让贤者分身离开，打开重要物品栏，选中对应的盟约，按 A 再选 Dismiss。 |
| 2026-12-03 | [disposable-equipment](../entries/disposable-equipment.yml) | disposable | 已补充 · 卡内 `[1]` · S72 · 附近没有固定料理锅时可以取出便携锅。它只能做一道料理，先选好这次最需要的食材。 |
| 2026-12-03 | [drainage-puzzle](../entries/drainage-puzzle.yml) | drainage | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S108 · 在水之神殿，先用水泡把球送到上层，再把球放到池中圆形底座的正上方。把浮游石接到闸门顶部并启动，用究极手提起闸门。池水排出后，球就会落进底座，打开栅门。 |
| 2026-12-03 | [drop-loot](../entries/drop-loot.yml) | drop | 已补充 · 卡内 `[1]` · S07 · 给怪物拍照收录进海拉鲁图鉴，查看对应条目就能查到它会掉落哪些素材。 |
| 2026-12-03 | [duration-equipment](../entries/duration-equipment.yml) | duration | 已补充 · 卡内 `[1]` · S94 · 做好料理后查料理笔记里的效果时间。临时御寒能维持多久，要看持续时间这一项。 |
| 2026-12-03 | [electric-discharge-combat](../entries/electric-discharge-combat.yml) | electric discharge | 已补充 · 卡内 `[2]` · S45 · 敌人在水里时，可以把电流果投进水中使其触电。自己也要避开放电区域。 |
| 2026-12-03 | [electrocute-combat](../entries/electrocute-combat.yml) | electrocute | 不适用 · 词义强调严重后果，短暂电击不能证明。出现有明确后果的同义实例再审。 |
| 2026-12-03 | [elemental-damage-combat](../entries/elemental-damage-combat.yml) | elemental damage | 已补充 · 卡内 `[2]` · S51 · 在 Whistling Hill Cave 找到橡胶紧身服后穿上，可以减少电击伤害。单穿这一件仍要躲雷。 |
| 2026-12-03 | [elemental-weakness-combat](../entries/elemental-weakness-combat.yml) | elemental weakness | 已补充 · 卡内 `[3]` · S59 · 在寒冷地区的遗迹听到空中传来脚步声，抬头找冰雪长袍魔法师。用火属性命中它就能一击击败。 |
| 2026-12-03 | [elevation-navigation](../entries/elevation-navigation.yml) | elevation | 已补充 · 卡内 `[2]` · S04 · 拿回丘栗的弓后，朝新标记爬上海布拉山山顶，再借丘栗的风滑向更高的浮空平台。 |
| 2026-12-03 | [emergency-landing-survival](../entries/emergency-landing-survival.yml) | emergency landing | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S114 · 滑翔途中留意精力。如果快撑不到陆地而下方有深水，可以改在深水里紧急降落，避开坠落伤害。 |
| 2026-12-03 | [encounter-general](../entries/encounter-general.yml) | encounter | 已补充 · 卡内 `[1]` · S55 · 遇到全身结冰的岩石巨人时，先用火属性化冰，就能暂时让它停下来。 |
| 2026-12-03 | [endurance-survival](../entries/endurance-survival.yml) | endurance | 已补充 · 卡内 `[1]` · S75 · 驯服黄金马时，从背后蹲着靠近，骑上后连续按 L。若总被甩下来，除了按键速度，也要检查精力够不够。 |
| 2026-12-03 | [energizing-elixir-zelda](../entries/energizing-elixir-zelda.yml) | Energizing Elixir | 已补充 · 卡内 `[2]` · S46 · 把精力蚱蜢和怪物素材一起放进锅里煮成精力药，精力消耗后喝下可以补充精力。 |
| 2026-12-03 | [evasive-maneuver-combat](../entries/evasive-maneuver-combat.yml) | evasive maneuver | 已补充 · 卡内 `[3]` · S03 · 从风之神殿船首高处打开舱盖，避开红色光束往下落。若触发机关，可以张开滑翔帆借风返回上方重试。 |
| 2026-12-03 | [exhaustion-survival](../entries/exhaustion-survival.yml) | exhaustion | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S114 · 攀爬时盯住精力槽，尽量在耗尽前找地方落脚。精力一旦用光，林克就会松手掉下去。 |
| 2026-12-03 | [explosive-equipment](../entries/explosive-equipment.yml) | explosive | 已补充 · 卡内 `[1]` · S36 · 桥上的刺球滚向爆炸桶时，先跳到下一层避开连锁爆炸，等路面安全了再上去。 |
| 2026-12-03 | [extinguish-puzzle](../entries/extinguish-puzzle.yml) | extinguish | 已补充 · 卡内 `[1]` · S76 · 利利特特湖上的桥断了，可以往桥边燃烧的营火里丢海拉鲁松果，借上升气流滑到对岸。火熄了就先重新点燃。 |
| 2026-12-03 | [eye-of-the-storm-puzzle](../entries/eye-of-the-storm-puzzle.yml) | eye of the storm | 已补充 · 卡内 `[2]` · S03 · 从风暴上方往中央平静处俯冲，落到风之神殿甲板后调查终端，就能开通传送点。 |
| 2026-12-03 | [eyeball-equipment](../entries/eyeball-equipment.yml) | eyeball | 已补充 · 卡内 `[1]` · S45 · 把蝙蝠的眼珠装在回旋镖上，投出后会追踪敌人，更容易命中移动目标。 |
| 2026-12-03 | [fall-to-one-s-death-combat](../entries/fall-to-one-s-death-combat.yml) | fall to one's death | 已补充 · 卡内 `[2]` · S09 · 从监视堡垒往南找到红色深穴。跳下去后在落地前打开滑翔帆，避免直接摔到地上。 |
| 2026-12-03 | [fish-pie-survival](../entries/fish-pie-survival.yml) | fish pie | 已补充 · 卡内 `[2]` · S17 · 丘栗的主线结束后，庚珂想做鱼肉派。把一条精力鲈鱼交给她，得到的回礼是炖水果。 |
| 2026-12-03 | [fit-into-navigation](../entries/fit-into-navigation.yml) | fit into | 已补充 · 卡内 `[2]` · S23 · 在监视堡垒南口接下修马厩的委托，用究极手转动地上的木板，嵌进屋顶缺口。修好后就能寄马。 |
| 2026-12-03 | [flank-combat](../entries/flank-combat.yml) | flank | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S114 · 在怪物附近保持锁定，横向移动就能绕到它的侧面。flank 在这里描述绕到侧面的动作。 |
| 2026-12-03 | [flood-puzzle](../entries/flood-puzzle.yml) | flood | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S124 · 向旅人打听拉姆达的财宝时，留意 Floria River 北岸的洞穴。河水淹了洞，旅人说自己因此进不去。 |
| 2026-12-03 | [formidable-general](../entries/formidable-general.yml) | formidable | 已补充 · 卡内 `[1]` · S07 · 遇到难缠的强敌或被多只怪物包围时，可以先撤离，保住性命再回来。 |
| 2026-12-03 | [forth-general](../entries/forth-general.yml) | forth | 已补充 · 卡内 `[1]` · S04 · 找回丘栗的弓时，让丘栗向前送风，趁风还在打开滑翔帆，就能飞到怪物下方的平台。 |
| 2026-12-03 | [fourth-general](../entries/fourth-general.yml) | fourth | 已补充 · 卡内 `[1]` · S03 · 解开三把锁后，可以挑任一处还没转动的涡轮来开第四把。这里的“第四”取决于自己的路线。 |
| 2026-12-03 | [frost-talus-zelda](../entries/frost-talus-zelda.yml) | Frost Talus | 已补充 · 卡内 `[2]` · S55 · 冰岩巨人身上结冰时，可以先用火焰效果化冰。趁它短暂停顿，再靠近它身上的矿床。 |
| 2026-12-03 | [frustrating-navigation](../entries/frustrating-navigation.yml) | frustrating | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [gear-mechanism](../entries/gear-mechanism.yml) | gear | 已补充 · 卡内 `[1]` · S03 · 在风之神殿地下一层，把冰柱横接在两组齿轮之间。转动的一端会带动原本静止的另一端，打开闸门。 |
| 2026-12-03 | [gemstone-equipment](../entries/gemstone-equipment.yml) | gemstone | 已补充 · 卡内 `[2]` · S03 · 风之神殿地下一层有个宝箱被栏杆挡住。把冰柱接到箱子上，从缝里拉出宝箱就能拿到蓝宝石。 |
| 2026-12-03 | [genli-s-home-cooking-zelda](../entries/genli-s-home-cooking-zelda.yml) | Genli's Home Cooking | 已补充 · 卡内 `[3]` · S17 · 丘栗的主线结束后，庚珂想做鱼肉派。把一条精力鲈鱼交给她，得到的回礼是炖水果。 |
| 2026-12-03 | [genli-zelda](../entries/genli-zelda.yml) | Genli | 已补充 · 卡内 `[1]` · S17 · 丘栗的主线结束后，庚珂想做鱼肉派。把一条精力鲈鱼交给她，得到的回礼是炖水果。 |
| 2026-12-03 | [get-back-to-navigation](../entries/get-back-to-navigation.yml) | get back to | 已补充 · 卡内 `[2]` · S09 · 拍好地底的雕像后，可以传送回监视堡垒找乔舒亚和洛贝利汇报，领取五个左纳尼乌姆。 |
| 2026-12-03 | [goflam-s-secret-hot-spring-zelda](../entries/goflam-s-secret-hot-spring-zelda.yml) | Goflam's Secret Hot Spring | 已补充 · 卡内 `[3]` · S16 · 解读秘密温泉的宝藏线索时，在地图上找出 Sturnida、Goflam’s 和 Sherfin’s 三处温泉，再去三者之间找洞口。 |
| 2026-12-03 | [grayed-out-navigation](../entries/grayed-out-navigation.yml) | grayed out | 暂缓 · 已知可标记和查阅地图，仍需原版界面验证该显示或指针操作。 |
| 2026-12-03 | [gunpowder-equipment](../entries/gunpowder-equipment.yml) | gunpowder | 不适用 · 现有义项涉及形态、材料或声光性质。外形、音效或游戏命名无法证明，需明确的本作描述。 |

### E03 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [guts-equipment](../entries/guts-equipment.yml) | guts | 已补充 · 12 月 15 日复核 · 卡内 `[2] [3]` · S125、S106 · 在材料栏找到 Frox Guts，把这份怪物内脏和蜥蜴或蝴蝶一起放进料理锅，就能制成药剂。 |
| 2026-12-03 | [hatch-puzzle](../entries/hatch-puzzle.yml) | hatch | 已补充 · 卡内 `[1]` · S03 · 降落在天鸟船后先调查甲板上的终端，查看五把锁。让丘栗吹动五处涡轮，再调查终端打开中央舱口。 |
| 2026-12-03 | [head-direction](../entries/head-direction.yml) | head | 已补充 · 卡内 `[1]` · S04 · 从洞中最后一处营火旁的人身后出洞，往北上山，找山顶那棵孤零零的雪松，就能遇到丘栗。 |
| 2026-12-03 | [headgear-general](../entries/headgear-general.yml) | headgear | 已补充 · 卡内 `[1]` · S37 · 完成鼓隆城的阿沅主线后，到死亡之山北侧两座蜥蜴形湖泊之间，打开被岩石封住的入口，就能进洞寻找神兽兵装·鲁达尼亚。 |
| 2026-12-03 | [heat-source-puzzle](../entries/heat-source-puzzle.yml) | heat source | 已补充 · 卡内 `[2]` · S34 · 在西海布拉天空诸岛的伊乔欧神庙，拿到右边魔像掉落的喷火盾，在门口冰块前举盾，让火焰融开通路。 |
| 2026-12-03 | [hebra-peak-zelda](../entries/hebra-peak-zelda.yml) | Hebra Peak | 已补充 · 卡内 `[2]` · S04 · 拿回丘栗的弓后，朝新标记爬上海布拉山山顶，再借丘栗的风滑向更高的浮空平台。 |
| 2026-12-03 | [hebra-south-summit-cave-zelda](../entries/hebra-south-summit-cave-zelda.yml) | Hebra South Summit Cave | 已补充 · 卡内 `[3]` · S65 · 从海布拉登山口小屋外爬上崖壁，沿山路找大篝火，就能找到海布拉山南岳的洞窟入口。 |
| 2026-12-03 | [home-cooking-survival](../entries/home-cooking-survival.yml) | home cooking | 已补充 · 卡内 `[3]` · S17 · 丘栗的主线结束后，庚珂想做鱼肉派。把一条精力鲈鱼交给她，得到的回礼是炖水果。 |
| 2026-12-03 | [hover-ui](../entries/hover-ui.yml) | hover | 已补充 · 12 月 15 日复核 · 卡内 `[1] [2]` · S123、S137 · 在地图上把光标停在左纳乌装置制造机的图标上，查看从这台机器拿到过的装置胶囊。hover 在这里指让光标停留在图标上。 |
| 2026-12-03 | [hull-puzzle](../entries/hull-puzzle.yml) | hull | 已补充 · 卡内 `[1]` · S03 · 从天鸟船侧面滑到船底，回身寻找船体下方的小房间。滑翔距离不够时让丘栗送一阵风。 |
| 2026-12-03 | [ice-sheet-puzzle](../entries/ice-sheet-puzzle.yml) | ice sheet | 已补充 · 卡内 `[1]` · S04 · 在去风之神殿的路上，站在冰面上连跳几次，踩破冰层露出船帆后，就能借它弹到更高处。 |
| 2026-12-03 | [ice-wizzrobe-zelda](../entries/ice-wizzrobe-zelda.yml) | Ice Wizzrobe | 已补充 · 卡内 `[2]` · S59 · 在寒冷地区的遗迹听到空中传来脚步声，抬头找冰雪长袍魔法师。用火属性命中它就能一击击败。 |
| 2026-12-03 | [icicle-puzzle](../entries/icicle-puzzle.yml) | icicle | 已补充 · 卡内 `[1]` · S03 · 风之神殿一层右侧的拉杆断了。用究极手把冰柱装到底座上充当把手，扳动它就能开门。 |
| 2026-12-03 | [ijo-o-shrine-zelda](../entries/ijo-o-shrine-zelda.yml) | Ijo-o Shrine | 已补充 · 卡内 `[2]` · S34 · 在西海布拉天空诸岛的伊乔欧神庙，拿到右边魔像掉落的喷火盾，在门口冰块前举盾，让火焰融开通路。 |
| 2026-12-03 | [immobilize-combat](../entries/immobilize-combat.yml) | immobilize | 已补充 · 卡内 `[1]` · S59 · 被冰雪长袍魔法师的寒气击中会短时间冻住，暂时无法移动。听见空中脚步声时先看清它的位置。 |
| 2026-12-03 | [in-bulk-survival](../entries/in-bulk-survival.yml) | in bulk | 已补充 · 卡内 `[2]` · S21 · 批量做料理时，把食材分成每锅最多五份，逐锅放进点着火的料理锅。 |
| 2026-12-03 | [indestructible-puzzle](../entries/indestructible-puzzle.yml) | indestructible | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S126 · 读依盖队成员的对白时，留意他听说可盖大人倒下后仍坚称首领 indestructible。这是他对首领的夸口，不能当作首领无敌的判定。 |
| 2026-12-03 | [infrared-puzzle](../entries/infrared-puzzle.yml) | infrared | 不适用 · 现有义项涉及形态、材料或声光性质。外形、音效或游戏命名无法证明，需明确的本作描述。 |
| 2026-12-03 | [insert-general](../entries/insert-general.yml) | insert | 已补充 · 卡内 `[1]` · S64 · 在 Jiosin Shrine，先从墙洞正面看方块的投影。把它转到与洞口的 X 形重合，就能把它送到另一边。 |
| 2026-12-03 | [insulation-combat](../entries/insulation-combat.yml) | insulation | 已补充 · 卡内 `[1]` · S51 · 在 Whistling Hill Cave 找到橡胶紧身服后穿上，可以减少电击伤害。单穿这一件仍要躲雷。 |
| 2026-12-03 | [intuitive-navigation](../entries/intuitive-navigation.yml) | intuitive | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [inventory-slot-equipment](../entries/inventory-slot-equipment.yml) | inventory slot | 已补充 · 卡内 `[2]` · S07 · 帮完伯库林后，可以交出克洛格的果实，选择增加武器、弓或盾的携带栏位。 |
| 2026-12-03 | [island-chain-navigation](../entries/island-chain-navigation.yml) | island chain | 已补充 · 卡内 `[2]` · S04 · 在通往天空的岛链上跳到飞船的帆上，借反弹升高，再开伞滑向 Mayaumekis Shrine，激活传送点。 |
| 2026-12-03 | [kahatanaum-shrine-zelda](../entries/kahatanaum-shrine-zelda.yml) | Kahatanaum Shrine | 已补充 · 卡内 `[2]` · S04 · 在 Kahatanaum Shrine 里沿直路就能到终点，途中可以开一个宝箱。出门前记得检查御寒准备。 |
| 2026-12-03 | [keep-track-of-navigation](../entries/keep-track-of-navigation.yml) | keep track of | 已补充 · 卡内 `[2]` · S07 · 看见想稍后再去的地方，可以直接在地图上盖图章。即使图钉用完也能这样记下位置。 |
| 2026-12-03 | [keese-eyeball-zelda](../entries/keese-eyeball-zelda.yml) | Keese Eyeball | 已补充 · 卡内 `[2]` · S45 · 把蝙蝠的眼珠装在回旋镖上，投出后会追踪敌人，更容易命中移动目标。 |
| 2026-12-03 | [keese-wing-zelda](../entries/keese-wing-zelda.yml) | Keese Wing | 已补充 · 卡内 `[2]` · S67 · 需要蝙蝠的翅膀时，可以夜里寻找蝙蝠群。留意发光的眼睛，打败蝙蝠后检查掉落物，未必每只都掉翅膀。 |
| 2026-12-03 | [knockback-combat](../entries/knockback-combat.yml) | knockback | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S114 · 让丘栗吹出一阵风，观察较轻的敌人被吹离原位。knockback 指这种被推退的效果。 |
| 2026-12-03 | [lake-totori-zelda](../entries/lake-totori-zelda.yml) | Lake Totori | 已补充 · 卡内 `[2]` · S76 · 利利特特湖上的桥断了，可以往桥边燃烧的营火里丢海拉鲁松果，借上升气流滑到对岸。火熄了就先重新点燃。 |
| 2026-12-03 | [landmark-navigation](../entries/landmark-navigation.yml) | landmark | 已补充 · 卡内 `[1]` · S65 · 从海布拉山南岳的洞窟出来，往波克布林营地北边的山顶走。夏利巴山上那棵孤树就是找丘栗的地标。 |
| 2026-12-03 | [lantern-puzzle](../entries/lantern-puzzle.yml) | lantern | 暂缓 · 当前资料不足以定位对应建筑细部。待有明确地标和路线的实机画面。 |
| 2026-12-03 | [large-zonai-charge-zelda](../entries/large-zonai-charge-zelda.yml) | Large Zonai Charge | 已补充 · 卡内 `[3]` · S72 · 把大的左纳乌能源投入装置制造机，可以一次换出多个胶囊。具体装置从这台机器能出的种类里随机抽取。 |
| 2026-12-03 | [laser-beam-puzzle](../entries/laser-beam-puzzle.yml) | laser beam | 已补充 · 卡内 `[2]` · S28 · 在萨喜罗瓦神庙，跳过低处光束，蹲下穿过较高的光束。遇到三道并排的光束就从右边台阶跳过去。 |
| 2026-12-03 | [lattice-puzzle](../entries/lattice-puzzle.yml) | lattice | 已补充 · 卡内 `[1]` · S03 · 风之神殿地下一层有个宝箱被栏杆挡住。把冰柱接到箱子上，从缝里拉出宝箱就能拿到蓝宝石。 |
| 2026-12-03 | [launcher-puzzle](../entries/launcher-puzzle.yml) | launcher | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S27 · 在 Ekochiu Shrine 最后一间，把方块摆在地面凸起的方形装置上，踩按钮把它弹起。等它落回后爬上去，使用倒转乾坤升空，再滑翔到出口。 |
| 2026-12-03 | [ledge-navigation](../entries/ledge-navigation.yml) | ledge | 已补充 · 卡内 `[1]` · S28 · 在萨喜罗瓦神庙避开激光后，用通天术登上移动平台，就能到达下一处突出的窄台。 |
| 2026-12-03 | [let-go-navigation](../entries/let-go-navigation.yml) | let go | 已补充 · 卡内 `[3]` · S50 · 用附近的建材撑住卡邦达手里的招牌，再请他松手。牌子不倒就能领奖，倒了还可以调整支撑再试。 |
| 2026-12-03 | [lethal-combat](../entries/lethal-combat.yml) | lethal | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S106 · 去格鲁德沙漠前按时段准备衣物或料理。白天酷热，夜晚严寒，毫无防护时两种气温都可能致命。 |
| 2026-12-03 | [lever-puzzle](../entries/lever-puzzle.yml) | lever | 已补充 · 卡内 `[1]` · S03 · 风之神殿一层右侧的拉杆断了。用究极手把冰柱装到底座上充当把手，扳动它就能开门。 |
| 2026-12-03 | [levitate-equipment](../entries/levitate-equipment.yml) | levitate | 已补充 · 卡内 `[1]` · S50 · 让浮游石悬在卡邦达的招牌下面托住牌子，再请他松手，检查支撑是否稳固。 |
| 2026-12-03 | [lone-navigation](../entries/lone-navigation.yml) | lone | 已补充 · 卡内 `[1]` · S04 · 从洞中最后一处营火旁的人身后出洞，往北上山，找山顶那棵孤零零的雪松，就能遇到丘栗。 |
| 2026-12-03 | [loot-equipment](../entries/loot-equipment.yml) | loot | 已补充 · 卡内 `[1]` · S66 · 打败蓝色莫力布林后，捡起它掉落的犄角。在材料栏查看这件素材，余料建造攻击力为 13。 |
| 2026-12-03 | [lose-one-s-bearings-navigation](../entries/lose-one-s-bearings-navigation.yml) | lose one's bearings | 已补充 · 卡内 `[2]` · S09 · 在地底找不到洛贝利时，从第一处发光的破魔之根沿营火向西走，到下一处树根旁就能见到他。 |
| 2026-12-03 | [luminous-equipment](../entries/luminous-equipment.yml) | luminous | 已补充 · 卡内 `[1]` · S09 · 在地底找到像发光蘑菇一样的树根，调查后能照亮周围，还会开启传送点。 |
| 2026-12-03 | [map-layer-navigation](../entries/map-layer-navigation.yml) | map layer | 已补充 · 卡内 `[3]` · S93 · 在地图上按方向键上、下切换天空和地表。找空岛传送点时切到天空层，再选已开启的神庙。 |
| 2026-12-03 | [map-legend-navigation](../entries/map-legend-navigation.yml) | map legend | 暂缓 · 已知可标记和查阅地图，仍需原版界面验证该显示或指针操作。 |
| 2026-12-03 | [mayaumekis-shrine-zelda](../entries/mayaumekis-shrine-zelda.yml) | Mayaumekis Shrine | 已补充 · 卡内 `[2]` · S04 · 在通往天空的岛链上跳到飞船的帆上，借反弹升高，再开伞滑向 Mayaumekis Shrine，激活传送点。 |
| 2026-12-03 | [mechanical-linkage-puzzle](../entries/mechanical-linkage-puzzle.yml) | mechanical linkage | 已补充 · 卡内 `[2]` · S03 · 在风之神殿地下一层，把冰柱横接在两组齿轮之间。转动的一端会带动原本静止的另一端，打开闸门。 |
| 2026-12-03 | [melt-away-navigation](../entries/melt-away-navigation.yml) | melt away | 已补充 · 卡内 `[3]` · S34 · 在西海布拉天空诸岛的伊乔欧神庙，拿到右边魔像掉落的喷火盾，在门口冰块前举盾，让火焰融开通路。 |
| 2026-12-03 | [midair-puzzle](../entries/midair-puzzle.yml) | midair | 已补充 · 卡内 `[2]` · S07 · 在空中拉弓瞄准会进入慢动作，方便看清移动中的目标。 |

### E04 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [milestone-general](../entries/milestone-general.yml) | milestone | 已补充 · 卡内 `[1]` · S02 · 击败伊尔巴基亚后，下一段路从山顶转入地底。往火山口跳下，接近地面时开伞。 |
| 2026-12-03 | [miniboss-general](../entries/miniboss-general.yml) | miniboss | 已补充 · 卡内 `[2]` · S38 · 先击中岩家巨人的弱点，趁它倒下时跑到它下方，用通天术登上顶部。 |
| 2026-12-03 | [momentum-puzzle](../entries/momentum-puzzle.yml) | momentum | 不适用 · 物理或几何概念，机关运动不足以证明具体受力或内部模型。可在有可复现实验时重审。 |
| 2026-12-03 | [monster-part-equipment](../entries/monster-part-equipment.yml) | monster part | 已补充 · 卡内 `[2]` · S21 · 把静静萤火虫和怪物素材一起煮成潜行药，喝下后能暂时提升潜行效果。 |
| 2026-12-03 | [mountainside-navigation](../entries/mountainside-navigation.yml) | mountainside | 已补充 · 卡内 `[1]` · S16 · 在三处秘泉中间的山腰找大冰块。取出喷火装置直接朝冰块加热，融化后就能看见洞口。 |
| 2026-12-03 | [nonlinear-navigation](../entries/nonlinear-navigation.yml) | nonlinear | 已补充 · 卡内 `[2]` · S03 · 如果已经解开三把锁，第四把可以挑任意一处还没吹动的涡轮。风之神殿的五把锁没有固定先后。 |
| 2026-12-03 | [north-northwest-navigation](../entries/north-northwest-navigation.yml) | north-northwest | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S127 · 在地图上找到 Spectacle Rock，从那里向北偏西北看，可以找到 Gerudo Canyon Skyview Tower。NNW 位于正北和西北之间。 |
| 2026-12-03 | [obscure-general](../entries/obscure-general.yml) | obscure | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [observation-tower-general](../entries/observation-tower-general.yml) | observation tower | 暂缓 · 须确认是普通观景塔或守卫瞭望塔，不能直接套用鸟望台的发射功能。 |
| 2026-12-03 | [obstruct-puzzle](../entries/obstruct-puzzle.yml) | obstruct | 已补充 · 卡内 `[1]` · S36 · 奥尔汀峡谷鸟望台的门被堵住时，到塔东侧找刚掉落的碎石。站上去用倒转乾坤，就能从上方进塔。 |
| 2026-12-03 | [on-the-verge-of-breaking-combat](../entries/on-the-verge-of-breaking-combat.yml) | on the verge of breaking | 已补充 · 卡内 `[3]` · S85 · 盾牌快坏时，可以把能修复的普通盾交给岩八爪怪吸入，等它吐出后再取回。 |
| 2026-12-03 | [one-shot-combat](../entries/one-shot-combat.yml) | one-shot | 已补充 · 卡内 `[2]` · S59 · 在寒冷地区的遗迹听到空中传来脚步声，抬头找冰雪长袍魔法师。用火属性命中它就能一击击败。 |
| 2026-12-03 | [orbit-puzzle](../entries/orbit-puzzle.yml) | orbit | 已补充 · 卡内 `[1]` · S04 · 等绕着风暴飞行的船靠近，借船帆逐艘弹高。升到云层上方再往风暴中心降落。 |
| 2026-12-03 | [orientation-puzzle](../entries/orientation-puzzle.yml) | orientation | 已补充 · 卡内 `[1]` · S64 · 在吉欧希尼欧神庙先看墙洞的轮廓，再旋转方块，让它从正面看呈相同的形状。穿过墙洞后还可以把它铺成桥。 |
| 2026-12-03 | [overhead-puzzle](../entries/overhead-puzzle.yml) | overhead | 已补充 · 卡内 `[1]` · S03 · 在风之神殿地下一层的塌顶房间，抬头找仍然完整的天花板，在它下方用通天术就能到上层。 |
| 2026-12-03 | [overlook-general](../entries/overlook-general.yml) | overlook | 已补充 · 卡内 `[1]` · S96 · 如果错过了只出现一次的首领，通关后再去哈特诺村研究所找洛贝利，购买精英敌人的图鉴照片。 |
| 2026-12-03 | [parry-combat](../entries/parry-combat.yml) | parry | 已补充 · 卡内 `[2]` · S07 · 敌人的攻击即将碰到盾时按 A，成功防反能让对方短暂失去行动能力，留下反击机会。 |
| 2026-12-03 | [passive-ability-equipment](../entries/passive-ability-equipment.yml) | passive ability | 已补充 · 卡内 `[3]` · S51 · 橡胶紧身服的防电效果在穿着时生效，不用另外按键发动。受到电击时能减轻伤害。 |
| 2026-12-03 | [peak-navigation](../entries/peak-navigation.yml) | peak | 已补充 · 卡内 `[1]` · S04 · 拿回丘栗的弓后，朝新标记爬上海布拉山山顶，再借丘栗的风滑向更高的浮空平台。 |
| 2026-12-03 | [penetrate-puzzle](../entries/penetrate-puzzle.yml) | penetrate | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S128 · 查看岩石巨人的图鉴时，注意它坚硬的石头身体。说明里的 pierce 表示穿透，和 penetrate 在这里的意思相近。 |
| 2026-12-03 | [perspective-general](../entries/perspective-general.yml) | perspective | 已补充 · 卡内 `[1]` · S64 · 过不了吉欧希尼欧神庙的墙洞时，换到正对洞口的视角，比对方块和孔洞的轮廓，再调整方向。 |
| 2026-12-03 | [phase-combat](../entries/phase-combat.yml) | phase | 已补充 · 卡内 `[2]` · S03 · 急冻盖拉进入第二阶段后会放出龙卷风。留意它从下方出现的时机，用丘栗的风避开攻击。 |
| 2026-12-03 | [pikida-stonegrove-skyview-tower-zelda](../entries/pikida-stonegrove-skyview-tower-zelda.yml) | Pikida Stonegrove Skyview Tower | 已补充 · 卡内 `[2]` · S36 · 从海布拉山高处可以滑翔到茨茨齐齐雪原鸟望台。若从山下走，可以用木板接长悬着的断桥。 |
| 2026-12-03 | [pin-navigation](../entries/pin-navigation.yml) | pin | 已补充 · 卡内 `[1]` · S07 · 按下右摇杆打开望远镜，对准远处地点按 A 放图钉，再打开地图就能找到同一标记。 |
| 2026-12-03 | [piston-puzzle](../entries/piston-puzzle.yml) | piston | 暂缓 · 旋转或弹射画面不足以判定方向或机械部件，待明确视角与连接结构。 |
| 2026-12-03 | [point-of-interest-navigation](../entries/point-of-interest-navigation.yml) | point of interest | 已补充 · 卡内 `[2]` · S07 · 看见想稍后再去的地方，可以直接在地图上盖图章。即使图钉用完也能这样记下位置。 |
| 2026-12-03 | [pond-survival](../entries/pond-survival.yml) | pond | 已补充 · 卡内 `[1]` · S17 · 在利特村和白诘报社之间的小岛上找池塘，捉一条精力鲈鱼交给庚珂。如果水面结冰，先推进当地的主线。 |
| 2026-12-03 | [portable-survival](../entries/portable-survival.yml) | portable | 已补充 · 卡内 `[1]` · S72 · 在野外找不到固定的锅时，可以随地取出便携锅烹饪。做完一道料理就会消失。 |
| 2026-12-03 | [potency-equipment](../entries/potency-equipment.yml) | potency | 已补充 · 卡内 `[1]` · S94 · 做过一道料理后，在料理笔记里查看效果。抗寒等级告诉你能抵御多强的寒冷，持续时间告诉你能维持多久。 |
| 2026-12-03 | [projectile-combat](../entries/projectile-combat.yml) | projectile | 已补充 · 卡内 `[1]` · S35 · 在欧亚米欧神庙摘下树上的火焰果，投向高台上的魔像。第一次命中后，第二轮要瞄准移动中的目标。 |
| 2026-12-03 | [prolonged-puzzle](../entries/prolonged-puzzle.yml) | prolonged | 已补充 · 卡内 `[1]` · S72 · 长时间开着载具时，留意装置是否开始闪绿光。这是它即将消失的信号，别把它当成单纯的电量不足。 |
| 2026-12-03 | [propel-puzzle](../entries/propel-puzzle.yml) | propel | 已补充 · 卡内 `[1]` · S27 · 在艾可奇乌神庙先踩按钮让方块沿轨道直线弹出。等它回来，站上去用倒转乾坤，就能搭到对面。 |
| 2026-12-03 | [propeller-puzzle](../entries/propeller-puzzle.yml) | propeller | 已补充 · 卡内 `[1]` · S72 · 左纳乌台车的轮子摩擦小，但车本身不会主动前进。装上风扇，螺旋桨吹出的风就能推动车辆。 |
| 2026-12-03 | [provisions-survival](../entries/provisions-survival.yml) | provisions | 已补充 · 卡内 `[2]` · S21 · 进寒冷地区前，可以把暖暖草果煮成料理。吃下去能暂时御寒。 |
| 2026-12-03 | [quest-giver-navigation](../entries/quest-giver-navigation.yml) | quest giver | 已补充 · 卡内 `[2]` · S05 · 在森林驿站找乐团却接不到委托时，先确认是否已在白诘报社接下调查，再回去和沛恩、米洛央交谈。 |
| 2026-12-03 | [quest-marker-navigation](../entries/quest-marker-navigation.yml) | quest marker | 已补充 · 卡内 `[3]` · S02 · 在奥尔汀地区跟着主线任务标记到鼓隆城，和长老交谈后就知道下一步要去哪儿。 |
| 2026-12-03 | [rage-quit-navigation](../entries/rage-quit-navigation.yml) | rage-quit | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [rauru-s-blessing-zelda](../entries/rauru-s-blessing-zelda.yml) | Rauru's Blessing | 已补充 · 卡内 `[2]` · S74 · 在 Kahatanaum Shrine 看到 Rauru’s Blessing 时，沿直路打开宝箱拿到大的左纳乌能源，再调查祭坛领取祝福之光。 |
| 2026-12-03 | [rebound-puzzle](../entries/rebound-puzzle.yml) | rebound | 已补充 · 卡内 `[1]` · S04 · 在通往天空的岛链上跳到飞船的帆上，借反弹升高，再开伞滑向 Mayaumekis Shrine，激活传送点。 |
| 2026-12-03 | [redundant-navigation](../entries/redundant-navigation.yml) | redundant | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [remaining-general](../entries/remaining-general.yml) | remaining | 已补充 · 卡内 `[1]` · S03 · 在甲板终端查看五把锁，逐个找还没启动的涡轮。全部转起来后回到终端，再调查一次打开舱口。 |
| 2026-12-03 | [repetitive-survival](../entries/repetitive-survival.yml) | repetitive | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [replenish-equipment](../entries/replenish-equipment.yml) | replenish | 已补充 · 卡内 `[1]` · S46 · 把精力蚱蜢和怪物素材一起放进锅里煮成精力药，精力消耗后喝下可以补充精力。 |
| 2026-12-03 | [reset-general](../entries/reset-general.yml) | reset | 已补充 · 卡内 `[1]` · S25 · 在马亚奇诺乌神庙挥杆落空后，再敲一次水晶开关就能让机关复位，等下一颗球滚来再试。 |
| 2026-12-03 | [resonance-equipment](../entries/resonance-equipment.yml) | resonance | 不适用 · 现有义项涉及形态、材料或声光性质。外形、音效或游戏命名无法证明，需明确的本作描述。 |
| 2026-12-03 | [resonate-equipment](../entries/resonate-equipment.yml) | resonate | 不适用 · 现有义项涉及形态、材料或声光性质。外形、音效或游戏命名无法证明，需明确的本作描述。 |
| 2026-12-03 | [respawn-equipment](../entries/respawn-equipment.yml) | respawn | 已补充 · 卡内 `[1]` · S42 · 血月出现后，先前打败的怪物会复活。再次经过清理过的营地时，先观察有没有敌人重新出现。 |
| 2026-12-03 | [rest-stop-navigation](../entries/rest-stop-navigation.yml) | rest stop | 已补充 · 卡内 `[3]` · S18 · 把驿站当作路上的歇脚点时，付费过夜还能攒一点。用住宿券则不加点。 |
| 2026-12-03 | [restless-cricket-zelda](../entries/restless-cricket-zelda.yml) | Restless Cricket | 已补充 · 卡内 `[3]` · S46 · 把精力蚱蜢和怪物素材一起放进锅里煮成精力药，精力消耗后喝下可以补充精力。 |
| 2026-12-03 | [restock-survival](../entries/restock-survival.yml) | restock | 已补充 · 卡内 `[1]` · S63 · 到萨托利山的 Sonapan Shrine 前找大片苹果树。先开启神庙传送点，下次缺食材就能直接回来补给。 |

### E05 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [retreat-combat](../entries/retreat-combat.yml) | retreat | 已补充 · 卡内 `[1]` · S07 · 一次碰到太多敌人时可以先撤离，等准备充分再回来挑战。 |
| 2026-12-03 | [revisit-general](../entries/revisit-general.yml) | revisit | 已补充 · 卡内 `[1]` · S39 · 解锁传送标记器后，从重要物品中选择它并放在脚下。以后可以从地图传送回这个位置。 |
| 2026-12-03 | [riddle-puzzle](../entries/riddle-puzzle.yml) | riddle | 已补充 · 卡内 `[1]` · S16 · 解读秘密温泉的宝藏线索时，在地图上找出 Sturnida、Goflam’s 和 Sherfin’s 三处温泉，再去三者之间找洞口。 |
| 2026-12-03 | [rising-island-chain-zelda](../entries/rising-island-chain-zelda.yml) | Rising Island Chain | 已补充 · 卡内 `[2]` · S04 · 在通往天空的岛链上跳到飞船的帆上，借反弹升高，再开伞滑向 Mayaumekis Shrine，激活传送点。 |
| 2026-12-03 | [roast-cooking](../entries/roast-cooking.yml) | roast | 已补充 · 卡内 `[1]` · S21 · 直接把苹果放在火上，冒烟烤好就及时捡起来。继续留在火里，烤苹果也会烧没。 |
| 2026-12-03 | [rocket-propelled-general](../entries/rocket-propelled-general.yml) | rocket-propelled | 已补充 · 卡内 `[3]` · S30 · 在欧修扎恩乌神庙，把长原木接到墙上的滑块，再装上火箭。启动后滑块会带着原木冲向靶子。 |
| 2026-12-03 | [rospro-pass-skyview-tower-zelda](../entries/rospro-pass-skyview-tower-zelda.yml) | Rospro Pass Skyview Tower | 已补充 · 卡内 `[2]` · S36 · 卡尔加岭鸟望台周围的荆棘挡住路时，可以先用火烧掉荆棘再进塔。 |
| 2026-12-03 | [rotation-puzzle](../entries/rotation-puzzle.yml) | rotation | 已补充 · 卡内 `[1]` · S03 · 在风之神殿塌顶房间上方，把石板接在垂下的杆上当叶片。让丘栗吹动它，趁轴还在转时穿过门。 |
| 2026-12-03 | [rubber-armor-zelda](../entries/rubber-armor-zelda.yml) | Rubber Armor | 已补充 · 卡内 `[2]` · S51 · 在 Whistling Hill Cave 找到橡胶紧身服后穿上，可以减少电击伤害。单穿这一件仍要躲雷。 |
| 2026-12-03 | [rubble-puzzle](../entries/rubble-puzzle.yml) | rubble | 已补充 · 卡内 `[1]` · S16 · 清掉秘密温泉宝藏洞内墙上三处大石堆，水就会流进洞底。积水足够后，隐藏通道会打开。 |
| 2026-12-03 | [run-low-on-combat](../entries/run-low-on-combat.yml) | run low on | 已补充 · 卡内 `[3]` · S89 · 箭快用完时，检查附近的木箱。打碎后有机会捡到成捆的箭，不必每次都回商店。 |
| 2026-12-03 | [rusty-shield-zelda](../entries/rusty-shield-zelda.yml) | Rusty Shield | 已补充 · 卡内 `[3]` · S68 · 在物品栏比较锅盖和生锈的盾，前者的盾防御力为 1，后者为 3。这个数字表示防御力，不能当成剩余耐久。 |
| 2026-12-03 | [scavenge-survival](../entries/scavenge-survival.yml) | scavenge | 已补充 · 卡内 `[1]` · S04 · 在登山口小屋向哈茨打听丘栗，得知他上山搜寻食物。沿山路找大篝火，就能找到洞口。 |
| 2026-12-03 | [scope-navigation](../entries/scope-navigation.yml) | scope | 已补充 · 卡内 `[1]` · S07 · 按下右摇杆打开望远镜，对准远处地点按 A 放图钉，再打开地图就能找到同一标记。 |
| 2026-12-03 | [scourge-general](../entries/scourge-general.yml) | scourge | 已补充 · 卡内 `[1]` · S84 · 在风之神殿看到 Scourge of the Wind Temple 这个称号时，指的就是造成暴风雪的急冻盖拉。击败它后，利特村一带的风雪会停。 |
| 2026-12-03 | [shatter-puzzle](../entries/shatter-puzzle.yml) | shatter | 已补充 · 卡内 `[1]` · S03 · 从天鸟船东侧滑向地下一层，打碎堵在入口的冰柱，就能进入齿轮走廊。 |
| 2026-12-03 | [sheathe-equipment](../entries/sheathe-equipment.yml) | sheathe | 暂缓 · 缺对应该物品的属性或动作说明，需核对具体物品栏、姿势或操作前提。 |
| 2026-12-03 | [sherfin-s-secret-hot-spring-zelda](../entries/sherfin-s-secret-hot-spring-zelda.yml) | Sherfin's Secret Hot Spring | 已补充 · 卡内 `[3]` · S16 · 解读秘密温泉的宝藏线索时，在地图上找出 Sturnida、Goflam’s 和 Sherfin’s 三处温泉，再去三者之间找洞口。 |
| 2026-12-03 | [shock-combat](../entries/shock-combat.yml) | shock | 已补充 · 卡内 `[1]` · S45 · 敌人在水里时，可以把电流果投进水中使其触电。自己也要避开放电区域。 |
| 2026-12-03 | [shock-fruit-zelda](../entries/shock-fruit-zelda.yml) | Shock Fruit | 已补充 · 卡内 `[3]` · S45 · 敌人在水里时，可以把电流果投进水中使其触电。自己也要避开放电区域。 |
| 2026-12-03 | [shoot-down-combat](../entries/shoot-down-combat.yml) | shoot down | 已补充 · 卡内 `[2]` · S04 · 在寻找丘栗的洞窟里，抬头看到天花板上爬行的怪物时，可以把它射落，也可以直接跑过去。 |
| 2026-12-03 | [show-up-navigation](../entries/show-up-navigation.yml) | show up | 已补充 · 卡内 `[2]` · S19 · 白天到柯尔天的摊位却没动静，先别认定任务出了问题。等到夜里再找发亮的气球。 |
| 2026-12-03 | [side-quest-navigation](../entries/side-quest-navigation.yml) | side quest | 已补充 · 卡内 `[1]` · S17 · 丘栗的主线结束后，庚珂想做鱼肉派。把一条精力鲈鱼交给她，得到的回礼是炖水果。 |
| 2026-12-03 | [signpost-navigation](../entries/signpost-navigation.yml) | signpost | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S129 · 沿死亡之山的路前进时，读第 4 号路标可以辨认鼓隆城的方向。登山路上另有指示牌提醒前方是奥尔汀桥。 |
| 2026-12-03 | [single-use-equipment](../entries/single-use-equipment.yml) | single-use | 已补充 · 卡内 `[1]` · S72 · 附近没有固定料理锅时可以取出便携锅。它只能做一道料理，先选好这次最需要的食材。 |
| 2026-12-03 | [skeletal-equipment](../entries/skeletal-equipment.yml) | skeletal | 已补充 · 卡内 `[1]` · S58 · 夜里遇到骷髅波克布林，骨架散开时还要留意头骨。头骨完好，它就能重新拼起来继续战斗。 |
| 2026-12-03 | [skull-navigation](../entries/skull-navigation.yml) | skull | 已补充 · 卡内 `[1]` · S58 · 夜里遇到骷髅波克布林，骨架散开时还要留意头骨。头骨完好，它就能重新拼起来继续战斗。 |
| 2026-12-03 | [slippery-puzzle](../entries/slippery-puzzle.yml) | slippery | 已补充 · 卡内 `[1]` · S21 · 雨天爬湿墙容易滑落，喝黏黏药能减少打滑，但仍可能滑下来。 |
| 2026-12-03 | [slow-motion-puzzle](../entries/slow-motion-puzzle.yml) | slow motion | 已补充 · 卡内 `[1]` · S07 · 在空中拉弓瞄准会进入慢动作，方便看清移动中的目标。 |
| 2026-12-03 | [soar-puzzle](../entries/soar-puzzle.yml) | soar | 已补充 · 卡内 `[1]` · S04 · 等绕着风暴飞行的船靠近，借船帆逐艘弹高。升到云层上方再往风暴中心降落。 |
| 2026-12-03 | [solid-puzzle](../entries/solid-puzzle.yml) | solid | 不适用 · 现有义项涉及形态、材料或声光性质。外形、音效或游戏命名无法证明，需明确的本作描述。 |
| 2026-12-03 | [spatial-awareness-navigation](../entries/spatial-awareness-navigation.yml) | spatial awareness | 已补充 · 卡内 `[3]` · S64 · 在吉欧希尼欧神庙先看墙洞的轮廓，再旋转方块，让它从正面看呈相同的形状。穿过墙洞后还可以把它铺成桥。 |
| 2026-12-03 | [spatial-reasoning-navigation](../entries/spatial-reasoning-navigation.yml) | spatial reasoning | 已补充 · 卡内 `[2]` · S64 · 在吉欧希尼欧神庙先看墙洞的轮廓，再旋转方块，让它从正面看呈相同的形状。穿过墙洞后还可以把它铺成桥。 |
| 2026-12-03 | [spell-equipment](../entries/spell-equipment.yml) | spell | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S130 · 遇到 Electric Wizzrobe 时留意天气，它能施法引来雷暴。打倒它后，由它引起的异常天气就会恢复正常。 |
| 2026-12-03 | [spellcaster-equipment](../entries/spellcaster-equipment.yml) | spellcaster | 已补充 · 卡内 `[2]` · S59 · 在寒冷地区的遗迹听到头顶有脚步声，抬头找施放寒气的冰雪长袍魔法师。被寒气击中会暂时无法移动。 |
| 2026-12-03 | [spiral-puzzle](../entries/spiral-puzzle.yml) | spiral | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S36 · 前往拉聂尔山鸟望台时，沿着绕山上升的路一直走到山顶。用 spiral 描述这条路，就是说它一圈圈盘旋而上。 |
| 2026-12-03 | [stab-combat](../entries/stab-combat.yml) | stab | 暂缓 · 需要可定位的敌人动作与实际结果，避免把普通移动或受击当成特定招式。 |
| 2026-12-03 | [stackable-puzzle](../entries/stackable-puzzle.yml) | stackable | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S131 · 在 Ihen-a Shrine 第一间，用究极手把四块绿色石板一块叠在另一块上，再爬上去跳到高台。stackable 描述这些石板可以层层叠放。 |
| 2026-12-03 | [stagger-combat](../entries/stagger-combat.yml) | stagger | 已补充 · 卡内 `[1]` · S07 · 成功防反会让敌人短暂失去行动能力。趁它还没恢复，靠近反击。 |
| 2026-12-03 | [stalkoblin-zelda](../entries/stalkoblin-zelda.yml) | Stalkoblin | 已补充 · 卡内 `[1]` · S58 · 夜里遇到骷髅波克布林，骨架散开时还要留意头骨。头骨完好，它就能重新拼起来继续战斗。 |
| 2026-12-03 | [stamella-shroom-zelda](../entries/stamella-shroom-zelda.yml) | Stamella Shroom | 已补充 · 卡内 `[2]` · S71 · 把精力蘑菇下锅做成恢复精力的料理，攀爬消耗精力后可以吃一份补回来。 |
| 2026-12-03 | [stamina-management-survival](../entries/stamina-management-survival.yml) | stamina management | 已补充 · 卡内 `[2]` · S75 · 驯服黄金马时，从背后蹲着靠近，骑上后连续按 L。若总被甩下来，除了按键速度，也要检查精力够不够。 |
| 2026-12-03 | [staminoka-bass-zelda](../entries/staminoka-bass-zelda.yml) | Staminoka Bass | 已补充 · 卡内 `[2]` · S17 · 在利特村和白诘报社之间的小岛上找池塘，捉一条精力鲈鱼交给庚珂。如果水面结冰，先推进当地的主线。 |
| 2026-12-03 | [stamp-navigation](../entries/stamp-navigation.yml) | stamp | 已补充 · 卡内 `[1]` · S07 · 看见想稍后再去的地方，可以直接在地图上盖图章。即使图钉用完也能这样记下位置。 |
| 2026-12-03 | [stamper-general](../entries/stamper-general.yml) | stamper | 不适用 · 现实物品义，不能把究极手粘接或地图图章当作该工具。出现对应实物操作再审。 |
| 2026-12-03 | [standalone-puzzle](../entries/standalone-puzzle.yml) | standalone | 已补充 · 卡内 `[2]` · S16 · 在三处秘泉中间的山腰找大冰块。取出喷火装置直接朝冰块加热，融化后就能看见洞口。 |
| 2026-12-03 | [start-all-over-again-combat](../entries/start-all-over-again-combat.yml) | start all over again | 已补充 · 卡内 `[2]` · S02 · 在伊尔巴基亚战中若从翼上掉下去，可能得从头再打。起飞后先控制好方向，再靠近目标。 |
| 2026-12-03 | [stash-equipment](../entries/stash-equipment.yml) | stash | 已补充 · 卡内 `[1]` · S86 · 只剩一颗克洛格的果实时，看看还有哪类袋子没扩过。各类第一次扩充只要一颗，第二次要两颗。 |
| 2026-12-03 | [stationary-puzzle](../entries/stationary-puzzle.yml) | stationary | 已补充 · 卡内 `[1]` · S03 · 在风之神殿地下一层，把冰柱横接在两组齿轮之间。转动的一端会带动原本静止的另一端，打开闸门。 |
| 2026-12-03 | [steep-learning-curve-navigation](../entries/steep-learning-curve-navigation.yml) | steep learning curve | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |

### E06 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [stock-up-on-combat](../entries/stock-up-on-combat.yml) | stock up on | 已补充 · 卡内 `[2]` · S63 · 到萨托利山的 Sonapan Shrine 前找大片苹果树。先开启神庙传送点，下次缺食材就能直接回来补给。 |
| 2026-12-03 | [stockpile-equipment](../entries/stockpile-equipment.yml) | stockpile | 已补充 · 卡内 `[1]` · S63 · 用究极手移动原木，碰落萨托利山果树上的苹果，再集中捡起地上的果子，省去逐棵爬树的工夫。 |
| 2026-12-03 | [stormwind-ark-zelda](../entries/stormwind-ark-zelda.yml) | Stormwind Ark | 已补充 · 卡内 `[2]` · S03 · 降落在天鸟船后先调查甲板上的终端，查看五把锁。让丘栗吹动五处涡轮，再调查终端打开中央舱口。 |
| 2026-12-03 | [strafe-combat](../entries/strafe-combat.yml) | strafe | 已补充 · 卡内 `[2]` · S02 · 戴面具的阿沅发动滚动攻击时，朝侧方移动，让他从身边滚过，撞墙后就会短暂晕眩。 |
| 2026-12-03 | [stun-combat](../entries/stun-combat.yml) | stun | 已补充 · 卡内 `[1]` · S07 · 敌人的攻击即将碰到盾时按 A，成功防反能让对方短暂失去行动能力，留下反击机会。 |
| 2026-12-03 | [sturnida-secret-hot-spring-zelda](../entries/sturnida-secret-hot-spring-zelda.yml) | Sturnida Secret Hot Spring | 已补充 · 卡内 `[3]` · S16 · 解读秘密温泉的宝藏线索时，在地图上找出 Sturnida、Goflam’s 和 Sherfin’s 三处温泉，再去三者之间找洞口。 |
| 2026-12-03 | [submerged-puzzle](../entries/submerged-puzzle.yml) | submerged | 已补充 · 12 月 15 日复核 · 卡内 `[2]` · S132 · 把食材浸入冰冷的水中，有些会冻起来。submerged 描述食材没入水里的状态。 |
| 2026-12-03 | [survey-navigation](../entries/survey-navigation.yml) | survey | 已补充 · 卡内 `[1]` · S07 · 从空中勘察地面时，即使正在下落也能按下右摇杆打开望远镜，对准目标按 A 放置图钉。 |
| 2026-12-03 | [synchronize-motion](../entries/synchronize-motion.yml) | synchronize | 已补充 · 卡内 `[2]` · S03 · 在齿轮走廊把冰柱接到两边的齿轮上，让原本静止的一端跟着另一端转动。两边联动时门就会打开。 |
| 2026-12-03 | [synergy-equipment](../entries/synergy-equipment.yml) | synergy | 已补充 · 卡内 `[1]` · S04 · 找回丘栗的弓时，让丘栗向前送风，趁风还在打开滑翔帆，就能飞到怪物下方的平台。 |
| 2026-12-03 | [take-cover-combat](../entries/take-cover-combat.yml) | take cover | 已补充 · 卡内 `[3]` · S34 · 在伊乔欧神庙用石板盾挡开喷来的火焰，穿过通道。下一间还能借火箭盾升空，滑到终点。 |
| 2026-12-03 | [take-down-combat](../entries/take-down-combat.yml) | take down | 已补充 · 卡内 `[2]` · S10 · 打败可盖大人后，别漏掉回监视堡垒向乔舒亚报告这一步。她会给你热气球的设计图石板。 |
| 2026-12-03 | [talonto-peak-zelda](../entries/talonto-peak-zelda.yml) | Talonto Peak | 已补充 · 卡内 `[2]` · S65 · 从海布拉山南岳的洞窟出来，往波克布林营地北边的山顶走。夏利巴山上那棵孤树就是找丘栗的地标。 |
| 2026-12-03 | [tedious-survival](../entries/tedious-survival.yml) | tedious | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [terminal-general](../entries/terminal-general.yml) | terminal | 已补充 · 卡内 `[1]` · S03 · 降落在天鸟船后先调查甲板上的终端，查看五把锁。让丘栗吹动五处涡轮，再调查终端打开中央舱口。 |
| 2026-12-03 | [thaw-puzzle](../entries/thaw-puzzle.yml) | thaw | 已补充 · 卡内 `[1]` · S03 · 在风之神殿地下一层找到冻住的拉杆，先融冰再开门，就能拿到里面的盾牌。 |
| 2026-12-03 | [thrust-combat](../entries/thrust-combat.yml) | thrust | 暂缓 · 需要可定位的敌人动作与实际结果，避免把普通移动或受击当成特定招式。 |
| 2026-12-03 | [time-consuming-navigation](../entries/time-consuming-navigation.yml) | time-consuming | 不适用 · 个人感受或评价。若有明确影响操作结果的具体对照，再审。 |
| 2026-12-03 | [topple-over-navigation](../entries/topple-over-navigation.yml) | topple over | 已补充 · 卡内 `[2]` · S50 · 用附近的建材撑住卡邦达手里的招牌，再请他松手。牌子不倒就能领奖，倒了还可以调整支撑再试。 |
| 2026-12-03 | [tornado-combat](../entries/tornado-combat.yml) | tornado | 已补充 · 卡内 `[1]` · S03 · 急冻盖拉进入第二阶段后会放出龙卷风。留意它从下方出现的时机，用丘栗的风避开攻击。 |
| 2026-12-03 | [trajectory-puzzle](../entries/trajectory-puzzle.yml) | trajectory | 已补充 · 卡内 `[1]` · S41 · 在雷恩伊杰神庙，把板子斜架在缺口前，再敲黄色柱子放球。调整坡面，让球飞越缺口落进对面球槽。 |
| 2026-12-03 | [trampoline-puzzle](../entries/trampoline-puzzle.yml) | trampoline | 已补充 · 卡内 `[1]` · S04 · 在通往天空的岛链上跳到飞船的帆上，借反弹升高，再开伞滑向 Mayaumekis Shrine，激活传送点。 |
| 2026-12-03 | [transmit-puzzle](../entries/transmit-puzzle.yml) | transmit | 已补充 · 卡内 `[2]` · S03 · 在风之神殿地下一层，把冰柱横接在两组齿轮之间。转动的一端会带动原本静止的另一端，打开闸门。 |
| 2026-12-03 | [trial-and-error-navigation](../entries/trial-and-error-navigation.yml) | trial and error | 已补充 · 卡内 `[2]` · S25 · 在马亚奇诺乌神庙打不准滚球时，先敲开关复位。下一次把挥杆时机提前或推迟一点，观察球往哪里飞。 |
| 2026-12-03 | [turbine-puzzle](../entries/turbine-puzzle.yml) | turbine | 已补充 · 卡内 `[1]` · S03 · 风之神殿里，找到涡轮后请丘栗朝它送风。叶片转起来，中央舱口就会解开一把锁。 |
| 2026-12-03 | [unblock-puzzle](../entries/unblock-puzzle.yml) | unblock | 已补充 · 卡内 `[1]` · S16 · 清掉秘密温泉宝藏洞内墙上三处大石堆，水就会流进洞底。积水足够后，隐藏通道会打开。 |
| 2026-12-03 | [unclog-puzzle](../entries/unclog-puzzle.yml) | unclog | 已补充 · 卡内 `[1]` · S16 · 清掉洞壁上堵住三股泉水的石堆，让水流到洞底，隐藏通道就会打开。 |
| 2026-12-03 | [underside-puzzle](../entries/underside-puzzle.yml) | underside | 已补充 · 卡内 `[1]` · S03 · 从天鸟船侧面滑到船底，回身寻找船体下方的小房间。滑翔距离不够时让丘栗送一阵风。 |
| 2026-12-03 | [unintuitive-navigation](../entries/unintuitive-navigation.yml) | unintuitive | 已补充 · 卡内 `[2]` · S33 · 在欧罗奇乌姆神庙通过第二组门、清掉魔像后，故意碰这里的激光，让地板打开。落到下层后再避开光束去拿小钥匙。 |
| 2026-12-03 | [unlit-puzzle](../entries/unlit-puzzle.yml) | unlit | 已补充 · 卡内 `[1]` · S04 · 找丘栗时，洞窟深处有未点燃的营火，可以用火焰果点着它，再继续沿通道前进。 |
| 2026-12-03 | [upward-puzzle](../entries/upward-puzzle.yml) | upward | 已补充 · 卡内 `[1]` · S04 · 在寻找丘栗的洞窟里，遇到向上的气流就打开滑翔帆，升到高处后落在洞壁开口。 |
| 2026-12-03 | [versatile-general](../entries/versatile-general.yml) | versatile | 已补充 · 卡内 `[1]` · S34 · 在伊乔欧神庙用石板盾挡开喷来的火焰，穿过通道。下一间还能借火箭盾升空，滑到终点。 |
| 2026-12-03 | [vicinity-navigation](../entries/vicinity-navigation.yml) | vicinity | 已补充 · 卡内 `[1]` · S04 · 找丘栗时，沿山路寻找洞口的大篝火。进洞向里面的人打听，就能知道丘栗往洞穴深处去了。 |
| 2026-12-03 | [volatile-equipment](../entries/volatile-equipment.yml) | volatile | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S133 · 查看炸弹花的图鉴说明，留意它遇火或电时有爆炸危险。用 volatile 形容它，强调条件一变就可能突然发生危险。 |
| 2026-12-03 | [vortex-puzzle](../entries/vortex-puzzle.yml) | vortex | 已补充 · 卡内 `[1]` · S03 · 从风暴上方往中央平静处俯冲，落到风之神殿甲板后调查终端，就能开通传送点。 |
| 2026-12-03 | [vow-general](../entries/vow-general.yml) | vow | 已补充 · 卡内 `[1]` · S73 · 在重要物品栏选中贤者的盟约，可以召唤对应的分身。想让分身离开时，再选同一件物品并选择 Dismiss。 |
| 2026-12-03 | [vow-of-tulin-sage-of-wind-zelda](../entries/vow-of-tulin-sage-of-wind-zelda.yml) | Vow of Tulin, Sage of Wind | 已补充 · 卡内 `[4]` · S04 · 完成利特村的丘栗主线后，使用盟约召唤丘栗的分身，就能在滑翔时借他的风前进。 |
| 2026-12-03 | [walkthrough-navigation](../entries/walkthrough-navigation.yml) | walkthrough | 已补充 · 卡内 `[2]` · S90 · 忘了任务进行到哪一步时，按减号打开菜单，再切换到冒险日志，先读当前任务的提示。仍然卡住再按任务名查攻略。 |
| 2026-12-03 | [watchtower-general](../entries/watchtower-general.yml) | watchtower | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S134 · 在沙漠里找 Kara Kara Bazaar 时，先找高高的瞭望塔。旅人会提示你用这座塔估计离集市还有多远。 |
| 2026-12-03 | [water-level-puzzle](../entries/water-level-puzzle.yml) | water level | 已补充 · 卡内 `[1]` · S16 · 清掉秘密温泉宝藏洞内墙上三处大石堆，水就会流进洞底。积水足够后，隐藏通道会打开。 |
| 2026-12-03 | [water-source-puzzle](../entries/water-source-puzzle.yml) | water source | 已补充 · 卡内 `[2]` · S29 · 在卡达乌纳里神庙启动水龙头，往熔岩上浇水做出落脚点。往左边继续浇水还能搭出台阶去拿宝箱。 |
| 2026-12-03 | [waypoint-navigation](../entries/waypoint-navigation.yml) | waypoint | 已补充 · 卡内 `[1]` · S04 · 取回丘栗的弓、听完同伴的对话后，地图上会出现新的目标点。朝海布拉山山顶上方的标记走。 |
| 2026-12-03 | [weapon-trait-equipment](../entries/weapon-trait-equipment.yml) | weapon trait | 已补充 · 卡内 `[2]` · S56 · 查看左纳尼乌姆之枪的特性，再给它组合左纳乌装置。除了素材本身的作用，枪的特性还会带来额外的攻击力加成。 |
| 2026-12-03 | [wear-out-combat](../entries/wear-out-combat.yml) | wear out | 已补充 · 卡内 `[2]` · S49 · 敲矿床会消耗装备耐久。准备连续采矿时，可以先留一件备用装备，以免中途损坏。 |
| 2026-12-03 | [west-hebra-sky-archipelago-zelda](../entries/west-hebra-sky-archipelago-zelda.yml) | West Hebra Sky Archipelago | 已补充 · 卡内 `[3]` · S34 · 在西海布拉天空诸岛的伊乔欧神庙，拿到右边魔像掉落的喷火盾，在门口冰块前举盾，让火焰融开通路。 |
| 2026-12-03 | [whereabouts-navigation](../entries/whereabouts-navigation.yml) | whereabouts | 已补充 · 卡内 `[1]` · S37 · 完成鼓隆城的阿沅主线后，到死亡之山北侧两座蜥蜴形湖泊之间，打开被岩石封住的入口，就能进洞寻找神兽兵装·鲁达尼亚。 |
| 2026-12-03 | [winding-navigation](../entries/winding-navigation.yml) | winding | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S36 · 去拉聂尔山鸟望台时，先备好防寒料理，再沿弯弯曲曲的山路走到山顶。winding 描述沿途不断转弯的路线。 |
| 2026-12-03 | [wizard-general](../entries/wizard-general.yml) | wizard | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S130 · 翻图鉴找能召来雷暴的魔法师时，认准 Electric Wizzrobe。wizard 可以用来描述这类会施法的角色，图鉴里要查的是具体名称。 |
| 2026-12-03 | [worthwhile-navigation](../entries/worthwhile-navigation.yml) | worthwhile | 已补充 · 卡内 `[1]` · S04 · 沿岛链刚到 Mayaumekis Shrine 时，离风暴顶端还有一段路。先开传送点，补给后就能直接回来。 |
| 2026-12-03 | [zonai-charge-zelda](../entries/zonai-charge-zelda.yml) | Zonai Charge | 已补充 · 卡内 `[2]` · S07 · 把左纳乌能源投入装置制造机可以换取装置。用过后还能从地图查看这台机器的出货种类。 |

### E07 · 2 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [zonaite-powered-zelda](../entries/zonaite-powered-zelda.yml) | Zonaite-Powered | 已补充 · 卡内 `[2]` · S56 · 查看左纳尼乌姆之枪的特性，再给它组合左纳乌装置。除了素材本身的作用，枪的特性还会带来额外的攻击力加成。 |
| 2026-12-03 | [zonaite-spear-zelda](../entries/zonaite-spear-zelda.yml) | Zonaite Spear | 已补充 · 卡内 `[2]` · S56 · 查看左纳尼乌姆之枪的特性，再给它组合左纳乌装置。除了素材本身的作用，枪的特性还会带来额外的攻击力加成。 |

## Batch F

### F01 · 13 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-10-28 | [blocker-workflow](../entries/blocker-workflow.yml) | blocker | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-11-19 | [complete-workflow](../entries/complete-workflow.yml) | complete | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [defer-tech](../entries/defer-tech.yml) | defer | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [inaccessible-tech](../entries/inaccessible-tech.yml) | inaccessible | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [independently-tech](../entries/independently-tech.yml) | independently | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [limitation-tech](../entries/limitation-tech.yml) | limitation | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [occupied-workflow](../entries/occupied-workflow.yml) | occupied | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [remain-unchanged-workflow](../entries/remain-unchanged-workflow.yml) | remain unchanged | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [reproduce-tech](../entries/reproduce-tech.yml) | reproduce | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [reproducible-tech](../entries/reproducible-tech.yml) | reproducible | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-10-28 | [reserve-workflow](../entries/reserve-workflow.yml) | reserve | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-11-19 | [resume-workflow](../entries/resume-workflow.yml) | resume | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |
| 2026-11-03 | [workaround-tech](../entries/workaround-tech.yml) | workaround | 不适用 · 当前语境限定软件任务、验证或资源管理。若新增同义的游戏语境再审，不把普通通关类比成工作流。 |

## Batch G

### G01 · 7 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-11-04 | [dagger-weapon](../entries/dagger-weapon.yml) | dagger | 暂缓 · 沿用原结论。短剑或弯刀的外形不足以确认是匕首。暂缺可核实的独立装备或剧情用例。 |
| 2026-11-20 | [decompose-general](../entries/decompose-general.yml) | decompose | 暂缓 · 沿用原结论。本作有武器腐朽的背景，但未找到适合当前生物腐解义项的场景。 |
| 2026-11-04 | [eagle-general](../entries/eagle-general.yml) | eagle | 暂缓 · 沿用原结论。会飞、有喙或外形像猛禽不足以确认是鹰。暂缺本作中能核对物种的用例。 |
| 2026-11-04 | [integrity-general](../entries/integrity-general.yml) | integrity | 已补充 · 12 月 15 日复核 · 卡内 `[1]` · S135 · 打开希多的人物档案，读到他无私地守护卓拉领地时，留意 integrity。这里说的是他为人正直。 |
| 2026-11-20 | [quicksave-game](../entries/quicksave-game.yml) | quicksave | 暂缓 · 沿用原结论。已有批次记录了本作的手动存档和自动存档。尚未核实另有独立的快捷存档操作。 |
| 2026-11-04 | [sear-cooking](../entries/sear-cooking.yml) | sear | 已覆盖 · 卡内 `[1]` · S136 · 把岩石烤肉交给 Cooke 后，留意奖励名 Seared Gourmet Steak。seared 描述成品，任务中不用自己煎肉。 |
| 2026-11-04 | [waistguard-clothing](../entries/waistguard-clothing.yml) | waistguard | 已补充 · 12 月 15 日复核 · 卡内 `[3]` · S102 · 在防具栏找到 Zonaite Waistguard（左纳尼乌姆之前挂）。穿上这件护腰能提高左纳乌装置的能源利用效率。 |

## 证据索引

S 编号供本表查阅。卡内编号对应词条自己的 References，后面的中文是实际写入的玩法段落。相同场景可以帮助理解几个不同的词。路线和操作均为可选示例，除非来源明确列为任务条件。只采用下列页面中可读的本作内容。

| 编号 | 页面 | 核对位置与内容 |
| --- | --- | --- |
| S01 | [Fire Temple Walkthrough: Route, 5 Gongs, Chests (TotK)](<https://questfern.com/totk/guides/fire-temple-walkthrough/>) | 火之神殿·五面锣的位置与通路 |
| S02 | [TotK - Yunobo of Goron City Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-yunobo-of-goron-city-walkthrough/>) | 总部矿车、购甲、面具战、登山、伊尔巴基亚及火山口下方的破魔之根 |
| S03 | [Wind Temple Walkthrough: Route, 5 Turbines, Chests (TotK)](<https://questfern.com/totk/guides/wind-temple-walkthrough/>) | 登船和终端、五个涡轮房间、宝箱表、急冻盖拉第二阶段 |
| S04 | [TotK - Tulin of Rito Village Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-tulin-of-rito-village-walkthrough/>) | 山洞找人、丘栗送风、海布拉山与岛链攀登、航路标记和盟约奖励 |
| S05 | [All Great Fairy Locations and Unlock Quests · Zelda TOTK · FinalBoss.io](<https://finalboss.io/zelda-totk-all-great-fairy-locations-and-unlock-quests>) | 报社前置、各驿站对应乐手、牵引条件和大妖精的开启顺序 |
| S06 | [Pony Point](<https://www.zeldadungeon.net/wiki/Pony_Point>) | 获取途径与驿站柜台对话；住宿与点数 |
| S07 | [More tips for your The Legend of Zelda: Tears of the Kingdom adventures! · News · Nintendo UK](<https://www.nintendo.com/en-gb/News/2023/July/More-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventures--2411783.html>) | 技巧 1–12 中的主线、地图、扩容、拆分、驯马、驿站、图鉴、制造机和战斗示例 |
| S08 | [TotK Bargainer Statues: All 7 Locations, Poe Prices and Rewards](<https://questfern.com/totk/guides/bargainer-statues/>) | 魄的面值、监视堡垒首次交付与交易表；兑换材料与地底采集 |
| S09 | [TotK - Camera Work in the Depths Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-camera-work-in-the-depths-walkthrough/>) | 跳入深穴、沿营火寻找洛贝利及拍照回报 |
| S10 | [TotK A Mystery in the Depths Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-a-mystery-in-the-depths-walkthrough/>) | 壁画线索、修车演示、战后奖励；修车与回报；地底修车与任务推进 |
| S11 | [TotK - A Deal With the Statue Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-a-deal-with-the-statue-walkthrough/>) | 取回心之容器与交换价格 |
| S12 | [TotK Messages from an Ancient Era Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-messages-from-an-ancient-era-walkthrough/>) | 监视堡垒接任务及卡卡利科村研究点；任务背景与交付十二张照片 |
| S13 | [TotK - The Dragon's Tears Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-dragons-tears-walkthrough/>) | 忘却神殿入口与对话 |
| S14 | [TotK - The Flute Player's Plan Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-flute-players-plan-walkthrough/>) | 高原驿站树上接任务、收集及夜间演出；夜间捕捉与交付；萤火虫捕捉 |
| S15 | [TotK The Hornist's Dramatic Escape Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-hornists-dramatic-escape-walkthrough/>) | 坑中马车的组装与乘车步骤；坑中抬车脱困 |
| S16 | [TotK Treasure of the Secret Springs Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-treasure-of-the-secret-springs-walkthrough/>) | 三处秘泉、山腰洞口与洞底来水步骤 |
| S17 | [TotK Genli's Home Cooking Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-genlis-home-cooking-walkthrough/>) | 利特村委托与精力鲈鱼出没处；精力鲈鱼捕捉条件 |
| S18 | [TotK · All Pony Points Rewards - What Are Pony Points? · Nintendo Life](<https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-all-pony-points-rewards-what-are-pony-points>) | 账本操作及累计奖励表；驿站住宿与点数、40 点折扣 |
| S19 | [Koltin Locations and Bubbul Gem Rewards · Zelda TOTK · FinalBoss.io](<https://finalboss.io/zelda-totk-koltin-locations-and-bubbul-gem-rewards>) | 鲁皮湖初遇、首次交付与夜间摊位；夜间出现的气球摊 |
| S20 | [TotK Battery Upgrades: Energy Wells, Costs and Max](<https://questfern.com/totk/guides/battery-upgrades/>) | Energy Well 费用与结晶换算表；兑换比例与电池扩容 |
| S21 | [TotK · Best Recipes - How To Cook, Full Recipe List · Nintendo Life](<https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-best-recipes-how-to-cook-full-recipe-list>) | How to cook、状态效果与药剂；烤制与锅底火源 |
| S22 | [TotK · All Paraglider Fabrics - Full List, Locations, How To Change · Nintendo Life](<https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-all-paraglider-fabrics-full-list-locations-how-to-change>) | 布料更换步骤与报社奖励条目；调查队布料解锁条件；染坊收费与外观说明 |
| S23 | [TotK - The Incomplete Stable Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-incomplete-stable-walkthrough/>) | 南门接任务、屋顶拼合和寄马 |
| S24 | [TotK - Who Goes There? Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-who-goes-there-walkthrough/>) | 避难壕声音来源与回报；避难壕入口 |
| S25 | [TotK - Mayachin Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-mayachin-shrine-walkthrough/>) | 旋转机关与击球复位步骤；击球时机；击球装置 |
| S26 | [TotK - Marakuguc Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-marakuguc-shrine-walkthrough/>) | 第一段断桥 |
| S27 | [TotK - Ekochiu Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-ekochiu-shrine-walkthrough/>) | 轨道方块与落水方块 |
| S28 | [TotK - Sahirow Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-sahirow-shrine-walkthrough/>) | 激光走廊与移动平台 |
| S29 | [TotK - Kadaunar Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-kadaunar-shrine-walkthrough/>) | 水龙头造平台与左侧宝箱 |
| S30 | [TotK - Oshozan-u Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-oshozan-u-shrine-walkthrough/>) | 第一间的火箭装置；齿轮带动原木 |
| S31 | [TotK - Mayausiy Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-mayausiy-shrine-walkthrough/>) | 忘却神殿后方的洞口 |
| S32 | [TotK - Susuyai Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-susuyai-shrine-walkthrough/>) | 逆向滚动地面；末段轨道平台 |
| S33 | [TotK - Orochium Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-orochium-shrine-walkthrough/>) | 第二组门后的陷阱 |
| S34 | [TotK - Ijo-o Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-ijo-o-shrine-walkthrough/>) | 西海布拉天空诸岛入口冰障；第二间挡火与最后一间升空 |
| S35 | [TotK - Yamiyo Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-yamiyo-shrine-walkthrough/>) | 投掷训练的两个阶段 |
| S36 | [TotK - All Skyview Tower Locations](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-all-skyview-tower-locations/>) | 鸟望台 3、4、6 的入口；海拉鲁平原鸟望台入口与桥上障碍；塔顶入口，另见鸟望台 11、13、15 的维修与路线 |
| S37 | [TotK - The Hidden Treasure at Lizard Lakes Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-hidden-treasure-at-lizard-lakes-walkthrough/>) | 两座蜥蜴湖之间的洞口与宝箱 |
| S38 | [TotK · How To Beat A Battle Talus · Nintendo Life](<https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-how-to-beat-a-battle-talus>) | 岩家巨人的弱点与通天术路线；岩家巨人接近与通天术 |
| S39 | [TotK · How To Create Fast Travel Points, How To Use Travel Medallions · Nintendo Life](<https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-how-to-create-fast-travel-points-how-to-use-travel-medallions>) | 阿卡莱实验室宝箱、安装与放置步骤 |
| S40 | [Sepapa Shrine](<https://www.zeldadungeon.net/wiki/Sepapa_Shrine>) | 火把渡水与回程 |
| S41 | [Ren-iz Shrine](<https://zeldadungeon.net/wiki/Ren-iz_Shrine>) | 第一间斜坡与球槽 |
| S42 | [Blood Moon - Zelda Wiki](<https://zeldawiki.wiki/wiki/Blood_Moon>) | Tears of the Kingdom 段落 |
| S43 | [TotK Horses: All 14 Stables, Special Horses, Pony Points, Gear](<https://questfern.com/totk/guides/horses/>) | 黄金马支线奖励；驿站面板的马匹属性说明 |
| S44 | [TotK All Memory Locations](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-all-memory-locations/>) | 回忆列表第 5、10 项 |
| S45 | [TotK · How To Throw Items & Best Throwable Items · Nintendo Life](<https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-how-to-throw-items-and-best-throwable-items>) | Shock Fruit 与回旋镖组合 |
| S46 | [Energizing Elixir Recipe in TOTK: Ingredients and Effects](<https://ragequit.gg/zelda/totk/recipes/energizing-elixir/>) | 精力药配方与效果 |
| S47 | [TotK · Sensor + - How To Unlock & Uses - GameWith](<https://gamewith.net/zelda-totk/article/show/39210>) | Sensor + 设置菜单及已登记条件；切换回神庙感应器 |
| S48 | [TotK · How To Save Guide - Can You Stop Autosave? - GameWith](<https://gamewith.net/zelda-totk/article/show/38883>) | 自动覆盖说明与系统菜单手动保存 |
| S49 | [TotK · Ore Deposit - How To Mine Black Rocks Guide - GameWith](<https://gamewith.net/zelda-totk/article/show/38917>) | 黑色矿床的掉落物与耐久消耗 |
| S50 | [TotK · Hudson Signs - Locations & How To Support - GameWith](<https://gamewith.net/zelda-totk/article/show/39417>) | 扶牌、松手检验与重试；招牌支撑 |
| S51 | [TotK · Rubber Armor - Upgrade & How To Get - GameWith](<https://gamewith.net/zelda-totk/article/show/40438>) | Whistling Hill Cave 与防电效果；防电效果 |
| S52 | [TotK · Sage Abilities Guide - How To Get & Upgrade - GameWith](<https://gamewith.net/zelda-totk/article/show/39062>) | 贤者能力的再次使用间隔 |
| S53 | [TotK · A Mystery In The Depths Walkthrough Guide - GameWith](<https://gamewith.net/zelda-totk/article/show/39063>) | 伊亚斯斯之根、雕像朝向、废矿及战后交谈 |
| S54 | [Pico Pond Cave](<https://www.zeldadungeon.net/wiki/index.php?mobileaction=toggle_view_desktop&title=Pico_Pond_Cave>) | 洞口位置与初次委托 |
| S55 | [Frost Talus](<https://www.zeldadungeon.net/wiki/Frost_Talus>) | Tears of the Kingdom 的解冻条件；冰岩巨人 |
| S56 | [Zonaite Spear](<https://www.zeldadungeon.net/wiki/Zonaite_Spear>) | 游戏内说明与组合效果 |
| S57 | [Presenting: Hero's Path Mode!](<https://zeldadungeon.net/wiki/Presenting%3A_Hero%27s_Path_Mode%21>) | 研究所委托与十五座神庙条件 |
| S58 | [Stalkoblin](<https://zeldadungeon.net/wiki/Stalkoblin>) | Tears of the Kingdom 图鉴与骷髅重组 |
| S59 | [Ice Wizzrobe](<https://zeldadungeon.net/wiki/Ice_Wizzrobe>) | Tears of the Kingdom 冰冻与火属性弱点 |
| S60 | [Nisoij Lightroot](<https://www.zeldadungeon.net/wiki/index.php?mobileaction=toggle_view_desktop&title=Nisoij_Lightroot>) | 地表对应位置与桌上留言 |
| S61 | [Violynne](<https://www.zeldadungeon.net/wiki/Violynne>) | 森林驿站舞台与演奏分工 |
| S62 | [Rist Peninsula](<https://www.zeldadungeon.net/wiki/Rist_Peninsula>) | Tears of the Kingdom 最后一滴龙之泪 |
| S63 | [〖ティアキン〗りんご集めの効率的なやり方と料理レシピ〖ゼルダの伝説ティアーズオブザキングダム〗 - 神ゲー攻略](<https://kamigame.jp/zeldatotk/page/263573023515235464.html>) | ソナパノの祠前的果园与采集步骤 |
| S64 | [Jiosin Shrine Location and Solution (TotK) — QuestFern](<https://questfern.com/totk/shrines/jiosin-shrine/>) | Shape Rotation 第一块与双立方体；方块投影与过孔；方块朝向 |
| S65 | [Walkthrough:Rito Village (Tears of the Kingdom)](<https://zeldadungeon.net/wiki/Walkthrough%3ARito_Village_%28Tears_of_the_Kingdom%29>) | 洞窟入口、Gesane 的指路与 Talonto Peak |
| S66 | [Blue Moblin Horn - Zelda Wiki](<https://www.zeldawiki.wiki/wiki/Blue_Moblin_Pulverizer>) | 图鉴掉落物与物品栏组合数值 |
| S67 | [Where to farm Keese Wings in TotK (TotK) · Pro Game Guides](<https://progameguides.com/zelda-tears-of-the-kingdom/where-to-farm-keese-wings-in-totk-zelda-tears-of-the-kingdom/>) | 夜间采集与组合效果 |
| S68 | [TotK Shields: Guard and Durability of All 33 — QuestFern](<https://questfern.com/totk/weapons/shields/>) | Guard 与耐久表第 472、490 项 |
| S69 | [TotK Sticks: Wooden, Thick and Long, Sturdy and Gnarled](<https://questfern.com/totk/weapons/sticks/>) | Sturdy Thick Stick 物品说明 |
| S70 | [Bokoblin Arm Locations, Stats and Effects｜Zelda: Tears of the Kingdom](<https://www.gamertw.com/en/zelda/totk/weapon/Bokoblin-Arm>) | 属性表 Durability |
| S71 | [Stamella Shroom — Cooking Ingredient Location & Uses · Zelda: TotK · Hyrule Archive](<https://hyrulearchive.com/tears-of-the-kingdom/materials/stamina-mushroom>) | Cooking 与 Stamina Recovery |
| S72 | [TotK Zonai Devices: All 27 and All 30 Device Dispensers](<https://questfern.com/totk/guides/zonai-devices/>) | 装置功能和寿命、普通与大型能源投入数量表 |
| S73 | [How to Turn off Sages TOTK, Disable Sage Abilities](<https://www.gosunoob.com/zelda-tears-of-the-kindom/how-turn-off-sages-disable-sage-abilities/>) | 重要物品菜单中的 Dismiss；盟约与贤者分身 |
| S74 | [Kahatanaum Shrine](<https://www.zeldadungeon.net/wiki/Kahatanaum_Shrine>) | Rauru’s Blessing 宝箱与祭坛 |
| S75 | [TotK - Zelda's Golden Horse Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-zeldas-golden-horse-walkthrough/>) | 黄金马接近与安抚步骤 |
| S76 | [Tulin of Rito Village · ZeldaCollection](<https://zeldacollection.de/en/walkthroughs/tears-of-the-kingdom/tulin-of-rito-village/>) | 断桥旁的营火与进村路线；利特村断桥 |
| S77 | [Bokoblin Mask](<https://zeldadungeon.net/wiki/Bokoblin_Mask>) | Tears of the Kingdom 面罩说明 |
| S78 | [Amber Dealer · Kiranico · The Legend of Zelda: Tears of the Kingdom](<https://zelda.kiranico.com/totk/data/quests/AmberCollector>) | Amber Dealer 任务日志第一、二阶段 |
| S79 | [TotK Reede's Secret Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-reedes-secret-walkthrough/>) | 屋旁小屋与井口 |
| S80 | [TotK - Kiuyoyou Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-kiuyoyou-shrine-walkthrough/>) | 冰块大小与挡火步骤 |
| S81 | [TotK - The Closed Door Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-closed-door-walkthrough/>) | 初始空岛断桥与木筏下水步骤 |
| S82 | [Zelda's Golden Horse](<https://www.zeldadungeon.net/wiki/Zelda%27s_Golden_Horse>) | 雪原驿站北上路线 |
| S83 | [Tears of the Kingdom Elixirs](<https://www.zeldadungeon.net/wiki/Tears_of_the_Kingdom_Elixirs>) | Fireproof Elixir 与 Mighty Elixir |
| S84 | [Colgera](<https://www.zeldadungeon.net/wiki/Colgera>) | 急冻盖拉称号与暴风雪消退 |
| S85 | [Guide:Can You Repair a Badly Damaged Weapon in Tears of the Kingdom?](<https://www.zeldadungeon.net/wiki/index.php?mobileaction=toggle_view_desktop&title=Guide%3ACan_You_Repair_a_Badly_Damaged_Weapon_in_Tears_of_the_Kingdom%3F>) | 临近损坏的普通装备与岩八爪怪 |
| S86 | [TotK Inventory Expansion: Hestu Locations and Korok Seed Costs](<https://questfern.com/totk/guides/inventory-expansion/>) | How many Korok Seeds 表前三档；第一次扩充 |
| S87 | [TotK Depths Guide: Map, Getting Down, Gloom, Lightroots](<https://questfern.com/totk/guides/depths/>) | Lightroots 位置与地图 |
| S88 | [The Dragon’s Tears and the Master Sword · ZeldaCollection](<https://zeldacollection.de/en/walkthroughs/tears-of-the-kingdom/the-dragons-tears-and-the-master-sword/>) | 忘却神殿墙画顺序与地面地图 |
| S89 | [TotK Arrow Farming: Cheapest Shops, Depths Iron Boxes, Lynels](<https://questfern.com/totk/guides/arrow-farming/>) | 箭束分布与木箱 |
| S90 | [General Tips for Playing The Legend of Zelda: Tears of the Kingdom · Nintendo Support](<https://en-americas-support.nintendo.com/app/answers/detail/a_id/62057>) | 任天堂支持页 Adventure Log 与烹饪提示；任天堂任务日志与特殊操作 |
| S91 | [Zelda: Tears Of The Kingdom Indulges Your Idiocy In The Very Best Way · Nintendo Life](<https://www.nintendolife.com/features/hands-on-zelda-tears-of-the-kingdom-indulges-your-idiocy-in-the-very-best-way>) | 试玩记录中背大背包的克洛格 |
| S92 | [The Rito Rope Bridge](<https://zeldadungeon.net/wiki/The_Rito_Rope_Bridge>) | 风雪结束后的木材委托与交付 |
| S93 | [TotK · Sky Island Map - Exploration Tool - GameWith](<https://gamewith.net/zelda-totk/article/show/39137>) | Sky Map 解锁与切换 |
| S94 | [TotK · How To Cook Guide - Cooking Pot - GameWith](<https://gamewith.net/zelda-totk/article/show/38906>) | 料理笔记与效果等级、持续时间 |
| S95 | [TotK - The Abandoned Laborer Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-abandoned-laborer-walkthrough/>) | Death Mountain West Tunnel 断轨与脱困 |
| S96 | [TotK Hyrule Compendium: All 509 Entries, Buying Pictures, Reward](<https://questfern.com/totk/guides/hyrule-compendium/>) | 只出现一次的首领照片在通关后开放购买 |
| S97 | [TotKText · Tips](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/StaticMsg/Tips/0000.json>) | die Fall_01_Text，blast radius EnemyChuchu_00_Text |
| S98 | [TotKText · Npc_HyrulePlain006](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Npc_HyrulePlain006/0000.json>) | ember Talk_15 |
| S99 | [TotKText · Info_TakeOfIce](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ChallengeMsg/Info_TakeOfIce/0000.json>) | alcove Step2、Complete |
| S100 | [TotKText · GameOver_00](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/LayoutMsg/GameOver_00/0000.json>) | death penalty Pa_Button_00-T_Btn_00、0000 |
| S101 | [TotKText · Obj_DiaryCannon02_A_01](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Obj_DiaryCannon02_A_01/0000.json>) | downstream Talk_0003、Talk_0005、Talk_0006 |
| S102 | [TotKText · PouchContent](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ActorMsg/PouchContent/0006.json>) | forge Armor_1091_Head_Caption、Armor_1091_Head_Name，waistguard Armor_1091_Upper_Caption、Armor_1091_Upper_Name |
| S103 | [How to Complete Ride the Giant Horse Shrine Quest - Faron - Shrine Quests · The Legend of Zelda: Tears of the Kingdom · Gamer Guides®](<https://www.gamerguides.com/the-legend-of-zelda-tears-of-the-kingdom/guide/shrine-quests/faron/how-to-complete-ride-the-giant-horse-shrine-quest/>) | fork in the road |
| S104 | [TotKText · PouchContent](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ActorMsg/PouchContent/0012.json>) | hollow Item_Cook_B_20_Caption、Item_Cook_B_20_Name |
| S105 | [TotKText · Info_GiantHorse](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ChallengeMsg/Info_GiantHorse/0000.json>) | lover Step1、Step2 |
| S106 | [TotKText · Tips](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/StaticMsg/Tips/0001.json>) | pace Horse_11_Text，lethal GerudoChallenge_09_Text，guts Material_02_Text |
| S107 | [TotKText · Circuit_FaronWoods_MiniGame](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Circuit_FaronWoods_MiniGame/0000.json>) | reins Talk_401 |
| S108 | [Zelda Tears of the Kingdom - Sidon of the Zora Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-sidon-of-the-zora-walkthrough/>) | reload，drainage |
| S109 | [TotKText · Info_CarryToShrine08_Zora](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ChallengeMsg/Info_CarryToShrine08_Zora/0000.json>) | upstream Complete |
| S110 | [TotKText · Npc_AncientAssistant003](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Npc_AncientAssistant003/0000.json>) | boundary talk_0147 |
| S111 | [Kadaunar Shrine · Zelda Wiki](<https://zelda.exputer.com/locations/kadaunar-shrine>) | cheese，crack |
| S112 | [Zelda Tears of the Kingdom Sikukuu Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-sikukuu-shrine-walkthrough/>) | clockwise，counterclockwise，crank |
| S113 | [Jochisiu Shrine · Zelda Wiki](<https://zelda.exputer.com/locations/jochisiu-shrine>) | diamond-shaped |
| S114 | [TotKText · Tips](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/StaticMsg/Tips/0003.json>) | overhang Player_26_Text，emergency landing Player_24_Text、Player_27_Text，exhaustion Player_13_Text，flank Player_11_Text，knockback Sage_02_Text |
| S115 | [TotKText · Info_Hateno_WhatToPlant](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ChallengeMsg/Info_Hateno_WhatToPlant/0000.json>) | renewable resource Complete |
| S116 | [TotKText · Npc_HatenoVillage023](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Npc_HatenoVillage023/0000.json>) | renewable Talk_3106、Talk_3200 |
| S117 | [Zelda Tears of the Kingdom - Jiosin Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-jiosin-shrine-walkthrough/>) | shortcut |
| S118 | [TotKText · Circuit_Desert](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Circuit_Desert/0000.json>) | archway talk0001、talk0006、talk0016 |
| S119 | [TotKText · Npc_Attacked02_003](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Npc_Attacked02_003/0000.json>) | attack range Talk01_00，blind spot Talk01_00 |
| S120 | [Turakamik Shrine · Zelda Wiki](<https://zelda.exputer.com/locations/turakamik-shrine>) | axle |
| S121 | [TotKText · Npc_HighMountain008](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Npc_HighMountain008/0000.json>) | beacon Talk1028 |
| S122 | [Zelda Tears of the Kingdom - Makasura Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-makasura-shrine-walkthrough/>) | catapult |
| S123 | [Zelda TOTK Device Dispenser Locations](<https://www.gosunoob.com/zelda-tears-of-the-kindom/device-dispenser-locations/>) | cursor，hover |
| S124 | [TotKText · Npc_Road_041_Road](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Npc_Road_041_Road/0000.json>) | flood GoRange_01、GoRange_01_2 |
| S125 | [TotKText · PouchContent](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ActorMsg/PouchContent/0016.json>) | guts Item_Enemy_190_Caption、Item_Enemy_190_Name |
| S126 | [TotKText · Npc_Assassin_Junior_Azito009](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Npc_Assassin_Junior_Azito009/0000.json>) | indestructible Talk_04 |
| S127 | [Tears of the Kingdom Skyview Towers: How to Unlock All 15](<https://gamertagmythras.com/blog/zelda-tears-of-the-kingdom/totk-skyview-tower-locations-unlock>) | north-northwest |
| S128 | [TotKText · PictureBook](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ActorMsg/PictureBook/0002.json>) | penetrate Enemy_Golem_Junior_Caption |
| S129 | [TotKText · SignboardWood](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/SignboardWood/0000.json>) | signpost Kanban_G-2_001、Kanban_G-2_006 |
| S130 | [TotKText · PictureBook](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ActorMsg/PictureBook/0003.json>) | spell Enemy_Wizzrobe_Electric_Caption、Enemy_Wizzrobe_Electric_Name，wizard Enemy_Wizzrobe_Electric_Caption、Enemy_Wizzrobe_Electric_Name |
| S131 | [Zelda Tears of the Kingdom - Ihen-a Shrine Walkthrough](<https://www.powerpyx.com/zelda-tears-of-the-kingdom-ihen-a-shrine-walkthrough/>) | stackable |
| S132 | [TotKText · Tips](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/StaticMsg/Tips/0002.json>) | submerged Material_12_Text |
| S133 | [TotKText · PictureBook](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ActorMsg/PictureBook/0001.json>) | volatile BombFruit_Caption |
| S134 | [TotKText · Npc_OasisGoron_001](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/EventFlowMsg/Npc_OasisGoron_001/0000.json>) | watchtower Talk_PointA_00、Talk_PointA_02 |
| S135 | [TotKText · CharaDirectory](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/ActorMsg/CharaDirectory/0000.json>) | integrity Npc_ZoraB001_Normal_Caption |
| S136 | [Rock Roast or Dust · Kiranico · The Legend of Zelda: Tears of the Kingdom](<https://zelda.kiranico.com/en-GB/totk/data/quests/MeatRock>) | sear · 已有奖励名称引用 |
| S137 | [TotKText · Tips](<https://github.com/sh0wer1ee/TotkText/blob/1c66ac1a02edf2d73d10b0dc6f0f2de29da7b119/data/chunks/StaticMsg/Tips/0004.json>) | cursor、hover · ZonauGear_08_Text，地图显示这台机器已给过的胶囊种类 |
