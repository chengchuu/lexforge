# 空缺 Example 第二批审阅计划

状态为已批准并实施。规划时剩余 240 条空缺。本轮补充了 69 条通用词与术语和 30 条游戏名称与专门用语，共 99 条（E169–E267）。[第一批计划与实施结果](MISSING_EXAMPLES_REVIEW_PLAN.md)

## 范围与选择

规划时全库有 1,968 条词条，其中 1,728 条已有 Example。240 条空缺均为英文，均省略了 `example` 字段。对照当时的 Word、Meaning、Context 与 Notes，优先选能体现义项或常见搭配的短句。游戏词优先选界面位置、装备功能、路线辨认和容易混淆的效果。已有完整 Notes 的条目仍可保留空白。

普通例句是新写的学习句。游戏句中的机制和地点依据现有 Notes 或下列可核对的出处。复用栏记录同一义项的稳定 ID，可作自然词形变化。无需为复用添加额外词，也无需同步给复用词补例句。例句适合作为完整句朗读。

## 分批审批

已按编号批准全部 99 项。每项仅新增表中所列的 `example` 值。

| 场景 | 编号 | 数量 |
| --- | --- | ---: |
| 日常、人物与叙事 | E169–E191 | 23 |
| 地形、建筑与照明 | E192–E206 | 15 |
| 衣物、食材与器物 | E207–E219 | 13 |
| 装备、防护与技术术语 | E220–E237 | 18 |
| 游戏界面、探索与交易 | E238–E252 | 15 |
| 游戏装备、装置与效果 | E253–E267 | 15 |

### 日常、人物与叙事

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 理由 |
| --- | --- | --- | --- | --- | --- |
| E169 | [blessing](../entries/blessing-general.yml)（`blessing-general`） | 祝福；被视为有益或带来幸福的事物。 | The king gave them his blessing before they left. | king [`king-general`](../entries/king-general.yml) | 用 give someone one's blessing 体现祝福或赞许。 |
| E170 | [sage](../entries/sage-general.yml)（`sage-general`） | 贤者；富有智慧的人。 | The prince asked a sage for advice. | prince [`prince-general`](../entries/prince-general.yml) | 用请教场景体现智慧之人。 |
| E171 | [prince](../entries/prince-general.yml)（`prince-general`） | 王子 | The prince grew up in a castle. | castle [`castle-architecture`](../entries/castle-architecture.yml) | 用成长地点呈现身份。 |
| E172 | [princess](../entries/princess-general.yml)（`princess-general`） | 公主 | The princess left the castle before dawn. | castle [`castle-architecture`](../entries/castle-architecture.yml) | 体现公主身份，保留短句。 |
| E173 | [king](../entries/king-general.yml)（`king-general`） | 国王 | The king invited the travelers to the castle. | traveler [`traveler-general`](../entries/traveler-general.yml)、castle [`castle-architecture`](../entries/castle-architecture.yml) | 用邀请的动作写出统治者身份。 |
| E174 | [queen](../entries/queen-general.yml)（`queen-general`） | 王后、女王 | The queen welcomed the prince at the gate. | prince [`prince-general`](../entries/prince-general.yml)、gate [`gate-architecture`](../entries/gate-architecture.yml) | 用王室接待场景带出词义。 |
| E175 | [champion](../entries/champion-general.yml)（`champion-general`） | 英杰、冠军 | She trained for years to become an archery champion. | archery [`archery-combat`](../entries/archery-combat.yml) | 练习可迁移的冠军义。 |
| E176 | [hero](../entries/hero-general.yml)（`hero-general`） | 英雄 | The villagers called the traveler a hero. | traveler [`traveler-general`](../entries/traveler-general.yml) | 通过人物评价体现英雄义。 |
| E177 | [guardian](../entries/guardian-general.yml)（`guardian-general`） | 守护者 | The knight was the guardian of the shrine. | knight [`knight-general`](../entries/knight-general.yml)、shrine [`shrine-architecture`](../entries/shrine-architecture.yml) | 用受保护地点说明守护者的职责。 |
| E178 | [knight](../entries/knight-general.yml)（`knight-general`） | 骑士。 | A knight in armor stood at the castle gate. | armor [`armor-equipment`](../entries/armor-equipment.yml)、castle [`castle-architecture`](../entries/castle-architecture.yml)、gate [`gate-architecture`](../entries/gate-architecture.yml) | 用穿戴和守卫场景说明骑士。 |
| E179 | [soldier](../entries/soldier-general.yml)（`soldier-general`） | 士兵。 | A soldier stood guard at the gate. | gate [`gate-architecture`](../entries/gate-architecture.yml) | 练习 stand guard at the gate 的常见搭配。 |
| E180 | [warrior](../entries/warrior-general.yml)（`warrior-general`） | 战士 | The warrior raised her shield. | shield [`shield-weapon`](../entries/shield-weapon.yml) | 用战斗动作建立词义。 |
| E181 | [dragon](../entries/dragon-story.yml)（`dragon-story`） | 龙。 | The dragon flew over the valley. | valley [`valley-terrain`](../entries/valley-terrain.yml) | 用叙事画面帮助记忆。 |
| E182 | [spirit](../entries/spirit-story.yml)（`spirit-story`） | 精神；灵魂。 | The story says a spirit guards the old temple. | temple [`temple-architecture`](../entries/temple-architecture.yml)、guard [`guard-combat`](../entries/guard-combat.yml) | 借故事语境明确灵体义。 |
| E183 | [demon](../entries/demon-story.yml)（`demon-story`） | 恶魔；魔鬼。 | The old tale describes a demon that lives in the cave. | cave [`cave-architecture`](../entries/cave-architecture.yml) | 用传说场景体现恶魔义。 |
| E184 | [mighty](../entries/mighty-general.yml)（`mighty-general`） | 强大的 | A mighty dragon guarded the bridge. | dragon [`dragon-story`](../entries/dragon-story.yml)、bridge [`bridge-architecture`](../entries/bridge-architecture.yml) | 让 mighty 修饰强大的生物。 |
| E185 | [sneaky](../entries/sneaky-general.yml)（`sneaky-general`） | 偷偷摸摸的；行动隐蔽的。 | That was a sneaky way to get into the castle. | castle [`castle-architecture`](../entries/castle-architecture.yml) | 用隐蔽进入体现偷偷摸摸的方式。 |
| E186 | [enormous](../entries/enormous-combat.yml)（`enormous-combat`） | 巨大的 | An enormous dragon blocked the entrance. | dragon [`dragon-story`](../entries/dragon-story.yml)、entrance [`entrance-architecture`](../entries/entrance-architecture.yml) | 用大体形和入口作空间对照。 |
| E187 | [colossal](../entries/colossal-combat.yml)（`colossal-combat`） | 极其庞大的 | A colossal statue towered over the village. | statue [`statue-architecture`](../entries/statue-architecture.yml)、village [`village-architecture`](../entries/village-architecture.yml) | 用比例突出比普通 large 更强的语气。 |
| E188 | [civilization](../entries/civilization-general.yml)（`civilization-general`） | 文明 | The ruins are all that remain of an ancient civilization. | ruins [`ruins-architecture`](../entries/ruins-architecture.yml)、ancient [`ancient-general`](../entries/ancient-general.yml) | 用遗迹和文明的关系说明词义。 |
| E189 | [calamity](../entries/calamity-story.yml)（`calamity-story`） | 灾厄、大灾难 | The flood was a calamity for the whole village. | village [`village-architecture`](../entries/village-architecture.yml) | 让词指影响广泛的重大灾难。 |
| E190 | [upheaval](../entries/upheaval-story.yml)（`upheaval-story`） | 剧变；动荡；重大变动。 | The kingdom went through years of upheaval after the war. | kingdom [`kingdom-general`](../entries/kingdom-general.yml) | 用战后长期变化说明剧变或动荡。 |
| E191 | [energize](../entries/energize-general.yml)（`energize-general`） | 使充满活力；补充能量。 | A short walk in the forest always energizes me. | forest [`forest-terrain`](../entries/forest-terrain.yml) | 用活动使人恢复精神的通用义。 |

