# 《王国之泪》玩法 Notes 第五批审阅计划

状态为已批准并实施。Z258–Z357 共 100 项，均对应带有 `zelda-totk` 标签的现有词条。已有玩法 Notes 的 257 项已排除。上一批见[第四批审阅计划](TOTK_GAMEPLAY_NOTES_BATCH_04_PLAN.md)。

本批补充具体配方、防具与武器用法、装置操作、探索技巧和贤者能力。普通词条用游戏场景帮助记忆现有词义。最后一组会提示角色能力及特殊敌人的机制。依据任天堂指南、游戏内说明和攻略资料整理，玩法尚未在游戏中逐项实测。

获批后，把表中正文追加到对应 `notes` 的引用区块之前。另起一行写 `玩法来源：[n]`，有多个出处时按表列顺序标注。匹配完整 URL，已有出处复用原编号和元数据，新出处使用来源表中的标题，按首次引用顺序追加到 `--- References ---` 区块。详见[编号引用格式](ENTRY_SCHEMA.md#notes-references)。

## 食材、料理与效果

Z258–Z277，共 20 项。

| 编号 | 稳定 ID                                                         | 拟追加的 Notes 原文                                                                                                           | 来源             |
| :--- | :-------------------------------------------------------------- | :---------------------------------------------------------------------------------------------------------------------------- | :--------------- |
| Z258 | [chilly-general](../entries/chilly-general.yml)                 | Chilly Elixir 这个名字说的是药剂带来的清凉效果。用 Cold Darner 配怪物素材可做这瓶药，适合去炎热地区前准备。                   | [CHILL][CHILL]   |
| Z259 | [heat-resistance-combat](../entries/heat-resistance-combat.yml) | 白天要经过炎热地区时，可以用 Chilly Elixir 获得 Heat Resistance。看效果名就能判断它对应高温环境。                             | [CHILL][CHILL]   |
| Z260 | [gloom-resistance-zelda](../entries/gloom-resistance-zelda.yml) | 下地底前可以用 Dark Clump、Tabantha Wheat 和 Rock Salt 做 Warding Wheat Bread。这道菜提供瘴气防护，可在接触瘴气前吃。         | [WARD][WARD]     |
| Z261 | [resistance-general](../entries/resistance-general.yml)         | 复习 resistance 时，可以用 Warding Wheat Bread 记住它在游戏里表示抵抗某种影响。这里的 Gloom Resistance 对应瘴气。             | [WARD][WARD]     |
| Z262 | [sunny-general](../entries/sunny-general.yml)                   | 看到菜名中的 Sunny，可以联想到向阳草做的料理。已有心之容器被瘴气损坏时，吃这种菜可修复受损部分。                              | [N4][N4]         |
| Z263 | [stealth-up-zelda](../entries/stealth-up-zelda.yml)             | 想隐蔽接近目标，可以先吃带 Stealth Up 的料理。用 Silent Princess 做一道 Sneaky Fried Wild Greens 就能获得该效果。             | [SNEAK][SNEAK]   |
| Z264 | [silent-princess-zelda](../entries/silent-princess-zelda.yml)   | 把 Silent Princess 单独下锅，可做 Sneaky Fried Wild Greens。留到要隐蔽行动时吃，便于把这株花和潜行效果联系起来。              | [SNEAK][SNEAK]   |
| Z265 | [fruit-food](../entries/fruit-food.yml)                         | 想做 Mighty Fruitcake 时，水果可以选 Mighty Bananas 和 Apple，再加 Tabantha Wheat 与 Cane Sugar。                             | [SUGAR][SUGAR]   |
| Z266 | [sugar-food](../entries/sugar-food.yml)                         | Cane Sugar 可和 Tabantha Wheat、Mighty Bananas、Apple 一起下锅做 Mighty Fruitcake。看到蛋糕配方里的 sugar，可以联想到甘蔗糖。 | [SUGAR][SUGAR]   |
| Z267 | [mighty-general](../entries/mighty-general.yml)                 | Mighty Fruitcake 名称中的 Mighty 对应攻击力提升。可以在准备开战时再吃，让效果留给战斗。                                       | [SUGAR][SUGAR]   |
| Z268 | [simmer-cooking](../entries/simmer-cooking.yml)                 | Warding Simmered Fruit 的菜名用 simmer 描述煮水果。把 Dark Clump 和普通 Apple 一起下锅，可做这道带瘴气防护的菜。              | [WARD][WARD]     |
| Z269 | [oil-food](../entries/oil-food.yml)                             | 做 Enduring Crunchy Fried Rice 时，Oil Jar 是关键配料之一。还需要 Endura Shroom、肉、Bird Egg 和 Hylian Rice。                | [CRUNCH][CRUNCH] |
| Z270 | [fry-cooking](../entries/fry-cooking.yml)                       | 用 Oil Jar 和 Raw Bird Drumstick 做油炸料理时，可以加入 Dark Clump，做带瘴气防护的 Warding Deep-Fried Drumstick。             | [WARD][WARD]     |
| Z271 | [grill-cooking](../entries/grill-cooking.yml)                   | 菜名 Salt-Grilled Fish 中的 grilled 可用「盐烤鱼」来记。游戏里把无附加效果的鱼和 Rock Salt 投进锅就可以做。                   | [ROCK][ROCK]     |
| Z272 | [seafood-food](../entries/seafood-food.yml)                     | 只用鱼可以做 Fish Skewer。想看看 Seafood Skewer 的区别，可以用 Bright-Eyed Crab 单独入锅，做成 Energizing Seafood Skewer。    | [SEA][SEA]       |
| Z273 | [curry-food](../entries/curry-food.yml)                         | 想做有耐寒效果的咖喱饭，可以把 Hylian Rice、Goron Spice 和 Spicy Pepper 一起下锅。成品叫 Spicy Curry Rice。                   | [CURRY][CURRY]   |
| Z274 | [spice-food](../entries/spice-food.yml)                         | Goron Spice 是游戏里的具体香料。它和 Hylian Rice 是 Curry Rice 的基础配料，加入 Spicy Pepper 可以做耐寒变体。                 | [CURRY][CURRY]   |
| Z275 | [pepper-vegetable](../entries/pepper-vegetable.yml)             | 在 Spicy Curry Rice 的配方中，Spicy Pepper 指暖暖草果。先用米和 Goron Spice 打底，再加入这种果子。                            | [CURRY][CURRY]   |
| Z276 | [campfire-general](../entries/campfire-general.yml)             | 附近只有篝火时，可以烤 Hearty Salmon 得到烤鱼。想让这条鱼提供 Hearty 的额外最大红心效果，就把它放进烹饪锅。                   | [ROAST][ROAST]   |
| Z277 | [frog-general](../entries/frog-general.yml)                     | Sticky Frog 是可以配怪物素材入锅的青蛙。做成 Sticky Elixir 后，雨天攀爬湿滑岩壁时可用。                                       | [STICKY][STICKY] |

## 战斗与装备

Z278–Z302，共 25 项。

| 编号 | 稳定 ID                                                             | 拟追加的 Notes 原文                                                                                            | 来源                              |
| :--- | :------------------------------------------------------------------ | :------------------------------------------------------------------------------------------------------------- | :-------------------------------- |
| Z278 | [armor-equipment](../entries/armor-equipment.yml)                   | 平时常穿的防具可以优先强化。大精灵会强化符合条件的装备，让这套防具在受击时更有用。                             | [N1][N1]                          |
| Z279 | [enhancement-general](../entries/enhancement-general.yml)           | 想提升装备的防御能力时，找大精灵看看哪些防具可强化。enhancement 在这个场景里指装备强化。                       | [N1][N1]                          |
| Z280 | [durable-general](../entries/durable-general.yml)                   | 要用武器敲矿或连续作战时，可以试试给它附上岩石。合适的附加材料能提高武器耐久。                                 | [N1][N1]                          |
| Z281 | [decayed-general](../entries/decayed-general.yml)                   | 物品说明把 Traveler's Sword 的剑刃写成 decayed。捡到这种剑时，可以给它附加材料，先解决眼前用途。               | [TRAV][TRAV] · [N1][N1]           |
| Z282 | [weapon-weapon](../entries/weapon-weapon.yml)                       | 进入陌生区域前，可以检查手头的武器是否有不同用途。任天堂的例子里，附加巨石的武器能敲碎墙，而其他组合可以点火。 | [N1][N1]                          |
| Z283 | [draw-general](../entries/draw-general.yml)                         | 复习 draw a bow 时，可以想象林克从高处跃下后拉弓。半空中拉开弓会让时间变慢，方便重新对准目标。                 | [N3][N3]                          |
| Z284 | [block-general](../entries/block-general.yml)                       | 水八爪怪浮出水面吐石时，举盾可以应对来袭的石块。需要反弹时，注意盾牌与石块接触的时机。                         | [OCTO][OCTO] · [N3][N3]           |
| Z285 | [fire-general](../entries/fire-general.yml)                         | 想在伊恩伊萨神庙里点燃枯叶，可把 Fire Fruit 附在箭上再射。这里的 fire 指火焰造成的点燃效果。                   | [N1][N1]                          |
| Z286 | [aggressive-combat](../entries/aggressive-combat.yml)               | 装备不足时，碰上主动追击的敌人可以先绕开。它的进攻性描述的是行为，是否接战可以视装备决定。                     | [N1][N1]                          |
| Z287 | [aquatic-combat](../entries/aquatic-combat.yml)                     | 水八爪怪平时待在水里，察觉林克后会浮出水面。想用箭打它时，可以等目标浮出再瞄准。                               | [OCTO][OCTO]                      |
| Z288 | [elusive-combat](../entries/elusive-combat.yml)                     | 蝙蝠飞行方向难预测。找不到合适的出手时机时，可以先观察它怎样折返，再等它进入容易瞄准的位置。                   | [KEESE][KEESE]                    |
| Z289 | [resilient-combat](../entries/resilient-combat.yml)                 | 碰上普通莱尼尔时，要把元素抗性考虑进去。resilient 可以联想到这种难以靠常用属性打倒的对手。                     | [LYNEL][LYNEL]                    |
| Z290 | [core-general](../entries/core-general.yml)                         | 方块魔像变成人形时，先找发光的核心方块。用究极手抽出它后，就有机会攻击核心。                                   | [FLUX][FLUX]                      |
| Z291 | [broadsword-weapon](../entries/broadsword-weapon.yml)               | 看到不同的 Broadsword 名称时，可以先看说明里的触发条件。比如 Royal Broadsword 强化完美回避后的 Flurry Rush。   | [ROYAL][ROYAL]                    |
| Z292 | [claymore-weapon](../entries/claymore-weapon.yml)                   | 想了解手上这把双手大剑的蓄力动作时，可以在安全位置按住 Y 试一下。武器种类不同，蓄力攻击动作也会不同。          | [N3][N3]                          |
| Z293 | [two-handed-combat](../entries/two-handed-combat.yml)               | 切换双手武器后，先找安全位置熟悉它的蓄力动作。任天堂指南建议用按住 Y 的方式测试不同武器的 Charged Attack。     | [N3][N3]                          |
| Z294 | [one-handed-combat](../entries/one-handed-combat.yml)               | 打算用单手武器并随时举盾时，可以在安全位置练习锁定和防御。熟悉后再尝试攻击快碰到盾时按 A。                     | [N1][N1] · [N3][N3]               |
| Z295 | [hylian-hood-zelda](../entries/hylian-hood-zelda.yml)               | Hylian Hood 是头部装备。物品说明提到兜帽可以用来挡住风雨，适合据此区分同套装的衣服和兜帽。                     | [HHOOD][HHOOD]                    |
| Z296 | [hylian-tunic-zelda](../entries/hylian-tunic-zelda.yml)             | Hylian Tunic 占躯干装备位。想记 tunic 的用法，可以和同套装中戴在头上的 Hylian Hood 对照。                      | [HTUNIC][HTUNIC] · [HHOOD][HHOOD] |
| Z297 | [fierce-deity-armor-zelda](../entries/fierce-deity-armor-zelda.yml) | 准备换一件带攻击力提升的防具时，可以考虑 Fierce Deity Armor。实战前可以看装备说明里的 Attack Up。              | [FIERCE][FIERCE]                  |
| Z298 | [great-eagle-bow-zelda](../entries/great-eagle-bow-zelda.yml)       | 需要用一把弓一次发出多支箭时，可以考虑 Great Eagle Bow。记这个专名时，也可以把它和多连发的箭束联系起来。       | [EAGLE][EAGLE]                    |
| Z299 | [scimitar-weapon](../entries/scimitar-weapon.yml)                   | 看到本作的 Gerudo Scimitar 时，可以留意刀身的弯曲轮廓。想利用附加材料增强它时，可先看武器说明里的 Fuse 特性。  | [GERUDO][GERUDO]                  |
| Z300 | [emit-physical](../entries/emit-physical.yml)                       | 测试 Beam Emitter 时，记得先对准方向再启动。名字里的 emit 是发出光束的动作。                                   | [BEAM][BEAM]                      |
| Z301 | [beam-engineering](../entries/beam-engineering.yml)                 | 需要从远处打到怪物时，可以用 Beam Emitter 做光束攻击。beam 对应从发射端射出的集中光束。                        | [BEAM][BEAM]                      |
| Z302 | [emitter-engineering](../entries/emitter-engineering.yml)           | 组装攻击装置时，可以先看 emitter 的发射方向。例如 Flame Emitter 的喷口朝向决定火焰往哪边喷。                   | [FIREDEV][FIREDEV]                |

## 装置与操作

Z303–Z327，共 25 项。

| 编号 | 稳定 ID                                                         | 拟追加的 Notes 原文                                                                                          | 来源                            |
| :--- | :-------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------- | :------------------------------ |
| Z303 | [bridge-architecture](../entries/bridge-architecture.yml)       | 遇到缺口时，可以先看附近有没有适合拼接的板材。用究极手把它们接成长桥，再跨过去。                             | [N2][N2]                        |
| Z304 | [opposite-shore-terrain](../entries/opposite-shore-terrain.yml) | 遇到水面阻隔时，可以做一艘能浮起来的简易载具，把它朝向对岸再出发。若船先漂走了，可以试试倒转乾坤把它带回来。 | [ABILITY][ABILITY]              |
| Z305 | [raft-watercraft](../entries/raft-watercraft.yml)               | 要过一段水面时，可以把材料拼成漂浮底座来做筏子，再用风扇提供推力。先在岸边试一下方向，再登上去。             | [ABILITY][ABILITY] · [FAN][FAN] |
| Z306 | [sprint-general](../entries/sprint-general.yml)                 | 想从敌人附近快速脱身时，可以先确认有一条能跑出去的路。任天堂的战斗指南也建议遇到棘手战斗时先撤离。           | [N3][N3]                        |
| Z307 | [hook-hardware](../entries/hook-hardware.yml)                   | 在乌可乌侯神庙里，可用究极手把挂钩接到木板上，再利用挂钩搭出能走的结构。                                     | [N1][N1]                        |
| Z308 | [platform-architecture](../entries/platform-architecture.yml)   | 碰到需要摆一处半空落脚点的地形时，可以先用 Hover Stone 做能悬停的底座，再考虑往上搭。                        | [HOVER][HOVER]                  |
| Z309 | [hover-general](../entries/hover-general.yml)                   | 想记 hover 时，可以用 Hover Stone 做一次悬停观察。装置停在半空时，hover 指保持悬浮。                         | [HOVER][HOVER]                  |
| Z310 | [suspend-hang-general](../entries/suspend-hang-general.yml)     | 进洞穴时也注意头顶。霍拉布林常悬挂在洞顶等猎物，这个姿势可以用 suspended from the ceiling 描述。             | [HORR][HORR]                    |
| Z311 | [construct-general](../entries/construct-general.yml)           | 要造一个解决眼前障碍的结构时，可以先把两个能配合的零件接起来测试。construct 在这里是「建造」的动作。         | [N1][N1]                        |
| Z312 | [construct-being-zelda](../entries/construct-being-zelda.yml)   | 在初始空岛遇到友好的魔像时，可以主动对话。它们可能提供当地路线提示。                                         | [N2][N2]                        |
| Z313 | [wheel-engineering](../entries/wheel-engineering.yml)           | 选轮胎前先看路况。平坦路面可以选转得较快的小轮胎，起伏地面或浅水可考虑大轮胎。                               | [SMALL][SMALL] · [BIG][BIG]     |
| Z314 | [homing-engineering](../entries/homing-engineering.yml)         | 想让装置主动往怪物那边走，可以用 Homing Cart 当载体。homing 在这里指自动朝目标移动。                         | [HOMING][HOMING]                |
| Z315 | [light-engineering](../entries/light-engineering.yml)           | 下地底前带上光亮花种子。想先看清远处地形时，把种子附在箭上射过去，能在落点形成光源。                         | [N4][N4]                        |
| Z316 | [illuminate-general](../entries/illuminate-general.yml)         | 探索地底时，可以用光亮花种子照亮前路。记 illuminate 的时候，把注意力放在原本看不清的地面被照亮的变化上。     | [N4][N4]                        |
| Z317 | [seed-general](../entries/seed-general.yml)                     | 想找照明用的种子时，可以去地表的洞穴或井里看看。Brightbloom Seed 撞到表面后会发光。                          | [N4][N4]                        |
| Z318 | [material-general](../entries/material-general.yml)             | 在地表赶路时，可以顺手在树根和树冠附近找材料。收集到以后再看它适合烹饪还是余料建造。                         | [N1][N1] · [N2][N2]             |
| Z319 | [pick-up-general](../entries/pick-up-general.yml)               | 找到落在地上的材料时，靠近了再捡。看不清掉落物时，也可以先用究极手的高亮帮助定位。                           | [N4][N4]                        |
| Z320 | [hold-general](../entries/hold-general.yml)                     | 想烹饪时，在随身袋选中食材并让林克拿在手上，再把材料投进烹饪锅。hold 在菜单里对应拿在手中。                  | [N2][N2] · [COOK][COOK]         |
| Z321 | [reuse-general](../entries/reuse-general.yml)                   | 经常要做同一辆载具时，可以用蓝图复现之前搭好的设计。这里可把 reuse 记成再次利用已有的设计。                  | [N1][N1] · [ABILITY][ABILITY]   |
| Z322 | [reattach-general](../entries/reattach-general.yml)             | 用究极手把装歪的零件拆开后，可以调好方向再装回去。这个动作可以用 reattach 描述。                             | [N1][N1]                        |
| Z323 | [launch-motion](../entries/launch-motion.yml)                   | 乘翼出发前，可以先把 Wing 放进初始空岛跑道的凹槽，等它沿槽滑出去。launch 在这个场景里是让载具出发。          | [N1][N1]                        |
| Z324 | [dispenser-engineering](../entries/dispenser-engineering.yml)   | 使用过一台装置制造机后，想知道它会发放哪些胶囊，可以打开地图查看该机器的物品列表。                           | [N3][N3]                        |
| Z325 | [rod-general](../entries/rod-general.yml)                       | 想试验宝石的元素效果时，可以把宝石附在 Magic Rod 上。这里的 rod 是细长的魔法杖。                             | [N4][N4]                        |
| Z326 | [jar-general](../entries/jar-general.yml)                       | 配方里看到 Oil Jar 时，可以把它认成一罐油。做 Enduring Crunchy Fried Rice 时，这罐油是需要投进锅的配料。     | [CRUNCH][CRUNCH]                |
| Z327 | [pot-general](../entries/pot-general.yml)                       | 遇到路边摆的罐子，可以打碎看看是否藏有箭或食材。能用来投料做菜的则是 Cooking Pot。                           | [N1][N1]                        |

## 探索与界面

Z328–Z352，共 25 项。

| 编号 | 稳定 ID                                                                 | 拟追加的 Notes 原文                                                                                              | 来源           |
| :--- | :---------------------------------------------------------------------- | :--------------------------------------------------------------------------------------------------------------- | :------------- |
| Z328 | [hylian-zelda](../entries/hylian-zelda.yml)                             | 在英语物品名里看到 Hylian 时，可以先检查它修饰什么。比如 Hylian Hood 是海利亚款的兜帽，Hylian 在这里用作形容词。 | [HHOOD][HHOOD] |
| Z329 | [hood-clothing](../entries/hood-clothing.yml)                           | 切换防具时，Hylian Hood 属于头部装备。可以用这个部位记住 hood 指覆盖头部的兜帽。                                 | [HHOOD][HHOOD] |
| Z330 | [tunic-clothing](../entries/tunic-clothing.yml)                         | Snowquill Tunic 是躯干部分的防具。去寒冷地区前换上它，可以把 tunic 和这件带羽毛内衬的衣服联系起来。              | [SNOW][SNOW]   |
| Z331 | [mask-clothing](../entries/mask-clothing.yml)                           | 探索暗处时，可以戴 Miner's Mask 照亮周围。看面罩上装的灯，能把 mask 对应到头部装备。                             | [MINER][MINER] |
| Z332 | [yiga-clan-hideout-zelda](../entries/yiga-clan-hideout-zelda.yml)       | 搜集齐 Yiga Mask、Yiga Armor 和 Yiga Tights 后，穿上整套依盖队服装，可以用伪装进入基地。                         | [YIGA][YIGA]   |
| Z333 | [descend-general](../entries/descend-general.yml)                       | 从初始空岛 descend to the surface 之后，可以根据地图圆形标记找下一处目标。这里 descend 指从高处下到地表。        | [N1][N1]       |
| Z334 | [dive-general](../entries/dive-general.yml)                             | 下落经过可标记的地点时，可以用 Scope 先放一个图钉。想记 dive 时，可以联想到从空岛向地面快速俯冲的动作。          | [N3][N3]       |
| Z335 | [land-motion](../entries/land-motion.yml)                               | 准备落地时先看下方有没有安全位置。滑翔帆消耗精力，剩余精力不够时，可以改选较近的落点。                           | [N3][N3]       |
| Z336 | [underground-general](../entries/underground-general.yml)               | 探索地下区域前，可准备光亮花种子。地底用地表神庙的位置找破魔之根，是对照两层地图的一种办法。                     | [N4][N4]       |
| Z337 | [root-general](../entries/root-general.yml)                             | 用地表神庙的位置找地底的 Lightroot 时，沿同一位置切换地图图层。root 对应这个地点看起来像植物根的一部分。         | [N4][N4]       |
| Z338 | [tower-architecture](../entries/tower-architecture.yml)                 | 去利特村的路上，可以把视野中高耸的鸟望台作为认路标志。tower 说的是这种竖直的塔形建筑。                           | [N1][N1]       |
| Z339 | [village-architecture](../entries/village-architecture.yml)             | 想换新拿到的滑翔帆布料时，可以到哈特诺村的 Kochi Dye Shop。village 指这类村落。                                  | [N3][N3]       |
| Z340 | [general-store-architecture](../entries/general-store-architecture.yml) | 探索时攒了多余的材料，可以找会收购物品的商店卖掉。先区分打算留来烹饪或建造的材料。                               | [N1][N1]       |
| Z341 | [interact-general](../entries/interact-general.yml)                     | 在新地点遇到友善角色，可以先走过去对话。任天堂指南把初始空岛的友善魔像列为可获得当地提示的例子。                 | [N2][N2]       |
| Z342 | [find-general](../entries/find-general.yml)                             | 要找还没摸到入口的洞穴时，看到 Blupee 可以顺着它逃走的方向找。这个场景可以用来记 find a cave entrance。          | [N4][N4]       |
| Z343 | [hidden-general](../entries/hidden-general.yml)                         | 如果怀疑地面旁有不显眼的道具，可以打开究极手，利用它的高亮帮助看出可抓取的东西。                                 | [N4][N4]       |
| Z344 | [examine-general](../entries/examine-general.yml)                       | 想找某种素材时，可以先查海拉鲁图鉴的对应条目。比如检查怪物记录中的掉落物，再决定要找哪种怪物。                   | [N3][N3]       |
| Z345 | [view-general](../entries/view-general.yml)                             | 看到远处有值得探索的建筑时，可以找高处看清周围。任天堂的入门建议也推荐利用高处观察地形与目标。                   | [N2][N2]       |
| Z346 | [select-general](../entries/select-general.yml)                         | 地图没显示当前目标时，先回 Adventure Log 选中想追踪的任务。回到地图再看圆形目标标记。                            | [N1][N1]       |
| Z347 | [system-ui](../entries/system-ui.yml)                                   | 需要复查基本操作时，打开随身袋，再切至 System 菜单。开始调整前先看清当前位于哪个菜单页。                         | [N2][N2]       |
| Z348 | [quest-game](../entries/quest-game.yml)                                 | 重新进入游戏一时想不起进度时，可以打开 Adventure Log，检查当前任务和目的地。                                     | [N2][N2]       |
| Z349 | [statue-architecture](../entries/statue-architecture.yml)               | 集齐四个 Light of Blessing 后，可以在女神像前祈祷，选择换心之容器或精力容器。                                    | [BLESS][BLESS] |
| Z350 | [blessing-general](../entries/blessing-general.yml)                     | 神庙通关时得到的 Light of Blessing 是可以带走的奖励。攒够四个后，可在女神像处换取上限提升。                      | [BLESS][BLESS] |
| Z351 | [compendium-general](../entries/compendium-general.yml)                 | 用相机给新见到的怪物拍照，可以在 Hyrule Compendium 里留下条目。之后从图鉴查它掉落的材料。                        | [N3][N3]       |
| Z352 | [key-items-zelda](../entries/key-items-zelda.yml)                       | 在 Key Items 类别看到 Light of Blessing 时，可以先留着攒数量。它可在女神像处换取上限提升。                       | [BLESS][BLESS] |

## 贤者能力与特殊敌人

Z353–Z357，共 5 项。

| 编号 | 稳定 ID                                               | 拟追加的 Notes 原文                                                                          | 来源           |
| :--- | :---------------------------------------------------- | :------------------------------------------------------------------------------------------- | :------------- |
| Z353 | [tulin-zelda](../entries/tulin-zelda.yml)             | 滑翔前先朝想去的方向对准。滑翔途中可以用丘栗的风之力向前推一段，帮助越过较远的缺口。         | [TULIN][TULIN] |
| Z354 | [sidon-zelda](../entries/sidon-zelda.yml)             | 希多的水之力会给林克套上水罩。需要把水打出去时，可以在水罩持续期间挥动武器发出水波。         | [WATER][WATER] |
| Z355 | [yunobo-zelda](../entries/yunobo-zelda.yml)           | 遇到可以打碎的岩障时，可以先调整阿沅冲撞的方向，再让他滚过去。把它记成在要清路时可用的能力。 | [YUNO][YUNO]   |
| Z356 | [riju-zelda](../entries/riju-zelda.yml)               | 等露珠的雷击范围盖到目标后，再用箭射中目标。命中点会引下闪电，适用于需要雷击的敌人或虫巢。   | [RIJU][RIJU]   |
| Z357 | [gloom-spawn-zelda](../entries/gloom-spawn-zelda.yml) | 看到地上的瘴气变成一群手时，先拉开距离。被手抓住会受到瘴气伤害，部分心之容器会暂时无法使用。 | [GSP][GSP]     |

## 来源

- **N1** [任天堂《王国之泪》入门指南][N1]
- **N2** [任天堂 · 12 条无剧透入门技巧][N2]
- **N3** [任天堂 · 地表探险技巧][N3]
- **N4** [任天堂 · 12 条进阶技巧][N4]
- **STICKY** [Sticky Elixir（Zelda Dungeon Wiki）][STICKY]
- **ROAST** [Roasted Hearty Salmon（Zelda Dungeon Wiki）][ROAST]
- **BLESS** [Light of Blessing（Zelda Dungeon Wiki）][BLESS]
- **TRAV** [Traveler's Sword（Kiranico 游戏内说明）][TRAV]
- **FAN** [Fan（Kiranico 游戏内说明）][FAN]
- **WARD** [Tears of the Kingdom Warding Meals（Zelda Dungeon Wiki）][WARD]
- **SNEAK** [Tears of the Kingdom Sneaky Meals（Zelda Dungeon Wiki）][SNEAK]
- **CHILL** [Chilly Elixir（Zelda Dungeon Wiki）][CHILL]
- **CRUNCH** [Enduring Crunchy Fried Rice（Zelda Dungeon Wiki）][CRUNCH]
- **SUGAR** [Mighty Fruitcake（Zelda Dungeon Wiki）][SUGAR]
- **CURRY** [Curry Rice（Zelda Dungeon Wiki）][CURRY]
- **ROCK** [Salt-Grilled Fish（Zelda Dungeon Wiki）][ROCK]
- **SEA** [Seafood Skewer（Zelda Dungeon Wiki）][SEA]
- **FIERCE** [Fierce Deity Armor（Zelda Dungeon Wiki）][FIERCE]
- **EAGLE** [Great Eagle Bow（Zelda Dungeon Wiki）][EAGLE]
- **FLUX** [Flux Construct（Zelda Dungeon Wiki）][FLUX]
- **TULIN** [Tulin's Power of Wind（Zelda Dungeon Wiki）][TULIN]
- **WATER** [Sidon's Power of Water（Zelda Dungeon Wiki）][WATER]
- **YUNO** [Yunobo's Power of Fire（Zelda Dungeon Wiki）][YUNO]
- **RIJU** [Riju's Power of Lightning（Zelda Dungeon Wiki）][RIJU]
- **GSP** [Gloom Spawn（Zelda Dungeon Wiki）][GSP]
- **YIGA** [Infiltrating the Yiga Clan（Zelda Dungeon Wiki）][YIGA]
- **OCTO** [Water Octorok（Kiranico 游戏内说明）][OCTO]
- **KEESE** [Keese（Kiranico 游戏内说明）][KEESE]
- **LYNEL** [Lynel（Kiranico 游戏内说明）][LYNEL]
- **ROYAL** [Royal Broadsword（Kiranico 游戏内说明）][ROYAL]
- **HHOOD** [Hylian Hood（Kiranico 游戏内说明）][HHOOD]
- **HTUNIC** [Hylian Tunic（Kiranico 游戏内说明）][HTUNIC]
- **GERUDO** [Gerudo Scimitar（Kiranico 游戏内说明）][GERUDO]
- **BEAM** [Beam Emitter（Kiranico 游戏内说明）][BEAM]
- **FIREDEV** [Flame Emitter（Kiranico 游戏内说明）][FIREDEV]
- **HOVER** [Hover Stone（Kiranico 游戏内说明）][HOVER]
- **SMALL** [Small Wheel（Kiranico 游戏内说明）][SMALL]
- **BIG** [Big Wheel（Kiranico 游戏内说明）][BIG]
- **HOMING** [Homing Cart（Kiranico 游戏内说明）][HOMING]
- **SNOW** [Snowquill Tunic（Kiranico 游戏内说明）][SNOW]
- **MINER** [Miner's Mask（Kiranico 游戏内说明）][MINER]
- **HORR** [Horriblin（Kiranico 游戏内说明）][HORR]
- **COOK** [How to Cook（Nintendo Life）][COOK]
- **ABILITY** [任天堂 · Get to know Link’s four new abilities][ABILITY]

## 实施核对

已将 100 项获批说明加入 Notes。各卡片共新增 106 条引用记录，3 处复用已有编号。Go 测试、`go vet`、词库验证和 `git diff --check` 均通过。两次构建生成的 TSV 字节一致。对比 1,833 条导出记录，确认只有这 100 条的 Notes 发生变化。Anki 实际导入和显示尚未验证。

[N1]: https://www.nintendo.com/jp/zelda/totk/guide/en/index.html
[N2]: https://www.nintendo.com/en-gb/News/2023/May/12-spoiler-free-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventure-2385024.html
[N3]: https://www.nintendo.com/en-gb/News/2023/July/More-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventures--2411783.html
[N4]: https://www.nintendo.com/en-gb/News/2023/August/12-advanced-tips-for-The-Legend-of-Zelda-Tears-of-the-Kingdom-players--2428580.html
[STICKY]: https://www.zeldadungeon.net/wiki/Sticky_Elixir
[ROAST]: https://www.zeldadungeon.net/wiki/Roasted_Hearty_Salmon
[BLESS]: https://www.zeldadungeon.net/wiki/Light_of_Blessing
[TRAV]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Sword_106
[FAN]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_WindGenerator_A_01
[WARD]: https://www.zeldadungeon.net/wiki/Tears_of_the_Kingdom_Warding_Meals
[SNEAK]: https://www.zeldadungeon.net/wiki/Tears_of_the_Kingdom_Sneaky_Meals
[CHILL]: https://www.zeldadungeon.net/wiki/Chilly_Elixir
[CRUNCH]: https://www.zeldadungeon.net/wiki/Enduring_Crunchy_Fried_Rice
[SUGAR]: https://www.zeldadungeon.net/wiki/Mighty_Fruitcake
[CURRY]: https://www.zeldadungeon.net/wiki/Curry_Rice
[ROCK]: https://www.zeldadungeon.net/wiki/Salt-Grilled_Fish
[SEA]: https://www.zeldadungeon.net/wiki/Seafood_Skewer
[FIERCE]: https://www.zeldadungeon.net/wiki/Fierce_Deity_Armor
[EAGLE]: https://www.zeldadungeon.net/wiki/Great_Eagle_Bow
[FLUX]: https://www.zeldadungeon.net/wiki/Flux_Construct
[TULIN]: https://www.zeldadungeon.net/wiki/Tulin%27s_Power_of_Wind
[WATER]: https://www.zeldadungeon.net/wiki/Sidon%27s_Power_of_Water
[YUNO]: https://www.zeldadungeon.net/wiki/Yunobo%27s_Power_of_Fire
[RIJU]: https://www.zeldadungeon.net/wiki/Riju%27s_Power_of_Lightning
[GSP]: https://www.zeldadungeon.net/wiki/Gloom_Spawn
[YIGA]: https://www.zeldadungeon.net/wiki/Infiltrating_the_Yiga_Clan
[OCTO]: https://zelda.kiranico.com/totk/data/enemies/Enemy_Octarock
[KEESE]: https://zelda.kiranico.com/totk/data/enemies/Enemy_Keese
[LYNEL]: https://zelda.kiranico.com/totk/data/enemies/Enemy_Lynel_Junior
[ROYAL]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Sword_124
[HHOOD]: https://zelda.kiranico.com/totk/data/armors/Armor_001_Head
[HTUNIC]: https://zelda.kiranico.com/totk/data/armors/Armor_001_Upper
[GERUDO]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Sword_129
[BEAM]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_Beamos_A_01
[FIREDEV]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_FlameThrower_A_01
[HOVER]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_FloatingStone_A_01
[SMALL]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_FastWheel_A_01
[BIG]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_SwitchWheel_B_01
[HOMING]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_Chaser_A_01
[SNOW]: https://zelda.kiranico.com/totk/data/armors/Armor_009_Upper
[MINER]: https://zelda.kiranico.com/totk/data/armors/Armor_1051_Head
[HORR]: https://zelda.kiranico.com/totk/data/enemies/Enemy_Horablin_Junior
[COOK]: https://www.nintendolife.com/guides/zelda-tears-of-the-kingdom-best-recipes-how-to-cook-full-recipe-list
[ABILITY]: https://www.nintendo.com/us/whatsnew/get-to-know-links-four-new-abilities-in-the-legend-of-zelda-tears-of-the-kingdom/
