# 《王国之泪》玩法 Notes 第四批审阅计划

状态为已批准并实施。Z158–Z257 共 100 项，均对应现有的 `zelda-totk` 词条。前 157 项已补充的玩法 Notes 不在本批。上一批见[第三批审阅计划](TOTK_GAMEPLAY_NOTES_BATCH_03_PLAN.md)。

本批优先选游戏中能直接使用的配方、战斗操作、探索技巧和装置用法，再补少量首领打法。首领打法集中在最后一组，包含战斗机制提示。文案依据任天堂指南、游戏内说明及攻略资料整理，尚未在游戏中逐项实测。

已将批准的文案另起一段追加到现有 YAML 的 `notes`，并附上来源。共有 16 处来源沿用了同一条 Notes 已有的链接。

## 食材、料理与效果

Z158–Z180，共 23 项。

| 编号 | 稳定 ID                                                           | 拟追加的 Notes 原文                                                                                                | 来源                              |
| :--- | :---------------------------------------------------------------- | :----------------------------------------------------------------------------------------------------------------- | :-------------------------------- |
| Z158 | [wheat-food](../entries/wheat-food.yml)                           | 把 Tabantha Wheat 和 Rock Salt 投进点燃的烹饪锅，可以做 Wheat Bread。Tabantha 是这里的小麦产地名。                 | [BREAD][BREAD]                    |
| Z159 | [risotto-cooking](../entries/risotto-cooking.yml)                 | 把 Hylian Shroom、Hylian Rice、Goat Butter 和 Rock Salt 一起下锅，可做 Mushroom Risotto。只用蘑菇和米会得到饭团。  | [RISOTTO][RISOTTO]                |
| Z160 | [hasty-general](../entries/hasty-general.yml)                     | Hasty Elixir 的 Hasty 对应移动速度提升。准备赶路时，可以用 Hightail Lizard 加怪物素材做一瓶。                      | [HASTY][HASTY]                    |
| Z161 | [speed-up-zelda](../entries/speed-up-zelda.yml)                   | 准备跑一大段路时，可以先喝 Hasty Elixir 获得 Speed Up。喝之前先确定路线，把持续时间留给赶路。                      | [HASTY][HASTY]                    |
| Z162 | [electro-cooking](../entries/electro-cooking.yml)                 | 料理或药剂名前的 Electro 提示抗电效果。用 Electric Darner 配怪物素材，可以做 Electro Elixir。                      | [ELECTRO][ELECTRO]                |
| Z163 | [shock-resistance-combat](../entries/shock-resistance-combat.yml) | 预计会遇到电属性敌人时，可以先喝 Electro Elixir。这里的 shock resistance 指降低电击的影响。                        | [ELECTRO][ELECTRO]                |
| Z164 | [elixir-cooking](../entries/elixir-cooking.yml)                   | 想做药剂时，可以用一只带效果的小动物配怪物素材。比如 Sticky Lizard 加怪物素材会得到 Sticky Elixir。                | [STICKY][STICKY]                  |
| Z165 | [slip-resistance-zelda](../entries/slip-resistance-zelda.yml)     | 雨天需要尝试攀爬时，可先喝 Sticky Elixir 减少滑落。记住 Slip Resistance 对应在湿滑表面上的攀爬效果。               | [STICKY][STICKY]                  |
| Z166 | [tough-general](../entries/tough-general.yml)                     | 药剂名 Tough Elixir 中的 Tough 对应防御提升。可以用 Rugged Rhino Beetle 加怪物素材来做。                           | [TOUGH][TOUGH]                    |
| Z167 | [defense-up-zelda](../entries/defense-up-zelda.yml)               | 要打容易受伤的一场战斗时，可以先喝 Tough Elixir 获得暂时的防御提升。Defense Up 对应防御数值的提升。                | [TOUGH][TOUGH]                    |
| Z168 | [banana-food](../entries/banana-food.yml)                         | 用 Mighty Bananas、Tabantha Wheat 和 Rock Salt 下锅，可做 Mighty Wheat Bread。Mighty 在菜名里提示攻击力提升。      | [BREAD][BREAD] · [BANANA][BANANA] |
| Z169 | [attack-up-zelda](../entries/attack-up-zelda.yml)                 | 想在战斗前提升攻击力，可以用 Mighty Bananas 做料理。Attack Up 记成暂时提高攻击力的效果。                           | [BANANA][BANANA]                  |
| Z170 | [hearty-general](../entries/hearty-general.yml)                   | Hearty Truffle 做进料理后，会回满红心并暂时增加最大红心数。看到 Hearty 时，可以用这个物品回忆游戏中的效果。        | [HEARTY][HEARTY]                  |
| Z171 | [truffle-food](../entries/truffle-food.yml)                       | 这里的 truffle 指食材松露。游戏中的 Hearty Truffle 可以做成回满红心的料理。                                        | [HEARTY][HEARTY]                  |
| Z172 | [endure-general](../entries/endure-general.yml)                   | 准备应对一段较难坚持下来的行程时，可以带 Endura Carrot 料理。把 endure 的「坚持、撑住」和多出来的精力联想起来。    | [ENDURA][ENDURA]                  |
| Z173 | [spicy-general](../entries/spicy-general.yml)                     | 看到 Spicy Sautéed Peppers 时，可以从 Spicy 认出辣味。这道菜另有耐寒效果，适合在寒冷地带使用。                     | [N1][N1]                          |
| Z174 | [steam-cooking](../entries/steam-cooking.yml)                     | 任天堂给出的蒸蘑菇例子是 Energizing Steamed Mushrooms。用 Stamella Shroom 和 Stambulb 可做这道回复精力和红心的菜。 | [N1][N1]                          |
| Z175 | [ingredient-cooking](../entries/ingredient-cooking.yml)           | 看 Energizing Steamed Mushrooms 的配方时，Stamella Shroom 和 Stambulb 是 ingredients，做好的蒸蘑菇是成品。         | [N1][N1]                          |
| Z176 | [cook-cooking](../entries/cook-cooking.yml)                       | 背包里有生肉或苹果，附近也有可用的锅时，可以先把食材做熟再出发。cook 在这里指把原料烹制成料理。                    | [N1][N1]                          |
| Z177 | [meal-cooking](../entries/meal-cooking.yml)                       | 开始长途探索前，可以在 Food 栏检查准备好的 meals。优先挑能应对接下来要去的环境的成品。                             | [N1][N1]                          |
| Z178 | [saute-cooking](../entries/saute-cooking.yml)                     | Fried Wild Greens 的游戏说明用 sauté 描述烹制野菜。用 Hyrule Herb 下锅一次，就能把这个动词和菜名一起记住。         | [GREENS][GREENS]                  |
| Z179 | [roast-food](../entries/roast-food.yml)                           | 手上有 Hearty Salmon 时，可以用火烤成 Roasted Hearty Salmon。这里 roasted 描述火烤的处理方式。                     | [ROAST][ROAST]                    |
| Z180 | [salmon-food](../entries/salmon-food.yml)                         | 游戏里带 Hearty 的鲑鱼可以入锅做增加最大红心数的料理。想保留这个效果时，把它作为烹饪食材使用。                     | [SALMON][SALMON]                  |

