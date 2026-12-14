# 《王国之泪》玩法笔记补充计划

**状态：待实施。** 本计划只登记候选词条和验收方法。尚未逐条核实游戏事实，也未修改词条。实施需另行批准。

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
| 2026-12-12 | [at-a-time-general](../entries/at-a-time-general.yml) | at a time | 待审 |
| 2026-12-12 | [at-the-same-time-general](../entries/at-the-same-time-general.yml) | at the same time | 待审 |
| 2026-12-12 | [clear-general](../entries/clear-general.yml) | clear | 待审 |
| 2026-12-12 | [come-back-communication](../entries/come-back-communication.yml) | come back | 待审 |
| 2026-12-12 | [die-general](../entries/die-general.yml) | die | 待审 |
| 2026-12-12 | [end-with-communication](../entries/end-with-communication.yml) | end with | 待审 |
| 2026-12-12 | [enough-general](../entries/enough-general.yml) | enough | 待审 |
| 2026-12-12 | [every-time-general](../entries/every-time-general.yml) | every time | 待审 |
| 2026-12-12 | [floor-architecture](../entries/floor-architecture.yml) | floor | 待审 |
| 2026-12-12 | [food-general](../entries/food-general.yml) | food | 待审 |
| 2026-12-12 | [immediately-communication](../entries/immediately-communication.yml) | immediately | 待审 |
| 2026-12-12 | [look-for-general](../entries/look-for-general.yml) | look for | 待审 |
| 2026-12-12 | [mark-navigation](../entries/mark-navigation.yml) | mark | 待审 |
| 2026-12-12 | [mineral-general](../entries/mineral-general.yml) | mineral | 待审 |
| 2026-12-12 | [start-with-communication](../entries/start-with-communication.yml) | start with | 待审 |

## Batch B

### B01 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-09 | [abandon-general](../entries/abandon-general.yml) | abandon | 待审 |
| 2026-12-09 | [accept-communication](../entries/accept-communication.yml) | accept | 待审 |
| 2026-12-09 | [alive-general](../entries/alive-general.yml) | alive | 待审 |
| 2026-12-09 | [ally-combat](../entries/ally-combat.yml) | ally | 待审 |
| 2026-12-09 | [arrive-communication](../entries/arrive-communication.yml) | arrive | 待审 |
| 2026-12-09 | [as-a-reward-communication](../entries/as-a-reward-communication.yml) | as a reward | 待审 |
| 2026-12-09 | [attack-combat](../entries/attack-combat.yml) | attack | 待审 |
| 2026-12-09 | [beat-combat](../entries/beat-combat.yml) | beat | 待审 |
| 2026-12-09 | [broken-general](../entries/broken-general.yml) | broken | 待审 |
| 2026-12-09 | [button-interface](../entries/button-interface.yml) | button | 待审 |
| 2026-12-09 | [buy-general](../entries/buy-general.yml) | buy | 待审 |
| 2026-12-09 | [card-general](../entries/card-general.yml) | card | 待审 |
| 2026-12-09 | [charge-combat](../entries/charge-combat.yml) | charge | 待审 |
| 2026-12-09 | [come-out-of-communication](../entries/come-out-of-communication.yml) | come out of | 待审 |
| 2026-12-09 | [conserve-general](../entries/conserve-general.yml) | conserve | 待审 |
| 2026-12-09 | [continue-communication](../entries/continue-communication.yml) | continue | 待审 |
| 2026-12-09 | [control-general](../entries/control-general.yml) | control | 待审 |
| 2026-12-09 | [cost-general](../entries/cost-general.yml) | cost | 待审 |
| 2026-12-09 | [crash-general](../entries/crash-general.yml) | crash | 待审 |
| 2026-12-09 | [cross-navigation](../entries/cross-navigation.yml) | cross | 待审 |
| 2026-12-09 | [curl-up-combat](../entries/curl-up-combat.yml) | curl up | 待审 |
| 2026-12-09 | [dealer-general](../entries/dealer-general.yml) | dealer | 待审 |
| 2026-12-09 | [defend-combat](../entries/defend-combat.yml) | defend | 待审 |
| 2026-12-09 | [drive-general](../entries/drive-general.yml) | drive | 待审 |
| 2026-12-09 | [ember-general](../entries/ember-general.yml) | ember | 待审 |
| 2026-12-09 | [empty-general](../entries/empty-general.yml) | empty | 待审 |
| 2026-12-09 | [envelope-general](../entries/envelope-general.yml) | envelope | 待审 |
| 2026-12-09 | [fight-combat](../entries/fight-combat.yml) | fight | 待审 |
| 2026-12-09 | [finally-communication](../entries/finally-communication.yml) | finally | 待审 |
| 2026-12-09 | [finish-communication](../entries/finish-communication.yml) | finish | 待审 |
| 2026-12-09 | [gap-general](../entries/gap-general.yml) | gap | 待审 |
| 2026-12-09 | [get-into-communication](../entries/get-into-communication.yml) | get into | 待审 |
| 2026-12-09 | [give-communication](../entries/give-communication.yml) | give | 待审 |
| 2026-12-09 | [glue-general](../entries/glue-general.yml) | glue | 待审 |
| 2026-12-09 | [guide-communication](../entries/guide-communication.yml) | guide | 待审 |
| 2026-12-09 | [halfway-navigation](../entries/halfway-navigation.yml) | halfway | 待审 |
| 2026-12-09 | [have-to-communication](../entries/have-to-communication.yml) | have to | 待审 |
| 2026-12-09 | [horse-general](../entries/horse-general.yml) | horse | 待审 |
| 2026-12-09 | [hot-spring-terrain](../entries/hot-spring-terrain.yml) | hot spring | 待审 |
| 2026-12-09 | [house-general](../entries/house-general.yml) | house | 待审 |
| 2026-12-09 | [instead-communication](../entries/instead-communication.yml) | instead | 待审 |
| 2026-12-09 | [introduce-communication](../entries/introduce-communication.yml) | introduce | 待审 |
| 2026-12-09 | [joystick-engineering](../entries/joystick-engineering.yml) | joystick | 待审 |
| 2026-12-09 | [key-general](../entries/key-general.yml) | key | 待审 |
| 2026-12-09 | [laborer-general](../entries/laborer-general.yml) | laborer | 待审 |
| 2026-12-09 | [left-general](../entries/left-general.yml) | left | 待审 |
| 2026-12-09 | [line-up-general](../entries/line-up-general.yml) | line up | 待审 |
| 2026-12-09 | [make-it-across-navigation](../entries/make-it-across-navigation.yml) | make it across | 待审 |
| 2026-12-09 | [meet-communication](../entries/meet-communication.yml) | meet | 待审 |
| 2026-12-09 | [monster-general](../entries/monster-general.yml) | monster | 待审 |

### B02 · 30 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-09 | [mount-travel](../entries/mount-travel.yml) | mount | 待审 |
| 2026-12-09 | [natural-communication](../entries/natural-communication.yml) | natural | 待审 |
| 2026-12-09 | [nearby-navigation](../entries/nearby-navigation.yml) | nearby | 待审 |
| 2026-12-09 | [nothing-happened-communication](../entries/nothing-happened-communication.yml) | nothing happened | 待审 |
| 2026-12-09 | [process-general](../entries/process-general.yml) | process | 待审 |
| 2026-12-09 | [progress-general](../entries/progress-general.yml) | progress | 待审 |
| 2026-12-09 | [railway-engineering](../entries/railway-engineering.yml) | railway | 待审 |
| 2026-12-09 | [reading-communication](../entries/reading-communication.yml) | reading | 待审 |
| 2026-12-09 | [ready-communication](../entries/ready-communication.yml) | ready | 待审 |
| 2026-12-09 | [receive-communication](../entries/receive-communication.yml) | receive | 待审 |
| 2026-12-09 | [remove-general](../entries/remove-general.yml) | remove | 待审 |
| 2026-12-09 | [rescue-general](../entries/rescue-general.yml) | rescue | 待审 |
| 2026-12-09 | [restart-recovery](../entries/restart-recovery.yml) | restart | 待审 |
| 2026-12-09 | [ride-general](../entries/ride-general.yml) | ride | 待审 |
| 2026-12-09 | [say-communication](../entries/say-communication.yml) | say | 待审 |
| 2026-12-09 | [see-communication](../entries/see-communication.yml) | see | 待审 |
| 2026-12-09 | [sentence-communication](../entries/sentence-communication.yml) | sentence | 待审 |
| 2026-12-09 | [share-communication](../entries/share-communication.yml) | share | 待审 |
| 2026-12-09 | [simple-communication](../entries/simple-communication.yml) | simple | 待审 |
| 2026-12-09 | [spend-general](../entries/spend-general.yml) | spend | 待审 |
| 2026-12-09 | [spot-general](../entries/spot-general.yml) | spot | 待审 |
| 2026-12-09 | [start-over-communication](../entries/start-over-communication.yml) | start over | 待审 |
| 2026-12-09 | [sticky-general](../entries/sticky-general.yml) | sticky | 待审 |
| 2026-12-09 | [stranded-general](../entries/stranded-general.yml) | stranded | 待审 |
| 2026-12-09 | [track-engineering](../entries/track-engineering.yml) | track | 待审 |
| 2026-12-09 | [trapped-general](../entries/trapped-general.yml) | trapped | 待审 |
| 2026-12-09 | [tunnel-architecture](../entries/tunnel-architecture.yml) | tunnel | 待审 |
| 2026-12-09 | [update-general](../entries/update-general.yml) | update | 待审 |
| 2026-12-09 | [vehicle-engineering](../entries/vehicle-engineering.yml) | vehicle | 待审 |
| 2026-12-09 | [win-communication](../entries/win-communication.yml) | win | 待审 |

## Batch C

### C01 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [aboard-travel](../entries/aboard-travel.yml) | aboard | 待审 |
| 2026-12-08 | [accommodation-rewards](../entries/accommodation-rewards.yml) | accommodation | 待审 |
| 2026-12-08 | [accumulate-general](../entries/accumulate-general.yml) | accumulate | 待审 |
| 2026-12-08 | [accumulation-general](../entries/accumulation-general.yml) | accumulation | 待审 |
| 2026-12-08 | [administrator-rewards](../entries/administrator-rewards.yml) | administrator | 待审 |
| 2026-12-08 | [alcove-motion](../entries/alcove-motion.yml) | alcove | 待审 |
| 2026-12-08 | [all-set-rewards](../entries/all-set-rewards.yml) | all set | 待审 |
| 2026-12-08 | [amber-zelda](../entries/amber-zelda.yml) | Amber | 待审 |
| 2026-12-08 | [at-least-communication](../entries/at-least-communication.yml) | at least | 待审 |
| 2026-12-08 | [autosave-recovery](../entries/autosave-recovery.yml) | autosave | 待审 |
| 2026-12-08 | [bargain-trading](../entries/bargain-trading.yml) | bargain | 待审 |
| 2026-12-08 | [bargainer-statue-zelda](../entries/bargainer-statue-zelda.yml) | Bargainer Statue | 待审 |
| 2026-12-08 | [bargainer-trading](../entries/bargainer-trading.yml) | bargainer | 待审 |
| 2026-12-08 | [basic-general](../entries/basic-general.yml) | basic | 待审 |
| 2026-12-08 | [birth-of-the-demon-king-zelda](../entries/birth-of-the-demon-king-zelda.yml) | Birth of the Demon King | 待审 |
| 2026-12-08 | [blend-in-trading](../entries/blend-in-trading.yml) | blend in | 待审 |
| 2026-12-08 | [blitz-communication](../entries/blitz-communication.yml) | blitz | 待审 |
| 2026-12-08 | [bokoblin-mask-zelda](../entries/bokoblin-mask-zelda.yml) | Bokoblin Mask | 待审 |
| 2026-12-08 | [breezer-zelda](../entries/breezer-zelda.yml) | Breezer | 待审 |
| 2026-12-08 | [bridle-travel](../entries/bridle-travel.yml) | bridle | 待审 |
| 2026-12-08 | [bubbul-gem-zelda](../entries/bubbul-gem-zelda.yml) | Bubbul Gem | 待审 |
| 2026-12-08 | [bubbulfrog-zelda](../entries/bubbulfrog-zelda.yml) | Bubbulfrog | 待审 |
| 2026-12-08 | [carriage-travel](../entries/carriage-travel.yml) | carriage | 待审 |
| 2026-12-08 | [carry-travel](../entries/carry-travel.yml) | carry | 待审 |
| 2026-12-08 | [catalog-interface](../entries/catalog-interface.yml) | catalog | 待审 |
| 2026-12-08 | [central-hub-general](../entries/central-hub-general.yml) | central hub | 待审 |
| 2026-12-08 | [chop-down-equipment](../entries/chop-down-equipment.yml) | chop down | 待审 |
| 2026-12-08 | [clerk-rewards](../entries/clerk-rewards.yml) | clerk | 待审 |
| 2026-12-08 | [coating-communication](../entries/coating-communication.yml) | coating | 待审 |
| 2026-12-08 | [collect-communication](../entries/collect-communication.yml) | collect | 待审 |
| 2026-12-08 | [conductor-music](../entries/conductor-music.yml) | conductor | 待审 |
| 2026-12-08 | [conversion-general](../entries/conversion-general.yml) | conversion | 待审 |
| 2026-12-08 | [conversion-rate-general](../entries/conversion-rate-general.yml) | conversion rate | 待审 |
| 2026-12-08 | [cosmetic-general](../entries/cosmetic-general.yml) | cosmetic | 待审 |
| 2026-12-08 | [counsel-communication](../entries/counsel-communication.yml) | counsel | 待审 |
| 2026-12-08 | [crystallization-engineering](../entries/crystallization-engineering.yml) | crystallization | 待审 |
| 2026-12-08 | [current-motion](../entries/current-motion.yml) | current | 待审 |
| 2026-12-08 | [custom-interface](../entries/custom-interface.yml) | custom | 待审 |
| 2026-12-08 | [customization-general](../entries/customization-general.yml) | customization | 待审 |
| 2026-12-08 | [customize-general](../entries/customize-general.yml) | customize | 待审 |
| 2026-12-08 | [dark-clump-zelda](../entries/dark-clump-zelda.yml) | Dark Clump | 待审 |
| 2026-12-08 | [dark-tunic-zelda](../entries/dark-tunic-zelda.yml) | Dark Tunic | 待审 |
| 2026-12-08 | [death-penalty-recovery](../entries/death-penalty-recovery.yml) | death penalty | 待审 |
| 2026-12-08 | [defeat-equipment](../entries/defeat-equipment.yml) | defeat | 待审 |
| 2026-12-08 | [detect-interface](../entries/detect-interface.yml) | detect | 待审 |
| 2026-12-08 | [detection-interface](../entries/detection-interface.yml) | detection | 待审 |
| 2026-12-08 | [disguise-trading](../entries/disguise-trading.yml) | disguise | 待审 |
| 2026-12-08 | [downhill-travel](../entries/downhill-travel.yml) | downhill | 待审 |
| 2026-12-08 | [downstream-motion](../entries/downstream-motion.yml) | downstream | 待审 |
| 2026-12-08 | [dramatic-music](../entries/dramatic-music.yml) | dramatic | 待审 |