### 地形、建筑与照明

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 理由 |
| --- | --- | --- | --- | --- | --- |
| E192 | [depths](../entries/depths-terrain.yml)（`depths-terrain`） | 深处；深层区域；常用复数形式。 | We heard a sound from the depths of the cave. | cave [`cave-architecture`](../entries/cave-architecture.yml) | 练习 the depths of 指空间深处。 |
| E193 | [citadel](../entries/citadel-architecture.yml)（`citadel-architecture`） | 城塞、堡垒 | The citadel stands above the village. | village [`village-architecture`](../entries/village-architecture.yml) | 让城塞与地形相连，保留简短结构。 |
| E194 | [fortress](../entries/fortress-architecture.yml)（`fortress-architecture`） | 要塞、堡垒 | The fortress overlooks the river. | river [`river-terrain`](../entries/river-terrain.yml) | 用防御建筑和地理位置体现堡垒义。 |
| E195 | [armory](../entries/armory-architecture.yml)（`armory-architecture`） | 武器库 | The soldiers returned their weapons to the armory. | soldier [`soldier-general`](../entries/soldier-general.yml)、weapon [`weapon-weapon`](../entries/weapon-weapon.yml) | 由归还武器说明场所功能。 |
| E196 | [hideout](../entries/hideout-architecture.yml)（`hideout-architecture`） | 藏身处；秘密据点。 | The cave served as a hideout. | cave [`cave-architecture`](../entries/cave-architecture.yml) | 用 served as 说明地点如何成为藏身处。 |
| E197 | [factory](../entries/factory-architecture.yml)（`factory-architecture`） | 工厂。 | The factory makes wheels for carts. | wheel [`wheel-engineering`](../entries/wheel-engineering.yml)、cart [`cart-engineering`](../entries/cart-engineering.yml) | 用产品体现工厂用途。 |
| E198 | [forge](../entries/forge-architecture.yml)（`forge-architecture`） | 锻造设施 | The blacksmith heated the metal at the forge. | — | 用锻造工序限定名词义。 |
| E199 | [fountain](../entries/fountain-architecture.yml)（`fountain-architecture`） | 喷泉、泉水设施 | We met by the fountain in the village square. | village [`village-architecture`](../entries/village-architecture.yml) | 用可充当地标的喷泉体现名词义。 |
| E200 | [mine](../entries/mine-architecture.yml)（`mine-architecture`） | 矿场 | The entrance to the mine is at the foot of the mountain. | entrance [`entrance-architecture`](../entries/entrance-architecture.yml)、mountain [`mountain-terrain`](../entries/mountain-terrain.yml) | 区分矿场名词和采矿动词。 |
| E201 | [light](../entries/light-engineering.yml)（`light-engineering`） | 光；光源；照明装置。 | Bring a light when you explore the cave. | cave [`cave-architecture`](../entries/cave-architecture.yml) | 用 a light 明确可携带的光源义。 |
| E202 | [lightning](../entries/lightning-terrain.yml)（`lightning-terrain`） | 闪电。 | Lightning struck a tree near the bridge. | tree [`tree-terrain`](../entries/tree-terrain.yml)、bridge [`bridge-architecture`](../entries/bridge-architecture.yml) | 练习 lightning strikes 的搭配。 |
| E203 | [decayed](../entries/decayed-general.yml)（`decayed-general`） | 腐朽的；腐败或衰损的。 | The bridge rested on a pair of decayed wooden posts. | bridge [`bridge-architecture`](../entries/bridge-architecture.yml) | 用木头的腐朽体现义项。 |
| E204 | [geoglyph](../entries/geoglyph-game.yml)（`geoglyph-game`） | 地上绘；通过地表图案或线条形成的大型图像。 | The geoglyph is easier to see from the top of the hill. | hill [`hill-terrain`](../entries/hill-terrain.yml) | 说明地上大图案适合从高处观察。 |
| E205 | [lookout](../entries/lookout-general.yml)（`lookout-general`） | 瞭望；警戒人员；瞭望处。 | Keep a lookout for falling rocks on the trail. | trail [`trail-path`](../entries/trail-path.yml) | 练习持续留意危险的常见搭配。 |
| E206 | [stone](../entries/stone-general.yml)（`stone-general`） | 石头；石料。 | She placed a flat stone beside the entrance. | entrance [`entrance-architecture`](../entries/entrance-architecture.yml) | 用形状和位置说明可数的石头。 |