## 战斗、装备与怪物

Z181–Z204，共 24 项。

| 编号 | 稳定 ID                                                       | 拟追加的 Notes 原文                                                                                          | 来源                      |
| :--- | :------------------------------------------------------------ | :----------------------------------------------------------------------------------------------------------- | :------------------------ |
| Z181 | [bomb-weapon](../entries/bomb-weapon.yml)                     | 遇到聚在一起的敌人，可以用 Bomb Flower 造成范围爆炸。游戏里可以把它扔出去，也可以附在箭上。                  | [N1][N1]                  |
| Z182 | [aim-general](../entries/aim-general.yml)                     | 从高处跃下再拉开弓，可以利用时间放慢来瞄准小目标。瞄准时留意落地位置。                                       | [N3][N3]                  |
| Z183 | [crouch-general](../entries/crouch-general.yml)               | 想骑上野马时，可以蹲低并从后方慢慢接近。靠得够近再上马。                                                     | [N3][N3] · [HORSE][HORSE] |
| Z184 | [sneaky-general](../entries/sneaky-general.yml)               | 想避开敌人的视线，可以用 Puffshroom 制造孢子云，再绕到侧面或背后。这个场景可以和 sneaky 的隐蔽行动联系起来。 | [N1][N1]                  |
| Z185 | [throw-general](../entries/throw-general.yml)                 | 材料可以直接扔向目标。想用 Muddle Bud 打乱首领波克布林的队伍时，就可以这样做。                               | [N3][N3]                  |
| Z186 | [attack-power-combat](../entries/attack-power-combat.yml)     | 在材料栏找适合附到武器上的东西时，可以用 Fuse Attack Power 排序。先按这项找到候选，再看材料的额外用途。      | [N1][N1]                  |
| Z187 | [damage-combat](../entries/damage-combat.yml)                 | 想为武器增加伤害时，可以试着附上怪物的角。附加后的攻击力和能用多久要分别考虑。                               | [N1][N1]                  |
| Z188 | [defense-combat](../entries/defense-combat.yml)               | 准备正面打难缠的敌人前，可以看看护甲是否适合升级。大精灵可以强化符合升级条件的防具。                         | [N1][N1]                  |
| Z189 | [equip-general](../entries/equip-general.yml)                 | 准备换成耐用的盾时，到装备栏选中盾牌并装备。Hylian Shield 的物品说明特别强调防御能力和耐久。                 | [HSHIELD][HSHIELD]        |
| Z190 | [dodge-general](../entries/dodge-general.yml)                 | 敌人的攻击快要落下时，可以侧跳或后空翻避开。时机合适时还有反击机会。                                         | [N3][N3]                  |
| Z191 | [armored-combat](../entries/armored-combat.yml)               | 遇到披着岩石外壳的 Rock Like，可以先用锤类武器打碎外壳，再找机会打露出的弱点。                               | [ARMOR][ARMOR]            |
| Z192 | [undead-combat](../entries/undead-combat.yml)                 | 夜间遇到骨架形态的 Stalkoblin，打散身体后再打头骨。把头部处理掉可以避免它重新拼起骨架。                      | [STAL][STAL]              |
| Z193 | [critical-hit-combat](../entries/critical-hit-combat.yml)     | 试着用箭瞄准普通西诺克斯的独眼。这个位置比随便射身体更值得瞄准，命中还能制造停顿。                           | [HINOX][HINOX]            |
| Z194 | [melee-combat](../entries/melee-combat.yml)                   | 吉波得被火或雷打得外壳发白时，再上前做 melee attacks。melee 指贴近敌人的近战。                               | [GIBDO][GIBDO]            |
| Z195 | [sword-weapon](../entries/sword-weapon.yml)                   | 在初始空岛的伊恩伊萨神庙里，可以利用余料建造能力将巨石接到剑上，再用它砸开挡路的岩壁。                       | [N1][N1]                  |
| Z196 | [club-weapon](../entries/club-weapon.yml)                     | 看到 Gloom Club 时留意它的附带效果。物品说明提醒这件棍棒会以瘴气侵蚀持有者。                                 | [CLUB][CLUB]              |
| Z197 | [boomerang-weapon](../entries/boomerang-weapon.yml)           | 把普通 Boomerang 投出去以后，留意它回来的方向，准备接住。boomerang 的回旋特点在这里可以直接看到。            | [BOOM][BOOM]              |
| Z198 | [spear-weapon](../entries/spear-weapon.yml)                   | 想用较长的武器从稍远处戳击时，可以试试长枪。游戏里的 spear 对应带长柄、用尖端刺击的装备。                    | [SPEAR][SPEAR]            |
| Z199 | [wield-story](../entries/wield-story.yml)                     | 观察队长魔像手上挥舞的武器时，可以把 wield 记成「持用武器」。同一种敌人手上的装备也可能经过 Fuse 强化。      | [CAPTAIN][CAPTAIN]        |
| Z200 | [summon-general](../entries/summon-general.yml)               | 遇到 Fire Wizzrobe 时，除了它丢出的火球，也要留意它召来的火属性怪物。这里 summon 指召来其他怪物。            | [WIZZ][WIZZ]              |
| Z201 | [flame-general](../entries/flame-general.yml)                 | 普通吉波得对火有弱点。用带火焰的攻击让它的外壳变白，再考虑进一步追击。                                       | [GIBDO][GIBDO]            |
| Z202 | [frost-general](../entries/frost-general.yml)                 | 想用冷气让敌人减慢时，可以试用 Frost Emitter。把 frost 和装置喷出的寒气联系起来。                            | [FROST][FROST]            |
| Z203 | [travelers-sword-zelda](../entries/travelers-sword-zelda.yml) | 手边只有 Traveler's Sword 这类基础武器时，也可以用 Fuse 给它接上材料，根据眼前的用途增加伤害或获得其他效果。 | [TRAV][TRAV] · [N1][N1]   |
| Z204 | [drop-general](../entries/drop-general.yml)                   | 复习 drop 的游戏义时，可以看海拉鲁图鉴。它会告诉你某只怪物被击败后会掉落什么材料。                           | [N3][N3]                  |