### C02 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [drift-motion](../entries/drift-motion.yml) | drift | 待审 |
| 2026-12-08 | [dueling-peaks-stable-zelda](../entries/dueling-peaks-stable-zelda.yml) | Dueling Peaks Stable | 待审 |
| 2026-12-08 | [eligibility-general](../entries/eligibility-general.yml) | eligibility | 待审 |
| 2026-12-08 | [energy-storage-engineering](../entries/energy-storage-engineering.yml) | energy storage | 待审 |
| 2026-12-08 | [equivalent-general](../entries/equivalent-general.yml) | equivalent | 待审 |
| 2026-12-08 | [escape-music](../entries/escape-music.yml) | escape | 待审 |
| 2026-12-08 | [eustus-zelda](../entries/eustus-zelda.yml) | Eustus | 待审 |
| 2026-12-08 | [fabric-music](../entries/fabric-music.yml) | fabric | 待审 |
| 2026-12-08 | [fabrication-engineering](../entries/fabrication-engineering.yml) | fabrication | 待审 |
| 2026-12-08 | [fanplane-zelda](../entries/fanplane-zelda.yml) | Fanplane | 待审 |
| 2026-12-08 | [firefly-music](../entries/firefly-music.yml) | firefly | 待审 |
| 2026-12-08 | [flow-motion](../entries/flow-motion.yml) | flow | 待审 |
| 2026-12-08 | [flute-music](../entries/flute-music.yml) | flute | 待审 |
| 2026-12-08 | [fly-communication](../entries/fly-communication.yml) | fly | 待审 |
| 2026-12-08 | [focal-point-motion](../entries/focal-point-motion.yml) | focal point | 待审 |
| 2026-12-08 | [forge-construct-zelda](../entries/forge-construct-zelda.yml) | Forge Construct | 待审 |
| 2026-12-08 | [forge-engineering](../entries/forge-engineering.yml) | forge | 待审 |
| 2026-12-08 | [fork-in-the-road-travel](../entries/fork-in-the-road-travel.yml) | fork in the road | 待审 |
| 2026-12-08 | [fossilized-equipment](../entries/fossilized-equipment.yml) | fossilized | 待审 |
| 2026-12-08 | [foundational-general](../entries/foundational-general.yml) | foundational | 待审 |
| 2026-12-08 | [fuse-attack-power-equipment](../entries/fuse-attack-power-equipment.yml) | Fuse Attack Power | 待审 |
| 2026-12-08 | [gadget-communication](../entries/gadget-communication.yml) | gadget | 待审 |
| 2026-12-08 | [glow-equipment](../entries/glow-equipment.yml) | glow | 待审 |
| 2026-12-08 | [grand-poe-zelda](../entries/grand-poe-zelda.yml) | Grand Poe | 待审 |
| 2026-12-08 | [great-fairy-cotera-zelda](../entries/great-fairy-cotera-zelda.yml) | Great Fairy Cotera | 待审 |
| 2026-12-08 | [great-fairy-kaysa-zelda](../entries/great-fairy-kaysa-zelda.yml) | Great Fairy Kaysa | 待审 |
| 2026-12-08 | [great-fairy-mija-zelda](../entries/great-fairy-mija-zelda.yml) | Great Fairy Mija | 待审 |
| 2026-12-08 | [groundwork-general](../entries/groundwork-general.yml) | groundwork | 待审 |
| 2026-12-08 | [harness-travel](../entries/harness-travel.yml) | harness | 待审 |
| 2026-12-08 | [hateno-village-research-lab-zelda](../entries/hateno-village-research-lab-zelda.yml) | Hateno Village Research Lab | 待审 |
| 2026-12-08 | [hero-s-path-mode-zelda](../entries/hero-s-path-mode-zelda.yml) | Hero's Path Mode | 待审 |
| 2026-12-08 | [highland-stable-zelda](../entries/highland-stable-zelda.yml) | Highland Stable | 待审 |
| 2026-12-08 | [hitch-travel](../entries/hitch-travel.yml) | hitch | 待审 |
| 2026-12-08 | [hollow-motion](../entries/hollow-motion.yml) | hollow | 待审 |
| 2026-12-08 | [hornist-music](../entries/hornist-music.yml) | hornist | 待审 |
| 2026-12-08 | [horse-drawn-travel](../entries/horse-drawn-travel.yml) | horse-drawn | 待审 |
| 2026-12-08 | [horse-god-fabric-zelda](../entries/horse-god-fabric-zelda.yml) | Horse-God Fabric | 待审 |
| 2026-12-08 | [huge-crystallized-charge-zelda](../entries/huge-crystallized-charge-zelda.yml) | Huge Crystallized Charge | 待审 |
| 2026-12-08 | [hunt-for-trading](../entries/hunt-for-trading.yml) | hunt for | 待审 |
| 2026-12-08 | [incline-motion](../entries/incline-motion.yml) | incline | 待审 |
| 2026-12-08 | [integrate-general](../entries/integrate-general.yml) | integrate | 待审 |
| 2026-12-08 | [jam-recovery](../entries/jam-recovery.yml) | jam | 待审 |
| 2026-12-08 | [jammed-recovery](../entries/jammed-recovery.yml) | jammed | 待审 |
| 2026-12-08 | [kadaunar-shrine-zelda](../entries/kadaunar-shrine-zelda.yml) | Kadaunar Shrine | 待审 |
| 2026-12-08 | [keep-doing-something-communication](../entries/keep-doing-something-communication.yml) | keep doing something | 待审 |
| 2026-12-08 | [kilton-zelda](../entries/kilton-zelda.yml) | Kilton | 待审 |
| 2026-12-08 | [kochi-dye-shop-zelda](../entries/kochi-dye-shop-zelda.yml) | Kochi Dye Shop | 待审 |
| 2026-12-08 | [koltin-zelda](../entries/koltin-zelda.yml) | Koltin | 待审 |
| 2026-12-08 | [laboratory-interface](../entries/laboratory-interface.yml) | laboratory | 待审 |
| 2026-12-08 | [large-crystallized-charge-zelda](../entries/large-crystallized-charge-zelda.yml) | Large Crystallized Charge | 待审 |

### C03 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [large-poe-zelda](../entries/large-poe-zelda.yml) | Large Poe | 待审 |
| 2026-12-08 | [large-zonaite-zelda](../entries/large-zonaite-zelda.yml) | Large Zonaite | 待审 |
| 2026-12-08 | [lay-the-groundwork-general](../entries/lay-the-groundwork-general.yml) | lay the groundwork | 待审 |
| 2026-12-08 | [ledger-rewards](../entries/ledger-rewards.yml) | ledger | 待审 |
| 2026-12-08 | [lid-recovery](../entries/lid-recovery.yml) | lid | 待审 |
| 2026-12-08 | [load-recovery](../entries/load-recovery.yml) | load | 待审 |
| 2026-12-08 | [lodging-rewards](../entries/lodging-rewards.yml) | lodging | 待审 |
| 2026-12-08 | [lover-communication](../entries/lover-communication.yml) | lover | 待审 |
| 2026-12-08 | [low-level-equipment](../entries/low-level-equipment.yml) | low-level | 待审 |
| 2026-12-08 | [loyalty-card-rewards](../entries/loyalty-card-rewards.yml) | loyalty card | 待审 |
| 2026-12-08 | [loyalty-program-rewards](../entries/loyalty-program-rewards.yml) | loyalty program | 待审 |
| 2026-12-08 | [loyalty-rewards](../entries/loyalty-rewards.yml) | loyalty | 待审 |
| 2026-12-08 | [lucky-clover-gazette-fabric-zelda](../entries/lucky-clover-gazette-fabric-zelda.yml) | Lucky Clover Gazette Fabric | 待审 |
| 2026-12-08 | [malanya-bed-zelda](../entries/malanya-bed-zelda.yml) | Malanya bed | 待审 |
| 2026-12-08 | [malfunction-recovery](../entries/malfunction-recovery.yml) | malfunction | 待审 |
| 2026-12-08 | [mane-travel](../entries/mane-travel.yml) | mane | 待审 |
| 2026-12-08 | [master-kohga-of-the-yiga-clan-zelda](../entries/master-kohga-of-the-yiga-clan-zelda.yml) | Master Kohga of the Yiga Clan | 待审 |
| 2026-12-08 | [mastro-zelda](../entries/mastro-zelda.yml) | Mastro | 待审 |
| 2026-12-08 | [medallion-interface](../entries/medallion-interface.yml) | medallion | 待审 |
| 2026-12-08 | [merchant-trading](../entries/merchant-trading.yml) | merchant | 待审 |
| 2026-12-08 | [mineru-s-counsel-zelda](../entries/mineru-s-counsel-zelda.yml) | Mineru's Counsel | 待审 |
| 2026-12-08 | [moderate-general](../entries/moderate-general.yml) | moderate | 待审 |
| 2026-12-08 | [muddle-bud-zelda](../entries/muddle-bud-zelda.yml) | Muddle Bud | 待审 |
| 2026-12-08 | [musician-music](../entries/musician-music.yml) | musician | 待审 |
| 2026-12-08 | [obtain-general](../entries/obtain-general.yml) | obtain | 待审 |
| 2026-12-08 | [on-board-travel](../entries/on-board-travel.yml) | on board | 待审 |
| 2026-12-08 | [once-i-ve-done-x-i-ll-do-y-communication](../entries/once-i-ve-done-x-i-ll-do-y-communication.yml) | once I’ve done X, I’ll do Y | 待审 |
| 2026-12-08 | [opening-recovery](../entries/opening-recovery.yml) | opening | 待审 |
| 2026-12-08 | [outskirt-stable-zelda](../entries/outskirt-stable-zelda.yml) | Outskirt Stable | 待审 |
| 2026-12-08 | [pace-general](../entries/pace-general.yml) | pace | 待审 |
| 2026-12-08 | [passenger-travel](../entries/passenger-travel.yml) | passenger | 待审 |
| 2026-12-08 | [permanent-general](../entries/permanent-general.yml) | permanent | 待审 |
| 2026-12-08 | [pico-pond-cave-zelda](../entries/pico-pond-cave-zelda.yml) | Pico Pond Cave | 待审 |
| 2026-12-08 | [pico-pond-zelda](../entries/pico-pond-zelda.yml) | Pico Pond | 待审 |
| 2026-12-08 | [poe-zelda](../entries/poe-zelda.yml) | Poe | 待审 |
| 2026-12-08 | [pony-points-card-zelda](../entries/pony-points-card-zelda.yml) | Pony Points Card | 待审 |
| 2026-12-08 | [pony-points-ledger-zelda](../entries/pony-points-ledger-zelda.yml) | Pony Points Ledger | 待审 |
| 2026-12-08 | [pony-points-zelda](../entries/pony-points-zelda.yml) | Pony Points | 待审 |
| 2026-12-08 | [pot-lid-zelda](../entries/pot-lid-zelda.yml) | Pot Lid | 待审 |
| 2026-12-08 | [prototype-engineering](../entries/prototype-engineering.yml) | prototype | 待审 |
| 2026-12-08 | [pyper-zelda](../entries/pyper-zelda.yml) | Pyper | 待审 |
| 2026-12-08 | [reach-communication](../entries/reach-communication.yml) | reach | 待审 |
| 2026-12-08 | [read-communication](../entries/read-communication.yml) | read | 待审 |
| 2026-12-08 | [recent-recovery](../entries/recent-recovery.yml) | recent | 待审 |
| 2026-12-08 | [recently-recovery](../entries/recently-recovery.yml) | recently | 待审 |
| 2026-12-08 | [redemption-trading](../entries/redemption-trading.yml) | redemption | 待审 |
| 2026-12-08 | [refine-engineering](../entries/refine-engineering.yml) | refine | 待审 |
| 2026-12-08 | [regular-rewards](../entries/regular-rewards.yml) | regular | 待审 |
| 2026-12-08 | [reinforcement-music](../entries/reinforcement-music.yml) | reinforcement | 待审 |
| 2026-12-08 | [reins-travel](../entries/reins-travel.yml) | reins | 待审 |

