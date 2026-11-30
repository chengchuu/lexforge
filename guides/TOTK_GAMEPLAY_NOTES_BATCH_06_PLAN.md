# 《王国之泪》玩法 Notes 第六批审阅计划

状态为已批准并实施。Z358–Z457 共 100 项，均对应带有 `zelda-totk` 标签的现有词条。已排除前五批有玩法 Notes 的 357 项。上一批见[第五批审阅计划](TOTK_GAMEPLAY_NOTES_BATCH_05_PLAN.md)。

本批补充界面操作、探索、食材与装备、地点任务及场景机关。现有普通词条用具体游戏场景帮助记忆。地点和场景条目会透露部分解法，神殿、首领与后期任务集中在最后一组。资料包括任天堂指南、可查阅的游戏内说明和攻略。未在游戏内逐项实测。

获批后，把表中正文追加到对应 `notes` 的引用区块之前，另起一行写 `玩法来源：[n]`。有多个出处时按表中顺序标注。按完整 URL 复用已有编号和元数据。新来源按首次引用顺序添加到 `--- References ---` 区块，缺少区块时新建。保留原有正文和其他 YAML 字段。详见[编号引用格式](ENTRY_SCHEMA.md#notes-references)。

## 操作、界面与探索

Z358–Z382，共 25 项。

| 编号 | 稳定 ID                                                         | 拟追加的 Notes 原文                                                                                               | 来源                            |
| :--- | :-------------------------------------------------------------- | :---------------------------------------------------------------------------------------------------------------- | :------------------------------ |
| Z358 | [auto-save-game](../entries/auto-save-game.yml)                 | 读档前可以看存档列表，把系统自动生成的 auto-save 和自己选 Save 写入的档案区分开。                                 | [SAVE][SAVE]                    |
| Z359 | [manual-save-game](../entries/manual-save-game.yml)             | 准备离开安全地点前，可以打开 System 菜单用 Save 手动存档。日后读档时可以凭时间辨认这次操作。                      | [SAVE][SAVE]                    |
| Z360 | [save-game](../entries/save-game.yml)                           | 把 save 记成主动保留当前进度。要回到先前的进度时，在同一个 System 菜单找 Load。                                   | [SAVE][SAVE]                    |
| Z361 | [menu-ui](../entries/menu-ui.yml)                               | 想存档时，从随身袋切到 System，选 Save。这里的 menu 指一组可选择的操作。                                          | [SAVE][SAVE]                    |
| Z362 | [special-controls-zelda](../entries/special-controls-zelda.yml) | 遇到记不清的操作时，可以先从随身袋切到 System，再查看 Special Controls。回到游戏后找安全位置试一下。              | [N2][N2] · [CONTROLS][CONTROLS] |
| Z363 | [shrine-quests-zelda](../entries/shrine-quests-zelda.yml)       | 在冒险笔记里看到 Shrine Quests 时，可先读挑战文字，找它指的神庙或解锁条件。完成对应挑战后，再查看神庙本身的奖励。 | [SHRINE][SHRINE]                |
| Z364 | [side-quests-zelda](../entries/side-quests-zelda.yml)           | 手上有多项任务时，可以从冒险笔记挑一项迷你挑战，先看该任务的条件，再决定要不要顺路完成。                          | [SIDE][SIDE]                    |
| Z365 | [memory-story](../entries/memory-story.yml)                     | 找到龙之泪后，看到的回忆会记录在 Adventure Log 的 Memories 栏。想回看剧情片段时，可以从这里重播。                 | [IMP][IMP]                      |
| Z366 | [tear-general](../entries/tear-general.yml)                     | 做地上画调查时，留意图案中有水的泪滴形位置。从高处看清位置后，再落地调查其中的 Dragon’s Tear。                    | [IMP][IMP] · [DRAGON][DRAGON]   |
| Z367 | [warp-general](../entries/warp-general.yml)                     | 想回到已经解锁的传送点时，可在地图选中对应图标再传送。这里的 warp 可以和英文界面中的 fast travel 一起记。         | [N1][N1]                        |
| Z368 | [fall-damage-game](../entries/fall-damage-game.yml)             | 从高处落下时，可以提早打开滑翔帆，给自己留出减速和找落点的距离。滑翔会消耗精力，长距离下降前要留意余量。          | [N3][N3]                        |
| Z369 | [descent-flight](../entries/descent-flight.yml)                 | 从高处滑翔下降时，先选一个看得清的落点。descent 指这段下降过程，精力不足时可以提前着陆。                          | [N3][N3]                        |
| Z370 | [fall-general](../entries/fall-general.yml)                     | 从空中下落时，来不及飞到原目标可以改落近处。fall 表示向下坠落的动作。                                             | [N3][N3]                        |
| Z371 | [updraft-flight](../entries/updraft-flight.yml)                 | 要借上升气流升空时，先看草地是否已经起火。靠近火焰上方打开滑翔帆，可以利用向上的气流抬高自己。                    | [UPDRAFT][UPDRAFT]              |
| Z372 | [gust-weather](../entries/gust-weather.yml)                     | 用丘栗的风之力滑翔时，可以观察阵风把林克朝前推的那一下。gust 指短促的一阵风。                                     | [TULIN][TULIN]                  |
| Z373 | [wind-terrain](../entries/wind-terrain.yml)                     | 滑翔时需要多飞一段，可以用丘栗的风之力朝前推进。wind 在这个场景里指帮助滑翔的气流。                               | [TULIN][TULIN]                  |
| Z374 | [sky-terrain](../entries/sky-terrain.yml)                       | 找地表目标时，可在空中用望远镜先标记，再打开地图确认。sky 在本作常和地表、地底的探索层级对照。                    | [N3][N3] · [N4][N4]             |
| Z375 | [collectible-game](../entries/collectible-game.yml)             | 探索洞穴时可以留意 Bubbulfrog。击败它会掉下 Bubbul Gem，可用地图上的勾标记回看该洞穴的收集状态。                  | [N4][N4]                        |
| Z376 | [closed-general](../entries/closed-general.yml)                 | 在纳裘亚哈神庙，门开启后很快就会关闭。等门打开时，对控制它的指针使用倒转乾坤，趁门还开着通过。                    | [N1][N1]                        |
| Z377 | [cancel-general](../entries/cancel-general.yml)                 | 用通天术探出头后，如果上面不适合立刻出去，可以按 B 退回。这个操作可用来记 cancel 的中止含义。                     | [N1][N1]                        |
| Z378 | [unlock-general](../entries/unlock-general.yml)                 | 想解锁普尔亚平板的额外功能，可以继续做洛贝利的哈特诺村研究所任务。解锁后，感应器能提示附近的神庙。                | [N1][N1]                        |
| Z379 | [upgrade-general](../entries/upgrade-general.yml)               | 遇到大精灵后，可以看看常用防具有没有强化选项。把 upgrade 用在这类已有装备变强的场景里。                           | [N1][N1]                        |
| Z380 | [optional-general](../entries/optional-general.yml)             | 地图上标了主目标后，可以先顺路看看感兴趣的地点。愿意绕路是一种可选路线，可以之后回到主目标。                      | [N2][N2]                        |
| Z381 | [progression-game](../entries/progression-game.yml)             | 刚到地表想继续推进主线时，可以先追踪前往监视堡垒的任务。滑翔帆会在这段进度中获得。                                | [N1][N1]                        |
| Z382 | [slope-terrain](../entries/slope-terrain.yml)                   | 给车选轮胎时，先看看路上有没有坡道。小轮胎适合平坦地面，越过起伏时可以考虑用大轮胎。                              | [SMALL][SMALL] · [BIG][BIG]     |

## 食材与装备

Z383–Z407，共 25 项。

| 编号 | 稳定 ID                                                                   | 拟追加的 Notes 原文                                                                                                                               | 来源                        |
| :--- | :------------------------------------------------------------------------ | :------------------------------------------------------------------------------------------------------------------------------------------------ | :-------------------------- |
| Z383 | [ancient-arowana-zelda](../entries/ancient-arowana-zelda.yml)             | 修复卓拉铠甲时，需要交给约娜一条 Ancient Arowana。遇到这种鱼可以先留一条，等做任务时再交。                                                        | [ZORAQUEST][ZORAQUEST]      |
| Z384 | [arowana-general](../entries/arowana-general.yml)                         | 在 Restoring the Zora Armor 的材料清单里，Ancient Arowana 指远昔骨舌鱼。arowana 在这里是鱼类名称。                                                | [ZORAQUEST][ZORAQUEST]      |
| Z385 | [radish-food](../entries/radish-food.yml)                                 | 有 Hearty Radish 时，把它放进烹饪锅做料理，可回满红心并暂时提高红心上限。这是游戏里 radish 对应的食材实例。                                       | [RADISH][RADISH]            |
| Z386 | [honey-food](../entries/honey-food.yml)                                   | 把 Apple 和 Courser Bee Honey 合在一起，可做 Energizing Honeyed Apple。这里的 honeyed 指加了蜂蜜，Energizing 提示精力回复。                       | [HONEY][HONEY]              |
| Z387 | [prime-food](../entries/prime-food.yml)                                   | 看到 Raw Prime Meat 时，可以用 prime 识别这一等级的兽肉。加入 Goron Spice 后，菜名 Prime Spiced Meat Skewer 仍保留这个词。                        | [PRIME][PRIME]              |
| Z388 | [gourmet-food](../entries/gourmet-food.yml)                               | 想记 gourmet 在游戏里的用法，可以把 Raw Gourmet Meat 和 Goron Spice 搭配。Gourmet Spiced Meat Skewer 的名字延续了食材的等级。                     | [GOURMET][GOURMET]          |
| Z389 | [golden-general](../entries/golden-general.yml)                           | 想让料理获得烹饪大成功时，可以在配方里加入 Golden Apple。看到物品名中的 golden，可以从果实的金色记住这个词。                                      | [GOLD][GOLD]                |
| Z390 | [torch-weapon](../entries/torch-weapon.yml)                               | 需要在黑暗处照明时，可以用现成的火源点燃手里的 Torch。点着后拿在手上，就能把火带到附近。                                                          | [TORCH][TORCH]              |
| Z391 | [stick-general](../entries/stick-general.yml)                             | 在开局只有简易武器时，可以试试把岩石附在木棍上。这样做出的武器可以敲碎挡路的岩壁。                                                                | [N1][N1] · [FUSE][FUSE]     |
| Z392 | [pristine-general](../entries/pristine-general.yml)                       | 下地底找武器时，留意站在石堆上的影子士兵。它们会提供未腐朽的武器，适合用来记 pristine 与 decayed 的区别。                                         | [PRISTINE][PRISTINE]        |
| Z393 | [rusty-general](../entries/rusty-general.yml)                             | 发现旧武器时，可以用游戏里的 Rusty Broadsword 记住 rusty 指生锈的外观。要临时使用时，再看武器说明决定附什么材料。                                 | [RUST][RUST] · [FUSE][FUSE] |
| Z394 | [halberd-weapon](../entries/halberd-weapon.yml)                           | Royal Halberd 是一把戟。在游戏里看到 halberd，可以先从长柄和有刃的头部认出武器类别，再看它的装备说明。                                            | [HALBERD][HALBERD]          |
| Z395 | [trident-weapon](../entries/trident-weapon.yml)                           | 卓拉的 Lightscale Trident 是一把三叉戟。林克处于湿润状态时，它及附加材料的攻击力会翻倍。                                                          | [TRIDENT][TRIDENT]          |
| Z396 | [scimitar-of-the-seven-zelda](../entries/scimitar-of-the-seven-zelda.yml) | 完成格鲁德小镇主线和救援 Isha 的任务后，用 4 颗钻石、10 颗打火石、Gerudo Scimitar 和 Gerudo Shield 请她制作 Scimitar of the Seven 与 Daybreaker。 | [SCIMITAR][SCIMITAR]        |
| Z397 | [sturdy-general](../entries/sturdy-general.yml)                           | 寻找比普通树枝结实的木制武器时，可以留意物品名 Sturdy Wooden Stick。sturdy 对应这种棍子结实的特点。                                               | [STICK][STICK]              |
| Z398 | [gear-equipment](../entries/gear-equipment.yml)                           | 去鼓隆区域的高温洞穴前，可以先备好 Flamebreaker 防具再进洞。这里的 gear 指为特定环境准备的装备。                                                  | [GORON][GORON]              |
| Z399 | [equipment-equipment](../entries/equipment-equipment.yml)                 | 开始战斗前可以先看盾牌和常用武器。需要增强手上装备时，可按用途给武器或盾牌附加材料。                                                              | [FUSE][FUSE]                |
| Z400 | [tights-clothing](../entries/tights-clothing.yml)                         | 准备伪装成依盖队成员时，注意腿部的 Yiga Tights 和头部的 Yiga Mask 都属于所需服装。                                                                | [YIGA][YIGA]                |
| Z401 | [headdress-clothing](../entries/headdress-clothing.yml)                   | 做环卡遗迹相关任务时，可以用 Charged Headdress 记住 headdress 是戴在头上的饰物。它和 Charged Shirt、Charged Trousers 是三件不同部位的装备。       | [KA][KA]                    |
| Z402 | [shirt-clothing](../entries/shirt-clothing.yml)                           | 收集雷光套装时，Charged Shirt 是上衣。在物品列表找装备时，可以用 shirt 将它与护腿区分。                                                           | [KA][KA]                    |
| Z403 | [trousers-clothing](../entries/trousers-clothing.yml)                     | 收集雷光套装时，Charged Trousers 是腿部装备。看到 trousers，可以想到这一件与上衣分开穿戴。                                                        | [KA][KA]                    |
| Z404 | [sleeve-clothing](../entries/sleeve-clothing.yml)                         | 雨天要攀湿滑的岩壁时，可以换上 Froggy Sleeve 减轻打滑。sleeve 对应手臂一带的防具名称。                                                            | [FROGGY][FROGGY]            |
| Z405 | [slip-general](../entries/slip-general.yml)                               | 雨天攀爬时滑下，可以尝试带 Slip Resistance 效果的 Sticky Elixir。把 slip 记成在湿滑表面上滑落。                                                   | [STICKY][STICKY]            |
| Z406 | [crystallized-general](../entries/crystallized-general.yml)               | 要扩充随身电池时，可以攒够 Crystallized Charges 再去电池制造机。crystallized 对应这些能源结晶的形态。                                             | [N3][N3]                    |
| Z407 | [recharge-general](../entries/recharge-general.yml)                       | 装置电量耗尽后，可以先让它停止使用，再等随身电池回充。recharge 指这段电量恢复的过程。                                                             | [ENERGY][ENERGY]            |

## 地点与任务

Z408–Z432，共 25 项。

| 编号 | 稳定 ID                                                         | 拟追加的 Notes 原文                                                                                                      | 来源                                        |
| :--- | :-------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------------------- | :------------------------------------------ |
| Z408 | [lurelin-village-zelda](../entries/lurelin-village-zelda.yml)   | 解放沃托里村后可以找 Bolson 开始重建。他会要求 20 份海拉鲁米和 15 根原木，原木可从附近山坡的树取得。                     | [RESTORE][RESTORE]                          |
| Z409 | [hudson-zelda](../entries/hudson-zelda.yml)                     | 在一始村与松达一家对话，开启 Mattison's Independence。任务中松达会请你收集 10 株向阳草，为女儿的热气球着色。             | [HUDSON][HUDSON]                            |
| Z410 | [inn-architecture](../entries/inn-architecture.yml)             | 修好沃托里村的 Fishing Resort 后，可以在那里免费过夜。这里的 inn 指提供住宿的旅店。                                      | [RESTORE][RESTORE]                          |
| Z411 | [restore-tech](../entries/restore-tech.yml)                     | 为沃托里村重建房屋时，要先清掉怪物，再收集木材和海拉鲁米。restore 在这个任务里是使设施恢复可用。                         | [RESTORE][RESTORE]                          |
| Z412 | [kakariko-village-zelda](../entries/kakariko-village-zelda.yml) | 准备调查卡卡利科村的环卡遗迹时，可以从帕雅和陶洛的对话开始。看到入口附近有调查队时，先确认任务是否已经开放。             | [KA][KA]                                    |
| Z413 | [paya-zelda](../entries/paya-zelda.yml)                         | 在 Secret of the Ring Ruins 中，帕雅与陶洛会查看遗迹里石板的照片。拍好后回去找他们推进任务。                             | [KA][KA]                                    |
| Z414 | [gerudo-desert-zelda](../entries/gerudo-desert-zelda.yml)       | 进入被沙尘包围的路线时，视野不清可以先退回已知位置。攻略给出的进沙漠方式之一是从东边接近 Kara Kara Bazaar。              | [GER][GER]                                  |
| Z415 | [gerudo-town-zelda](../entries/gerudo-town-zelda.yml)           | 在格鲁德小镇做露珠的相关任务时，先弄清当前指示是前往集市，还是回来防守小镇。两处目标在任务记录里分别更新。               | [GER][GER]                                  |
| Z416 | [gerudo-zelda](../entries/gerudo-zelda.yml)                     | 在格鲁德沙漠遇到名称里带 Gerudo 的地点时，可以对照 Gerudo Town。跟随当地首领露珠的任务，有助于把种族名称和地区联系起来。 | [GER][GER]                                  |
| Z417 | [goron-city-zelda](../entries/goron-city-zelda.yml)             | 去鼓隆城推进主线时，可顺便看看防具店的 Flamebreaker 防具。打算进入有岩浆的洞穴时，先准备防火装备。                       | [GORON][GORON]                              |
| Z418 | [goron-zelda](../entries/goron-zelda.yml)                       | 到鼓隆城后，可以找当地鼓隆人了解洞穴和防火装备。把 Goron 和这个高温地区的居民联系起来记。                                | [GORON][GORON]                              |
| Z419 | [death-mountain-zelda](../entries/death-mountain-zelda.yml)     | 在死亡之山一带看到岩浆或高温洞穴时，先检查是否需要 Flame Guard。鼓隆地区可入手相应防具。                                 | [GORON][GORON]                              |
| Z420 | [zoras-domain-zelda](../entries/zoras-domain-zelda.yml)         | 到卓拉领地时，可以查看修复卓拉铠甲的任务。拿到铠甲后，向上游瀑布就会成为一条可走的路线。                                 | [ZORAQUEST][ZORAQUEST] · [ZORAARM][ZORAARM] |
| Z421 | [zora-zelda](../entries/zora-zelda.yml)                         | 找到标着 Zora 的铠甲时，可以把这个族名和水域联系起来。卓拉铠甲能让穿戴者沿瀑布向上游。                                   | [ZORAARM][ZORAARM]                          |
| Z422 | [yona-zelda](../entries/yona-zelda.yml)                         | 推进修复卓拉铠甲的任务时，约娜会需要 Ancient Arowana。找到鱼以后把它带回给她。                                           | [ZORAQUEST][ZORAQUEST]                      |
| Z423 | [teba-zelda](../entries/teba-zelda.yml)                         | 完成利特村主线后，想制作大鹫弓可以去找特巴。他会在 Legacy of the Rito 相关对话中说明所需材料。                           | [RITO][RITO]                                |
| Z424 | [rito-zelda](../entries/rito-zelda.yml)                         | 想把 Rito 和专有装备联系起来，可以在利特村完成主线后留意大鹫弓的制作任务。弓的来源会把它和当地族群联系起来。             | [RITO][RITO]                                |
| Z425 | [hyrule-castle-zelda](../entries/hyrule-castle-zelda.yml)       | 在冒险日志看到 Crisis at Hyrule Castle 后，可以跟着地图目标推进。拿到滑翔帆以前，这条主线值得先跟。                      | [N1][N1]                                    |
| Z426 | [forgotten-temple-zelda](../entries/forgotten-temple-zelda.yml) | 沿英帕的地上画任务抵达忘却神殿后，可以观察深处地面的地图。它能提示其他地上画的位置。                                     | [DRAGON][DRAGON]                            |
| Z427 | [impa-zelda](../entries/impa-zelda.yml)                         | 想找到地上画任务的起点时，可以到新玛丽塔驿站附近找英帕。同行时试着从高处观察地上画轮廓。                                 | [IMP][IMP]                                  |
| Z428 | [geoglyph-game](../entries/geoglyph-game.yml)                   | 从高处看地上画时，先识别图案里的泪滴。寻找有龙之泪的那一处，再下去查看。                                                 | [DRAGON][DRAGON]                            |
| Z429 | [clue-story](../entries/clue-story.yml)                         | 做地上画调查时，可以用忘却神殿里的地图辅助找下一张地上画。地图的位置提示就是下一步探索的 clue。                          | [DRAGON][DRAGON]                            |
| Z430 | [kingdom-general](../entries/kingdom-general.yml)               | 刚到地表看见 To the Kingdom of Hyrule 时，可以从任务标题记住 kingdom 是王国。追踪任务后，从地图看接下来该往哪里走。      | [N1][N1]                                    |
| Z431 | [lake-terrain](../entries/lake-terrain.yml)                     | 做环卡遗迹相关任务走到 Dracozu Lake 时，可以在湖边留意陶洛留下的线索。lake 对应该地名中的湖。                            | [KA][KA]                                    |
| Z432 | [foothill-terrain](../entries/foothill-terrain.yml)             | 环卡遗迹调查要找 Calip 时，可以先去 Popla Foothills Skyview Tower 一带。foothills 指山脚周围的丘陵。                     | [KA][KA]                                    |

## 场景机关与地形

Z433–Z445，共 13 项。

| 编号 | 稳定 ID                                                               | 拟追加的 Notes 原文                                                                                            | 来源                                |
| :--- | :-------------------------------------------------------------------- | :------------------------------------------------------------------------------------------------------------- | :---------------------------------- |
| Z433 | [mine-cart-engineering](../entries/mine-cart-engineering.yml)         | 在鼓隆地区用矿车时，先把车放上轨道，再把风扇装到车尾，让它沿轨道前进。mine cart 指这种在矿区轨道上行驶的车。   | [GORON][GORON] · [FIRETEM][FIRETEM] |
| Z434 | [railway-track-engineering](../entries/railway-track-engineering.yml) | 沿矿车轨道前进时，先看轨道通向哪里。火之神殿有岔路和转向装置，选对轨道再让矿车开动。                           | [FIRETEM][FIRETEM]                  |
| Z435 | [sled-engineering](../entries/sled-engineering.yml)                   | 要在沙地拼装滑行载具时，可以用 Sled 做底座。它的底面光滑，安装时先确认滑行面朝地。                             | [SLED][SLED]                        |
| Z436 | [lava-terrain](../entries/lava-terrain.yml)                           | 看到岩浆挡路时，可以把 Hydrant 的出水口朝向岩浆。水碰到岩浆后会形成可以利用的石板。                            | [FIRETEM][FIRETEM]                  |
| Z437 | [volcanic-combat](../entries/volcanic-combat.yml)                     | 去火山洞穴前，可以检查 Flame Guard 是否准备妥当。volcanic 指火山环境，鼓隆地区的高温洞穴是游戏里的例子。       | [GORON][GORON]                      |
| Z438 | [stone-general](../entries/stone-general.yml)                         | 走到有矿的地方时，可把岩石与武器组合出能敲击的工具。先留意目标表面是否是能打碎的矿床。                         | [N1][N1]                            |
| Z439 | [crystal-general](../entries/crystal-general.yml)                     | 看见能源相关材料时，可查看 Crystallized Charge 的物品说明。此处晶体是扩充随身电池的交易材料。                  | [N3][N3]                            |
| Z440 | [forge-architecture](../entries/forge-architecture.yml)               | 在地底遇到 Forge Construct 时，可以看它有没有材料交易选项。部分地点可支付 Zonaite 换 Crystallized Charges。    | [N3][N3]                            |
| Z441 | [gate-architecture](../entries/gate-architecture.yml)                 | 在纳裘亚哈神庙查看机关门时，可以等门打开再倒转旁边的指针。这里的 gate 是用来开关通路的结构。                   | [N1][N1]                            |
| Z442 | [passage-architecture](../entries/passage-architecture.yml)           | 进入新区域时，如果前方通道被障碍拦住，可以先看上方是否有能用通天术穿过去的结构。古塔恩巴奇神庙可练习这个思路。 | [N1][N1]                            |
| Z443 | [staircase-architecture](../entries/staircase-architecture.yml)       | 在魔像制造房的 Left-Arm Depot，入内后沿楼梯上去找装置。把 staircase 记成通往高一层的整段楼梯。                 | [FACTORY][FACTORY]                  |
| Z444 | [factory-architecture](../entries/factory-architecture.yml)           | 任务要组装魔像时，四个存放点的部件要带回 Construct Factory。factory 在这个名字里对应集中组装的设施。           | [FACTORY][FACTORY]                  |
| Z445 | [canyon-terrain](../entries/canyon-terrain.yml)                       | 沿英帕的任务去忘却神殿时，可以从海布拉的高处向峡谷底部滑翔。canyon 对应这条低而狭长的地形。                    | [DRAGON][DRAGON]                    |

## 神殿、首领与后期任务

Z446–Z457，共 12 项。

**剧透提示**　这一组涉及首领打法、魂之神殿及大师之剑的位置和取得条件。

| 编号 | 稳定 ID                                                                                 | 拟追加的 Notes 原文                                                                                    | 来源                    |
| :--- | :-------------------------------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------- | :---------------------- |
| Z446 | [wind-temple-zelda](../entries/wind-temple-zelda.yml)                                   | 寻找风之神殿的入口时，可以跟丘栗沿空中的落脚点和船帆往上走。抵达后要启动五台涡轮，可按地图标记逐一找。 | [WINDTEM][WINDTEM]      |
| Z447 | [fire-temple-zelda](../entries/fire-temple-zelda.yml)                                   | 火之神殿里先看目标在第几层，再挑矿车轨道。到不了目标时，检查沿线的轨道转向开关。                       | [FIRETEM][FIRETEM]      |
| Z448 | [water-temple-zelda](../entries/water-temple-zelda.yml)                                 | 在水之神殿找水龙头时，可以用地图标记逐个排查。遇到阻路的污泥，可借希多的水之力把它冲开。               | [WATERTEM][WATERTEM]    |
| Z449 | [lightning-temple-zelda](../entries/lightning-temple-zelda.yml)                         | 雷之神殿激活装置时，需要让露珠的雷击范围覆盖目标，再用箭把雷引到目标上。地图可以帮你找到还没激活的点。 | [LIGHTTEM][LIGHTTEM]    |
| Z450 | [construct-factory-zelda](../entries/construct-factory-zelda.yml)                       | 到魔像制造房后，先分清四个部件存放点分别对应哪条手臂或腿。拿到一个箱子后，把它带回制造房再去下一个点。 | [FACTORY][FACTORY]      |
| Z451 | [mineru-zelda](../entries/mineru-zelda.yml)                                             | 给米涅鲁组装魔像时，每个存放点取回一件部件。把部件交回制造房后，再按相同方式取其余部件。               | [FACTORY][FACTORY]      |
| Z452 | [spirit-temple-zelda](../entries/spirit-temple-zelda.yml)                               | 完成魔像组装后，跟着主线标记前往魂之神殿。沿途可以试一下魔像的移动和攻击，再进入神殿。                 | [FACTORY][FACTORY]      |
| Z453 | [great-abandoned-central-mine-zelda](../entries/great-abandoned-central-mine-zelda.yml) | 第一次去中央大废矿时，可以留意与蓝图解锁有关的魔像和交互点。学会蓝图后，就能复现刚做过的结构。         | [N1][N1] · [MYST][MYST] |
| Z454 | [master-kohga-zelda](../entries/master-kohga-zelda.yml)                                 | 第一次在中央大废矿与可盖大人对战时，可以用箭先让驾驶位的可盖大人暂时停手，再从侧面的车轮爬上车攻击。   | [MYST][MYST]            |
| Z455 | [korok-forest-zelda](../entries/korok-forest-zelda.yml)                                 | 从地表穿不过迷失森林时，可以尝试从地底绕到克洛格森林下方，再在相应的柱子处用通天术上去。               | [GK][GK]                |
| Z456 | [master-sword-zelda](../entries/master-sword-zelda.yml)                                 | 尝试拔出白龙头上的大师之剑前，先准备至少两整圈常规精力。精力不足时，可继续做神庙挑战并提高上限后再来。 | [SWORD][SWORD]          |
| Z457 | [king-gleeok-zelda](../entries/king-gleeok-zelda.yml)                                   | 古栗欧克王的三个头分别使用火、冰和雷。用箭集中打头，三个头都失去战斗能力后再利用坠地机会追击。         | [KING][KING]            |

## 来源

- **SAVE** [How to Save（GameWith）][SAVE]
- **N2** [任天堂 · 12 条无剧透入门技巧][N2]
- **CONTROLS** [TotK Controls（QuestFern）][CONTROLS]
- **SHRINE** [Shrine Quests（Zelda Central）][SHRINE]
- **SIDE** [Tears of the Kingdom Side Quests（Zelda Dungeon Wiki）][SIDE]
- **IMP** [Impa and the Geoglyphs（Zelda Central）][IMP]
- **DRAGON** [The Dragon’s Tears Walkthrough（PowerPyx）][DRAGON]
- **N1** [任天堂《王国之泪》入门指南][N1]
- **N3** [任天堂 · 地表探险技巧][N3]
- **UPDRAFT** [Paraglider Guide（Hyrule Archive）][UPDRAFT]
- **TULIN** [Tulin's Power of Wind（Zelda Dungeon Wiki）][TULIN]
- **N4** [任天堂 · 12 条进阶技巧][N4]
- **SMALL** [Small Wheel（Kiranico 游戏内说明）][SMALL]
- **BIG** [Big Wheel（Kiranico 游戏内说明）][BIG]
- **ZORAQUEST** [Restoring the Zora Armor（GameWith）][ZORAQUEST]
- **RADISH** [Hearty Radish（Kiranico 游戏内说明）][RADISH]
- **HONEY** [Energizing Honeyed Apple（Zelda Dungeon Wiki）][HONEY]
- **PRIME** [Prime Spiced Meat Skewer（Zelda Dungeon Wiki）][PRIME]
- **GOURMET** [Gourmet Spiced Meat Skewer（RageQuit）][GOURMET]
- **GOLD** [Golden Apple（Zelda Dungeon Wiki）][GOLD]
- **TORCH** [Torch（Kiranico 游戏内说明）][TORCH]
- **FUSE** [任天堂 · Get to know Link’s four new abilities][FUSE]
- **PRISTINE** [Depths Ghosts & Pristine Weapons（Zelda Central）][PRISTINE]
- **RUST** [Rusty Broadsword（Kiranico 游戏内说明）][RUST]
- **HALBERD** [Royal Halberd（Kiranico 游戏内说明）][HALBERD]
- **TRIDENT** [Lightscale Trident（Zelda Dungeon Wiki，《王国之泪》段落）][TRIDENT]
- **SCIMITAR** [Pride of the Gerudo（Zelda Dungeon Wiki）][SCIMITAR]
- **STICK** [Sturdy Wooden Stick（Kiranico 游戏内说明）][STICK]
- **GORON** [Goron City Walkthrough（Zelda Dungeon Wiki）][GORON]
- **YIGA** [Infiltrating the Yiga Clan（Zelda Dungeon Wiki）][YIGA]
- **KA** [Secret of the Ring Ruins（Zelda Dungeon Wiki）][KA]
- **FROGGY** [Froggy Sleeve（Kiranico 游戏内说明）][FROGGY]
- **STICKY** [Sticky Elixir（Zelda Dungeon Wiki）][STICKY]
- **ENERGY** [TotK Battery Upgrades（QuestFern）][ENERGY]
- **RESTORE** [Lurelin Village Restoration Project（Zelda Dungeon Wiki）][RESTORE]
- **HUDSON** [Mattison's Independence（Zelda Dungeon Wiki）][HUDSON]
- **GER** [Riju of Gerudo Town（Zelda Dungeon Wiki）][GER]
- **ZORAARM** [Zora Armor（Kiranico 游戏内说明）][ZORAARM]
- **RITO** [Great Eagle Bow（Zelda Dungeon Wiki）][RITO]
- **FIRETEM** [Fire Temple Walkthrough（Zelda Dungeon Wiki）][FIRETEM]
- **SLED** [Sled（Kiranico 游戏内说明）][SLED]
- **FACTORY** [Guidance From Ages Past（Nintendo Life）][FACTORY]
- **WINDTEM** [Wind Temple Walkthrough（QuestFern）][WINDTEM]
- **WATERTEM** [Water Temple Walkthrough（Zelda Dungeon Wiki）][WATERTEM]
- **LIGHTTEM** [Lightning Temple Walkthrough（Quest Compendium）][LIGHTTEM]
- **MYST** [Master Kohga of the Yiga Clan（Nintendo Life）][MYST]
- **GK** [Gloom Spawn · Korok Forest（Zelda Dungeon Wiki）][GK]
- **SWORD** [Recovering the Hero's Sword（Zelda Dungeon Wiki）][SWORD]
- **KING** [Gleeok Strategy（Zelda Central）][KING]

## 获批后实施和验证

1. 检查 Git 状态，重新按稳定 ID 核对范围，保存词条、现有导出与媒体哈希的基线。只追加获批的 Notes 正文和对应引用。
2. 运行 `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go`、`go run scripts/build/main.go` 和 `git diff --check`。检查新文件的空白字符。
3. 在输入相同的情况下构建两次并比较字节。核对导出中的批准文案和引用，确认只有获批词条的 Notes 列改变，并核对行数、稳定 ID、StudyOrder 与媒体哈希。
4. 在本计划记录实际实施和检查结果。将游戏内实测和真实 Anki 显示验证单独记录。审阅阶段只创建本文件。

## 实施核对

已按审批将 Z358–Z457 的 100 项说明写入 Notes。共新增 107 条引用记录，复用已有编号 2 次，其中 1 条词条新建引用区块。

Go 测试、`go vet`、词库验证和 `git diff --check` 均通过。两次导出字节一致。对比实施前后的 1,833 条导出记录，只有这 100 条的 Notes 列变化。稳定 ID、StudyOrder 和其他列保持一致，2,446 个现有媒体文件的 SHA-256 保持一致。构建的同词提示与实施前一致。

游戏内实测和真实 Anki 导入及显示尚未验证。

[SAVE]: https://gamewith.net/zelda-totk/article/show/38883
[N2]: https://www.nintendo.com/en-gb/News/2023/May/12-spoiler-free-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventure-2385024.html
[CONTROLS]: https://questfern.com/totk/guides/controls/
[SHRINE]: https://zeldacentral.com/games/tears-of-the-kingdom/shrine-quests/
[SIDE]: https://www.zeldadungeon.net/wiki/Tears_of_the_Kingdom_Side_Quests
[IMP]: https://zeldacentral.com/games/tears-of-the-kingdom/main-quests/impa-and-the-geoglyphs/
[DRAGON]: https://www.powerpyx.com/zelda-tears-of-the-kingdom-the-dragons-tears-walkthrough/
[N1]: https://www.nintendo.com/jp/zelda/totk/guide/en/index.html
[N3]: https://www.nintendo.com/en-gb/News/2023/July/More-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventures--2411783.html
[UPDRAFT]: https://hyrulearchive.com/tears-of-the-kingdom/guide/paraglider-guide
[TULIN]: https://www.zeldadungeon.net/wiki/Tulin%27s_Power_of_Wind
[N4]: https://www.nintendo.com/en-gb/News/2023/August/12-advanced-tips-for-The-Legend-of-Zelda-Tears-of-the-Kingdom-players--2428580.html
[SMALL]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_FastWheel_A_01
[BIG]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_SwitchWheel_B_01
[ZORAQUEST]: https://gamewith.net/zelda-totk/article/show/39424
[RADISH]: https://zelda.kiranico.com/totk/data/materials/Item_PlantGet_B
[HONEY]: https://www.zeldadungeon.net/wiki/Energizing_Honeyed_Apple
[PRIME]: https://www.zeldadungeon.net/wiki/Prime_Spiced_Meat_Skewer
[GOURMET]: https://ragequit.gg/zelda/totk/recipes/gourmet-spiced-meat-skewer/
[GOLD]: https://www.zeldadungeon.net/wiki/Golden_Apple
[TORCH]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Sword_043
[FUSE]: https://www.nintendo.com/us/whatsnew/get-to-know-links-four-new-abilities-in-the-legend-of-zelda-tears-of-the-kingdom/
[PRISTINE]: https://zeldacentral.com/games/tears-of-the-kingdom/exploration/depths-ghosts/
[RUST]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Sword_021
[HALBERD]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Spear_124
[TRIDENT]: https://www.zeldadungeon.net/wiki/Lightscale_Trident#Tears_of_the_Kingdom
[SCIMITAR]: https://www.zeldadungeon.net/wiki/Pride_of_the_Gerudo
[STICK]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Sword_108
[GORON]: https://www.zeldadungeon.net/wiki/Walkthrough%3AGoron_City_%28Tears_of_the_Kingdom%29
[YIGA]: https://www.zeldadungeon.net/wiki/Infiltrating_the_Yiga_Clan
[KA]: https://www.zeldadungeon.net/wiki/Secret_of_the_Ring_Ruins
[FROGGY]: https://zelda.kiranico.com/totk/data/armors/Armor_1046_Upper
[STICKY]: https://www.zeldadungeon.net/wiki/Sticky_Elixir
[ENERGY]: https://questfern.com/totk/guides/battery-upgrades/
[RESTORE]: https://www.zeldadungeon.net/wiki/Lurelin_Village_Restoration_Project
[HUDSON]: https://www.zeldadungeon.net/wiki/Mattison%27s_Independence
[GER]: https://www.zeldadungeon.net/wiki/Riju_of_Gerudo_Town
[ZORAARM]: https://zelda.kiranico.com/totk/data/armors/Armor_006_Upper
[RITO]: https://www.zeldadungeon.net/wiki/Great_Eagle_Bow
[FIRETEM]: https://zeldadungeon.net/wiki/Walkthrough%3AFire_Temple_%28Tears_of_the_Kingdom%29
[SLED]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_SlipBoard_A_01
[FACTORY]: https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-guidance-from-ages-past-quest-construct-factory-spirit-temple-walkthrough
[WINDTEM]: https://questfern.com/totk/guides/wind-temple-walkthrough/
[WATERTEM]: https://zeldadungeon.net/wiki/Walkthrough%3AWater_Temple_%28Tears_of_the_Kingdom%29
[LIGHTTEM]: https://questcompendium.com/guides/the-legend-of-zelda-tears-of-the-kingdom/lightning-temple-gerudo-regional-phenomenon/
[MYST]: https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-master-kohga-of-the-yiga-clan-walkthrough-all-boss-battle-locations-and-strategies
[GK]: https://www.zeldadungeon.net/wiki/Gloom_Spawn
[SWORD]: https://www.zeldadungeon.net/wiki/Recovering_the_Hero%27s_Sword
[KING]: https://zeldacentral.com/games/tears-of-the-kingdom/boss-strategies/gleeok/