## 探索与界面

Z205–Z228，共 24 项。

| 编号 | 稳定 ID                                                             | 拟追加的 Notes 原文                                                                                          | 来源                |
| :--- | :------------------------------------------------------------------ | :----------------------------------------------------------------------------------------------------------- | :------------------ |
| Z205 | [inventory-ui](../entries/inventory-ui.yml)                         | 要给武器、盾或弓多留一个栏位时，可以带着 Korok Seeds 找伯库林。这里的 inventory 指玩家带着的物品集合。       | [N1][N1] · [N3][N3] |
| Z206 | [objective-ui](../entries/objective-ui.yml)                         | 停玩一阵后回来，可以先看 Adventure Log 里当前任务的目的地，确认下一步要完成的 objective。                    | [N2][N2]            |
| Z207 | [destination-ui](../entries/destination-ui.yml)                     | 选好任务后，打开地图找对应标记。destination 指要去的地方，走到那里后再看下一步目标。                         | [N1][N1] · [N2][N2] |
| Z208 | [album-ui](../entries/album-ui.yml)                                 | 用 Switch 的截图键记下需要回看的线索，可以在主机 HOME 菜单的 Album 找回那张截图。                            | [N1][N1]            |
| Z209 | [coordinates-ui](../entries/coordinates-ui.yml)                     | 用攻略找地点时，可以把地图坐标的三个数依次对照。任天堂在介绍伯库林的早期位置时，也给出了三维坐标。           | [N1][N1]            |
| Z210 | [detour-general](../entries/detour-general.yml)                     | 地图上有主目标时，也可以中途绕去附近看起来值得探索的地方。绕行前留意主目标的标记，之后更容易回到原路线。     | [N2][N2]            |
| Z211 | [chasm-terrain](../entries/chasm-terrain.yml)                       | 找通往地底的入口时，留意地表的 Chasm。这类大裂口连接地表和地底，入口周围往往有瘴气。                         | [CHASM][CHASM]      |
| Z212 | [surface-terrain](../entries/surface-terrain.yml)                   | 地底找破魔之根时，可切到地表图层看相同位置有没有发现过神庙。surface 指地表这一层。                           | [N4][N4]            |
| Z213 | [depths-terrain](../entries/depths-terrain.yml)                     | 从地表地图找到神庙后，可以切到地底图层看正下方。这里的 Depths 是地下区域的名称。                             | [N4][N4]            |
| Z214 | [sky-island-zelda](../entries/sky-island-zelda.yml)                 | 在空岛上探索时，可以留意外形像胶囊机的装置制造机。想在之后再来补给，可以先记下它在地图上的位置。             | [N3][N3]            |
| Z215 | [ceiling-architecture](../entries/ceiling-architecture.yml)         | 用通天术找上行路线时，先看头顶是否有能穿过的天花板或岩层。通天术会把林克直接送到它的另一侧。                 | [N1][N1]            |
| Z216 | [cliff-terrain](../entries/cliff-terrain.yml)                       | 初始空岛上遇到结冰、爬不上去的峭壁时，可以找没结冰的区域，或利用附近的树做出可通过的路线。                   | [N1][N1]            |
| Z217 | [climb-general](../entries/climb-general.yml)                       | 想攀上湿滑的壁面时，可以用 Sticky Elixir 减少滑落。尝试前也可以先找相对平缓的路线。                          | [STICKY][STICKY]    |
| Z218 | [free-fall-flight](../entries/free-fall-flight.yml)                 | 从空中下落时，如果暂时只想标记目标，可以在下落中打开望远镜放一个图钉。继续下降时还是要留意怎么着陆。         | [N3][N3]            |
| Z219 | [landing-general](../entries/landing-general.yml)                   | 滑翔时一直消耗精力。发现精力不够飞到原定目的地时，可以换一个较近的着陆点。                                   | [N3][N3]            |
| Z220 | [waterfall-terrain](../entries/waterfall-terrain.yml)               | 穿着卓拉铠甲遇到瀑布时，可以往瀑布脚下游，利用铠甲沿水流往上。这个场景能直观记住 waterfall。                 | [ZORA][ZORA]        |
| Z221 | [rupee-game](../entries/rupee-game.yml)                             | 想换些卢比时，可以打碎矿床，再把得到的琥珀等宝石卖到店里。准备一把能敲矿的武器会更方便。                     | [N1][N1]            |
| Z222 | [mine-architecture](../entries/mine-architecture.yml)               | 在地底矿区找到可交易的 Forge Construct 后，支付左纳尼乌姆（Zonaite），换取能源结晶（Crystallized Charges）。 | [N3][N3]            |
| Z223 | [refinery-architecture](../entries/refinery-architecture.yml)       | 能源结晶攒够以后，可以去地图上标作 Crystal Refinery 的设施扩充随身电池。把这个词和加工材料的地点联系起来。   | [N3][N3]            |
| Z224 | [josha-zelda](../entries/josha-zelda.yml)                           | 想继续了解地底时，到监视堡垒找乔舒亚。官方攻略把 Camera Work in the Depths 和后续地底调查都与她联系起来。    | [N1][N1] · [N3][N3] |
| Z225 | [purah-zelda](../entries/purah-zelda.yml)                           | 在监视堡垒先找普尔亚推进取得滑翔帆的主线。拿到滑翔帆后，还可以再次去找她了解四地区的异变。                   | [N1][N1]            |
| Z226 | [regional-phenomena-zelda](../entries/regional-phenomena-zelda.yml) | 接到 Regional Phenomena 后，可以从地图上的四个目标中挑一个先去。官方入门指南建议新手可以先往西北走去利特村。 | [N1][N1]            |
| Z227 | [temple-of-time-zelda](../entries/temple-of-time-zelda.yml)         | 在初始空岛上的时之神殿附近，可以把经过的空岛跑道当作路线线索。任天堂的入门路线示范了用 Wing 飞到这座神殿。   | [N1][N1]            |
| Z228 | [light-of-blessing-zelda](../entries/light-of-blessing-zelda.yml)   | 神庙通关后获得的 Light of Blessing 可以攒起来。集齐四个后，可以在女神像处换心之容器或精力容器。              | [BLESS][BLESS]      |