### C04 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [reload-recovery](../entries/reload-recovery.yml) | reload | 待审 |
| 2026-12-08 | [ren-iz-shrine-zelda](../entries/ren-iz-shrine-zelda.yml) | Ren-iz Shrine | 待审 |
| 2026-12-08 | [resin-equipment](../entries/resin-equipment.yml) | resin | 待审 |
| 2026-12-08 | [resupply-equipment](../entries/resupply-equipment.yml) | resupply | 待审 |
| 2026-12-08 | [retroactively-general](../entries/retroactively-general.yml) | retroactively | 待审 |
| 2026-12-08 | [reunion-travel](../entries/reunion-travel.yml) | reunion | 待审 |
| 2026-12-08 | [reverse-motion](../entries/reverse-motion.yml) | reverse | 待审 |
| 2026-12-08 | [reward-trading](../entries/reward-trading.yml) | reward | 待审 |
| 2026-12-08 | [rewind-motion](../entries/rewind-motion.yml) | rewind | 待审 |
| 2026-12-08 | [rise-motion](../entries/rise-motion.yml) | rise | 待审 |
| 2026-12-08 | [riverbank-equipment](../entries/riverbank-equipment.yml) | riverbank | 待审 |
| 2026-12-08 | [royal-bridle-zelda](../entries/royal-bridle-zelda.yml) | Royal Bridle | 待审 |
| 2026-12-08 | [royal-saddle-zelda](../entries/royal-saddle-zelda.yml) | Royal Saddle | 待审 |
| 2026-12-08 | [ruby-gem](../entries/ruby-gem.yml) | ruby | 待审 |
| 2026-12-08 | [saddle-travel](../entries/saddle-travel.yml) | saddle | 待审 |
| 2026-12-08 | [save-file-recovery](../entries/save-file-recovery.yml) | save file | 待审 |
| 2026-12-08 | [schema-engineering](../entries/schema-engineering.yml) | schema | 待审 |
| 2026-12-08 | [schema-stone-zelda](../entries/schema-stone-zelda.yml) | Schema Stone | 待审 |
| 2026-12-08 | [sensor-interface](../entries/sensor-interface.yml) | sensor | 待审 |
| 2026-12-08 | [sensor-plus-zelda](../entries/sensor-plus-zelda.yml) | Sensor + | 待审 |
| 2026-12-08 | [sensor-zelda](../entries/sensor-zelda.yml) | Sensor | 待审 |
| 2026-12-08 | [sepapa-shrine-zelda](../entries/sepapa-shrine-zelda.yml) | Sepapa Shrine | 待审 |
| 2026-12-08 | [serenade-to-kaysa-zelda](../entries/serenade-to-kaysa-zelda.yml) | Serenade to Kaysa | 待审 |
| 2026-12-08 | [serenade-to-mija-zelda](../entries/serenade-to-mija-zelda.yml) | Serenade to Mija | 待审 |
| 2026-12-08 | [serve-as-general](../entries/serve-as-general.yml) | serve as | 待审 |
| 2026-12-08 | [shield-guard-equipment](../entries/shield-guard-equipment.yml) | Shield Guard | 待审 |
| 2026-12-08 | [shine-communication](../entries/shine-communication.yml) | shine | 待审 |
| 2026-12-08 | [slab-motion](../entries/slab-motion.yml) | slab | 待审 |
| 2026-12-08 | [solidify-motion](../entries/solidify-motion.yml) | solidify | 待审 |
| 2026-12-08 | [soul-trading](../entries/soul-trading.yml) | soul | 待审 |
| 2026-12-08 | [stable-trotters-zelda](../entries/stable-trotters-zelda.yml) | Stable Trotters | 待审 |
| 2026-12-08 | [stage-communication](../entries/stage-communication.yml) | stage | 待审 |
| 2026-12-08 | [stage-motion](../entries/stage-motion.yml) | stage | 待审 |
| 2026-12-08 | [stanza-communication](../entries/stanza-communication.yml) | stanza | 待审 |
| 2026-12-08 | [steward-construct-zelda](../entries/steward-construct-zelda.yml) | Steward Construct | 待审 |
| 2026-12-08 | [sturdy-thick-stick-zelda](../entries/sturdy-thick-stick-zelda.yml) | Sturdy Thick Stick | 待审 |
| 2026-12-08 | [substitution-engineering](../entries/substitution-engineering.yml) | substitution | 待审 |
| 2026-12-08 | [sunset-firefly-zelda](../entries/sunset-firefly-zelda.yml) | Sunset Firefly | 待审 |
| 2026-12-08 | [sunset-music](../entries/sunset-music.yml) | sunset | 待审 |
| 2026-12-08 | [tame-travel](../entries/tame-travel.yml) | tame | 待审 |
| 2026-12-08 | [temporary-general](../entries/temporary-general.yml) | temporary | 待审 |
| 2026-12-08 | [the-flute-player-s-plan-zelda](../entries/the-flute-player-s-plan-zelda.yml) | The Flute Player's Plan | 待审 |
| 2026-12-08 | [the-hornist-s-dramatic-escape-zelda](../entries/the-hornist-s-dramatic-escape-zelda.yml) | The Hornist's Dramatic Escape | 待审 |
| 2026-12-08 | [the-hunt-for-bubbul-gems-zelda](../entries/the-hunt-for-bubbul-gems-zelda.yml) | The Hunt for Bubbul Gems! | 待审 |
| 2026-12-08 | [the-search-for-koltin-zelda](../entries/the-search-for-koltin-zelda.yml) | The Search for Koltin | 待审 |
| 2026-12-08 | [threshold-general](../entries/threshold-general.yml) | threshold | 待审 |
| 2026-12-08 | [tier-communication](../entries/tier-communication.yml) | tier | 待审 |
| 2026-12-08 | [tow-travel](../entries/tow-travel.yml) | tow | 待审 |
| 2026-12-08 | [towing-harness-zelda](../entries/towing-harness-zelda.yml) | Towing Harness | 待审 |
| 2026-12-08 | [tracking-interface](../entries/tracking-interface.yml) | tracking | 待审 |

### C05 · 10 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-08 | [transport-travel](../entries/transport-travel.yml) | transport | 待审 |
| 2026-12-08 | [travel-medallion-zelda](../entries/travel-medallion-zelda.yml) | Travel Medallion | 待审 |
| 2026-12-08 | [troupe-music](../entries/troupe-music.yml) | troupe | 待审 |
| 2026-12-08 | [tunic-of-the-depths-zelda](../entries/tunic-of-the-depths-zelda.yml) | Tunic of the Depths | 待审 |
| 2026-12-08 | [uphill-travel](../entries/uphill-travel.yml) | uphill | 待审 |
| 2026-12-08 | [upstream-motion](../entries/upstream-motion.yml) | upstream | 待审 |
| 2026-12-08 | [violinist-music](../entries/violinist-music.yml) | violinist | 待审 |
| 2026-12-08 | [violynne-zelda](../entries/violynne-zelda.yml) | Violynne | 待审 |
| 2026-12-08 | [wagon-travel](../entries/wagon-travel.yml) | wagon | 待审 |
| 2026-12-08 | [yamiyo-shrine-zelda](../entries/yamiyo-shrine-zelda.yml) | Yamiyo Shrine | 待审 |

## Batch D

### D01 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [a-deal-with-the-statue-zelda](../entries/a-deal-with-the-statue-zelda.yml) | A Deal With the Statue | 待审 |
| 2026-12-05 | [a-mystery-in-the-depths-zelda](../entries/a-mystery-in-the-depths-zelda.yml) | A Mystery in the Depths | 待审 |
| 2026-12-05 | [accessible-navigation](../entries/accessible-navigation.yml) | accessible | 待审 |
| 2026-12-05 | [aerial-navigation](../entries/aerial-navigation.yml) | aerial | 待审 |
| 2026-12-05 | [aid-zelda](../entries/aid-zelda.yml) | aid | 待审 |
| 2026-12-05 | [allocate-general](../entries/allocate-general.yml) | allocate | 待审 |
| 2026-12-05 | [allocation-general](../entries/allocation-general.yml) | allocation | 待审 |
| 2026-12-05 | [alternative-general](../entries/alternative-general.yml) | alternative | 待审 |
| 2026-12-05 | [angular-momentum-puzzle](../entries/angular-momentum-puzzle.yml) | angular momentum | 待审 |
| 2026-12-05 | [archaeological-history](../entries/archaeological-history.yml) | archaeological | 待审 |
| 2026-12-05 | [archaeology-history](../entries/archaeology-history.yml) | archaeology | 待审 |
| 2026-12-05 | [artifact-history](../entries/artifact-history.yml) | artifact | 待审 |
| 2026-12-05 | [assembly-puzzle](../entries/assembly-puzzle.yml) | assembly | 待审 |
| 2026-12-05 | [assignment-general](../entries/assignment-general.yml) | assignment | 待审 |
| 2026-12-05 | [attribute-general](../entries/attribute-general.yml) | attribute | 待审 |
| 2026-12-05 | [barricade-navigation](../entries/barricade-navigation.yml) | barricade | 待审 |
| 2026-12-05 | [baseball-puzzle](../entries/baseball-puzzle.yml) | baseball | 待审 |
| 2026-12-05 | [bat-puzzle](../entries/bat-puzzle.yml) | bat | 待审 |
| 2026-12-05 | [battle-talus-game](../entries/battle-talus-game.yml) | Battle Talus | 待审 |
| 2026-12-05 | [be-worth-doing-communication](../entries/be-worth-doing-communication.yml) | be worth doing | 待审 |
| 2026-12-05 | [blood-moon-game](../entries/blood-moon-game.yml) | Blood Moon | 待审 |
| 2026-12-05 | [blue-moblin-game](../entries/blue-moblin-game.yml) | Blue Moblin | 待审 |
| 2026-12-05 | [blue-moblin-horn-game](../entries/blue-moblin-horn-game.yml) | Blue Moblin Horn | 待审 |
| 2026-12-05 | [blueprint-exploration](../entries/blueprint-exploration.yml) | blueprint | 待审 |
| 2026-12-05 | [bottleneck-general](../entries/bottleneck-general.yml) | bottleneck | 待审 |
| 2026-12-05 | [boundary-navigation](../entries/boundary-navigation.yml) | boundary | 待审 |
| 2026-12-05 | [brute-force-puzzle](../entries/brute-force-puzzle.yml) | brute force | 待审 |
| 2026-12-05 | [building-block-zelda](../entries/building-block-zelda.yml) | building block | 待审 |
| 2026-12-05 | [bullseye-puzzle](../entries/bullseye-puzzle.yml) | bullseye | 待审 |
| 2026-12-05 | [cado-zelda](../entries/cado-zelda.yml) | Cado | 待审 |
| 2026-12-05 | [camera-work-in-the-depths-zelda](../entries/camera-work-in-the-depths-zelda.yml) | Camera Work in the Depths | 待审 |
| 2026-12-05 | [camera-zelda](../entries/camera-zelda.yml) | Camera | 待审 |
| 2026-12-05 | [capacity-equipment](../entries/capacity-equipment.yml) | capacity | 待审 |
| 2026-12-05 | [catch-survival](../entries/catch-survival.yml) | catch | 待审 |
| 2026-12-05 | [cheese-game](../entries/cheese-game.yml) | cheese | 待审 |
| 2026-12-05 | [chronological-history](../entries/chronological-history.yml) | chronological | 待审 |
| 2026-12-05 | [chronological-order-history](../entries/chronological-order-history.yml) | chronological order | 待审 |
| 2026-12-05 | [chronology-history](../entries/chronology-history.yml) | chronology | 待审 |
| 2026-12-05 | [clockwise-puzzle](../entries/clockwise-puzzle.yml) | clockwise | 待审 |
| 2026-12-05 | [combat-readiness-equipment](../entries/combat-readiness-equipment.yml) | combat readiness | 待审 |
| 2026-12-05 | [community-made-navigation](../entries/community-made-navigation.yml) | community-made | 待审 |
| 2026-12-05 | [completion-general](../entries/completion-general.yml) | completion | 待审 |
| 2026-12-05 | [conditional-general](../entries/conditional-general.yml) | conditional | 待审 |
| 2026-12-05 | [constraint-general](../entries/constraint-general.yml) | constraint | 待审 |
| 2026-12-05 | [contact-surface-general](../entries/contact-surface-general.yml) | contact surface | 待审 |
| 2026-12-05 | [conventional-general](../entries/conventional-general.yml) | conventional | 待审 |
| 2026-12-05 | [conveyor-belt-puzzle](../entries/conveyor-belt-puzzle.yml) | conveyor belt | 待审 |
| 2026-12-05 | [conveyor-puzzle](../entries/conveyor-puzzle.yml) | conveyor | 待审 |
| 2026-12-05 | [cost-someone-something-communication](../entries/cost-someone-something-communication.yml) | cost someone something | 待审 |
| 2026-12-05 | [counterclockwise-puzzle](../entries/counterclockwise-puzzle.yml) | counterclockwise | 待审 |