### 衣物、食材与器物

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 理由 |
| --- | --- | --- | --- | --- | --- |
| E207 | [bandanna](../entries/bandanna-clothing.yml)（`bandanna-clothing`） | 头巾 | She tied a bandanna around her head. | head [`head-general`](../entries/head-general.yml) | 用 around her head 说明头巾戴法。 |
| E208 | [headdress](../entries/headdress-clothing.yml)（`headdress-clothing`） | 头饰 | She wore a feathered headdress during the ceremony. | — | 体现典礼服饰的用途。 |
| E209 | [leggings](../entries/leggings-clothing.yml)（`leggings-clothing`） | 紧身裤、护腿 | She packed a shirt and a pair of leggings. | shirt [`shirt-clothing`](../entries/shirt-clothing.yml) | 练习 a pair of 和日常搭配。 |
| E210 | [tights](../entries/tights-clothing.yml)（`tights-clothing`） | 紧身裤；连裤袜。 | She wore black tights under her skirt. | — | 用衣物层次说明连裤袜义。 |
| E211 | [hand](../entries/hand-general.yml)（`hand-general`） | 手。 | He held the torch in his left hand. | torch [`torch-weapon`](../entries/torch-weapon.yml) | 用持握动作说明手。 |
| E212 | [head](../entries/head-general.yml)（`head-general`） | 头；头部。 | Put the helmet on your head before you ride. | helmet [`helmet-clothing`](../entries/helmet-clothing.yml) | 用身体部位和穿戴搭配。 |
| E213 | [ring](../entries/ring-general.yml)（`ring-general`） | 环；圈；戒指。 | He took off his ring before washing his hands. | hand [`hand-general`](../entries/hand-general.yml) | 句子体现首饰义。 |
| E214 | [jar](../entries/jar-general.yml)（`jar-general`） | 罐；广口瓶。 | We keep the honey in a glass jar. | honey [`honey-food`](../entries/honey-food.yml) | 练习 a glass jar 和盛放物。 |
| E215 | [pot](../entries/pot-general.yml)（`pot-general`） | 锅；罐。 | Bring the water to a boil in a large pot. | water [`water-general`](../entries/water-general.yml) | 体现烹饪容器义。 |
| E216 | [bass](../entries/bass-food.yml)（`bass-food`） | 鲈鱼。 | We grilled the bass and served it with greens. | grill [`grill-cooking`](../entries/grill-cooking.yml)、greens [`greens-food`](../entries/greens-food.yml) | 用烹饪情境区分鲈鱼和低音。 |
| E217 | [frog](../entries/frog-general.yml)（`frog-general`） | 青蛙。 | A frog jumped into the water. | water [`water-general`](../entries/water-general.yml) | 用动作和环境呈现普通动物义。 |
| E218 | [rupee](../entries/rupee-game.yml)（`rupee-game`） | 卢比；本作的货币单位。 | I sold some gems to earn a few rupees. | sell [`sell-general`](../entries/sell-general.yml)、gem [`gem-mineral`](../entries/gem-mineral.yml) | 在既有游戏语境中体现货币用法。 |
| E219 | [pad](../entries/pad-general.yml)（`pad-general`） | 垫；写字用的便笺簿；此处也用于平板装置名称。 | She wrote the recipe on a pad of paper. | recipe [`recipe-cooking`](../entries/recipe-cooking.yml) | 用纸质便笺义与装置名 Purah Pad 区分。 |

