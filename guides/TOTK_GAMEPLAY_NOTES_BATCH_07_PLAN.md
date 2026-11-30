# 《王国之泪》玩法 Notes 第七批审阅计划

状态为已批准并实施。Z458–Z557 共 100 项，均对应现有的 `zelda-totk` 词条。背景与前次实施结果见[第六批审阅计划](TOTK_GAMEPLAY_NOTES_BATCH_06_PLAN.md)。

规划时有 736 条词条带 `zelda-totk` 标签，其中 481 条已有 `玩法来源` 标注，255 条没有该标注。本批从这 255 条中选出 100 条，余下 155 条暂缓。筛选以规划时的 YAML 及稳定 ID 为准。部分候选已有例句、普通说明或配图出处，本批追加玩法段落与引用。

优先选择能通过具体操作理解词义的词条，再补充材料、装备和任务专名。普通词的用法说明是学习提示。神庙组包含少量解法，后期任务和剧情剧透集中在最后一组。依据包括任天堂指南、可阅读的游戏内说明、社区攻略和剧情梗概。本批未在游戏内实测。

获批后，把表中正文原样追加到对应 `notes` 的引用区块之前，另起一行写 `玩法来源：[n]`。有多个来源时按表中顺序列出编号。按完整 URL 复用已有条目及其元数据，新增 URL 按首次使用顺序追加至 `--- References ---` 区块，缺少时新建。详见[编号引用格式](ENTRY_SCHEMA.md#notes-references)。

## 战斗操作与动作辨析

Z458–Z481，共 24 项。

| 编号 | 稳定 ID | 拟追加的 Notes 原文 | 来源 |
| --- | --- | --- | --- |
| Z458 | [headshot-combat](../entries/headshot-combat.yml) | 在 Makurukis Shrine，训练要求用箭击中魔像头部。若打中躯干，重新调整瞄准点再射。 | [MAK][MAK] |
| Z459 | [shot-firing](../entries/shot-firing.yml) | 在弓箭训练里，每次放箭都是一次 shot。先让准星对准魔像头部，再放开弓弦。 | [MAK][MAK] |
| Z460 | [head-general](../entries/head-general.yml) | 在 Makurukis Shrine 练习射箭时，目标是魔像的头部。这里的 head 指命中部位。 | [MAK][MAK] |
| Z461 | [target-combat](../entries/target-combat.yml) | 弓箭训练中的 target 是要命中的魔像。出现多个目标时，可以逐个瞄准头部。 | [MAK][MAK] |
| Z462 | [ranged-attack-combat](../entries/ranged-attack-combat.yml) | 需要远程攻击时，可先找高处。跳下后在半空拉弓可以放慢时间，方便瞄准。 | [N3][N3] |
| Z463 | [timing-combat](../entries/timing-combat.yml) | 练习完美防御时，先举盾。等攻击快碰到盾牌再按 A，用这段时间差体会 timing。 | [N3][N3] |
| Z464 | [strike-combat](../entries/strike-combat.yml) | 留意敌人的攻击何时会碰到盾。练完美防御时，等挥击接近才按下 A。 | [N3][N3] |
| Z465 | [anticipation-combat](../entries/anticipation-combat.yml) | 练习完美闪避时，先看敌人的攻击起手动作，提前决定往哪边躲。用预判减少临时判断。 | [N3][N3] |
| Z466 | [anticipate-general](../entries/anticipate-general.yml) | 练习盾反前，先观察对方的动作，预判这次攻击什么时候到。等攻击接近盾牌时再按 A。 | [N3][N3] |
| Z467 | [wind-up-combat](../entries/wind-up-combat.yml) | 练完美防御时，先观察敌人挥击前的准备动作。把 wind-up 和盾牌即将被击中的时刻分开记。 | [N3][N3] |
| Z468 | [reaction-general](../entries/reaction-general.yml) | 敌人打来时，举盾、后空翻和侧跳是不同的应对方式。练习时可先选一种，熟悉时机后再换。 | [N3][N3] |
| Z469 | [react-general](../entries/react-general.yml) | 敌人开始攻击后，可以用侧跳或后空翻应对。躲避是否触发突击取决于实际时机。 | [N3][N3] |
| Z470 | [keep-your-distance-general](../entries/keep-your-distance-general.yml) | 对付装备暂时应付不了的敌人时，可以先拉开距离，离开战斗后再决定是否回来。 | [N3][N3] |
| Z471 | [distance-control-combat](../entries/distance-control-combat.yml) | 遇到难以应付的敌人，可以先离开近身交战范围。把距离控制和攻击时机分开练。 | [N3][N3] |
| Z472 | [out-of-range-general](../entries/out-of-range-general.yml) | 用 ZL 锁定前，先靠近到可以选中目标的位置。目标过远时，可缩短距离后再尝试。 | [CONT][CONT] |
| Z473 | [lock-on-to-combat](../entries/lock-on-to-combat.yml) | 靠近敌人时按住 ZL 锁定。绕着敌人移动时继续按住 ZL，便于观察其动作。 | [CONT][CONT] |
| Z474 | [horizontal-general](../entries/horizontal-general.yml) | 锁定敌人后练习左右侧跳时，留意林克向侧面移开的距离。horizontal 描述这个动作中沿地面方向的位移。 | [CONT][CONT] |
| Z475 | [vertical-general](../entries/vertical-general.yml) | 用通天术从下层穿到上层时，观察林克沿上下方向移动。vertical 指这个例子里的垂直方向。 | [N0][N0] |
| Z476 | [swing-combat](../entries/swing-combat.yml) | 把 swing 和记得住的挥击动作连起来。练完美防御时，看武器经过的弧线，等攻击快到盾前再按 A。 | [N3][N3] |
| Z477 | [slash-combat](../entries/slash-combat.yml) | 在安全位置跳起后按 Y，可做 Jump Slash。slash 对应挥动武器劈砍的动作。 | [CONT][CONT] |
| Z478 | [impact-physical](../entries/impact-physical.yml) | 练完美防御时，把 impact 理解成攻击实际碰到盾牌的一刻。按 A 的时机要稍早一些。 | [N3][N3] |
| Z479 | [flurry-general](../entries/flurry-general.yml) | 成功完美闪避后，按提示发动 Flurry Rush。动作是一段接连出手的攻击，可借此记住 flurry 的连续感。 | [N3][N3] |
| Z480 | [survivability-combat](../entries/survivability-combat.yml) | 装备不足时，先避开暂时打不过的敌人。随着探索推进，可找大精灵强化合适的防具，提高承受攻击的能力。 | [N0][N0] |
| Z481 | [damaged-general](../entries/damaged-general.yml) | 装备出现严重损坏提示后，先收起有保留价值的装备。岩八爪怪能恢复部分装备的耐久。 | [ROCK][ROCK] |

## 探索、神庙与装置

Z482–Z505，共 24 项。

| 编号 | 稳定 ID | 拟追加的 Notes 原文 | 来源 |
| --- | --- | --- | --- |
| Z482 | [draft-airflow](../entries/draft-airflow.yml) | 到利特村断桥旁，把海拉鲁松果投入营火。用滑翔帆借上升气流飞起。这里的 draft 指流动的空气。 | [CROSS][CROSS] |
| Z483 | [pine-cone-plant](../entries/pine-cone-plant.yml) | 在利特村断桥附近，可以用一颗 Hylian Pine Cone 造出上升气流。把 pine cone 和投入营火的松果联系起来。 | [CROSS][CROSS] |
| Z484 | [altitude-general](../entries/altitude-general.yml) | 断桥前先借营火上方的气流升高，再滑翔过缺口。这里的 gain altitude 是提高飞行高度。 | [CROSS][CROSS] |
| Z485 | [shore-terrain](../entries/shore-terrain.yml) | 去 In-isa Shrine 时，可让风吹动帆筏渡湖。抵达另一侧后，从木筏登岸。shore 指水陆相接的一带。 | [RAFT][RAFT] |
| Z486 | [sail-watercraft](../entries/sail-watercraft.yml) | 去 In-isa Shrine 的路上，可把帆竖着固定在木筏上，让风推动木筏渡湖。 | [RAFT][RAFT] |
| Z487 | [lock-fastening](../entries/lock-fastening.yml) | 在 In-isa Shrine，先用火焰箭烧掉高处宝箱下方的可燃物。打开落下的宝箱后，可用小钥匙打开锁着的门。 | [RAFT][RAFT] |
| Z488 | [trail-path](../entries/trail-path.yml) | 接近利特村时，先沿路到报社附近。村口断桥使这段路中断，可以改用滑翔帆过去。 | [CROSS][CROSS] |
| Z489 | [on-the-way-to-general](../entries/on-the-way-to-general.yml) | 去利特村途中可以经过 Lucky Clover Gazette。用 on the way to Rito Village 描述这一段路线。 | [CROSS][CROSS] |
| Z490 | [take-a-detour-travel](../entries/take-a-detour-travel.yml) | 利特村入口的桥断开后，可改走空中路线。先借营火的上升气流升空，再滑翔过桥。 | [CROSS][CROSS] |
| Z491 | [horseback-travel](../entries/horseback-travel.yml) | 需要骑马旅行时，可以在驿站登记驯服的马。以后可到驿站再次领出。 | [HORSE][HORSE] |
| Z492 | [retrieve-general](../entries/retrieve-general.yml) | 离开马匹后，下次路过驿站可以问工作人员取出已登记的马。retrieve 指把已寄存的马再领出来。 | [HORSE][HORSE] |
| Z493 | [leave-behind-general](../entries/leave-behind-general.yml) | 需要步行进入不便骑马的区域时，可以暂时把已登记的马留在后面。之后可在驿站再次领出。 | [HORSE][HORSE] |
| Z494 | [melt-physical](../entries/melt-physical.yml) | 在 Kiuyoyou Shrine，把冰块短暂靠近火焰，让冰融化一部分。冰块变小后就能放进相应的机关。 | [KIU][KIU] |
| Z495 | [entrance-architecture](../entries/entrance-architecture.yml) | 发现 Blupee 跑开时，可以沿它跑走的方向找附近的洞口。entrance 在这里指进入洞穴的入口。 | [N4][N4] |
| Z496 | [exit-architecture](../entries/exit-architecture.yml) | 用通天术探出头后，先看看出口附近是否安全。需要退回时按 B，确认出去时按 A。 | [N0][N0] |
| Z497 | [mechanism-engineering](../entries/mechanism-engineering.yml) | 在纳裘亚哈神庙，观察指针与门的联动时机。门打开后可对指针使用倒转乾坤，趁门仍开着通过。 | [N0][N0] |
| Z498 | [switch-engineering](../entries/switch-engineering.yml) | 火之神殿的矿车路线上有轨道开关。若矿车通向另一条路，先检查能否切换轨道。 | [FIRETEM][FIRETEM] |
| Z499 | [rail-engineering](../entries/rail-engineering.yml) | 矿车要沿铁轨走。火之神殿里先看轨道通往哪一层，再决定下一段怎么走。 | [FIRETEM][FIRETEM] |
| Z500 | [ramp-terrain](../entries/ramp-terrain.yml) | 在 Oromuwak Shrine 最后一段，把装有火箭的矿车放上朝向祭坛的斜坡。启动火箭后，矿车可越过缺口。 | [ORO][ORO] |
| Z501 | [treasure-chest-game](../entries/treasure-chest-game.yml) | 弓箭训练完成后，可以在后面的房间找宝箱。Makurukis Shrine 的箱中可取得 Strong Construct Bow。 | [MAK][MAK] |
| Z502 | [puzzle-game](../entries/puzzle-game.yml) | Sinakawak Shrine 可用蜡烛为气球提供热源。先做出能升空的简单组合，再用它解决搬运机关。 | [SIN][SIN] |
| Z503 | [candle-general](../entries/candle-general.yml) | 把蜡烛装到气球下方的底板上。火焰加热后，组合可以升空。 | [SIN][SIN] |
| Z504 | [lift-physical](../entries/lift-physical.yml) | 在升空装置的试炼里，火源使气球和连在一起的底板上升。用这个例子理解 lift 的向上作用。 | [SIN][SIN] |
| Z505 | [buoyancy-physics](../entries/buoyancy-physics.yml) | 点火后的气球会升起所连的平台。可以用这道机关记住热空气气球依靠浮力上升。 | [SIN][SIN] |

## 装备、材料与生存

Z506–Z526，共 21 项。

| 编号 | 稳定 ID | 拟追加的 Notes 原文 | 来源 |
| --- | --- | --- | --- |
| Z506 | [helmet-clothing](../entries/helmet-clothing.yml) | 需要防寒时，可以把 Vah Medoh Divine Helm 作为头部装备选择。看装备栏时，helmet 指戴在头上的防具。 | [HELM][HELM] |
| Z507 | [helm-clothing](../entries/helm-clothing.yml) | 在 Vah Medoh Divine Helm 这个物品名里，helm 指头盔。它和上衣、护腿占不同的装备位置。 | [HELM][HELM] |
| Z508 | [greaves-clothing](../entries/greaves-clothing.yml) | 初始空岛可找到 Archaic Warm Greaves。greaves 在这里指腿部防具，穿上后可获得一级耐寒。 | [GRE][GRE] |
| Z509 | [archaic-general](../entries/archaic-general.yml) | 在初始空岛找防寒装备时，可以用 Archaic Warm Greaves 记住 archaic 的古老义。这件装备提供一级耐寒。 | [GRE][GRE] |
| Z510 | [cold-resistant-general](../entries/cold-resistant-general.yml) | 进入寒冷地带前，可以穿上有耐寒效果的防具。Archaic Warm Greaves 是可在初始空岛找到的例子。 | [GRE][GRE] · [FROST][FROST] |
| Z511 | [freezing-temperature](../entries/freezing-temperature.yml) | 如果严寒仍造成伤害，先检查耐寒是否达到当地需要的等级。冰冷水域有不同的伤害规则。 | [FROST][FROST] |
| Z512 | [stack-effects-game](../entries/stack-effects-game.yml) | 当一级耐寒不够时，可同时装备两件各提供一级耐寒的防具。这里的 stack 指同一类效果累积到二级。 | [FROST][FROST] · [GRE][GRE] |
| Z513 | [resist-general](../entries/resist-general.yml) | 穿耐寒防具可以抵御低温环境。用 resist the cold 记这种抵抗作用，遇到冰冷水域仍要留意伤害。 | [FROST][FROST] |
| Z514 | [repair-general](../entries/repair-general.yml) | 若想恢复一件受损装备的耐久，可到奥尔汀找岩八爪怪尝试处理。部分特殊装备无法直接这样修复。 | [ROCK][ROCK] |
| Z515 | [enhance-general](../entries/enhance-general.yml) | 找到大精灵后，可以看看哪些防具能够强化。强化提高防御，用来记 enhance 表示增强原有能力。 | [N0][N0] |
| Z516 | [gem-mineral](../entries/gem-mineral.yml) | 在 Oromuwak Shrine，留意高处的宝箱。可借火箭升空后滑翔过去，打开就能取得红宝石 Ruby。 | [ORO][ORO] |
| Z517 | [purchase-general](../entries/purchase-general.yml) | 到利特村后，可在防具店查看 Snowquill 系列。选好需要的部位，再用卢比购买。 | [SHOP][SHOP] |
| Z518 | [sell-general](../entries/sell-general.yml) | 买利特村的防寒服前，若卢比不足，可以出售暂时用不到的素材。sell 描述交出物品换取钱。 | [CROSS][CROSS] |
| Z519 | [surplus-general](../entries/surplus-general.yml) | 换防寒装备前，可先看哪些常见素材有富余，再挑多出来的部分卖掉。 | [CROSS][CROSS] |
| Z520 | [save-up-for-general](../entries/save-up-for-general.yml) | 身上的卢比还不够时，可以继续积攒来买 Snowquill Tunic。这里的 save up for 表示为选择的装备攒钱。 | [SHOP][SHOP] · [CROSS][CROSS] |
| Z521 | [afford-general](../entries/afford-general.yml) | 先查看店里的装备价格，再对照手里的卢比。够买某一件时，就可以说 afford it。 | [SHOP][SHOP] · [CROSS][CROSS] |
| Z522 | [flint-material](../entries/flint-material.yml) | 遇到未点燃的营火时，可以在火堆旁放燧石，用金属武器击打燧石产生火花。 | [CROSS][CROSS] |
| Z523 | [dubious-general](../entries/dubious-general.yml) | 看到菜名 Dubious Food 时，用物品说明理解 dubious 的语气。成品看起来可疑，描述也对食用效果带着玩笑般的不确定。 | [FOOD][FOOD] |
| Z524 | [heart-health-game](../entries/heart-health-game.yml) | 需要提高生命值上限时，可到女神像换心之容器。这里的 hearts 指界面上的红心单位。 | [GOD][GOD] |
| Z525 | [vessel-container](../entries/vessel-container.yml) | 在女神像那里看到 Stamina Vessel 时，用 vessel 的容器义来记物品名。这项兑换提高精力上限。 | [GOD][GOD] |
| Z526 | [exchange-for-general](../entries/exchange-for-general.yml) | 在能进行成长兑换的女神像前，可以交出祝福之光来换取心之容器或精力容器。exchange A for B 中的 A 是交出去的一方。 | [GOD][GOD] |

## 任务、界面与地形

Z527–Z542，共 16 项。

| 编号 | 稳定 ID | 拟追加的 Notes 原文 | 来源 |
| --- | --- | --- | --- |
| Z527 | [gazette-news](../entries/gazette-news.yml) | 看到 Lucky Clover Gazette 时，可以把 gazette 记成报纸或公报。到店址后，与 Penn 和 Traysi 对话可开始调查。 | [GAZ][GAZ] |
| Z528 | [journalist-news](../entries/journalist-news.yml) | 报社委托会让林克到驿站追查线索。可以用 journalist 来记负责采访和核实消息的人。 | [GAZ][GAZ] |
| Z529 | [reporter-news](../entries/reporter-news.yml) | 到驿站后找记者 Penn 交谈。reporter 在这段任务里指追查并报道线索的人。 | [GAZ][GAZ] |
| Z530 | [editor-news](../entries/editor-news.yml) | 去报社接任务时留意 Traysi 的角色。她是决定调查内容并安排工作的编辑。 | [GAZ][GAZ] |
| Z531 | [investigation-general](../entries/investigation-general.yml) | 接下报社委托后，按驿站逐个查访。每次找到 Penn，再判断当地线索该如何追查。 | [GAZ][GAZ] |
| Z532 | [rumor-general](../entries/rumor-general.yml) | 到驿站听说公主相关消息时，把它当作尚待核实的传闻。与 Penn 交谈可继续调查。 | [GAZ][GAZ] |
| Z533 | [sighting-general](../entries/sighting-general.yml) | 任务名 Potential Princess Sightings! 提醒你调查疑似目击报告。看到 sighting 时，注意它指一次目击或报告。 | [GAZ][GAZ] |
| Z534 | [potential-general](../entries/potential-general.yml) | Potential Princess Sightings! 中的 potential 表示有可能。先核查驿站线索，再判断报告是否可信。 | [GAZ][GAZ] |
| Z535 | [settlement-architecture](../entries/settlement-architecture.yml) | 沃托里村重建前，先处理占据村庄的怪物。接下来收集海拉鲁米和原木。settlement 在这里指有人长期居住的村落。 | [RESTORE][RESTORE] |
| Z536 | [regional-general](../entries/regional-general.yml) | 拿到滑翔帆后，Regional Phenomena 会引导你调查各地区。可以从利特村方向开始，再安排其他地区。 | [N0][N0] |
| Z537 | [region-general](../entries/region-general.yml) | 主线画出的四个调查目标分布在不同地区。看地图时，region 指一片范围更大的区域。 | [N0][N0] |
| Z538 | [phenomenon-story](../entries/phenomenon-story.yml) | 看到任务名 Regional Phenomena 时，想想四个地区各有异常需要调查。单数叫 phenomenon，任务标题使用复数。 | [N0][N0] |
| Z539 | [desert-terrain](../entries/desert-terrain.yml) | 去格鲁德小镇时会遇到沙尘，视野受限时留意绿洲位置。desert 指这一大片沙漠地形。 | [GER][GER] |
| Z540 | [cavern-architecture](../entries/cavern-architecture.yml) | 从初始空岛前往 Gutanbac Shrine 时，可以进入 Bottomless Cave。走进洞内再看空间大小，用 cavern 记较大的洞穴。 | [RAFT][RAFT] |
| Z541 | [valley-terrain](../entries/valley-terrain.yml) | 找忘却神殿时，可以沿峡谷下方寻找入口。valley 可用来记两侧高地之间较低的地带。 | [DRAGON][DRAGON] |
| Z542 | [pray-general](../entries/pray-general.yml) | 找到女神像后，与神像互动可以用祝福之光兑换成长奖励。用 pray at a statue 记住这类祈祷场景。 | [GOD][GOD] |

## 剧情任务与后期机制

Z543–Z557，共 15 项。

| 编号 | 稳定 ID | 拟追加的 Notes 原文 | 来源 |
| --- | --- | --- | --- |
| Z543 | [fifth-general](../entries/fifth-general.yml) | 主线 Find the Fifth Sage 的线索把你带到环卡遗迹相关调查。fifth 说明这是寻找第五位贤者的阶段。 | [KA][KA] |
| Z544 | [sage-general](../entries/sage-general.yml) | 接到寻找第五位贤者的任务时，先沿主线调查环卡遗迹。这里的 sage 是剧情中拥有特殊能力的贤者身份。 | [KA][KA] |
| Z545 | [guidance-story](../entries/guidance-story.yml) | 在 Guidance from Ages Past 中，沿主线指示找到魔像制造房，并从存放点搬回所需部件。 | [FACTORY][FACTORY] |
| Z546 | [ancient-general](../entries/ancient-general.yml) | 进入环卡遗迹调查时，可对石板拍照并带回给调查人员。ancient 用来描述这类古代遗物。 | [KA][KA] |
| Z547 | [ruins-architecture](../entries/ruins-architecture.yml) | 调查环卡遗迹时，先听调查人员的提示，再进入指定位置找石板。ruins 指遗留下来的古代建筑。 | [KA][KA] |
| Z548 | [altar-architecture](../entries/altar-architecture.yml) | 穿齐 Charged Set 后，把一枚 Zonai Charge 放到河尾遗迹的祭坛上，以推进环卡遗迹任务。 | [KA][KA] |
| Z549 | [chamber-architecture](../entries/chamber-architecture.yml) | 探索 Dragonhead Island 时，打开大门后可进入放有左纳乌遗物的房间。任务日志用 chamber 指这间密室。 | [KA][KA] |
| Z550 | [recover-story](../entries/recover-story.yml) | 想找回大师之剑时，先准备足够的精力，再跟随任务线索寻找白龙。这里 recover 指找回失去的物品。 | [SWORD][SWORD] |
| Z551 | [light-dragon-zelda](../entries/light-dragon-zelda.yml) | 想拔剑时，要抵达白龙头部并准备至少两整圈常规精力。精力不足时，可以先做神庙提高上限。 | [SWORD][SWORD] |
| Z552 | [dragon-story](../entries/dragon-story.yml) | 寻找白龙时，可借鸟望台升空后滑翔到它背上。这里的 dragon 指在空中飞行的龙。 | [SWORD][SWORD] |
| Z553 | [draconification-zelda](../entries/draconification-zelda.yml) | 调查龙之泪的回忆时，会看到塞尔达吞下秘石化为白龙。draconification 指这种化龙的过程。 | [PLOT][PLOT] |
| Z554 | [sacrifice-story](../entries/sacrifice-story.yml) | 在封印战争的回忆里，劳鲁为封印加侬多夫而牺牲自己。用这个剧情记住 sacrifice 可以指为了保护他人而付出的代价。 | [PLOT][PLOT] |
| Z555 | [great-deku-tree-zelda](../entries/great-deku-tree-zelda.yml) | 到克洛格森林后，可从德库树长老体内进入深穴，击败里面的瘴气之手和幻影加侬，再回到地面与长老交谈。 | [DEKU][DEKU] |
| Z556 | [phantom-ganon-zelda](../entries/phantom-ganon-zelda.yml) | 在德库树长老体内的战斗里，击败瘴气之手后，还要处理出现的幻影加侬。先确认下一阶段目标再离开。 | [DEKU][DEKU] |
| Z557 | [secret-stone-zelda](../entries/secret-stone-zelda.yml) | 在回忆里，留意加侬多夫得到索尼娅的秘石后变成魔王的情节。Secret Stone 指这类与持有者力量有关的秘石。 | [PLOT][PLOT] |

## 来源索引

| 编号 | 页面 |
| --- | --- |
| MAK | [Makurukis Shrine（QuestFern）][MAK] |
| N3 | [任天堂《王国之泪》地表探险技巧][N3] |
| CONT | [TotK Controls（QuestFern）][CONT] |
| N0 | [任天堂《王国之泪》入门指南][N0] |
| ROCK | [Rock Octorok（Zelda Dungeon Wiki）][ROCK] |
| CROSS | [Rito Village Walkthrough（Zelda Dungeon Wiki）][CROSS] |
| RAFT | [How to Reach and Solve All Four Shrines in TotK's Great Sky Island（Inverse）][RAFT] |
| HORSE | [How to Get a Horse（PowerPyx）][HORSE] |
| KIU | [Kiuyoyou Shrine（QuestFern）][KIU] |
| N4 | [任天堂《王国之泪》进阶探索技巧][N4] |
| FIRETEM | [Fire Temple Walkthrough（Zelda Dungeon Wiki）][FIRETEM] |
| ORO | [Oromuwak Shrine（Zelda Dungeon Wiki）][ORO] |
| SIN | [Sinakawak Shrine Walkthrough（SAMURAI GAMERS）][SIN] |
| HELM | [Vah Medoh Divine Helm（Zelda Dungeon Wiki）][HELM] |
| GRE | [Archaic Warm Greaves（Zelda Dungeon Wiki）][GRE] |
| FROST | [Chill-Proof（Zelda Wiki）][FROST] |
| SHOP | [Rito Village（Zelda Central）][SHOP] |
| FOOD | [Food（Kiranico 游戏内说明）][FOOD] |
| GOD | [Goddess Statue（Zelda Dungeon Wiki）][GOD] |
| GAZ | [Potential Princess Sightings!（Zelda Dungeon Wiki）][GAZ] |
| RESTORE | [Lurelin Village Restoration Project（Zelda Dungeon Wiki）][RESTORE] |
| GER | [Riju of Gerudo Town（Zelda Dungeon Wiki）][GER] |
| DRAGON | [The Dragon’s Tears（PowerPyx）][DRAGON] |
| KA | [Secret of the Ring Ruins（Zelda Dungeon Wiki）][KA] |
| FACTORY | [Guidance From Ages Past（Nintendo Life）][FACTORY] |
| SWORD | [Recovering the Hero’s Sword（Zelda Dungeon Wiki）][SWORD] |
| PLOT | [The Legend of Zelda: Tears of the Kingdom · Plot（Wikipedia）][PLOT] |
| DEKU | [TotK Korok Forest: Getting Past the Fog and Saving the Deku Tree（QuestFern）][DEKU] |

## 获批后的实施与验证

1. 重新检查 Git 状态，按稳定 ID 比对本批候选与当前 YAML。遇到已经追加的玩法段落或引用变化时，先核对正文与来源，保留已有内容，避免重复。记录条目原文、当前导出及媒体哈希。
2. 只修改获批词条的 `notes`。保留已有正文、引用及其他字段。源文件更改完成后，运行下列检查。

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

3. 在源文件不变的情况下再构建一次，比较两次输出字节。与变更前基线按 ID 比较，检查 TSV 仍有相同的条目集合、列顺序和 StudyOrder，差异仅出现在获批词条的 Notes。检查新增段落、引用编号和链接目标正确，已有媒体哈希一致。
4. 在计划记录已实施范围与实际检查结果。实际游玩与 Anki 导入、显示和播放分别记录。此次计划不授权修改 Anki、暂存文件、提交或推送。

## 计划检查

已对照现有 YAML 核对 100 个稳定 ID、标签、缺少玩法来源标注的状态、连续编号与本地链接。计划阶段仅新增本文，未运行构建。

## 实施结果

- 已按批准的原文补充 100 条 Notes，使用 28 个来源 URL，共追加 104 条引用记录。已有正文、引用、其他 YAML 字段和媒体文件均保留。
- `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go` 和 `git diff --check` 均通过。校验和构建仍报告基线中已有的 46 条同词提示。
- 两次 `go run scripts/build/main.go` 生成的 TSV 字节一致。与实施前的 1,968 行、19 列导出相比，仅获批词条的 Notes 列改变。已核对编号、导出的链接目标、StudyOrder、音频引用和媒体哈希。
- 全部 736 条 `zelda-totk` 词条中，581 条已有玩法来源标注，155 条尚无标注。未在游戏内逐项实测，也未验证 Anki 导入、显示或播放。

[MAK]: https://questfern.com/totk/shrines/makurukis-shrine/
[N3]: https://www.nintendo.com/en-gb/News/2023/July/More-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventures--2411783.html
[CONT]: https://questfern.com/totk/guides/controls/
[N0]: https://www.nintendo.com/jp/zelda/totk/guide/en/index.html
[ROCK]: https://www.zeldadungeon.net/wiki/Rock_Octorok
[CROSS]: https://www.zeldadungeon.net/wiki/index.php?mobileaction=toggle_view_desktop&title=Walkthrough%3ARito_Village_%28Tears_of_the_Kingdom%29
[RAFT]: https://www.inverse.com/gaming/totk-tutorial-area-guide
[HORSE]: https://www.powerpyx.com/zelda-tears-of-the-kingdom-how-to-get-a-horse/
[KIU]: https://questfern.com/totk/shrines/kiuyoyou-shrine/
[N4]: https://www.nintendo.com/en-gb/News/2023/August/12-advanced-tips-for-The-Legend-of-Zelda-Tears-of-the-Kingdom-players--2428580.html
[FIRETEM]: https://zeldadungeon.net/wiki/Walkthrough%3AFire_Temple_%28Tears_of_the_Kingdom%29
[ORO]: https://www.zeldadungeon.net/wiki/Oromuwak_Shrine
[SIN]: https://samurai-gamers.com/zelda-tears-of-the-kingdom/sinakawak-shrine-walkthrough/
[HELM]: https://www.zeldadungeon.net/wiki/Vah_Medoh_Divine_Helm
[GRE]: https://www.zeldadungeon.net/wiki/Archaic_Warm_Greaves
[FROST]: https://zeldawiki.wiki/wiki/Chill-Proof#Tears_of_the_Kingdom
[SHOP]: https://zeldacentral.com/games/tears-of-the-kingdom/walkthrough/rito-village/
[FOOD]: https://zelda.kiranico.com/totk/data/food
[GOD]: https://www.zeldadungeon.net/wiki/Goddess_Statue
[GAZ]: https://www.zeldadungeon.net/wiki/Potential_Princess_Sightings!
[RESTORE]: https://www.zeldadungeon.net/wiki/Lurelin_Village_Restoration_Project
[GER]: https://www.zeldadungeon.net/wiki/Riju_of_Gerudo_Town
[DRAGON]: https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-dragons-tears-walkthrough/
[KA]: https://www.zeldadungeon.net/wiki/Secret_of_the_Ring_Ruins
[FACTORY]: https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-guidance-from-ages-past-quest-construct-factory-spirit-temple-walkthrough
[SWORD]: https://www.zeldadungeon.net/wiki/Recovering_the_Hero%27s_Sword
[PLOT]: https://en.wikipedia.org/wiki/The_Legend_of_Zelda:_Tears_of_the_Kingdom#Plot
[DEKU]: https://questfern.com/totk/guides/korok-forest/