### D02 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [cross-section-general](../entries/cross-section-general.yml) | cross-section | 待审 |
| 2026-12-05 | [crystal-switch-puzzle](../entries/crystal-switch-puzzle.yml) | crystal switch | 待审 |
| 2026-12-05 | [cumulative-cost-equipment](../entries/cumulative-cost-equipment.yml) | cumulative cost | 待审 |
| 2026-12-05 | [cumulative-equipment](../entries/cumulative-equipment.yml) | cumulative | 待审 |
| 2026-12-05 | [cylinder-puzzle](../entries/cylinder-puzzle.yml) | cylinder | 待审 |
| 2026-12-05 | [cylindrical-puzzle](../entries/cylindrical-puzzle.yml) | cylindrical | 待审 |
| 2026-12-05 | [deal-exploration](../entries/deal-exploration.yml) | deal | 待审 |
| 2026-12-05 | [decipher-history](../entries/decipher-history.yml) | decipher | 待审 |
| 2026-12-05 | [deliberate-general](../entries/deliberate-general.yml) | deliberate | 待审 |
| 2026-12-05 | [deliberately-general](../entries/deliberately-general.yml) | deliberately | 待审 |
| 2026-12-05 | [dependency-general](../entries/dependency-general.yml) | dependency | 待审 |
| 2026-12-05 | [deposit-terrain](../entries/deposit-terrain.yml) | deposit | 待审 |
| 2026-12-05 | [dialogue-exploration](../entries/dialogue-exploration.yml) | dialogue | 待审 |
| 2026-12-05 | [diamond-shaped-puzzle](../entries/diamond-shaped-puzzle.yml) | diamond-shaped | 待审 |
| 2026-12-05 | [diminishing-returns-general](../entries/diminishing-returns-general.yml) | diminishing returns | 待审 |
| 2026-12-05 | [disambiguate-general](../entries/disambiguate-general.yml) | disambiguate | 待审 |
| 2026-12-05 | [documentation-history](../entries/documentation-history.yml) | documentation | 待审 |
| 2026-12-05 | [eerie-exploration](../entries/eerie-exploration.yml) | eerie | 待审 |
| 2026-12-05 | [ekochiu-shrine-zelda](../entries/ekochiu-shrine-zelda.yml) | Ekochiu Shrine | 待审 |
| 2026-12-05 | [eldin-canyon-skyview-tower-zelda](../entries/eldin-canyon-skyview-tower-zelda.yml) | Eldin Canyon Skyview Tower | 待审 |
| 2026-12-05 | [emergency-shelter-zelda](../entries/emergency-shelter-zelda.yml) | Emergency Shelter | 待审 |
| 2026-12-05 | [encampment-navigation](../entries/encampment-navigation.yml) | encampment | 待审 |
| 2026-12-05 | [end-to-end-communication](../entries/end-to-end-communication.yml) | end to end | 待审 |
| 2026-12-05 | [engrave-history](../entries/engrave-history.yml) | engrave | 待审 |
| 2026-12-05 | [engraving-history](../entries/engraving-history.yml) | engraving | 待审 |
| 2026-12-05 | [era-history](../entries/era-history.yml) | era | 待审 |
| 2026-12-05 | [essence-equipment](../entries/essence-equipment.yml) | essence | 待审 |
| 2026-12-05 | [essential-general](../entries/essential-general.yml) | essential | 待审 |
| 2026-12-05 | [expand-equipment](../entries/expand-equipment.yml) | expand | 待审 |
| 2026-12-05 | [expansion-equipment](../entries/expansion-equipment.yml) | expansion | 待审 |
| 2026-12-05 | [exploit-game](../entries/exploit-game.yml) | exploit | 待审 |
| 2026-12-05 | [fast-travel-point-navigation](../entries/fast-travel-point-navigation.yml) | fast travel point | 待审 |
| 2026-12-05 | [feasibility-general](../entries/feasibility-general.yml) | feasibility | 待审 |
| 2026-12-05 | [feasible-general](../entries/feasible-general.yml) | feasible | 待审 |
| 2026-12-05 | [figure-something-out-communication](../entries/figure-something-out-communication.yml) | figure something out | 待审 |
| 2026-12-05 | [fin-survival](../entries/fin-survival.yml) | fin | 待审 |
| 2026-12-05 | [flame-guard-terrain](../entries/flame-guard-terrain.yml) | Flame Guard | 待审 |
| 2026-12-05 | [flameproof-terrain](../entries/flameproof-terrain.yml) | flameproof | 待审 |
| 2026-12-05 | [floor-switch-puzzle](../entries/floor-switch-puzzle.yml) | floor switch | 待审 |
| 2026-12-05 | [focus-on-doing-something-communication](../entries/focus-on-doing-something-communication.yml) | focus on doing something | 待审 |
| 2026-12-05 | [food-supply-survival](../entries/food-supply-survival.yml) | food supply | 待审 |
| 2026-12-05 | [force-transmission-general](../entries/force-transmission-general.yml) | force transmission | 待审 |
| 2026-12-05 | [forgotten-history](../entries/forgotten-history.yml) | forgotten | 待审 |
| 2026-12-05 | [friction-puzzle](../entries/friction-puzzle.yml) | friction | 待审 |
| 2026-12-05 | [gather-survival](../entries/gather-survival.yml) | gather | 待审 |
| 2026-12-05 | [get-back-on-track-communication](../entries/get-back-on-track-communication.yml) | get back on track | 待审 |
| 2026-12-05 | [get-past-communication](../entries/get-past-communication.yml) | get past | 待审 |
| 2026-12-05 | [gliding-range-navigation](../entries/gliding-range-navigation.yml) | gliding range | 待审 |
| 2026-12-05 | [great-fairy-tera-zelda](../entries/great-fairy-tera-zelda.yml) | Great Fairy Tera | 待审 |
| 2026-12-05 | [great-fairy-zelda](../entries/great-fairy-zelda.yml) | Great Fairy | 待审 |

### D03 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [hand-something-over-communication](../entries/hand-something-over-communication.yml) | hand something over | 待审 |
| 2026-12-05 | [harvest-survival](../entries/harvest-survival.yml) | harvest | 待审 |
| 2026-12-05 | [have-never-done-something-communication](../entries/have-never-done-something-communication.yml) | have never done something | 待审 |
| 2026-12-05 | [have-something-left-communication](../entries/have-something-left-communication.yml) | have something left | 待审 |
| 2026-12-05 | [horned-exploration](../entries/horned-exploration.yml) | horned | 待审 |
| 2026-12-05 | [horned-statue-zelda](../entries/horned-statue-zelda.yml) | Horned Statue | 待审 |
| 2026-12-05 | [hyrule-field-chasm-zelda](../entries/hyrule-field-chasm-zelda.yml) | Hyrule Field Chasm | 待审 |
| 2026-12-05 | [hyrule-field-skyview-tower-zelda](../entries/hyrule-field-skyview-tower-zelda.yml) | Hyrule Field Skyview Tower | 待审 |
| 2026-12-05 | [iayusus-lightroot-zelda](../entries/iayusus-lightroot-zelda.yml) | Iayusus Lightroot | 待审 |
| 2026-12-05 | [illumination-exploration](../entries/illumination-exploration.yml) | illumination | 待审 |
| 2026-12-05 | [impractical-general](../entries/impractical-general.yml) | impractical | 待审 |
| 2026-12-05 | [impracticality-general](../entries/impracticality-general.yml) | impracticality | 待审 |
| 2026-12-05 | [in-parallel-communication](../entries/in-parallel-communication.yml) | in parallel | 待审 |
| 2026-12-05 | [in-the-long-term-communication](../entries/in-the-long-term-communication.yml) | in the long term | 待审 |
| 2026-12-05 | [incomplete-exploration](../entries/incomplete-exploration.yml) | incomplete | 待审 |
| 2026-12-05 | [incremental-cost-equipment](../entries/incremental-cost-equipment.yml) | incremental cost | 待审 |
| 2026-12-05 | [incremental-equipment](../entries/incremental-equipment.yml) | incremental | 待审 |
| 2026-12-05 | [independent-general](../entries/independent-general.yml) | independent | 待审 |
| 2026-12-05 | [infeasible-general](../entries/infeasible-general.yml) | infeasible | 待审 |
| 2026-12-05 | [inscription-history](../entries/inscription-history.yml) | inscription | 待审 |
| 2026-12-05 | [intended-general](../entries/intended-general.yml) | intended | 待审 |
| 2026-12-05 | [interactive-map-navigation](../entries/interactive-map-navigation.yml) | interactive map | 待审 |
| 2026-12-05 | [jerrin-zelda](../entries/jerrin-zelda.yml) | Jerrin | 待审 |
| 2026-12-05 | [jiosin-shrine-zelda](../entries/jiosin-shrine-zelda.yml) | Jiosin Shrine | 待审 |
| 2026-12-05 | [karson-zelda](../entries/karson-zelda.yml) | Karson | 待审 |
| 2026-12-05 | [leave-something-alone-communication](../entries/leave-something-alone-communication.yml) | leave something alone | 待审 |
| 2026-12-05 | [linear-motion-puzzle](../entries/linear-motion-puzzle.yml) | linear motion | 待审 |
| 2026-12-05 | [linear-puzzle](../entries/linear-puzzle.yml) | linear | 待审 |
| 2026-12-05 | [loadout-equipment](../entries/loadout-equipment.yml) | loadout | 待审 |
| 2026-12-05 | [log-puzzle](../entries/log-puzzle.yml) | log | 待审 |
| 2026-12-05 | [low-value-game](../entries/low-value-game.yml) | low-value | 待审 |
| 2026-12-05 | [make-contact-with-communication](../entries/make-contact-with-communication.yml) | make contact with | 待审 |
| 2026-12-05 | [mallet-puzzle](../entries/mallet-puzzle.yml) | mallet | 待审 |
| 2026-12-05 | [marakuguc-shrine-zelda](../entries/marakuguc-shrine-zelda.yml) | Marakuguc Shrine | 待审 |
| 2026-12-05 | [mayachin-shrine-zelda](../entries/mayachin-shrine-zelda.yml) | Mayachin Shrine | 待审 |
| 2026-12-05 | [mayausiy-shrine-zelda](../entries/mayausiy-shrine-zelda.yml) | Mayausiy Shrine | 待审 |
| 2026-12-05 | [meet-the-requirements-communication](../entries/meet-the-requirements-communication.yml) | meet the requirements | 待审 |
| 2026-12-05 | [messages-from-an-ancient-era-zelda](../entries/messages-from-an-ancient-era-zelda.yml) | Messages from an Ancient Era | 待审 |
| 2026-12-05 | [mini-stable-zelda](../entries/mini-stable-zelda.yml) | Mini Stable | 待审 |
| 2026-12-05 | [moragia-zelda](../entries/moragia-zelda.yml) | Moragia | 待审 |
| 2026-12-05 | [mural-history](../entries/mural-history.yml) | mural | 待审 |
| 2026-12-05 | [nisoij-lightroot-zelda](../entries/nisoij-lightroot-zelda.yml) | Nisoij Lightroot | 待审 |
| 2026-12-05 | [north-tabantha-snowfield-zelda](../entries/north-tabantha-snowfield-zelda.yml) | North Tabantha Snowfield | 待审 |
| 2026-12-05 | [npc-exploration](../entries/npc-exploration.yml) | NPC | 待审 |
| 2026-12-05 | [on-foot-navigation](../entries/on-foot-navigation.yml) | on foot | 待审 |
| 2026-12-05 | [on-my-own-communication](../entries/on-my-own-communication.yml) | on my own | 待审 |
| 2026-12-05 | [ongoing-general](../entries/ongoing-general.yml) | ongoing | 待审 |
| 2026-12-05 | [opportunity-cost-general](../entries/opportunity-cost-general.yml) | opportunity cost | 待审 |
| 2026-12-05 | [orchard-survival](../entries/orchard-survival.yml) | orchard | 待审 |
| 2026-12-05 | [ore-terrain](../entries/ore-terrain.yml) | ore | 待审 |