### 装备、防护与技术术语

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 理由 |
| --- | --- | --- | --- | --- | --- |
| E220 | [armored](../entries/armored-combat.yml)（`armored-combat`） | 装甲覆盖的 | The villagers watched an armored knight ride past. | knight [`knight-general`](../entries/knight-general.yml) | 用可见的防护装备体现形容词义。 |
| E221 | [broadsword](../entries/broadsword-weapon.yml)（`broadsword-weapon`） | 阔剑 | The knight drew a broadsword from its scabbard. | knight [`knight-general`](../entries/knight-general.yml) | 用武器和鞘说明武器类型。 |
| E222 | [club](../entries/club-weapon.yml)（`club-weapon`） | 棍棒 | The guard carried a wooden club. | — | 通过材质和持握情境体现棍棒义。 |
| E223 | [boomerang](../entries/boomerang-weapon.yml)（`boomerang-weapon`） | 回旋镖 | The boomerang curved back toward the person who threw it. | — | 用典型轨迹解释回旋镖。 |
| E224 | [dispenser](../entries/dispenser-engineering.yml)（`dispenser-engineering`） | 分配器；按需放出物品的装置。 | The water dispenser is next to the entrance. | water [`water-general`](../entries/water-general.yml)、entrance [`entrance-architecture`](../entries/entrance-architecture.yml) | 用常见饮水装置说明分配器义。 |
| E225 | [enhancement](../entries/enhancement-general.yml)（`enhancement-general`） | 强化、增强 | The enhancement improved the armor's durability. | armor [`armor-equipment`](../entries/armor-equipment.yml)、durability [`durability-equipment`](../entries/durability-equipment.yml) | 用明确改善的属性说明强化。 |
| E226 | [heat resistance](../entries/heat-resistance-combat.yml)（`heat-resistance-combat`） | 耐热；承受酷暑环境影响的能力。 | This gear offers heat resistance for trips across the desert. | gear [`gear-equipment`](../entries/gear-equipment.yml)、desert [`desert-terrain`](../entries/desert-terrain.yml) | 用炎热环境说明耐热。 |
| E227 | [shock resistance](../entries/shock-resistance-combat.yml)（`shock-resistance-combat`） | 抗电；抵抗电击影响的能力。 | This armor offers shock resistance. | armor [`armor-equipment`](../entries/armor-equipment.yml) | 用装备属性说明抗电，避免暗示完全免疫。 |
| E228 | [homing](../entries/homing-engineering.yml)（`homing-engineering`） | 自动导引的；能自动追踪目标的。 | The homing device follows a moving target. | device [`device-engineering`](../entries/device-engineering.yml)、target [`target-combat`](../entries/target-combat.yml) | 直接体现装置主动追踪的特点。 |
| E229 | [rod](../entries/rod-general.yml)（`rod-general`） | 杆；棒。 | A metal rod holds the two wheels in place. | wheel [`wheel-engineering`](../entries/wheel-engineering.yml) | 让 rod 指一根实际支撑的杆。 |
| E230 | [stabilizer](../entries/stabilizer-engineering.yml)（`stabilizer-engineering`） | 稳定器 | The stabilizer keeps the cart upright on the slope. | cart [`cart-engineering`](../entries/cart-engineering.yml)、slope [`slope-terrain`](../entries/slope-terrain.yml) | 用扶正用途说明稳定器。 |
| E231 | [hydrant](../entries/hydrant-engineering.yml)（`hydrant-engineering`） | 消防栓；连接供水管道的取水装置。 | The fire crew connected a hose to the hydrant. | — | 练习消防栓的常见实际用法。 |
| E232 | [wing](../entries/wing-engineering.yml)（`wing-engineering`） | 翼；翅膀。 | Ice formed on the aircraft's wing. | — | 用航空器说明翼的通用义。 |
| E233 | [compendium](../entries/compendium-general.yml)（`compendium-general`） | 概要汇编；汇集某领域资料的手册。 | The guide is a compendium of local recipes. | recipe [`recipe-cooking`](../entries/recipe-cooking.yml) | 说明 compendium of 的汇编义。 |
| E234 | [resistance](../entries/resistance-general.yml)（`resistance-general`） | 抵抗；抵抗力。 | Water resistance is useful when you wear the watch in the rain. | water [`water-general`](../entries/water-general.yml) | 通过对水的抵抗能力体现普通用法。 |
| E235 | [halberd](../entries/halberd-weapon.yml)（`halberd-weapon`） | 戟 | A soldier with a halberd stood at the gate. | soldier [`soldier-general`](../entries/soldier-general.yml)、gate [`gate-architecture`](../entries/gate-architecture.yml) | 借守门场景识别武器名称。 |
| E236 | [trident](../entries/trident-weapon.yml)（`trident-weapon`） | 三叉戟 | The statue holds a trident in its left hand. | statue [`statue-architecture`](../entries/statue-architecture.yml)、hand [`hand-general`](../entries/hand-general.yml) | 用可见的物件体现三叉戟义。 |
| E237 | [undead](../entries/undead-combat.yml)（`undead-combat`） | 不死的 | An undead soldier rose from the ground. | soldier [`soldier-general`](../entries/soldier-general.yml) | 用幻想叙事体现死后仍活动。 |

### 游戏界面、探索与交易

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 理由 |
| --- | --- | --- | --- | --- | --- |
| E238 | [Side Adventures](../entries/side-adventures-zelda.yml)（`side-adventures-zelda`） | 情节挑战；《王国之泪》中的界面类别或功能名称。 | Look for “Potential Princess Sightings!” under Side Adventures. | Potential Princess Sightings! [`potential-princess-sightings-zelda`](../entries/potential-princess-sightings-zelda.yml) | 用已知任务标题辨认分类标签。 |
| E239 | [Shrine Quests](../entries/shrine-quests-zelda.yml)（`shrine-quests-zelda`） | 神庙挑战；《王国之泪》中的界面类别或功能名称。 | Check Shrine Quests in the Adventure Log. | Adventure Log [`adventure-log-zelda`](../entries/adventure-log-zelda.yml) | 通过栏目位置辨认标签。 |
| E240 | [Key Items](../entries/key-items-zelda.yml)（`key-items-zelda`） | 重要物品；《王国之泪》中的界面类别或功能名称。 | Look under Key Items for your Light of Blessing. | Light of Blessing [`light-of-blessing-zelda`](../entries/light-of-blessing-zelda.yml) | 用已有实物说明栏目用途。 |
| E241 | [Light of Blessing](../entries/light-of-blessing-zelda.yml)（`light-of-blessing-zelda`） | 祝福之光；通过神庙挑战后获得的重要物品。 | You receive a Light of Blessing after completing a shrine. | shrine [`shrine-architecture`](../entries/shrine-architecture.yml) | 将奖励名称与来源相连。 |
| E242 | [Autobuild](../entries/autobuild-zelda.yml)（`autobuild-zelda`） | 蓝图；复现已记录组合设计的能力。 | Use Autobuild to rebuild the cart. | cart [`cart-engineering`](../entries/cart-engineering.yml) | 用重建操作说明能力用途。 |
| E243 | [Device Dispenser](../entries/device-dispenser-zelda.yml)（`device-dispenser-zelda`） | 左纳乌装置制造机；《王国之泪》中的地点或设施。 | Check the map to see which devices you have received from this Device Dispenser. | map [`map-ui`](../entries/map-ui.yml) | 用地图回看已取得的装置类型。 |
| E244 | [Crystal Refinery](../entries/crystal-refinery-zelda.yml)（`crystal-refinery-zelda`） | 电池制造机；《王国之泪》中的地点或设施。 | Take your Crystallized Charges to a Crystal Refinery. | Crystallized Charge [`crystallized-charge-zelda`](../entries/crystallized-charge-zelda.yml) | 说明升级资源的交付地点。 |
| E245 | [Zonaite](../entries/zonaite-zelda.yml)（`zonaite-zelda`） | 左纳尼乌姆；用于左纳乌技术相关制作和交换的矿石材料。 | Trade Zonaite for Crystallized Charges. | Crystallized Charge [`crystallized-charge-zelda`](../entries/crystallized-charge-zelda.yml) | 通过交易方向区分两种资源。 |
| E246 | [Korok Forest](../entries/korok-forest-zelda.yml)（`korok-forest-zelda`） | 克洛格森林；《王国之泪》中的地点或设施。 | Use Ascend to reach Korok Forest from below. | — | 用地底路线辨认地名。 |
| E247 | [Tabantha Bridge Stable](../entries/tabantha-bridge-stable-zelda.yml)（`tabantha-bridge-stable-zelda`） | 塔邦挞大桥驿站；塔邦挞大桥旁的驿站 | Stop at Tabantha Bridge Stable before continuing toward Rito Village. | Rito Village [`rito-village-zelda`](../entries/rito-village-zelda.yml) | 用相邻路线目标帮助定位驿站。 |
| E248 | [Tabantha Great Bridge](../entries/tabantha-great-bridge-zelda.yml)（`tabantha-great-bridge-zelda`） | 塔邦挞大桥；横跨峡谷的大桥 | Cross Tabantha Great Bridge to continue toward Rito Village. | Rito Village [`rito-village-zelda`](../entries/rito-village-zelda.yml) | 和同名驿站区分。 |
| E249 | [Lucky Clover Gazette](../entries/lucky-clover-gazette-zelda.yml)（`lucky-clover-gazette-zelda`） | 白诘报社；接取塞尔达公主目击调查的地点 | Visit the Lucky Clover Gazette to ask about the princess sightings. | — | 以任务线索辨认报社。 |
| E250 | [Tarrey Town](../entries/tarrey-town-zelda.yml)（`tarrey-town-zelda`） | 一始村；《王国之泪》中的地点或设施。 | Go to Tarrey Town if you want to separate a fused material from your weapon. | weapon [`weapon-weapon`](../entries/weapon-weapon.yml) | 用已记录的拆分服务辨认地点。 |
| E251 | [The Depths](../entries/the-depths-zelda.yml)（`the-depths-zelda`） | 地底；本作位于地表下方的广大区域。 | Bring a light before you descend into the Depths. | light [`light-engineering`](../entries/light-engineering.yml)、descend [`descend-general`](../entries/descend-general.yml) | 用地下探索的照明准备辨认区域。 |
| E252 | [sky island](../entries/sky-island-zelda.yml)（`sky-island-zelda`） | 空岛；悬浮在空中的岛屿。 | We glided from one sky island to another. | glide [`glide-general`](../entries/glide-general.yml) | 将地点类型与常见移动方式连起来。 |