## 装置与组装

Z229–Z252，共 24 项。

| 编号 | 稳定 ID                                                         | 拟追加的 Notes 原文                                                                                       | 来源                |
| :--- | :-------------------------------------------------------------- | :-------------------------------------------------------------------------------------------------------- | :------------------ |
| Z229 | [fan-engineering](../entries/fan-engineering.yml)               | 需要让组装物前进时，可以用 Fan 提供持续推力。装好后先确认它的气流会把载具推向想走的方向。                 | [FAN][FAN]          |
| Z230 | [spring-mechanical](../entries/spring-mechanical.yml)           | 想把物件弹出去，可以让它正对 Spring 的伸出方向。启动后，弹簧会先压缩再伸开。                              | [SPRING][SPRING]    |
| Z231 | [stake-engineering](../entries/stake-engineering.yml)           | 要在墙面临时做一个落脚点，可以把 Stake 插进墙里，让它固定住。                                             | [STAKE][STAKE]      |
| Z232 | [stabilizer-engineering](../entries/stabilizer-engineering.yml) | 搭出来的结构容易倾倒时，可以试着接上 Stabilizer。装置启动后会竖直立起。                                   | [STAB][STAB]        |
| Z233 | [cannon-engineering](../entries/cannon-engineering.yml)         | 用 Cannon 攻击目标时，先调整炮口角度再启动。炮弹会间隔射出，命中后爆炸。                                  | [CANNON][CANNON]    |
| Z234 | [rocket-engineering](../entries/rocket-engineering.yml)         | 需要一段短而强的推力时，可以用 Rocket。它燃烧得快，适合短时发力。                                         | [ROCKET][ROCKET]    |
| Z235 | [hydrant-engineering](../entries/hydrant-engineering.yml)       | 需要连续喷水时，把 Hydrant 的出水口朝向目标，再敲一下启动。                                               | [HYDRANT][HYDRANT]  |
| Z236 | [balloon-engineering](../entries/balloon-engineering.yml)       | 想让 Balloon 上升，可以在气囊开口下方布置热源。热空气进入气囊后会带它向上。                               | [BALLOON][BALLOON]  |
| Z237 | [cart-engineering](../entries/cart-engineering.yml)             | 在较平坦的地面搬东西时，可以用 Cart 做移动底座。给它一个动力来源，让平台开始移动。                        | [CART][CART]        |
| Z238 | [mirror-general](../entries/mirror-general.yml)                 | 要把光线引向别处，可以转动 Mirror 直到光束照向目标。这里的镜子能把现有光线反射出去。                      | [MIRROR][MIRROR]    |
| Z239 | [wing-engineering](../entries/wing-engineering.yml)             | 用 Wing 飞往时之神殿时，可以先把翼放进跑道的凹槽，再趁它滑动时登上去。                                    | [N1][N1]            |
| Z240 | [runway-flight](../entries/runway-flight.yml)                   | 初始空岛上想让 Wing 平稳起步时，找带凹槽的 runway。让翼沿凹槽滑出，比直接在平地上摆放更容易起飞。         | [N1][N1]            |
| Z241 | [propulsion-engineering](../entries/propulsion-engineering.yml) | 用 Fan 组装载具时，留意风带来的推力。propulsion 记成让载具持续向前运动的动力作用。                        | [FAN][FAN]          |
| Z242 | [rotate-general](../entries/rotate-general.yml)                 | 用究极手拿起零件后，按住 R，再用方向键转动它。角度调对之后再粘到主体上。                                  | [N1][N1]            |
| Z243 | [wiggle-general](../entries/wiggle-general.yml)                 | 用究极手抓住粘好的部件后，左右来回晃动右摇杆就可以拆开。这里的 wiggle 指快速来回小幅晃动。                | [N1][N1]            |
| Z244 | [assemble-general](../entries/assemble-general.yml)             | 遇到需要跨越缺口的机关时，可以用究极手把几块木板接成一块长板，再放到缺口上。assemble 对应组装零件的过程。 | [N1][N1] · [N2][N2] |
| Z245 | [detach-general](../entries/detach-general.yml)                 | 如果某个零件装错了位置，可以先用究极手把它从主体上拆下来，再调整后重新安装。                              | [N1][N1]            |
| Z246 | [destroy-general](../entries/destroy-general.yml)               | 随身袋里的 Destroy fused material 会移除附加物并消耗这份材料。处理贵重材料前先确认是否值得。              | [N3][N3]            |
| Z247 | [dispense-general](../entries/dispense-general.yml)             | 使用左纳乌装置制造机时，投入材料后，机器会发放装置胶囊。这里的 dispense 指机器按操作发放物品。            | [N3][N3]            |
| Z248 | [sort-general](../entries/sort-general.yml)                     | 材料太多、找不到想要的附加物时，可以按 Y 切换排序。查武器附加材料时，可试试按 Fuse Attack Power 排。      | [N1][N1]            |
| Z249 | [device-engineering](../entries/device-engineering.yml)         | 把有不同用途的左纳乌装置接到同一结构上时，可以先分别试运行。确认方向和用途后再把它们一起启动。            | [N1][N1] · [N4][N4] |
| Z250 | [activate-general](../entries/activate-general.yml)             | 使用装置前注意是否处于启动状态。组好的载具接上 Steering Stick 后，操作它可以一起启动连接的装置。          | [STEER][STEER]      |
| Z251 | [build-construction](../entries/build-construction.yml)         | 需要跨越缺口时，可以用附近的材料造一条过得去的路。任天堂的探索建议也把搭桥作为解决地形问题的一种方法。    | [N2][N2]            |
| Z252 | [steer-general](../entries/steer-general.yml)                   | 装好车后，可用 Steering Stick 控制行驶方向。steer 对应转向或掌控方向的动作。                              | [STEER][STEER]      |