### D04 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [orochium-shrine-zelda](../entries/orochium-shrine-zelda.yml) | Orochium Shrine | 待审 |
| 2026-12-05 | [oshozan-u-shrine-zelda](../entries/oshozan-u-shrine-zelda.yml) | Oshozan-u Shrine | 待审 |
| 2026-12-05 | [outskirts-navigation](../entries/outskirts-navigation.yml) | outskirts | 待审 |
| 2026-12-05 | [overestimate-general](../entries/overestimate-general.yml) | overestimate | 待审 |
| 2026-12-05 | [overhang-puzzle](../entries/overhang-puzzle.yml) | overhang | 待审 |
| 2026-12-05 | [parallel-general](../entries/parallel-general.yml) | parallel | 待审 |
| 2026-12-05 | [particularly-general](../entries/particularly-general.yml) | particularly | 待审 |
| 2026-12-05 | [pathway-zelda](../entries/pathway-zelda.yml) | pathway | 待审 |
| 2026-12-05 | [photograph-history](../entries/photograph-history.yml) | photograph | 待审 |
| 2026-12-05 | [photography-history](../entries/photography-history.yml) | photography | 待审 |
| 2026-12-05 | [pinpoint-navigation](../entries/pinpoint-navigation.yml) | pinpoint | 待审 |
| 2026-12-05 | [pitch-dark-exploration](../entries/pitch-dark-exploration.yml) | pitch-dark | 待审 |
| 2026-12-05 | [pivot-puzzle](../entries/pivot-puzzle.yml) | pivot | 待审 |
| 2026-12-05 | [plank-exploration](../entries/plank-exploration.yml) | plank | 待审 |
| 2026-12-05 | [pole-puzzle](../entries/pole-puzzle.yml) | pole | 待审 |
| 2026-12-05 | [postpone-general](../entries/postpone-general.yml) | postpone | 待审 |
| 2026-12-05 | [practical-general](../entries/practical-general.yml) | practical | 待审 |
| 2026-12-05 | [practicality-general](../entries/practicality-general.yml) | practicality | 待审 |
| 2026-12-05 | [prerequisite-general](../entries/prerequisite-general.yml) | prerequisite | 待审 |
| 2026-12-05 | [present-perfect-communication](../entries/present-perfect-communication.yml) | present perfect | 待审 |
| 2026-12-05 | [prioritize-general](../entries/prioritize-general.yml) | prioritize | 待审 |
| 2026-12-05 | [priority-general](../entries/priority-general.yml) | priority | 待审 |
| 2026-12-05 | [proceed-with-communication](../entries/proceed-with-communication.yml) | proceed with | 待审 |
| 2026-12-05 | [projection-general](../entries/projection-general.yml) | projection | 待审 |
| 2026-12-05 | [proofread-general](../entries/proofread-general.yml) | proofread | 待审 |
| 2026-12-05 | [put-something-on-hold-communication](../entries/put-something-on-hold-communication.yml) | put something on hold | 待审 |
| 2026-12-05 | [quest-objective-exploration](../entries/quest-objective-exploration.yml) | quest objective | 待审 |
| 2026-12-05 | [quest-state-exploration](../entries/quest-state-exploration.yml) | quest state | 待审 |
| 2026-12-05 | [reallocate-general](../entries/reallocate-general.yml) | reallocate | 待审 |
| 2026-12-05 | [reassemble-puzzle](../entries/reassemble-puzzle.yml) | reassemble | 待审 |
| 2026-12-05 | [recurring-general](../entries/recurring-general.yml) | recurring | 待审 |
| 2026-12-05 | [redeem-equipment](../entries/redeem-equipment.yml) | redeem | 待审 |
| 2026-12-05 | [renewable-resource-survival](../entries/renewable-resource-survival.yml) | renewable resource | 待审 |
| 2026-12-05 | [renewable-survival](../entries/renewable-survival.yml) | renewable | 待审 |
| 2026-12-05 | [replenishable-general](../entries/replenishable-general.yml) | replenishable | 待审 |
| 2026-12-05 | [replenishment-survival](../entries/replenishment-survival.yml) | replenishment | 待审 |
| 2026-12-05 | [replicate-puzzle](../entries/replicate-puzzle.yml) | replicate | 待审 |
| 2026-12-05 | [report-back-to-communication](../entries/report-back-to-communication.yml) | report back to | 待审 |
| 2026-12-05 | [resource-allocation-equipment](../entries/resource-allocation-equipment.yml) | resource allocation | 待审 |
| 2026-12-05 | [resource-efficiency-survival](../entries/resource-efficiency-survival.yml) | resource efficiency | 待审 |
| 2026-12-05 | [resource-farming-survival](../entries/resource-farming-survival.yml) | resource farming | 待审 |
| 2026-12-05 | [resource-gathering-survival](../entries/resource-gathering-survival.yml) | resource gathering | 待审 |
| 2026-12-05 | [respec-equipment](../entries/respec-equipment.yml) | respec | 待审 |
| 2026-12-05 | [rise-and-fall-zelda](../entries/rise-and-fall-zelda.yml) | rise and fall | 待审 |
| 2026-12-05 | [rist-peninsula-zelda](../entries/rist-peninsula-zelda.yml) | Rist Peninsula | 待审 |
| 2026-12-05 | [roof-exploration](../entries/roof-exploration.yml) | roof | 待审 |
| 2026-12-05 | [rotation-axis-puzzle](../entries/rotation-axis-puzzle.yml) | rotation axis | 待审 |
| 2026-12-05 | [rotational-motion-puzzle](../entries/rotational-motion-puzzle.yml) | rotational motion | 待审 |
| 2026-12-05 | [rotational-puzzle](../entries/rotational-puzzle.yml) | rotational | 待审 |
| 2026-12-05 | [royal-hidden-passage-zelda](../entries/royal-hidden-passage-zelda.yml) | Royal Hidden Passage | 待审 |

### D05 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [rule-out-communication](../entries/rule-out-communication.yml) | rule out | 待审 |
| 2026-12-05 | [sahirow-shrine-zelda](../entries/sahirow-shrine-zelda.yml) | Sahirow Shrine | 待审 |
| 2026-12-05 | [satori-mountain-zelda](../entries/satori-mountain-zelda.yml) | Satori Mountain | 待审 |
| 2026-12-05 | [scarcity-general](../entries/scarcity-general.yml) | scarcity | 待审 |
| 2026-12-05 | [schematic-exploration](../entries/schematic-exploration.yml) | schematic | 待审 |
| 2026-12-05 | [scholar-history](../entries/scholar-history.yml) | scholar | 待审 |
| 2026-12-05 | [serenade-history](../entries/serenade-history.yml) | serenade | 待审 |
| 2026-12-05 | [serenade-to-a-great-fairy-zelda](../entries/serenade-to-a-great-fairy-zelda.yml) | Serenade to a Great Fairy | 待审 |
| 2026-12-05 | [shallow-water-survival](../entries/shallow-water-survival.yml) | shallow water | 待审 |
| 2026-12-05 | [shelter-exploration](../entries/shelter-exploration.yml) | shelter | 待审 |
| 2026-12-05 | [shortcut-navigation](../entries/shortcut-navigation.yml) | shortcut | 待审 |
| 2026-12-05 | [silhouette-puzzle](../entries/silhouette-puzzle.yml) | silhouette | 待审 |
| 2026-12-05 | [skip-game](../entries/skip-game.yml) | skip | 待审 |
| 2026-12-05 | [smash-puzzle](../entries/smash-puzzle.yml) | smash | 待审 |
| 2026-12-05 | [sneak-navigation](../entries/sneak-navigation.yml) | sneak | 待审 |
| 2026-12-05 | [spare-equipment](../entries/spare-equipment.yml) | spare | 待审 |
| 2026-12-05 | [state-transition-exploration](../entries/state-transition-exploration.yml) | state transition | 待审 |
| 2026-12-05 | [stealth-navigation](../entries/stealth-navigation.yml) | stealth | 待审 |
| 2026-12-05 | [stick-to-a-plan-communication](../entries/stick-to-a-plan-communication.yml) | stick to a plan | 待审 |
| 2026-12-05 | [structural-support-puzzle](../entries/structural-support-puzzle.yml) | structural support | 待审 |
| 2026-12-05 | [supply-point-survival](../entries/supply-point-survival.yml) | supply point | 待审 |
| 2026-12-05 | [support-puzzle](../entries/support-puzzle.yml) | support | 待审 |
| 2026-12-05 | [surprisingly-general](../entries/surprisingly-general.yml) | surprisingly | 待审 |
| 2026-12-05 | [suspension-puzzle](../entries/suspension-puzzle.yml) | suspension | 待审 |
| 2026-12-05 | [susuyai-shrine-zelda](../entries/susuyai-shrine-zelda.yml) | Susuyai Shrine | 待审 |
| 2026-12-05 | [tablet-history](../entries/tablet-history.yml) | tablet | 待审 |
| 2026-12-05 | [take-a-picture-of-communication](../entries/take-a-picture-of-communication.yml) | take a picture of | 待审 |
| 2026-12-05 | [tangential-force-puzzle](../entries/tangential-force-puzzle.yml) | tangential force | 待审 |
| 2026-12-05 | [tangential-puzzle](../entries/tangential-puzzle.yml) | tangential | 待审 |
| 2026-12-05 | [the-dragon-s-tears-zelda](../entries/the-dragon-s-tears-zelda.yml) | The Dragon's Tears | 待审 |
| 2026-12-05 | [the-incomplete-stable-zelda](../entries/the-incomplete-stable-zelda.yml) | The Incomplete Stable | 待审 |
| 2026-12-05 | [torque-puzzle](../entries/torque-puzzle.yml) | torque | 待审 |
| 2026-12-05 | [traction-puzzle](../entries/traction-puzzle.yml) | traction | 待审 |
| 2026-12-05 | [trade-off-general](../entries/trade-off-general.yml) | trade-off | 待审 |
| 2026-12-05 | [traversal-navigation](../entries/traversal-navigation.yml) | traversal | 待审 |
| 2026-12-05 | [trigger-exploration](../entries/trigger-exploration.yml) | trigger | 待审 |
| 2026-12-05 | [troubleshoot-general](../entries/troubleshoot-general.yml) | troubleshoot | 待审 |
| 2026-12-05 | [uncover-history](../entries/uncover-history.yml) | uncover | 待审 |
| 2026-12-05 | [underestimate-general](../entries/underestimate-general.yml) | underestimate | 待审 |
| 2026-12-05 | [underlying-general](../entries/underlying-general.yml) | underlying | 待审 |
| 2026-12-05 | [underneath-puzzle](../entries/underneath-puzzle.yml) | underneath | 待审 |
| 2026-12-05 | [unnecessary-general](../entries/unnecessary-general.yml) | unnecessary | 待审 |
| 2026-12-05 | [vah-rudania-divine-helm-zelda](../entries/vah-rudania-divine-helm-zelda.yml) | Vah Rudania Divine Helm | 待审 |
| 2026-12-05 | [vertical-mobility-navigation](../entries/vertical-mobility-navigation.yml) | vertical mobility | 待审 |
| 2026-12-05 | [volcano-terrain](../entries/volcano-terrain.yml) | volcano | 待审 |
| 2026-12-05 | [vow-of-yunobo-sage-of-fire-zelda](../entries/vow-of-yunobo-sage-of-fire-zelda.yml) | Vow of Yunobo, Sage of Fire | 待审 |
| 2026-12-05 | [who-goes-there-zelda](../entries/who-goes-there-zelda.yml) | Who Goes There? | 待审 |
| 2026-12-05 | [woodland-stable-zelda](../entries/woodland-stable-zelda.yml) | Woodland Stable | 待审 |
| 2026-12-05 | [wortsworth-zelda](../entries/wortsworth-zelda.yml) | Wortsworth | 待审 |
| 2026-12-05 | [would-rather-communication](../entries/would-rather-communication.yml) | would rather | 待审 |