### 游戏装备、装置与效果

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 理由 |
| --- | --- | --- | --- | --- | --- |
| E253 | [Zora Armor](../entries/zora-armor-zelda.yml)（`zora-armor-zelda`） | 卓拉铠甲；《王国之泪》中的防具名称。 | Wear the Zora Armor to swim up the waterfall. | waterfall [`waterfall-terrain`](../entries/waterfall-terrain.yml) | 用明确的装备功能辨认名称。 |
| E254 | [Snowquill Tunic](../entries/snowquill-tunic-zelda.yml)（`snowquill-tunic-zelda`） | 利特的羽绒服；《王国之泪》中的防具名称。 | Wear the Snowquill Tunic for cold resistance. | cold resistance [`cold-resistance-combat`](../entries/cold-resistance-combat.yml) | 把服装名连到耐寒效果。 |
| E255 | [Glide Shirt](../entries/glide-shirt-zelda.yml)（`glide-shirt-zelda`） | 滑翔紧身服；《王国之泪》中的防具名称。 | Wear the Glide Shirt to steer more easily while falling. | — | 用空中下落中的操控辨认装备。 |
| E256 | [Steering Stick](../entries/steering-stick-zelda.yml)（`steering-stick-zelda`） | 操纵杆；《王国之泪》中的左纳乌装置。 | Attach a Steering Stick to the cart to control its direction. | cart [`cart-engineering`](../entries/cart-engineering.yml) | 把零件名称与转向用途关联。 |
| E257 | [Beam Emitter](../entries/beam-emitter-zelda.yml)（`beam-emitter-zelda`） | 光线头；《王国之泪》中的左纳乌装置。 | Aim the Beam Emitter at the target before turning it on. | aim [`aim-general`](../entries/aim-general.yml)、target [`target-combat`](../entries/target-combat.yml) | 用瞄准情境辨认发射装置。 |
| E258 | [Flame Emitter](../entries/flame-emitter-zelda.yml)（`flame-emitter-zelda`） | 火龙头；《王国之泪》中的左纳乌装置。 | Turn on the Flame Emitter to see which way the flame goes. | flame [`flame-general`](../entries/flame-general.yml) | 用喷火方向帮助辨认设备。 |
| E259 | [Big Wheel](../entries/big-wheel-zelda.yml)（`big-wheel-zelda`） | 大轮胎；《王国之泪》中的左纳乌装置。 | Use Big Wheels on a cart that needs to cross rough ground. | cart [`cart-engineering`](../entries/cart-engineering.yml) | 用不平地面说明大轮适用场景。 |
| E260 | [Small Wheel](../entries/small-wheel-zelda.yml)（`small-wheel-zelda`） | 小轮胎；《王国之泪》中的左纳乌装置。 | Use Small Wheels for a cart on a smooth road. | cart [`cart-engineering`](../entries/cart-engineering.yml) | 用平坦路面对照大轮适用场景。 |
| E261 | [Portable Pot](../entries/portable-pot-zelda.yml)（`portable-pot-zelda`） | 便携锅；《王国之泪》中的左纳乌装置。 | Use a Portable Pot to cook a meal away from camp. | cook [`cook-cooking`](../entries/cook-cooking.yml)、meal [`meal-cooking`](../entries/meal-cooking.yml) | 以临时做饭说明便携性。 |
| E262 | [Gloom Resistance](../entries/gloom-resistance-zelda.yml)（`gloom-resistance-zelda`） | 瘴气防护；《王国之泪》中的能力效果名称。 | Eat a meal with Gloom Resistance before crossing the gloom. | meal [`meal-cooking`](../entries/meal-cooking.yml)、Gloom [`gloom-zelda`](../entries/gloom-zelda.yml) | 强调接触前的防护用途。 |
| E263 | [Gloom Recovery](../entries/gloom-recovery-zelda.yml)（`gloom-recovery-zelda`） | 瘴气伤害回复；《王国之泪》中的能力效果名称。 | Use a meal with Gloom Recovery after gloom damages your hearts. | meal [`meal-cooking`](../entries/meal-cooking.yml)、Gloom [`gloom-zelda`](../entries/gloom-zelda.yml)、heart [`heart-health-game`](../entries/heart-health-game.yml) | 强调受损后恢复，和预防区分。 |
| E264 | [Sundelion](../entries/sundelion-zelda.yml)（`sundelion-zelda`） | 向阳草；《王国之泪》中的材料名称。 | Cook a Sundelion to make a meal with Gloom Recovery. | cook [`cook-cooking`](../entries/cook-cooking.yml)、meal [`meal-cooking`](../entries/meal-cooking.yml)、Gloom Recovery [`gloom-recovery-zelda`](../entries/gloom-recovery-zelda.yml) | 将材料与核心效果连起来。 |
| E265 | [Slip Resistance](../entries/slip-resistance-zelda.yml)（`slip-resistance-zelda`） | 滑落减轻；减少攀爬湿滑表面时滑落的效果。 | Drink an elixir with Slip Resistance before climbing in the rain. | elixir [`elixir-cooking`](../entries/elixir-cooking.yml)、climb [`climb-general`](../entries/climb-general.yml) | 用雨天攀爬体现效果的用途。 |
| E266 | [Hylian Shield](../entries/hylian-shield-zelda.yml)（`hylian-shield-zelda`） | 海利亚盾；《王国之泪》中的装备名称。 | Choose the Hylian Shield when you need a shield with high durability. | shield [`shield-weapon`](../entries/shield-weapon.yml)、durability [`durability-equipment`](../entries/durability-equipment.yml) | 给装备名称配上可核查的耐用特点。 |
| E267 | [Zonai Device](../entries/zonai-device-zelda.yml)（`zonai-device-zelda`） | 左纳乌装置；使用左纳乌技术的功能装置。 | A Steering Stick is a Zonai Device that lets you steer a vehicle. | Steering Stick [`steering-stick-zelda`](../entries/steering-stick-zelda.yml) | 用已核实的具体例子说明装置统称。 |