## 首领打法

Z253–Z257，共 5 项。

| 编号 | 稳定 ID                                                         | 拟追加的 Notes 原文                                                                                  | 来源                        |
| :--- | :-------------------------------------------------------------- | :--------------------------------------------------------------------------------------------------- | :-------------------------- |
| Z253 | [colgera-zelda](../entries/colgera-zelda.yml)                   | 在空中找急冻盖拉身上的圆形冰层。可以俯冲撞破冰层，对准露出的弱点继续攻击。                           | [BOSS][BOSS]                |
| Z254 | [marbled-gohma-zelda](../entries/marbled-gohma-zelda.yml)       | 巨砾哥马站在地面时，用阿沅的冲撞打断两条腿。它趴下后，爬上身体打上方露出的眼睛。                     | [BOSS][BOSS]                |
| Z255 | [mucktorok-zelda](../entries/mucktorok-zelda.yml)               | 先用水冲掉八爪怪章身上的污泥。看到小个体露出来，就追上去攻击。                                       | [BOSS][BOSS]                |
| Z256 | [queen-gibdo-zelda](../entries/queen-gibdo-zelda.yml)           | 用露珠的雷击让吉波得女王变白，再趁它虚弱时攻击。出现虫巢后，等紫色核心亮起，再用露珠的雷击破坏虫巢。 | [BOSS][BOSS] · [HIVE][HIVE] |
| Z257 | [seized-construct-zelda](../entries/seized-construct-zelda.yml) | 驾驶米涅鲁的魔像，让被夺之魔像失去平衡，再连打把它推向场边带电的围栏。撞到围栏是这个打法的关键。     | [BOSS][BOSS]                |