### D06 · 3 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-05 | [yunobo-of-goron-city-zelda](../entries/yunobo-of-goron-city-zelda.yml) | Yunobo of Goron City | 待审 |
| 2026-12-05 | [yunoboco-hq-zelda](../entries/yunoboco-hq-zelda.yml) | YunoboCo HQ | 待审 |
| 2026-12-05 | [zonai-survey-team-fabric-zelda](../entries/zonai-survey-team-fabric-zelda.yml) | Zonai Survey Team Fabric | 待审 |

## Batch E

### E01 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [a-long-way-to-go-navigation](../entries/a-long-way-to-go-navigation.yml) | a long way to go | 待审 |
| 2026-12-03 | [addison-zelda](../entries/addison-zelda.yml) | Addison | 待审 |
| 2026-12-03 | [air-current-puzzle](../entries/air-current-puzzle.yml) | air current | 待审 |
| 2026-12-03 | [align-puzzle](../entries/align-puzzle.yml) | align | 待审 |
| 2026-12-03 | [along-the-way-navigation](../entries/along-the-way-navigation.yml) | along the way | 待审 |
| 2026-12-03 | [ammunition-equipment](../entries/ammunition-equipment.yml) | ammunition | 待审 |
| 2026-12-03 | [amplify-equipment](../entries/amplify-equipment.yml) | amplify | 待审 |
| 2026-12-03 | [archway-navigation](../entries/archway-navigation.yml) | archway | 待审 |
| 2026-12-03 | [ark-general](../entries/ark-general.yml) | ark | 待审 |
| 2026-12-03 | [attack-bonus-equipment](../entries/attack-bonus-equipment.yml) | attack bonus | 待审 |
| 2026-12-03 | [attack-pattern-combat](../entries/attack-pattern-combat.yml) | attack pattern | 待审 |
| 2026-12-03 | [attack-range-combat](../entries/attack-range-combat.yml) | attack range | 待审 |
| 2026-12-03 | [avatar-general](../entries/avatar-general.yml) | avatar | 待审 |
| 2026-12-03 | [axle-puzzle](../entries/axle-puzzle.yml) | axle | 待审 |
| 2026-12-03 | [backtrack-navigation](../entries/backtrack-navigation.yml) | backtrack | 待审 |
| 2026-12-03 | [barrel-equipment](../entries/barrel-equipment.yml) | barrel | 待审 |
| 2026-12-03 | [base-attack-equipment](../entries/base-attack-equipment.yml) | base attack | 待审 |
| 2026-12-03 | [batch-cooking-survival](../entries/batch-cooking-survival.yml) | batch cooking | 待审 |
| 2026-12-03 | [batch-general](../entries/batch-general.yml) | batch | 待审 |
| 2026-12-03 | [beacon-navigation](../entries/beacon-navigation.yml) | beacon | 待审 |
| 2026-12-03 | [blast-radius-equipment](../entries/blast-radius-equipment.yml) | blast radius | 待审 |
| 2026-12-03 | [blind-spot-general](../entries/blind-spot-general.yml) | blind spot | 待审 |
| 2026-12-03 | [bokoblin-arm-zelda](../entries/bokoblin-arm-zelda.yml) | Bokoblin Arm | 待审 |
| 2026-12-03 | [bonfire-general](../entries/bonfire-general.yml) | bonfire | 待审 |
| 2026-12-03 | [bounce-puzzle](../entries/bounce-puzzle.yml) | bounce | 待审 |
| 2026-12-03 | [break-through-navigation](../entries/break-through-navigation.yml) | break through | 待审 |
| 2026-12-03 | [brittle-puzzle](../entries/brittle-puzzle.yml) | brittle | 待审 |
| 2026-12-03 | [built-in-navigation](../entries/built-in-navigation.yml) | built-in | 待审 |
| 2026-12-03 | [bypass-travel](../entries/bypass-travel.yml) | bypass | 待审 |
| 2026-12-03 | [catapult-puzzle](../entries/catapult-puzzle.yml) | catapult | 待审 |
| 2026-12-03 | [cedar-navigation](../entries/cedar-navigation.yml) | cedar | 待审 |
| 2026-12-03 | [chain-reaction-equipment](../entries/chain-reaction-equipment.yml) | chain reaction | 待审 |
| 2026-12-03 | [cliff-face-navigation](../entries/cliff-face-navigation.yml) | cliff face | 待审 |
| 2026-12-03 | [close-in-combat](../entries/close-in-combat.yml) | close in | 待审 |
| 2026-12-03 | [clutter-navigation](../entries/clutter-navigation.yml) | clutter | 待审 |
| 2026-12-03 | [come-across-navigation](../entries/come-across-navigation.yml) | come across | 待审 |
| 2026-12-03 | [companion-general](../entries/companion-general.yml) | companion | 待审 |
| 2026-12-03 | [compartment-puzzle](../entries/compartment-puzzle.yml) | compartment | 待审 |
| 2026-12-03 | [compatible-equipment](../entries/compatible-equipment.yml) | compatible | 待审 |
| 2026-12-03 | [completionist-navigation](../entries/completionist-navigation.yml) | completionist | 待审 |
| 2026-12-03 | [concealed-puzzle](../entries/concealed-puzzle.yml) | concealed | 待审 |
| 2026-12-03 | [consumable-equipment](../entries/consumable-equipment.yml) | consumable | 待审 |
| 2026-12-03 | [cooldown-survival](../entries/cooldown-survival.yml) | cooldown | 待审 |
| 2026-12-03 | [cost-effective-general](../entries/cost-effective-general.yml) | cost-effective | 待审 |
| 2026-12-03 | [counterattack-combat](../entries/counterattack-combat.yml) | counterattack | 待审 |
| 2026-12-03 | [counterintuitive-navigation](../entries/counterintuitive-navigation.yml) | counterintuitive | 待审 |
| 2026-12-03 | [crack-puzzle](../entries/crack-puzzle.yml) | crack | 待审 |
| 2026-12-03 | [crank-puzzle](../entries/crank-puzzle.yml) | crank | 待审 |
| 2026-12-03 | [crate-puzzle](../entries/crate-puzzle.yml) | crate | 待审 |
| 2026-12-03 | [critter-equipment](../entries/critter-equipment.yml) | critter | 待审 |

### E02 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [crowd-control-combat](../entries/crowd-control-combat.yml) | crowd control | 待审 |
| 2026-12-03 | [crumble-navigation](../entries/crumble-navigation.yml) | crumble | 待审 |
| 2026-12-03 | [cube-puzzle](../entries/cube-puzzle.yml) | cube | 待审 |
| 2026-12-03 | [culinary-survival](../entries/culinary-survival.yml) | culinary | 待审 |
| 2026-12-03 | [cursor-ui](../entries/cursor-ui.yml) | cursor | 待审 |
| 2026-12-03 | [damage-output-equipment](../entries/damage-output-equipment.yml) | damage output | 待审 |
| 2026-12-03 | [debris-puzzle](../entries/debris-puzzle.yml) | debris | 待审 |
| 2026-12-03 | [deck-general](../entries/deck-general.yml) | deck | 待审 |
| 2026-12-03 | [deflect-general](../entries/deflect-general.yml) | deflect | 待审 |
| 2026-12-03 | [deplete-survival](../entries/deplete-survival.yml) | deplete | 待审 |
| 2026-12-03 | [detonate-equipment](../entries/detonate-equipment.yml) | detonate | 待审 |
| 2026-12-03 | [disarm-combat](../entries/disarm-combat.yml) | disarm | 待审 |
| 2026-12-03 | [dismiss-general](../entries/dismiss-general.yml) | dismiss | 待审 |
| 2026-12-03 | [disposable-equipment](../entries/disposable-equipment.yml) | disposable | 待审 |
| 2026-12-03 | [drainage-puzzle](../entries/drainage-puzzle.yml) | drainage | 待审 |
| 2026-12-03 | [drop-loot](../entries/drop-loot.yml) | drop | 待审 |
| 2026-12-03 | [duration-equipment](../entries/duration-equipment.yml) | duration | 待审 |
| 2026-12-03 | [electric-discharge-combat](../entries/electric-discharge-combat.yml) | electric discharge | 待审 |
| 2026-12-03 | [electrocute-combat](../entries/electrocute-combat.yml) | electrocute | 待审 |
| 2026-12-03 | [elemental-damage-combat](../entries/elemental-damage-combat.yml) | elemental damage | 待审 |
| 2026-12-03 | [elemental-weakness-combat](../entries/elemental-weakness-combat.yml) | elemental weakness | 待审 |
| 2026-12-03 | [elevation-navigation](../entries/elevation-navigation.yml) | elevation | 待审 |
| 2026-12-03 | [emergency-landing-survival](../entries/emergency-landing-survival.yml) | emergency landing | 待审 |
| 2026-12-03 | [encounter-general](../entries/encounter-general.yml) | encounter | 待审 |
| 2026-12-03 | [endurance-survival](../entries/endurance-survival.yml) | endurance | 待审 |
| 2026-12-03 | [energizing-elixir-zelda](../entries/energizing-elixir-zelda.yml) | Energizing Elixir | 待审 |
| 2026-12-03 | [evasive-maneuver-combat](../entries/evasive-maneuver-combat.yml) | evasive maneuver | 待审 |
| 2026-12-03 | [exhaustion-survival](../entries/exhaustion-survival.yml) | exhaustion | 待审 |
| 2026-12-03 | [explosive-equipment](../entries/explosive-equipment.yml) | explosive | 待审 |
| 2026-12-03 | [extinguish-puzzle](../entries/extinguish-puzzle.yml) | extinguish | 待审 |
| 2026-12-03 | [eye-of-the-storm-puzzle](../entries/eye-of-the-storm-puzzle.yml) | eye of the storm | 待审 |
| 2026-12-03 | [eyeball-equipment](../entries/eyeball-equipment.yml) | eyeball | 待审 |
| 2026-12-03 | [fall-to-one-s-death-combat](../entries/fall-to-one-s-death-combat.yml) | fall to one's death | 待审 |
| 2026-12-03 | [fish-pie-survival](../entries/fish-pie-survival.yml) | fish pie | 待审 |
| 2026-12-03 | [fit-into-navigation](../entries/fit-into-navigation.yml) | fit into | 待审 |
| 2026-12-03 | [flank-combat](../entries/flank-combat.yml) | flank | 待审 |
| 2026-12-03 | [flood-puzzle](../entries/flood-puzzle.yml) | flood | 待审 |
| 2026-12-03 | [formidable-general](../entries/formidable-general.yml) | formidable | 待审 |
| 2026-12-03 | [forth-general](../entries/forth-general.yml) | forth | 待审 |
| 2026-12-03 | [fourth-general](../entries/fourth-general.yml) | fourth | 待审 |
| 2026-12-03 | [frost-talus-zelda](../entries/frost-talus-zelda.yml) | Frost Talus | 待审 |
| 2026-12-03 | [frustrating-navigation](../entries/frustrating-navigation.yml) | frustrating | 待审 |
| 2026-12-03 | [gear-mechanism](../entries/gear-mechanism.yml) | gear | 待审 |
| 2026-12-03 | [gemstone-equipment](../entries/gemstone-equipment.yml) | gemstone | 待审 |
| 2026-12-03 | [genli-s-home-cooking-zelda](../entries/genli-s-home-cooking-zelda.yml) | Genli's Home Cooking | 待审 |
| 2026-12-03 | [genli-zelda](../entries/genli-zelda.yml) | Genli | 待审 |
| 2026-12-03 | [get-back-to-navigation](../entries/get-back-to-navigation.yml) | get back to | 待审 |
| 2026-12-03 | [goflam-s-secret-hot-spring-zelda](../entries/goflam-s-secret-hot-spring-zelda.yml) | Goflam's Secret Hot Spring | 待审 |
| 2026-12-03 | [grayed-out-navigation](../entries/grayed-out-navigation.yml) | grayed out | 待审 |
| 2026-12-03 | [gunpowder-equipment](../entries/gunpowder-equipment.yml) | gunpowder | 待审 |