## 游戏语境依据

- Side Adventures 的任务分类、Autobuild 对已有组合的重建，以及矿石换能源结晶的方向均与指南一致。[任天堂入门指南](https://www.nintendo.com/jp/zelda/totk/guide/en/index.html) · [任天堂地表探险技巧](https://www.nintendo.com/en-gb/News/2023/July/More-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventures--2411783.html)
- Tabantha Bridge Stable 是驿站，Tabantha Great Bridge 是西行跨过的桥。Device Dispenser 的地图信息会逐步显示玩家取得过的装置种类。[驿站路线](https://www.zeldadungeon.net/wiki/index.php?%2FTabantha_Bridge_Stable=&mobileaction=toggle_view_desktop&title=Tabantha_Bridge_Stable) · [装置制造机](https://www.zeldadungeon.net/wiki/Device_Dispenser)
- 装备句区分游上瀑布、耐寒和下落时转向。效果句区分接触瘴气前防护、受损后恢复和雨天攀爬时减少滑落。[防具游戏数据](https://zelda.kiranico.com/en-GB/totk/data/armors) · [Gloom Resistance](https://questfern.com/totk/recipes/warding/) · [Gloom Recovery](https://questfern.com/totk/recipes/sunny/) · [Slip Resistance](https://gamewith.net/zelda-totk/article/show/39594)
- 其余游戏用法可从每行词条链接查看已有 Notes。未逐项在游戏内实测。

## 本轮保留空白的词条

实施本批 99 条后，当时还有 141 条空缺。其中 132 条游戏词后来另行获批并已补充，另外 9 条继续暂缓。下方清单保留本批完成时的范围。[后续 132 条的批准与实施记录](ZELDA_EXAMPLE_BACKFILL_IMPLEMENTATION_RECORD.md)

### 本轮暂缓的通用词与术语（5 条）

- [`arowana-general`](../entries/arowana-general.yml)。已有 Ancient Arowana 的游戏用法和鱼类辨认说明。合适的通用搭配需要明确区分观赏鱼与游戏材料。
- [`bomb-weapon`](../entries/bomb-weapon.yml)。已有道具用途说明。本轮未找到比泛写爆炸更有学习价值的短句。
- [`cannon-engineering`](../entries/cannon-engineering.yml)。已有装置用途说明。普通武器名与本作装置可在之后分别挑选语境。
- [`corrupted-combat`](../entries/corrupted-combat.yml)。当前义项是受到外力腐化。避免借用文件损坏义，也避免把学习用形容词写成怪物的官方分类。
- [`helm-clothing`](../entries/helm-clothing.yml)。已有头盔释义及命名说明。待有适合展示其盔甲或奇幻语体的独立情境再补。

### 上一轮已暂缓（4 条）

- [`dagger-weapon`](../entries/dagger-weapon.yml)。日常英文可另拟，当前批次保留与游戏内可核实用例有关的暂缓决定。
- [`eagle-general`](../entries/eagle-general.yml)。通用英语可另拟，当前批次保留与可核实游戏物种有关的暂缓决定。
- [`electro-cooking`](../entries/electro-cooking.yml)。料理效果名前缀，保留既有完整名称与抗电说明。
- [`lex-name-element`](../entries/lex-name-element.yml)。名称片段保留既有 Notes。

### 未选入本轮的游戏词（132 条）

这些词已参与筛选。本轮优先收录能提供具体操作、定位或辨析的项目。后续有新的学习场景时再逐条判断。

[`aerocuda-zelda`](../entries/aerocuda-zelda.yml) · [`ancient-arowana-zelda`](../entries/ancient-arowana-zelda.yml) · [`attack-up-zelda`](../entries/attack-up-zelda.yml) · [`big-battery-zelda`](../entries/big-battery-zelda.yml) · [`bokoblin-zelda`](../entries/bokoblin-zelda.yml) · [`boss-bokoblin-zelda`](../entries/boss-bokoblin-zelda.yml) · [`brightcap-zelda`](../entries/brightcap-zelda.yml)

[`captain-construct-zelda`](../entries/captain-construct-zelda.yml) · [`chuchu-zelda`](../entries/chuchu-zelda.yml) · [`climbing-gear-zelda`](../entries/climbing-gear-zelda.yml) · [`colgera-zelda`](../entries/colgera-zelda.yml) · [`construct-being-zelda`](../entries/construct-being-zelda.yml) · [`construct-factory-zelda`](../entries/construct-factory-zelda.yml) · [`construct-head-zelda`](../entries/construct-head-zelda.yml)

[`courser-bee-honey-zelda`](../entries/courser-bee-honey-zelda.yml) · [`death-mountain-zelda`](../entries/death-mountain-zelda.yml) · [`defense-up-zelda`](../entries/defense-up-zelda.yml) · [`demon-dragon-zelda`](../entries/demon-dragon-zelda.yml) · [`demon-king-ganondorf-zelda`](../entries/demon-king-ganondorf-zelda.yml) · [`demon-king-zelda`](../entries/demon-king-zelda.yml) · [`demon-kings-bow-zelda`](../entries/demon-kings-bow-zelda.yml)

[`draconification-zelda`](../entries/draconification-zelda.yml) · [`endura-carrot-zelda`](../entries/endura-carrot-zelda.yml) · [`endura-shroom-zelda`](../entries/endura-shroom-zelda.yml) · [`evermean-zelda`](../entries/evermean-zelda.yml) · [`fierce-deity-armor-zelda`](../entries/fierce-deity-armor-zelda.yml) · [`fire-temple-zelda`](../entries/fire-temple-zelda.yml) · [`flamebreaker-armor-zelda`](../entries/flamebreaker-armor-zelda.yml)

[`flux-construct-zelda`](../entries/flux-construct-zelda.yml) · [`forgotten-temple-zelda`](../entries/forgotten-temple-zelda.yml) · [`froggy-sleeve-zelda`](../entries/froggy-sleeve-zelda.yml) · [`frost-emitter-zelda`](../entries/frost-emitter-zelda.yml) · [`frox-zelda`](../entries/frox-zelda.yml) · [`ganondorf-zelda`](../entries/ganondorf-zelda.yml) · [`gerudo-desert-zelda`](../entries/gerudo-desert-zelda.yml)

[`gerudo-town-zelda`](../entries/gerudo-town-zelda.yml) · [`gerudo-zelda`](../entries/gerudo-zelda.yml) · [`gibdo-zelda`](../entries/gibdo-zelda.yml) · [`gleeok-zelda`](../entries/gleeok-zelda.yml) · [`gloom-spawn-zelda`](../entries/gloom-spawn-zelda.yml) · [`gloom-sword-zelda`](../entries/gloom-sword-zelda.yml) · [`gloom-zelda`](../entries/gloom-zelda.yml)

[`golden-apple-zelda`](../entries/golden-apple-zelda.yml) · [`goron-city-zelda`](../entries/goron-city-zelda.yml) · [`goron-spice-zelda`](../entries/goron-spice-zelda.yml) · [`goron-zelda`](../entries/goron-zelda.yml) · [`great-deku-tree-zelda`](../entries/great-deku-tree-zelda.yml) · [`great-eagle-bow-zelda`](../entries/great-eagle-bow-zelda.yml) · [`great-sky-island-zelda`](../entries/great-sky-island-zelda.yml)

[`hateno-village-zelda`](../entries/hateno-village-zelda.yml) · [`hearty-radish-zelda`](../entries/hearty-radish-zelda.yml) · [`hearty-salmon-zelda`](../entries/hearty-salmon-zelda.yml) · [`hearty-truffle-zelda`](../entries/hearty-truffle-zelda.yml) · [`hinox-zelda`](../entries/hinox-zelda.yml) · [`homing-cart-zelda`](../entries/homing-cart-zelda.yml) · [`horriblin-zelda`](../entries/horriblin-zelda.yml)

[`hover-stone-zelda`](../entries/hover-stone-zelda.yml) · [`hudson-zelda`](../entries/hudson-zelda.yml) · [`hylian-hood-zelda`](../entries/hylian-hood-zelda.yml) · [`hylian-tunic-zelda`](../entries/hylian-tunic-zelda.yml) · [`hylian-zelda`](../entries/hylian-zelda.yml) · [`hyrule-bass-zelda`](../entries/hyrule-bass-zelda.yml) · [`hyrule-castle-zelda`](../entries/hyrule-castle-zelda.yml)

[`hyrule-zelda`](../entries/hyrule-zelda.yml) · [`kakariko-village-zelda`](../entries/kakariko-village-zelda.yml) · [`keese-zelda`](../entries/keese-zelda.yml) · [`king-gleeok-zelda`](../entries/king-gleeok-zelda.yml) · [`knights-broadsword-zelda`](../entries/knights-broadsword-zelda.yml) · [`korok-zelda`](../entries/korok-zelda.yml) · [`light-dragon-zelda`](../entries/light-dragon-zelda.yml)

[`lightning-temple-zelda`](../entries/lightning-temple-zelda.yml) · [`like-like-zelda`](../entries/like-like-zelda.yml) · [`link-zelda`](../entries/link-zelda.yml) · [`lizalfos-zelda`](../entries/lizalfos-zelda.yml) · [`lurelin-village-zelda`](../entries/lurelin-village-zelda.yml) · [`lynel-zelda`](../entries/lynel-zelda.yml) · [`magic-rod-zelda`](../entries/magic-rod-zelda.yml)

[`marbled-gohma-zelda`](../entries/marbled-gohma-zelda.yml) · [`master-kohga-zelda`](../entries/master-kohga-zelda.yml) · [`master-sword-zelda`](../entries/master-sword-zelda.yml) · [`mighty-bananas-zelda`](../entries/mighty-bananas-zelda.yml) · [`miners-mask-zelda`](../entries/miners-mask-zelda.yml) · [`mineru-zelda`](../entries/mineru-zelda.yml) · [`moblin-zelda`](../entries/moblin-zelda.yml)

[`mucktorok-zelda`](../entries/mucktorok-zelda.yml) · [`octorok-zelda`](../entries/octorok-zelda.yml) · [`oromuwak-shrine-zelda`](../entries/oromuwak-shrine-zelda.yml) · [`paya-zelda`](../entries/paya-zelda.yml) · [`phantom-ganon-zelda`](../entries/phantom-ganon-zelda.yml) · [`princess-zelda-zelda`](../entries/princess-zelda-zelda.yml) · [`puffshroom-zelda`](../entries/puffshroom-zelda.yml)

[`purah-zelda`](../entries/purah-zelda.yml) · [`queen-gibdo-zelda`](../entries/queen-gibdo-zelda.yml) · [`rauru-zelda`](../entries/rauru-zelda.yml) · [`raw-gourmet-meat-zelda`](../entries/raw-gourmet-meat-zelda.yml) · [`raw-prime-meat-zelda`](../entries/raw-prime-meat-zelda.yml) · [`riju-zelda`](../entries/riju-zelda.yml) · [`rito-zelda`](../entries/rito-zelda.yml)

[`robbie-zelda`](../entries/robbie-zelda.yml) · [`royal-broadsword-zelda`](../entries/royal-broadsword-zelda.yml) · [`scimitar-of-the-seven-zelda`](../entries/scimitar-of-the-seven-zelda.yml) · [`secret-stone-zelda`](../entries/secret-stone-zelda.yml) · [`seized-construct-zelda`](../entries/seized-construct-zelda.yml) · [`sheikah-zelda`](../entries/sheikah-zelda.yml) · [`shock-emitter-zelda`](../entries/shock-emitter-zelda.yml)

[`sidon-zelda`](../entries/sidon-zelda.yml) · [`silent-princess-zelda`](../entries/silent-princess-zelda.yml) · [`skyshroom-zelda`](../entries/skyshroom-zelda.yml) · [`soldier-construct-zelda`](../entries/soldier-construct-zelda.yml) · [`soldiers-broadsword-zelda`](../entries/soldiers-broadsword-zelda.yml) · [`sonia-zelda`](../entries/sonia-zelda.yml) · [`speed-up-zelda`](../entries/speed-up-zelda.yml)

[`spicy-pepper-zelda`](../entries/spicy-pepper-zelda.yml) · [`spirit-temple-zelda`](../entries/spirit-temple-zelda.yml) · [`stealth-mask-zelda`](../entries/stealth-mask-zelda.yml) · [`stealth-up-zelda`](../entries/stealth-up-zelda.yml) · [`stone-talus-zelda`](../entries/stone-talus-zelda.yml) · [`teba-zelda`](../entries/teba-zelda.yml) · [`temple-of-time-zelda`](../entries/temple-of-time-zelda.yml)

[`time-bomb-zelda`](../entries/time-bomb-zelda.yml) · [`travelers-sword-zelda`](../entries/travelers-sword-zelda.yml) · [`tulin-zelda`](../entries/tulin-zelda.yml) · [`water-temple-zelda`](../entries/water-temple-zelda.yml) · [`wind-temple-zelda`](../entries/wind-temple-zelda.yml) · [`wizzrobe-zelda`](../entries/wizzrobe-zelda.yml) · [`yiga-clan-hideout-zelda`](../entries/yiga-clan-hideout-zelda.yml)

[`yiga-clan-zelda`](../entries/yiga-clan-zelda.yml) · [`yona-zelda`](../entries/yona-zelda.yml) · [`yunobo-zelda`](../entries/yunobo-zelda.yml) · [`zonai-zelda`](../entries/zonai-zelda.yml) · [`zora-zelda`](../entries/zora-zelda.yml) · [`zoras-domain-zelda`](../entries/zoras-domain-zelda.yml)

## 获批后的实施与验证

1. 核对工作区、稳定 ID、义项和 Example 仍为空的状态。记录原始 YAML、当前导出和媒体哈希。保留既有工作区改动。
2. 仅向批准的词条加入表中 Example 原文。保留已有例句、其他 YAML 字段与媒体。运行以下检查。

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

3. 保持源文件不变再构建一次，核对 TSV 字节一致。按稳定 ID 比较实施前后的导出，核对获批句子和非获批行，确认其他导出字段、学习顺序、语音区域、媒体引用和媒体哈希保持原样。
4. 更新计划状态、实施数量和实际检查。游戏实测、例句朗读与 Anki 导入另行记录。批准范围限获批 Example，不涉及暂存、提交、推送或修改 Anki 数据。

规划阶段已核对 240 条分配、99 个审批编号、已引用的 71 个复用 ID、全句重复和本地链接。此次只新增计划。

## 实施结果

- 已按批准原文补齐 E169–E267。已有 Example 的词条从 1,728 条增至 1,827 条，剩余 141 条空缺。前两轮例句改动均已保留。
- `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go` 和 `git diff --check` 均通过。校验和构建仍报告原有的 46 条同词提示。
- 两次 `go run scripts/build/main.go` 的 TSV 字节一致。与实施前的 1,968 条、19 列导出相比，只有批准的 99 个 Example 值变化。已核对其他 YAML 字段、学习顺序、语音区域、媒体引用和媒体哈希。
- 已核对计划链接与导出。尚未在游戏或 Anki 内实测，也未实测例句朗读。