## 来源

- **N1** [任天堂《王国之泪》入门指南][N1]
- **N2** [任天堂 · 12 条无剧透入门技巧][N2]
- **N3** [任天堂 · 地表探险技巧][N3]
- **N4** [任天堂 · 12 条进阶技巧][N4]
- **GREENS** [Fried Wild Greens（Zelda Dungeon Wiki）][GREENS]
- **ENDURA** [Endura Carrot（Kiranico 游戏内说明）][ENDURA]
- **WIZZ** [Fire Wizzrobe（Kiranico 游戏内说明）][WIZZ]
- **GIBDO** [Gibdo（Kiranico 游戏内说明）][GIBDO]
- **HSHIELD** [Hylian Shield（Kiranico 游戏内说明）][HSHIELD]
- **BREAD** [Wheat Bread（Zelda Dungeon Wiki）][BREAD]
- **RISOTTO** [Mushroom Risotto（Zelda Dungeon Wiki）][RISOTTO]
- **HASTY** [Hasty Elixir（Zelda Dungeon Wiki）][HASTY]
- **ELECTRO** [Electro Elixir（Zelda Dungeon Wiki）][ELECTRO]
- **STICKY** [Sticky Elixir（Zelda Dungeon Wiki）][STICKY]
- **TOUGH** [Tough Elixir（Zelda Dungeon Wiki）][TOUGH]
- **ROAST** [Roasted Hearty Salmon（Zelda Dungeon Wiki）][ROAST]
- **ARMOR** [Rock Like（Zelda Dungeon Wiki）][ARMOR]
- **HINOX** [Hinox · Tears of the Kingdom（Zelda Dungeon Wiki）][HINOX]
- **CHASM** [Chasm（Zelda Dungeon Wiki）][CHASM]
- **BLESS** [Light of Blessing（Zelda Dungeon Wiki）][BLESS]
- **BANANA** [Mighty Bananas（Kiranico 游戏内说明）][BANANA]
- **HEARTY** [Hearty Truffle（Kiranico 游戏内说明）][HEARTY]
- **SALMON** [Hearty Salmon（Kiranico 游戏内说明）][SALMON]
- **CLUB** [Gloom Club（Kiranico 游戏内说明）][CLUB]
- **BOOM** [Boomerang（Kiranico 游戏内说明）][BOOM]
- **SPEAR** [Traveler's Spear（Kiranico 游戏内说明）][SPEAR]
- **CAPTAIN** [Captain Construct I（Kiranico 游戏内说明）][CAPTAIN]
- **FROST** [Frost Emitter（Kiranico 游戏内说明）][FROST]
- **TRAV** [Traveler's Sword（Kiranico 游戏内说明）][TRAV]
- **ZORA** [Zora Armor（Kiranico 游戏内说明）][ZORA]
- **STEER** [Steering Stick（Kiranico 游戏内说明）][STEER]
- **FAN** [Fan（Kiranico 游戏内说明）][FAN]
- **SPRING** [Spring（Kiranico 游戏内说明）][SPRING]
- **STAKE** [Stake（Kiranico 游戏内说明）][STAKE]
- **STAB** [Stabilizer（Kiranico 游戏内说明）][STAB]
- **CANNON** [Cannon（Kiranico 游戏内说明）][CANNON]
- **ROCKET** [Rocket（Kiranico 游戏内说明）][ROCKET]
- **HYDRANT** [Hydrant（Kiranico 游戏内说明）][HYDRANT]
- **BALLOON** [Balloon（Kiranico 游戏内说明）][BALLOON]
- **CART** [Cart（Kiranico 游戏内说明）][CART]
- **MIRROR** [Mirror（Kiranico 游戏内说明）][MIRROR]
- **STAL** [Stalkoblin 游戏图鉴与打法（Gamer Guides）][STAL]
- **HORSE** [Zelda Tears of the Kingdom - How to Get a Horse（PowerPyx）][HORSE]
- **BOSS** [TotK Temple Bosses（QuestFern）][BOSS]
- **HIVE** [Lightning Temple · Gerudo regional phenomenon（Quest Compendium）][HIVE]

## 实施核对

Go 测试、`go vet`、词库验证和 `git diff --check` 均通过。两次构建生成的 TSV 字节一致。对比全部 1,833 条导出记录，确认只有获批的 100 条 Notes 发生变化。实际 Anki 导入及显示尚未验证。

[N1]: https://www.nintendo.com/jp/zelda/totk/guide/en/index.html
[N2]: https://www.nintendo.com/en-gb/News/2023/May/12-spoiler-free-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventure-2385024.html
[N3]: https://www.nintendo.com/en-gb/News/2023/July/More-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventures--2411783.html
[N4]: https://www.nintendo.com/en-gb/News/2023/August/12-advanced-tips-for-The-Legend-of-Zelda-Tears-of-the-Kingdom-players--2428580.html
[GREENS]: https://www.zeldadungeon.net/wiki/Fried_Wild_Greens
[ENDURA]: https://zelda.kiranico.com/totk/data/materials/Item_PlantGet_Q
[WIZZ]: https://zelda.kiranico.com/totk/data/enemies/Enemy_Wizzrobe_Fire
[GIBDO]: https://zelda.kiranico.com/totk/data/enemies/Enemy_Zombie_Junior
[HSHIELD]: https://zelda.kiranico.com/totk/data/shields/Weapon_Shield_030
[BREAD]: https://www.zeldadungeon.net/wiki/Wheat_Bread
[RISOTTO]: https://www.zeldadungeon.net/wiki/Mushroom_Risotto
[HASTY]: https://www.zeldadungeon.net/wiki/Hasty_Elixir
[ELECTRO]: https://www.zeldadungeon.net/wiki/Electro_Elixir
[STICKY]: https://www.zeldadungeon.net/wiki/Sticky_Elixir
[TOUGH]: https://www.zeldadungeon.net/wiki/Tough_Elixir
[ROAST]: https://www.zeldadungeon.net/wiki/Roasted_Hearty_Salmon
[ARMOR]: https://www.zeldadungeon.net/wiki/Rock_Like
[HINOX]: https://www.zeldadungeon.net/wiki/Hinox#Tears_of_the_Kingdom
[CHASM]: https://www.zeldadungeon.net/wiki/Chasm
[BLESS]: https://www.zeldadungeon.net/wiki/Light_of_Blessing
[BANANA]: https://zelda.kiranico.com/totk/data/materials/Item_Fruit_H
[HEARTY]: https://zelda.kiranico.com/totk/data/materials/Item_Mushroom_F
[SALMON]: https://zelda.kiranico.com/totk/data/materials/Item_FishGet_I
[CLUB]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Lsword_166
[BOOM]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Sword_051
[SPEAR]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Spear_001
[CAPTAIN]: https://zelda.kiranico.com/totk/data/enemies/Enemy_Zonau_Golem_Junior
[FROST]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_SnowMachine_A_01
[TRAV]: https://zelda.kiranico.com/totk/data/weapons/Weapon_Sword_106
[ZORA]: https://zelda.kiranico.com/totk/data/armors/Armor_006_Upper
[STEER]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_ControlStick_A_01
[FAN]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_WindGenerator_A_01
[SPRING]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_SpringPiston_A_01
[STAKE]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_Pile_A_01
[STAB]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_TiltingDoll_A_01
[CANNON]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_Cannon_A_01
[ROCKET]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_Rocket_A_01
[HYDRANT]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_WaterPump_A_01
[BALLOON]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_BalloonEnvelope_A_01
[CART]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_Cart_A_01
[MIRROR]: https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_LightMirror_A_01
[STAL]: https://www.gamerguides.com/the-legend-of-zelda-tears-of-the-kingdom/database/enemies/monsters/stalkoblin
[HORSE]: https://www.powerpyx.com/zelda-tears-of-the-kingdom-how-to-get-a-horse/
[BOSS]: https://questfern.com/totk/bosses/temple-bosses/
[HIVE]: https://questcompendium.com/guides/the-legend-of-zelda-tears-of-the-kingdom/lightning-temple-gerudo-regional-phenomenon/