### E03 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [guts-equipment](../entries/guts-equipment.yml) | guts | 待审 |
| 2026-12-03 | [hatch-puzzle](../entries/hatch-puzzle.yml) | hatch | 待审 |
| 2026-12-03 | [head-direction](../entries/head-direction.yml) | head | 待审 |
| 2026-12-03 | [headgear-general](../entries/headgear-general.yml) | headgear | 待审 |
| 2026-12-03 | [heat-source-puzzle](../entries/heat-source-puzzle.yml) | heat source | 待审 |
| 2026-12-03 | [hebra-peak-zelda](../entries/hebra-peak-zelda.yml) | Hebra Peak | 待审 |
| 2026-12-03 | [hebra-south-summit-cave-zelda](../entries/hebra-south-summit-cave-zelda.yml) | Hebra South Summit Cave | 待审 |
| 2026-12-03 | [home-cooking-survival](../entries/home-cooking-survival.yml) | home cooking | 待审 |
| 2026-12-03 | [hover-ui](../entries/hover-ui.yml) | hover | 待审 |
| 2026-12-03 | [hull-puzzle](../entries/hull-puzzle.yml) | hull | 待审 |
| 2026-12-03 | [ice-sheet-puzzle](../entries/ice-sheet-puzzle.yml) | ice sheet | 待审 |
| 2026-12-03 | [ice-wizzrobe-zelda](../entries/ice-wizzrobe-zelda.yml) | Ice Wizzrobe | 待审 |
| 2026-12-03 | [icicle-puzzle](../entries/icicle-puzzle.yml) | icicle | 待审 |
| 2026-12-03 | [ijo-o-shrine-zelda](../entries/ijo-o-shrine-zelda.yml) | Ijo-o Shrine | 待审 |
| 2026-12-03 | [immobilize-combat](../entries/immobilize-combat.yml) | immobilize | 待审 |
| 2026-12-03 | [in-bulk-survival](../entries/in-bulk-survival.yml) | in bulk | 待审 |
| 2026-12-03 | [indestructible-puzzle](../entries/indestructible-puzzle.yml) | indestructible | 待审 |
| 2026-12-03 | [infrared-puzzle](../entries/infrared-puzzle.yml) | infrared | 待审 |
| 2026-12-03 | [insert-general](../entries/insert-general.yml) | insert | 待审 |
| 2026-12-03 | [insulation-combat](../entries/insulation-combat.yml) | insulation | 待审 |
| 2026-12-03 | [intuitive-navigation](../entries/intuitive-navigation.yml) | intuitive | 待审 |
| 2026-12-03 | [inventory-slot-equipment](../entries/inventory-slot-equipment.yml) | inventory slot | 待审 |
| 2026-12-03 | [island-chain-navigation](../entries/island-chain-navigation.yml) | island chain | 待审 |
| 2026-12-03 | [kahatanaum-shrine-zelda](../entries/kahatanaum-shrine-zelda.yml) | Kahatanaum Shrine | 待审 |
| 2026-12-03 | [keep-track-of-navigation](../entries/keep-track-of-navigation.yml) | keep track of | 待审 |
| 2026-12-03 | [keese-eyeball-zelda](../entries/keese-eyeball-zelda.yml) | Keese Eyeball | 待审 |
| 2026-12-03 | [keese-wing-zelda](../entries/keese-wing-zelda.yml) | Keese Wing | 待审 |
| 2026-12-03 | [knockback-combat](../entries/knockback-combat.yml) | knockback | 待审 |
| 2026-12-03 | [lake-totori-zelda](../entries/lake-totori-zelda.yml) | Lake Totori | 待审 |
| 2026-12-03 | [landmark-navigation](../entries/landmark-navigation.yml) | landmark | 待审 |
| 2026-12-03 | [lantern-puzzle](../entries/lantern-puzzle.yml) | lantern | 待审 |
| 2026-12-03 | [large-zonai-charge-zelda](../entries/large-zonai-charge-zelda.yml) | Large Zonai Charge | 待审 |
| 2026-12-03 | [laser-beam-puzzle](../entries/laser-beam-puzzle.yml) | laser beam | 待审 |
| 2026-12-03 | [lattice-puzzle](../entries/lattice-puzzle.yml) | lattice | 待审 |
| 2026-12-03 | [launcher-puzzle](../entries/launcher-puzzle.yml) | launcher | 待审 |
| 2026-12-03 | [ledge-navigation](../entries/ledge-navigation.yml) | ledge | 待审 |
| 2026-12-03 | [let-go-navigation](../entries/let-go-navigation.yml) | let go | 待审 |
| 2026-12-03 | [lethal-combat](../entries/lethal-combat.yml) | lethal | 待审 |
| 2026-12-03 | [lever-puzzle](../entries/lever-puzzle.yml) | lever | 待审 |
| 2026-12-03 | [levitate-equipment](../entries/levitate-equipment.yml) | levitate | 待审 |
| 2026-12-03 | [lone-navigation](../entries/lone-navigation.yml) | lone | 待审 |
| 2026-12-03 | [loot-equipment](../entries/loot-equipment.yml) | loot | 待审 |
| 2026-12-03 | [lose-one-s-bearings-navigation](../entries/lose-one-s-bearings-navigation.yml) | lose one's bearings | 待审 |
| 2026-12-03 | [luminous-equipment](../entries/luminous-equipment.yml) | luminous | 待审 |
| 2026-12-03 | [map-layer-navigation](../entries/map-layer-navigation.yml) | map layer | 待审 |
| 2026-12-03 | [map-legend-navigation](../entries/map-legend-navigation.yml) | map legend | 待审 |
| 2026-12-03 | [mayaumekis-shrine-zelda](../entries/mayaumekis-shrine-zelda.yml) | Mayaumekis Shrine | 待审 |
| 2026-12-03 | [mechanical-linkage-puzzle](../entries/mechanical-linkage-puzzle.yml) | mechanical linkage | 待审 |
| 2026-12-03 | [melt-away-navigation](../entries/melt-away-navigation.yml) | melt away | 待审 |
| 2026-12-03 | [midair-puzzle](../entries/midair-puzzle.yml) | midair | 待审 |

### E04 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [milestone-general](../entries/milestone-general.yml) | milestone | 待审 |
| 2026-12-03 | [miniboss-general](../entries/miniboss-general.yml) | miniboss | 待审 |
| 2026-12-03 | [momentum-puzzle](../entries/momentum-puzzle.yml) | momentum | 待审 |
| 2026-12-03 | [monster-part-equipment](../entries/monster-part-equipment.yml) | monster part | 待审 |
| 2026-12-03 | [mountainside-navigation](../entries/mountainside-navigation.yml) | mountainside | 待审 |
| 2026-12-03 | [nonlinear-navigation](../entries/nonlinear-navigation.yml) | nonlinear | 待审 |
| 2026-12-03 | [north-northwest-navigation](../entries/north-northwest-navigation.yml) | north-northwest | 待审 |
| 2026-12-03 | [obscure-general](../entries/obscure-general.yml) | obscure | 待审 |
| 2026-12-03 | [observation-tower-general](../entries/observation-tower-general.yml) | observation tower | 待审 |
| 2026-12-03 | [obstruct-puzzle](../entries/obstruct-puzzle.yml) | obstruct | 待审 |
| 2026-12-03 | [on-the-verge-of-breaking-combat](../entries/on-the-verge-of-breaking-combat.yml) | on the verge of breaking | 待审 |
| 2026-12-03 | [one-shot-combat](../entries/one-shot-combat.yml) | one-shot | 待审 |
| 2026-12-03 | [orbit-puzzle](../entries/orbit-puzzle.yml) | orbit | 待审 |
| 2026-12-03 | [orientation-puzzle](../entries/orientation-puzzle.yml) | orientation | 待审 |
| 2026-12-03 | [overhead-puzzle](../entries/overhead-puzzle.yml) | overhead | 待审 |
| 2026-12-03 | [overlook-general](../entries/overlook-general.yml) | overlook | 待审 |
| 2026-12-03 | [parry-combat](../entries/parry-combat.yml) | parry | 待审 |
| 2026-12-03 | [passive-ability-equipment](../entries/passive-ability-equipment.yml) | passive ability | 待审 |
| 2026-12-03 | [peak-navigation](../entries/peak-navigation.yml) | peak | 待审 |
| 2026-12-03 | [penetrate-puzzle](../entries/penetrate-puzzle.yml) | penetrate | 待审 |
| 2026-12-03 | [perspective-general](../entries/perspective-general.yml) | perspective | 待审 |
| 2026-12-03 | [phase-combat](../entries/phase-combat.yml) | phase | 待审 |
| 2026-12-03 | [pikida-stonegrove-skyview-tower-zelda](../entries/pikida-stonegrove-skyview-tower-zelda.yml) | Pikida Stonegrove Skyview Tower | 待审 |
| 2026-12-03 | [pin-navigation](../entries/pin-navigation.yml) | pin | 待审 |
| 2026-12-03 | [piston-puzzle](../entries/piston-puzzle.yml) | piston | 待审 |
| 2026-12-03 | [point-of-interest-navigation](../entries/point-of-interest-navigation.yml) | point of interest | 待审 |
| 2026-12-03 | [pond-survival](../entries/pond-survival.yml) | pond | 待审 |
| 2026-12-03 | [portable-survival](../entries/portable-survival.yml) | portable | 待审 |
| 2026-12-03 | [potency-equipment](../entries/potency-equipment.yml) | potency | 待审 |
| 2026-12-03 | [projectile-combat](../entries/projectile-combat.yml) | projectile | 待审 |
| 2026-12-03 | [prolonged-puzzle](../entries/prolonged-puzzle.yml) | prolonged | 待审 |
| 2026-12-03 | [propel-puzzle](../entries/propel-puzzle.yml) | propel | 待审 |
| 2026-12-03 | [propeller-puzzle](../entries/propeller-puzzle.yml) | propeller | 待审 |
| 2026-12-03 | [provisions-survival](../entries/provisions-survival.yml) | provisions | 待审 |
| 2026-12-03 | [quest-giver-navigation](../entries/quest-giver-navigation.yml) | quest giver | 待审 |
| 2026-12-03 | [quest-marker-navigation](../entries/quest-marker-navigation.yml) | quest marker | 待审 |
| 2026-12-03 | [rage-quit-navigation](../entries/rage-quit-navigation.yml) | rage-quit | 待审 |
| 2026-12-03 | [rauru-s-blessing-zelda](../entries/rauru-s-blessing-zelda.yml) | Rauru's Blessing | 待审 |
| 2026-12-03 | [rebound-puzzle](../entries/rebound-puzzle.yml) | rebound | 待审 |
| 2026-12-03 | [redundant-navigation](../entries/redundant-navigation.yml) | redundant | 待审 |
| 2026-12-03 | [remaining-general](../entries/remaining-general.yml) | remaining | 待审 |
| 2026-12-03 | [repetitive-survival](../entries/repetitive-survival.yml) | repetitive | 待审 |
| 2026-12-03 | [replenish-equipment](../entries/replenish-equipment.yml) | replenish | 待审 |
| 2026-12-03 | [reset-general](../entries/reset-general.yml) | reset | 待审 |
| 2026-12-03 | [resonance-equipment](../entries/resonance-equipment.yml) | resonance | 待审 |
| 2026-12-03 | [resonate-equipment](../entries/resonate-equipment.yml) | resonate | 待审 |
| 2026-12-03 | [respawn-equipment](../entries/respawn-equipment.yml) | respawn | 待审 |
| 2026-12-03 | [rest-stop-navigation](../entries/rest-stop-navigation.yml) | rest stop | 待审 |
| 2026-12-03 | [restless-cricket-zelda](../entries/restless-cricket-zelda.yml) | Restless Cricket | 待审 |
| 2026-12-03 | [restock-survival](../entries/restock-survival.yml) | restock | 待审 |

### E05 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [retreat-combat](../entries/retreat-combat.yml) | retreat | 待审 |
| 2026-12-03 | [revisit-general](../entries/revisit-general.yml) | revisit | 待审 |
| 2026-12-03 | [riddle-puzzle](../entries/riddle-puzzle.yml) | riddle | 待审 |
| 2026-12-03 | [rising-island-chain-zelda](../entries/rising-island-chain-zelda.yml) | Rising Island Chain | 待审 |
| 2026-12-03 | [roast-cooking](../entries/roast-cooking.yml) | roast | 待审 |
| 2026-12-03 | [rocket-propelled-general](../entries/rocket-propelled-general.yml) | rocket-propelled | 待审 |
| 2026-12-03 | [rospro-pass-skyview-tower-zelda](../entries/rospro-pass-skyview-tower-zelda.yml) | Rospro Pass Skyview Tower | 待审 |
| 2026-12-03 | [rotation-puzzle](../entries/rotation-puzzle.yml) | rotation | 待审 |
| 2026-12-03 | [rubber-armor-zelda](../entries/rubber-armor-zelda.yml) | Rubber Armor | 待审 |
| 2026-12-03 | [rubble-puzzle](../entries/rubble-puzzle.yml) | rubble | 待审 |
| 2026-12-03 | [run-low-on-combat](../entries/run-low-on-combat.yml) | run low on | 待审 |
| 2026-12-03 | [rusty-shield-zelda](../entries/rusty-shield-zelda.yml) | Rusty Shield | 待审 |
| 2026-12-03 | [scavenge-survival](../entries/scavenge-survival.yml) | scavenge | 待审 |
| 2026-12-03 | [scope-navigation](../entries/scope-navigation.yml) | scope | 待审 |
| 2026-12-03 | [scourge-general](../entries/scourge-general.yml) | scourge | 待审 |
| 2026-12-03 | [shatter-puzzle](../entries/shatter-puzzle.yml) | shatter | 待审 |
| 2026-12-03 | [sheathe-equipment](../entries/sheathe-equipment.yml) | sheathe | 待审 |
| 2026-12-03 | [sherfin-s-secret-hot-spring-zelda](../entries/sherfin-s-secret-hot-spring-zelda.yml) | Sherfin's Secret Hot Spring | 待审 |
| 2026-12-03 | [shock-combat](../entries/shock-combat.yml) | shock | 待审 |
| 2026-12-03 | [shock-fruit-zelda](../entries/shock-fruit-zelda.yml) | Shock Fruit | 待审 |
| 2026-12-03 | [shoot-down-combat](../entries/shoot-down-combat.yml) | shoot down | 待审 |
| 2026-12-03 | [show-up-navigation](../entries/show-up-navigation.yml) | show up | 待审 |
| 2026-12-03 | [side-quest-navigation](../entries/side-quest-navigation.yml) | side quest | 待审 |
| 2026-12-03 | [signpost-navigation](../entries/signpost-navigation.yml) | signpost | 待审 |
| 2026-12-03 | [single-use-equipment](../entries/single-use-equipment.yml) | single-use | 待审 |
| 2026-12-03 | [skeletal-equipment](../entries/skeletal-equipment.yml) | skeletal | 待审 |
| 2026-12-03 | [skull-navigation](../entries/skull-navigation.yml) | skull | 待审 |
| 2026-12-03 | [slippery-puzzle](../entries/slippery-puzzle.yml) | slippery | 待审 |
| 2026-12-03 | [slow-motion-puzzle](../entries/slow-motion-puzzle.yml) | slow motion | 待审 |
| 2026-12-03 | [soar-puzzle](../entries/soar-puzzle.yml) | soar | 待审 |
| 2026-12-03 | [solid-puzzle](../entries/solid-puzzle.yml) | solid | 待审 |
| 2026-12-03 | [spatial-awareness-navigation](../entries/spatial-awareness-navigation.yml) | spatial awareness | 待审 |
| 2026-12-03 | [spatial-reasoning-navigation](../entries/spatial-reasoning-navigation.yml) | spatial reasoning | 待审 |
| 2026-12-03 | [spell-equipment](../entries/spell-equipment.yml) | spell | 待审 |
| 2026-12-03 | [spellcaster-equipment](../entries/spellcaster-equipment.yml) | spellcaster | 待审 |
| 2026-12-03 | [spiral-puzzle](../entries/spiral-puzzle.yml) | spiral | 待审 |
| 2026-12-03 | [stab-combat](../entries/stab-combat.yml) | stab | 待审 |
| 2026-12-03 | [stackable-puzzle](../entries/stackable-puzzle.yml) | stackable | 待审 |
| 2026-12-03 | [stagger-combat](../entries/stagger-combat.yml) | stagger | 待审 |
| 2026-12-03 | [stalkoblin-zelda](../entries/stalkoblin-zelda.yml) | Stalkoblin | 待审 |
| 2026-12-03 | [stamella-shroom-zelda](../entries/stamella-shroom-zelda.yml) | Stamella Shroom | 待审 |
| 2026-12-03 | [stamina-management-survival](../entries/stamina-management-survival.yml) | stamina management | 待审 |
| 2026-12-03 | [staminoka-bass-zelda](../entries/staminoka-bass-zelda.yml) | Staminoka Bass | 待审 |
| 2026-12-03 | [stamp-navigation](../entries/stamp-navigation.yml) | stamp | 待审 |
| 2026-12-03 | [stamper-general](../entries/stamper-general.yml) | stamper | 待审 |
| 2026-12-03 | [standalone-puzzle](../entries/standalone-puzzle.yml) | standalone | 待审 |
| 2026-12-03 | [start-all-over-again-combat](../entries/start-all-over-again-combat.yml) | start all over again | 待审 |
| 2026-12-03 | [stash-equipment](../entries/stash-equipment.yml) | stash | 待审 |
| 2026-12-03 | [stationary-puzzle](../entries/stationary-puzzle.yml) | stationary | 待审 |
| 2026-12-03 | [steep-learning-curve-navigation](../entries/steep-learning-curve-navigation.yml) | steep learning curve | 待审 |

### E06 · 50 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [stock-up-on-combat](../entries/stock-up-on-combat.yml) | stock up on | 待审 |
| 2026-12-03 | [stockpile-equipment](../entries/stockpile-equipment.yml) | stockpile | 待审 |
| 2026-12-03 | [stormwind-ark-zelda](../entries/stormwind-ark-zelda.yml) | Stormwind Ark | 待审 |
| 2026-12-03 | [strafe-combat](../entries/strafe-combat.yml) | strafe | 待审 |
| 2026-12-03 | [stun-combat](../entries/stun-combat.yml) | stun | 待审 |
| 2026-12-03 | [sturnida-secret-hot-spring-zelda](../entries/sturnida-secret-hot-spring-zelda.yml) | Sturnida Secret Hot Spring | 待审 |
| 2026-12-03 | [submerged-puzzle](../entries/submerged-puzzle.yml) | submerged | 待审 |
| 2026-12-03 | [survey-navigation](../entries/survey-navigation.yml) | survey | 待审 |
| 2026-12-03 | [synchronize-motion](../entries/synchronize-motion.yml) | synchronize | 待审 |
| 2026-12-03 | [synergy-equipment](../entries/synergy-equipment.yml) | synergy | 待审 |
| 2026-12-03 | [take-cover-combat](../entries/take-cover-combat.yml) | take cover | 待审 |
| 2026-12-03 | [take-down-combat](../entries/take-down-combat.yml) | take down | 待审 |
| 2026-12-03 | [talonto-peak-zelda](../entries/talonto-peak-zelda.yml) | Talonto Peak | 待审 |
| 2026-12-03 | [tedious-survival](../entries/tedious-survival.yml) | tedious | 待审 |
| 2026-12-03 | [terminal-general](../entries/terminal-general.yml) | terminal | 待审 |
| 2026-12-03 | [thaw-puzzle](../entries/thaw-puzzle.yml) | thaw | 待审 |
| 2026-12-03 | [thrust-combat](../entries/thrust-combat.yml) | thrust | 待审 |
| 2026-12-03 | [time-consuming-navigation](../entries/time-consuming-navigation.yml) | time-consuming | 待审 |
| 2026-12-03 | [topple-over-navigation](../entries/topple-over-navigation.yml) | topple over | 待审 |
| 2026-12-03 | [tornado-combat](../entries/tornado-combat.yml) | tornado | 待审 |
| 2026-12-03 | [trajectory-puzzle](../entries/trajectory-puzzle.yml) | trajectory | 待审 |
| 2026-12-03 | [trampoline-puzzle](../entries/trampoline-puzzle.yml) | trampoline | 待审 |
| 2026-12-03 | [transmit-puzzle](../entries/transmit-puzzle.yml) | transmit | 待审 |
| 2026-12-03 | [trial-and-error-navigation](../entries/trial-and-error-navigation.yml) | trial and error | 待审 |
| 2026-12-03 | [turbine-puzzle](../entries/turbine-puzzle.yml) | turbine | 待审 |
| 2026-12-03 | [unblock-puzzle](../entries/unblock-puzzle.yml) | unblock | 待审 |
| 2026-12-03 | [unclog-puzzle](../entries/unclog-puzzle.yml) | unclog | 待审 |
| 2026-12-03 | [underside-puzzle](../entries/underside-puzzle.yml) | underside | 待审 |
| 2026-12-03 | [unintuitive-navigation](../entries/unintuitive-navigation.yml) | unintuitive | 待审 |
| 2026-12-03 | [unlit-puzzle](../entries/unlit-puzzle.yml) | unlit | 待审 |
| 2026-12-03 | [upward-puzzle](../entries/upward-puzzle.yml) | upward | 待审 |
| 2026-12-03 | [versatile-general](../entries/versatile-general.yml) | versatile | 待审 |
| 2026-12-03 | [vicinity-navigation](../entries/vicinity-navigation.yml) | vicinity | 待审 |
| 2026-12-03 | [volatile-equipment](../entries/volatile-equipment.yml) | volatile | 待审 |
| 2026-12-03 | [vortex-puzzle](../entries/vortex-puzzle.yml) | vortex | 待审 |
| 2026-12-03 | [vow-general](../entries/vow-general.yml) | vow | 待审 |
| 2026-12-03 | [vow-of-tulin-sage-of-wind-zelda](../entries/vow-of-tulin-sage-of-wind-zelda.yml) | Vow of Tulin, Sage of Wind | 待审 |
| 2026-12-03 | [walkthrough-navigation](../entries/walkthrough-navigation.yml) | walkthrough | 待审 |
| 2026-12-03 | [watchtower-general](../entries/watchtower-general.yml) | watchtower | 待审 |
| 2026-12-03 | [water-level-puzzle](../entries/water-level-puzzle.yml) | water level | 待审 |
| 2026-12-03 | [water-source-puzzle](../entries/water-source-puzzle.yml) | water source | 待审 |
| 2026-12-03 | [waypoint-navigation](../entries/waypoint-navigation.yml) | waypoint | 待审 |
| 2026-12-03 | [weapon-trait-equipment](../entries/weapon-trait-equipment.yml) | weapon trait | 待审 |
| 2026-12-03 | [wear-out-combat](../entries/wear-out-combat.yml) | wear out | 待审 |
| 2026-12-03 | [west-hebra-sky-archipelago-zelda](../entries/west-hebra-sky-archipelago-zelda.yml) | West Hebra Sky Archipelago | 待审 |
| 2026-12-03 | [whereabouts-navigation](../entries/whereabouts-navigation.yml) | whereabouts | 待审 |
| 2026-12-03 | [winding-navigation](../entries/winding-navigation.yml) | winding | 待审 |
| 2026-12-03 | [wizard-general](../entries/wizard-general.yml) | wizard | 待审 |
| 2026-12-03 | [worthwhile-navigation](../entries/worthwhile-navigation.yml) | worthwhile | 待审 |
| 2026-12-03 | [zonai-charge-zelda](../entries/zonai-charge-zelda.yml) | Zonai Charge | 待审 |

### E07 · 2 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-12-03 | [zonaite-powered-zelda](../entries/zonaite-powered-zelda.yml) | Zonaite-Powered | 待审 |
| 2026-12-03 | [zonaite-spear-zelda](../entries/zonaite-spear-zelda.yml) | Zonaite Spear | 待审 |

## Batch F

### F01 · 13 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-10-28 | [blocker-workflow](../entries/blocker-workflow.yml) | blocker | 待审 |
| 2026-11-19 | [complete-workflow](../entries/complete-workflow.yml) | complete | 待审 |
| 2026-10-28 | [defer-tech](../entries/defer-tech.yml) | defer | 待审 |
| 2026-10-28 | [inaccessible-tech](../entries/inaccessible-tech.yml) | inaccessible | 待审 |
| 2026-10-28 | [independently-tech](../entries/independently-tech.yml) | independently | 待审 |
| 2026-10-28 | [limitation-tech](../entries/limitation-tech.yml) | limitation | 待审 |
| 2026-10-28 | [occupied-workflow](../entries/occupied-workflow.yml) | occupied | 待审 |
| 2026-10-28 | [remain-unchanged-workflow](../entries/remain-unchanged-workflow.yml) | remain unchanged | 待审 |
| 2026-10-28 | [reproduce-tech](../entries/reproduce-tech.yml) | reproduce | 待审 |
| 2026-10-28 | [reproducible-tech](../entries/reproducible-tech.yml) | reproducible | 待审 |
| 2026-10-28 | [reserve-workflow](../entries/reserve-workflow.yml) | reserve | 待审 |
| 2026-11-19 | [resume-workflow](../entries/resume-workflow.yml) | resume | 待审 |
| 2026-11-03 | [workaround-tech](../entries/workaround-tech.yml) | workaround | 待审 |

## Batch G

### G01 · 7 条

| 收录日期 | 稳定 ID | 词条 | 结论与依据 |
| --- | --- | --- | --- |
| 2026-11-04 | [dagger-weapon](../entries/dagger-weapon.yml) | dagger | 暂缓 |
| 2026-11-20 | [decompose-general](../entries/decompose-general.yml) | decompose | 暂缓 |
| 2026-11-04 | [eagle-general](../entries/eagle-general.yml) | eagle | 暂缓 |
| 2026-11-04 | [integrity-general](../entries/integrity-general.yml) | integrity | 暂缓 |
| 2026-11-20 | [quicksave-game](../entries/quicksave-game.yml) | quicksave | 暂缓 |
| 2026-11-04 | [sear-cooking](../entries/sear-cooking.yml) | sear | 暂缓 |
| 2026-11-04 | [waistguard-clothing](../entries/waistguard-clothing.yml) | waistguard | 暂缓 |
