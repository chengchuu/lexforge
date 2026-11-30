# 空缺 Example 分批审阅计划

状态为已批准并实施。本轮从 408 条空缺中补充了 168 条英文例句（E001–E168），其余 240 条按原因列入待审或暂缓清单。

## 扫描基线与选择原则

规划时全库共 1,968 条。408 条空缺均省略了 `example` 字段，全部是英文词条。其中 407 条带 `zelda-totk` 标签，405 条已有玩法来源标注。另一个词条是 LexForge 名称片段 `lex`。本轮查看了空缺词条的稳定 ID、Word、Meaning、Context、标签和已有玩法段落，并从全库查找能自然配对的词。

优先用短句展示词条当前义项、词性和常见搭配。烹饪及日常句可用通用语境，装备和路线句采用贴近项目的场景。专名、界面名称和标题只在能帮助定位、辨认或使用时入选，游戏机制以条目 Notes 或下列可查证资料为依据。普通例句是新写的学习句。

同语言词条可按实际句法使用复数、时态等词形。共复用 110 个不同的稳定 ID。无需为了加入第二个词而改长句子。保留 17 条无需复用也自然的例句。复用栏指明学习搭配，既可引用已有 Example 的词条，也可引用本轮或后续待补例句的词条。批准任何单条例句都无需先批准它所复用词的例句。

例句会在卡片背面提供朗读入口。句子使用适合朗读的纯文本，专业细节继续放在 Notes。[词条规范](ENTRY_SCHEMA.md) · [例句朗读](../README.md#example-speech) · [上一轮例句复用记录](EXAMPLE_REUSE_REVIEW_PLAN.md)

## 分批审批

可以按场景或指定编号批准。每条只拟新增 `example`，现有值均为省略。复用词栏给出已核对的词形对应和稳定 ID。

| 批次 | 场景 | 编号范围 | 数量 |
| --- | --- | --- | ---: |
| 1 | 通用动作与日常表达 | E001–E037 | 37 |
| 2 | 地形、路线与建筑 | E038–E076 | 39 |
| 3 | 装备、战斗与装置 | E077–E110 | 34 |
| 4 | 烹饪与食材 | E111–E138 | 28 |
| 5 | 界面、地图与任务操作 | E139–E152 | 14 |
| 6 | 少量高价值专名与任务标题 | E153–E168 | 16 |

### 通用动作与日常表达

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 拟补理由 |
| --- | --- | --- | --- | --- | --- |
| E001 | [fifth](../entries/fifth-general.yml)（`fifth-general`） | 第五。 | Turn left at the fifth staircase. | staircase [`staircase-architecture`](../entries/staircase-architecture.yml) | 用序数指明一连串楼梯中的位置。 |
| E002 | [select](../entries/select-general.yml)（`select-general`） | 选择 | Select the quest you want to track. | quest [`quest-game`](../entries/quest-game.yml) | 用挑选要追踪的任务体现普通动词义。 |
| E003 | [find](../entries/find-general.yml)（`find-general`） | 找到；发现。 | Did you find the entrance to the cave? | entrance [`entrance-architecture`](../entries/entrance-architecture.yml)、cave [`cave-architecture`](../entries/cave-architecture.yml) | 用找入口说明发现目标。 |
| E004 | [destroy](../entries/destroy-general.yml)（`destroy-general`） | 摧毁；毁灭。 | The fire destroyed the wooden bridge. | fire [`fire-general`](../entries/fire-general.yml)、bridge [`bridge-architecture`](../entries/bridge-architecture.yml) | 体现彻底毁坏。 |
| E005 | [closed](../entries/closed-general.yml)（`closed-general`） | 关闭的；未敞开的。 | The gate was closed when we arrived. | gate [`gate-architecture`](../entries/gate-architecture.yml) | 用门的状态体现形容词义。 |
| E006 | [hidden](../entries/hidden-general.yml)（`hidden-general`） | 隐藏的 | We found a hidden entrance behind the waterfall. | entrance [`entrance-architecture`](../entries/entrance-architecture.yml)、waterfall [`waterfall-terrain`](../entries/waterfall-terrain.yml) | 用瀑布遮住入口呈现隐藏义。 |
| E007 | [sturdy](../entries/sturdy-general.yml)（`sturdy-general`） | 坚固的 | We need a sturdy bridge to cross the river. | bridge [`bridge-architecture`](../entries/bridge-architecture.yml)、river [`river-terrain`](../entries/river-terrain.yml) | 强调结构坚固。 |
| E008 | [sunny](../entries/sunny-general.yml)（`sunny-general`） | 阳光明媚的；充满阳光的。 | It was a sunny morning by the lake. | lake [`lake-terrain`](../entries/lake-terrain.yml) | 用天气和地点构成自然口语。 |
| E009 | [chilly](../entries/chilly-general.yml)（`chilly-general`） | 寒冷的；凉飕飕的。 | It gets chilly by the river after sunset. | river [`river-terrain`](../entries/river-terrain.yml) | 用生活场景体现凉意。 |
| E010 | [brave](../entries/brave-general.yml)（`brave-general`） | 勇敢的 | The brave traveler went back to help us. | traveler [`traveler-general`](../entries/traveler-general.yml) | 用回去帮人体现勇敢。 |
| E011 | [hasty](../entries/hasty-general.yml)（`hasty-general`） | 匆忙的；仓促的。 | We made a hasty decision to cross the river. | river [`river-terrain`](../entries/river-terrain.yml) | 通过 hasty decision 体现决策仓促。 |
| E012 | [view](../entries/view-general.yml)（`view-general`） | 景色；视野；看到的景象。 | The inn has a view of the lake. | inn [`inn-architecture`](../entries/inn-architecture.yml)、lake [`lake-terrain`](../entries/lake-terrain.yml) | 用住宿时能看到的景色体现 view。 |
| E013 | [secret](../entries/secret-story.yml)（`secret-story`） | 秘密 | She kept the location of the cave a secret. | cave [`cave-architecture`](../entries/cave-architecture.yml) | 练习 keep something a secret。 |
| E014 | [traveler](../entries/traveler-general.yml)（`traveler-general`） | 旅行者；旅人。 | A traveler asked where to find the inn. | inn [`inn-architecture`](../entries/inn-architecture.yml)、find [`find-general`](../entries/find-general.yml) | 用问路体现旅人身份。 |
| E015 | [adventure](../entries/adventure-general.yml)（`adventure-general`） | 冒险；冒险经历。 | Our trip across the desert turned into an adventure. | desert [`desert-terrain`](../entries/desert-terrain.yml) | 用经历体现可数名词义。 |
| E016 | [material](../entries/material-general.yml)（`material-general`） | 材料；用于制作物品的原料。 | Stone is a sturdy material for a wall. | stone [`stone-general`](../entries/stone-general.yml)、sturdy [`sturdy-general`](../entries/sturdy-general.yml) | 区分原料与制成物。 |
| E017 | [water](../entries/water-general.yml)（`water-general`） | 水。 | Fill the pot with water. | pot [`pot-general`](../entries/pot-general.yml) | 复用厨房容器，句子可直接用于日常。 |
| E018 | [mirror](../entries/mirror-general.yml)（`mirror-general`） | 镜子。 | She adjusted her hood in front of the mirror. | hood [`hood-clothing`](../entries/hood-clothing.yml) | 用穿戴动作说明镜子的用途。 |
| E019 | [bee](../entries/bee-general.yml)（`bee-general`） | 蜂；蜜蜂。 | A bee landed on the apple. | apple [`apple-food`](../entries/apple-food.yml) | 用日常可见的动作体现 bee 的名词义。 |
| E020 | [tree](../entries/tree-terrain.yml)（`tree-terrain`） | 树；木本植物。 | A tall tree stood by the entrance. | entrance [`entrance-architecture`](../entries/entrance-architecture.yml) | 复用入口，避免为 tree 虚构怪树机制。 |
| E021 | [root](../entries/root-general.yml)（`root-general`） | 根；植物的根。 | The roots of the tree grew around a stone. | tree [`tree-terrain`](../entries/tree-terrain.yml)、stone [`stone-general`](../entries/stone-general.yml) | 让 root 清楚指植物的根。 |
| E022 | [kingdom](../entries/kingdom-general.yml)（`kingdom-general`） | 王国；由国王或女王统治的国家。 | The queen returned to her kingdom. | queen [`queen-general`](../entries/queen-general.yml) | 以统治者帮助回忆 kingdom。 |
| E023 | [mystery](../entries/mystery-story.yml)（`mystery-story`） | 谜团、神秘之事 | How they found the hidden cave is still a mystery. | find [`find-general`](../entries/find-general.yml)、hidden [`hidden-general`](../entries/hidden-general.yml)、cave [`cave-architecture`](../entries/cave-architecture.yml) | 让 mystery 指尚未解开的事。 |
| E024 | [endure](../entries/endure-general.yml)（`endure-general`） | 持久；忍受；持续存在。 | The travelers endured a chilly night in the mountains. | traveler [`traveler-general`](../entries/traveler-general.yml)、chilly [`chilly-general`](../entries/chilly-general.yml)、mountain [`mountain-terrain`](../entries/mountain-terrain.yml) | 展示 endure 后接令人难受的经历。 |
| E025 | [tear](../entries/tear-general.yml)（`tear-general`） | 眼泪；泪水。 | A tear rolled down the traveler's cheek. | traveler [`traveler-general`](../entries/traveler-general.yml) | 通过脸颊上的泪水区分同拼写的撕裂义。 |
| E026 | [frost](../entries/frost-general.yml)（`frost-general`） | 霜；冰霜。 | There was frost on the bridge this morning. | bridge [`bridge-architecture`](../entries/bridge-architecture.yml) | 用常见表面说明霜。 |
| E027 | [ancient](../entries/ancient-general.yml)（`ancient-general`） | 古代的 | We followed the trail to an ancient temple. | trail [`trail-path`](../entries/trail-path.yml)、temple [`temple-architecture`](../entries/temple-architecture.yml) | 用建筑的年代体现 ancient。 |
| E028 | [golden](../entries/golden-general.yml)（`golden-general`） | 金色的；金黄色的。 | The lake turned golden at sunset. | lake [`lake-terrain`](../entries/lake-terrain.yml) | 用光线下的色彩体现形容词义。 |
| E029 | [fire](../entries/fire-general.yml)（`fire-general`） | 火。 | We lit a fire to warm up after crossing the river. | river [`river-terrain`](../entries/river-terrain.yml) | 练习 light a fire。 |
| E030 | [memory](../entries/memory-story.yml)（`memory-story`） | 记忆 | The old inn brought back a childhood memory. | inn [`inn-architecture`](../entries/inn-architecture.yml) | 体现一段可以回想的记忆。 |
| E031 | [powerful](../entries/powerful-general.yml)（`powerful-general`） | 强大的 | A powerful gust pushed the raft toward the shore. | gust [`gust-weather`](../entries/gust-weather.yml)、raft [`raft-watercraft`](../entries/raft-watercraft.yml)、shore [`shore-terrain`](../entries/shore-terrain.yml) | 用风的实际作用体现力量。 |
| E032 | [regional](../entries/regional-general.yml)（`regional-general`） | 地区性的 | The inn serves regional dishes. | inn [`inn-architecture`](../entries/inn-architecture.yml) | 修饰具有地方特色的菜肴。 |
| E033 | [hearty](../entries/hearty-general.yml)（`hearty-general`） | 丰盛的；有益健康的；充满活力的。 | We ate a hearty stew after the long climb. | stew [`stew-cooking`](../entries/stew-cooking.yml)、climb [`climb-general`](../entries/climb-general.yml) | 练习 hearty 修饰充足而有饱腹感的食物。 |
| E034 | [tough](../entries/tough-general.yml)（`tough-general`） | 坚韧的；结实的；难以对付的。 | These trousers are made from tough fabric. | trousers [`trousers-clothing`](../entries/trousers-clothing.yml) | 用织物说明耐磨、结实的义项。 |
| E035 | [flame](../entries/flame-general.yml)（`flame-general`） | 火焰。 | Keep the sleeve away from the flame. | sleeve [`sleeve-clothing`](../entries/sleeve-clothing.yml) | 用衣袖与火焰体现具体名词义。 |
| E036 | [seed](../entries/seed-general.yml)（`seed-general`） | 种子。 | Plant the seeds in a pot. | pot [`pot-general`](../entries/pot-general.yml) | 通过栽种区分植物种子义。 |
| E037 | [crystal](../entries/crystal-general.yml)（`crystal-general`） | 水晶；晶体。 | A small crystal caught the light. | light [`light-engineering`](../entries/light-engineering.yml) | 用反光说明可见的结晶物。 |

### 地形、路线与建筑

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 拟补理由 |
| --- | --- | --- | --- | --- | --- |
| E038 | [desert](../entries/desert-terrain.yml)（`desert-terrain`） | 沙漠 | We crossed the desert before sunset. | — | 用 cross 搭配地形。 |
| E039 | [canyon](../entries/canyon-terrain.yml)（`canyon-terrain`） | 峡谷 | The river runs through a narrow canyon. | river [`river-terrain`](../entries/river-terrain.yml) | 体现峡谷和河流的空间关系。 |
| E040 | [crater](../entries/crater-terrain.yml)（`crater-terrain`） | 火山口 | We stopped at the edge of the crater to look down. | — | 用边缘和俯视体现形状。 |
| E041 | [island](../entries/island-terrain.yml)（`island-terrain`） | 岛屿 | We took a raft to the island. | raft [`raft-watercraft`](../entries/raft-watercraft.yml) | 复用过水路线。 |
| E042 | [cliff](../entries/cliff-terrain.yml)（`cliff-terrain`） | 悬崖 | Stay away from the edge of the cliff. | — | 用悬崖边缘说明所指。 |
| E043 | [cave](../entries/cave-architecture.yml)（`cave-architecture`） | 洞穴 | We lit a torch before entering the cave. | torch [`torch-weapon`](../entries/torch-weapon.yml) | 结合洞穴里需要照明的场景。 |
| E044 | [cavern](../entries/cavern-architecture.yml)（`cavern-architecture`） | 大型洞穴 | We stopped when the passage opened into a huge cavern. | — | 用开阔空间提示 cavern 的常见用法。 |
| E045 | [ridge](../entries/ridge-terrain.yml)（`ridge-terrain`） | 山脊 | We followed the ridge until we could see the valley below. | valley [`valley-terrain`](../entries/valley-terrain.yml) | 以高线和低地的相对位置帮助理解。 |
| E046 | [valley](../entries/valley-terrain.yml)（`valley-terrain`） | 山谷 | A small village lies in the valley. | village [`village-architecture`](../entries/village-architecture.yml) | 把山谷作为村庄所在的地形。 |
| E047 | [river](../entries/river-terrain.yml)（`river-terrain`） | 河流 | The raft drifted down the river. | raft [`raft-watercraft`](../entries/raft-watercraft.yml) | 搭配自然的顺流移动。 |
| E048 | [lake](../entries/lake-terrain.yml)（`lake-terrain`） | 湖泊 | We walked back to the inn by the lake. | inn [`inn-architecture`](../entries/inn-architecture.yml) | 以湖边旅馆交代场景。 |
| E049 | [highlands](../entries/highlands-terrain.yml)（`highlands-terrain`） | 高地 | We spent a chilly night in the highlands. | chilly [`chilly-general`](../entries/chilly-general.yml) | 用气候与出行体现高地区域。 |
| E050 | [waterfall](../entries/waterfall-terrain.yml)（`waterfall-terrain`） | 瀑布 | We heard the waterfall before we saw it. | — | 用声音引出自然地貌。 |
| E051 | [slope](../entries/slope-terrain.yml)（`slope-terrain`） | 斜坡 | The path follows a gentle slope down to the river. | river [`river-terrain`](../entries/river-terrain.yml) | 展示坡度和下行方向。 |
| E052 | [swamp](../entries/swamp-terrain.yml)（`swamp-terrain`） | 沼泽 | We took a detour to avoid the swamp. | take a detour [`take-a-detour-travel`](../entries/take-a-detour-travel.yml) | 用绕路体现不易通行的地形。 |
| E053 | [forest](../entries/forest-terrain.yml)（`forest-terrain`） | 森林 | We crossed the forest to reach the village. | village [`village-architecture`](../entries/village-architecture.yml) | 展示行进中的地貌和目的地。 |
| E054 | [mountain](../entries/mountain-terrain.yml)（`mountain-terrain`） | 山；山岳。 | We reached the summit of the mountain before dark. | summit [`summit-terrain`](../entries/summit-terrain.yml) | 用山顶练习自然搭配。 |
| E055 | [entrance](../entries/entrance-architecture.yml)（`entrance-architecture`） | 入口 | Wait for me at the entrance to the shrine. | shrine [`shrine-architecture`](../entries/shrine-architecture.yml) | 复用地点并练习 entrance to。 |
| E056 | [exit](../entries/exit-architecture.yml)（`exit-architecture`） | 出口 | The exit is at the top of the staircase. | staircase [`staircase-architecture`](../entries/staircase-architecture.yml) | 用楼梯说明出口的位置。 |
| E057 | [staircase](../entries/staircase-architecture.yml)（`staircase-architecture`） | 楼梯 | A narrow staircase leads down to the chamber. | chamber [`chamber-architecture`](../entries/chamber-architecture.yml) | 练习 staircase 作建筑内部路线。 |
| E058 | [bridge](../entries/bridge-architecture.yml)（`bridge-architecture`） | 桥梁 | The bridge crosses a deep canyon. | canyon [`canyon-terrain`](../entries/canyon-terrain.yml) | 用跨越峡谷体现桥梁的功能。 |
| E059 | [gate](../entries/gate-architecture.yml)（`gate-architecture`） | 大门 | The gate to the castle was closed. | castle [`castle-architecture`](../entries/castle-architecture.yml)、closed [`closed-general`](../entries/closed-general.yml) | 练习 gate to 的搭配。 |
| E060 | [inn](../entries/inn-architecture.yml)（`inn-architecture`） | 旅馆 | We stayed at an inn near the village. | village [`village-architecture`](../entries/village-architecture.yml) | 在住宿情境体现 inn。 |
| E061 | [well](../entries/well-architecture.yml)（`well-architecture`） | 水井 | The villagers drew water from the well. | water [`water-general`](../entries/water-general.yml) | 展示井与取水的常见搭配。 |
| E062 | [village](../entries/village-architecture.yml)（`village-architecture`） | 村庄 | The village has an inn and a general store. | inn [`inn-architecture`](../entries/inn-architecture.yml)、general store [`general-store-architecture`](../entries/general-store-architecture.yml) | 用常见建筑说明村庄规模。 |
| E063 | [tower](../entries/tower-architecture.yml)（`tower-architecture`） | 高塔 | We could see the castle from the top of the tower. | castle [`castle-architecture`](../entries/castle-architecture.yml) | 用高处视野练习 tower。 |
| E064 | [chamber](../entries/chamber-architecture.yml)（`chamber-architecture`） | 房间、密室 | A heavy door leads to the chamber. | door [`door-architecture`](../entries/door-architecture.yml) | 用门界定独立房间。 |
| E065 | [statue](../entries/statue-architecture.yml)（`statue-architecture`） | 雕像 | Meet me by the statue outside the temple. | temple [`temple-architecture`](../entries/temple-architecture.yml) | 用雕像作会合地标。 |
| E066 | [surface](../entries/surface-terrain.yml)（`surface-terrain`） | 地表 | We returned to the surface after exploring the cave. | cave [`cave-architecture`](../entries/cave-architecture.yml) | 从洞内回到地面体现义项。 |
| E067 | [underground](../entries/underground-general.yml)（`underground-general`） | 地下的 | An underground passage connects the cave to the castle. | cave [`cave-architecture`](../entries/cave-architecture.yml)、castle [`castle-architecture`](../entries/castle-architecture.yml) | 让 underground 修饰通道而非用作副词。 |
| E068 | [door](../entries/door-architecture.yml)（`door-architecture`） | 门。 | Close the door when you leave the chamber. | chamber [`chamber-architecture`](../entries/chamber-architecture.yml) | 用门连接房间与离开的动作。 |
| E069 | [shrine](../entries/shrine-architecture.yml)（`shrine-architecture`） | 神龛；圣祠；供奉或祭祀的场所。 | A small shrine stands at the edge of the village. | village [`village-architecture`](../entries/village-architecture.yml) | 体现通用的圣祠义。 |
| E070 | [castle](../entries/castle-architecture.yml)（`castle-architecture`） | 城堡 | The trail climbs from the river to the castle. | trail [`trail-path`](../entries/trail-path.yml)、river [`river-terrain`](../entries/river-terrain.yml) | 以地标交代路线。 |
| E071 | [temple](../entries/temple-architecture.yml)（`temple-architecture`） | 神殿、寺庙 | The temple is visible from across the lake. | lake [`lake-terrain`](../entries/lake-terrain.yml) | 把神殿作为远处可辨认的建筑。 |
| E072 | [general store](../entries/general-store-architecture.yml)（`general-store-architecture`） | 杂货店 | We bought salt and oil at the general store. | salt [`salt-food`](../entries/salt-food.yml)、oil [`oil-food`](../entries/oil-food.yml) | 用常见商品说明杂货店的用途。 |
| E073 | [lava](../entries/lava-terrain.yml)（`lava-terrain`） | 熔岩 | Lava flowed out of the crater. | crater [`crater-terrain`](../entries/crater-terrain.yml) | 通过流动提示 lava 的熔融岩石义。 |
| E074 | [sky](../entries/sky-terrain.yml)（`sky-terrain`） | 天空 | We saw lightning light up the sky. | lightning [`lightning-terrain`](../entries/lightning-terrain.yml) | 把天空放进具体景象。 |
| E075 | [wind](../entries/wind-terrain.yml)（`wind-terrain`） | 风。 | The wind filled the sail and pushed us forward. | sail [`sail-watercraft`](../entries/sail-watercraft.yml) | 用帆受风体现 wind。 |
| E076 | [landing](../entries/landing-general.yml)（`landing-general`） | 着陆；登陆；登岸处。 | The pilot made a smooth landing. | pilot [`pilot-general`](../entries/pilot-general.yml) | 练习 make a landing 的常用搭配。 |

### 装备、战斗与装置

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 拟补理由 |
| --- | --- | --- | --- | --- | --- |
| E077 | [helmet](../entries/helmet-clothing.yml)（`helmet-clothing`） | 头盔 | Put on your helmet before you pick up the shield. | shield [`shield-weapon`](../entries/shield-weapon.yml) | 通过穿戴和持物区分装备。 |
| E078 | [armor](../entries/armor-equipment.yml)（`armor-equipment`） | 护甲 | I packed my armor before heading into the mountains. | mountain [`mountain-terrain`](../entries/mountain-terrain.yml) | 交代出发前准备护甲的场景。 |
| E079 | [cold resistance](../entries/cold-resistance-combat.yml)（`cold-resistance-combat`） | 耐寒；承受寒冷环境影响的能力。 | Wear armor that offers cold resistance. | armor [`armor-equipment`](../entries/armor-equipment.yml) | 说明耐寒属性可以由装备提供。 |
| E080 | [boots](../entries/boots-clothing.yml)（`boots-clothing`） | 靴子 | My boots were soaked after we crossed the river. | river [`river-terrain`](../entries/river-terrain.yml) | 用涉水体现鞋靴的复数形式。 |
| E081 | [hood](../entries/hood-clothing.yml)（`hood-clothing`） | 兜帽 | I pulled up my hood when the wind picked up. | wind [`wind-terrain`](../entries/wind-terrain.yml) | 在起风时体现兜帽的实际用途。 |
| E082 | [mask](../entries/mask-clothing.yml)（`mask-clothing`） | 面具 | The mask covered most of her face. | — | 用位置和作用限定面具义。 |
| E083 | [robe](../entries/robe-clothing.yml)（`robe-clothing`） | 长袍 | The sage wore a long robe. | sage [`sage-general`](../entries/sage-general.yml) | 用角色外观说明 robe。 |
| E084 | [torch](../entries/torch-weapon.yml)（`torch-weapon`） | 火把 | Hold the torch high so we can see the staircase. | staircase [`staircase-architecture`](../entries/staircase-architecture.yml) | 明确是持握的照明用火把。 |
| E085 | [axe](../entries/axe-weapon.yml)（`axe-weapon`） | 斧头 | Use an axe to cut the fallen tree. | tree [`tree-terrain`](../entries/tree-terrain.yml) | 用砍木头的场景连接工具。 |
| E086 | [hammer](../entries/hammer-weapon.yml)（`hammer-weapon`） | 锤子 | Tap the stake into the ground with a hammer. | stake [`stake-engineering`](../entries/stake-engineering.yml) | 用实际动作体现工具搭配。 |
| E087 | [weapon](../entries/weapon-weapon.yml)（`weapon-weapon`） | 武器。 | The soldier lowered his weapon. | soldier [`soldier-general`](../entries/soldier-general.yml) | 用持械人物体现通用义。 |
| E088 | [sword](../entries/sword-weapon.yml)（`sword-weapon`） | 剑 | The knight drew his sword. | knight [`knight-general`](../entries/knight-general.yml) | 复用骑士，练习 draw a sword。 |
| E089 | [arrow](../entries/arrow-weapon.yml)（`arrow-weapon`） | 箭 | The arrow hit the center of the target. | target [`target-combat`](../entries/target-combat.yml) | 用射中靶心说明箭的用途。 |
| E090 | [critical hit](../entries/critical-hit-combat.yml)（`critical-hit-combat`） | 暴击 | The first arrow scored a critical hit. | arrow [`arrow-weapon`](../entries/arrow-weapon.yml) | 复用弓箭场景，练习 score a critical hit。 |
| E091 | [defense](../entries/defense-combat.yml)（`defense-combat`） | 防御力 | This armor offers better defense than my old tunic. | armor [`armor-equipment`](../entries/armor-equipment.yml)、tunic [`tunic-clothing`](../entries/tunic-clothing.yml) | 用防具比较说明防御属性。 |
| E092 | [damage](../entries/damage-combat.yml)（`damage-combat`） | 伤害 | The armor reduced the damage from the hit. | armor [`armor-equipment`](../entries/armor-equipment.yml) | 以单次命中说明伤害。 |
| E093 | [fan](../entries/fan-engineering.yml)（`fan-engineering`） | 风扇；扇子。 | Use the fan to keep the room cool. | — | 用降温体现风扇义。 |
| E094 | [battery](../entries/battery-engineering.yml)（`battery-engineering`） | 电池 | The device needs a new battery. | device [`device-engineering`](../entries/device-engineering.yml) | 用换电池体现供能关系。 |
| E095 | [device](../entries/device-engineering.yml)（`device-engineering`） | 装置；设备；为某种用途设计的器具。 | Turn off the device before changing its battery. | battery [`battery-engineering`](../entries/battery-engineering.yml) | 用更换电池前的操作体现装置义。 |
| E096 | [cart](../entries/cart-engineering.yml)（`cart-engineering`） | 小车；运货车。 | We used a cart to carry the equipment. | equipment [`equipment-equipment`](../entries/equipment-equipment.yml) | 说明运输用途。 |
| E097 | [wheel](../entries/wheel-engineering.yml)（`wheel-engineering`） | 轮子。 | One wheel on the cart is loose. | cart [`cart-engineering`](../entries/cart-engineering.yml) | 用可观察的问题练习轮子名词。 |
| E098 | [rocket](../entries/rocket-engineering.yml)（`rocket-engineering`） | 火箭。 | The rocket lifted off from the platform. | platform [`platform-architecture`](../entries/platform-architecture.yml) | 用升空时点体现火箭义。 |
| E099 | [platform](../entries/platform-architecture.yml)（`platform-architecture`） | 平台 | We stepped onto the platform at the top of the staircase. | staircase [`staircase-architecture`](../entries/staircase-architecture.yml) | 用可站立的平面体现建筑义。 |
| E100 | [hover](../entries/hover-general.yml)（`hover-general`） | 悬停；在空中保持相近位置。 | The balloon hovered just above the lake. | balloon [`balloon-engineering`](../entries/balloon-engineering.yml)、lake [`lake-terrain`](../entries/lake-terrain.yml) | 用 just above 表达位置大致不变。 |
| E101 | [balloon](../entries/balloon-engineering.yml)（`balloon-engineering`） | 气球。 | The balloon lifted the basket into the air. | — | 用载物升空体现气球义。 |
| E102 | [equipment](../entries/equipment-equipment.yml)（`equipment-equipment`） | 装备 | Check your equipment before climbing the mountain. | climb [`climb-general`](../entries/climb-general.yml)、mountain [`mountain-terrain`](../entries/mountain-terrain.yml) | 以攀登准备体现装备的集合义。 |
| E103 | [trousers](../entries/trousers-clothing.yml)（`trousers-clothing`） | 长裤 | These trousers fit over my boots. | boots [`boots-clothing`](../entries/boots-clothing.yml) | 在穿戴场景复习复数服装名词。 |
| E104 | [shirt](../entries/shirt-clothing.yml)（`shirt-clothing`） | 衬衫；上衣。 | I packed an extra shirt and a pair of trousers. | trousers [`trousers-clothing`](../entries/trousers-clothing.yml) | 用打包装备的场景串联衣物。 |
| E105 | [sleeve](../entries/sleeve-clothing.yml)（`sleeve-clothing`） | 袖子。 | He rolled up his sleeves before washing the pot. | pot [`pot-general`](../entries/pot-general.yml) | 练习 roll up one's sleeves 的字面用法。 |
| E106 | [headband](../entries/headband-clothing.yml)（`headband-clothing`） | 头带 | She wore a headband to keep her hair off her face. | — | 以佩戴用途体现头带义。 |
| E107 | [attack power](../entries/attack-power-combat.yml)（`attack-power-combat`） | 攻击力 | Compare the attack power of the two swords before you choose one. | sword [`sword-weapon`](../entries/sword-weapon.yml) | 用比较装备属性说明攻击力。 |
| E108 | [sled](../entries/sled-engineering.yml)（`sled-engineering`） | 雪橇；可在雪地等表面滑行的载具。 | We pulled the sled up the slope. | slope [`slope-terrain`](../entries/slope-terrain.yml) | 用搬运路径展示雪橇义。 |
| E109 | [stake](../entries/stake-engineering.yml)（`stake-engineering`） | 桩、固定钉 | Drive a stake into the ground with a hammer. | hammer [`hammer-weapon`](../entries/hammer-weapon.yml) | 练习 drive a stake into the ground。 |
| E110 | [stick](../entries/stick-general.yml)（`stick-general`） | 棍；条状或杆状物。 | He used a stick to stir the water. | water [`water-general`](../entries/water-general.yml) | 让 stick 明确指可握在手里的细棍。 |

### 烹饪与食材

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 拟补理由 |
| --- | --- | --- | --- | --- | --- |
| E111 | [wheat](../entries/wheat-food.yml)（`wheat-food`） | 小麦。 | This bread is made with wheat flour. | — | 用 wheat flour 场景说明谷物。 |
| E112 | [cook](../entries/cook-cooking.yml)（`cook-cooking`） | 烹饪 | Cook the salmon in a little oil. | salmon [`salmon-food`](../entries/salmon-food.yml)、oil [`oil-food`](../entries/oil-food.yml) | 用自然的食材和介质搭配。 |
| E113 | [fry](../entries/fry-cooking.yml)（`fry-cooking`） | 油煎；油炸；以热油烹饪。 | Fry the egg in a little butter. | egg [`egg-food`](../entries/egg-food.yml)、butter [`butter-food`](../entries/butter-food.yml) | 用油脂煎制的动作体现 fry。 |
| E114 | [meal](../entries/meal-cooking.yml)（`meal-cooking`） | 一餐、料理 | We cooked a simple meal with rice and vegetables. | cook [`cook-cooking`](../entries/cook-cooking.yml) | 以准备一餐体现 meal。 |
| E115 | [omelet](../entries/omelet-cooking.yml)（`omelet-cooking`） | 煎蛋卷 | I made a mushroom and cheese omelet. | mushroom [`mushroom-food`](../entries/mushroom-food.yml)、cheese [`cheese-food`](../entries/cheese-food.yml) | 复用常见煎蛋卷配料。 |
| E116 | [gourmet](../entries/gourmet-food.yml)（`gourmet-food`） | 美食的；讲究精美饮食的。 | The inn serves gourmet meals on weekends. | inn [`inn-architecture`](../entries/inn-architecture.yml)、meal [`meal-cooking`](../entries/meal-cooking.yml) | 让 gourmet 修饰经过讲究准备的料理。 |
| E117 | [butter](../entries/butter-food.yml)（`butter-food`） | 黄油。 | Add a little butter to the cooking pot. | cooking pot [`cooking-pot-cooking`](../entries/cooking-pot-cooking.yml) | 练习常见用量表达。 |
| E118 | [cooking pot](../entries/cooking-pot-cooking.yml)（`cooking-pot-cooking`） | 烹饪锅 | Cover the cooking pot while the stew simmers. | stew [`stew-cooking`](../entries/stew-cooking.yml)、simmer [`simmer-cooking`](../entries/simmer-cooking.yml) | 把容器与炖煮动作相连。 |
| E119 | [salt](../entries/salt-food.yml)（`salt-food`） | 盐。 | Taste the stew before adding more salt. | stew [`stew-cooking`](../entries/stew-cooking.yml) | 用尝味后的调味情境说明 salt。 |
| E120 | [oil](../entries/oil-food.yml)（`oil-food`） | 油。 | Heat a little oil before you fry the egg. | fry [`fry-cooking`](../entries/fry-cooking.yml)、egg [`egg-food`](../entries/egg-food.yml) | 用烹饪用油和煎制体现义项。 |
| E121 | [tomato](../entries/tomato-food.yml)（`tomato-food`） | 番茄。 | Slice the tomato before adding it to the salad. | — | 用准备食物的动作展示名词义。 |
| E122 | [sugar](../entries/sugar-food.yml)（`sugar-food`） | 糖。 | There is already enough sugar in the sauce. | sauce [`sauce-food`](../entries/sauce-food.yml) | 练习不可数用法和甜味调节。 |
| E123 | [truffle](../entries/truffle-food.yml)（`truffle-food`） | 松露；生长在地下的食用真菌。 | The chef shaved some truffle over the risotto. | risotto [`risotto-cooking`](../entries/risotto-cooking.yml) | 用实际配料搭配和切薄片体现食材。 |
| E124 | [greens](../entries/greens-food.yml)（`greens-food`） | 绿叶蔬菜。 | Serve the salmon with a side of greens. | salmon [`salmon-food`](../entries/salmon-food.yml) | 用 a side of 表达配菜。 |
| E125 | [salmon](../entries/salmon-food.yml)（`salmon-food`） | 三文鱼；鲑鱼。 | We grilled the salmon and served it with greens. | grill [`grill-cooking`](../entries/grill-cooking.yml)、greens [`greens-food`](../entries/greens-food.yml) | 展示鱼类在用餐时的表达。 |
| E126 | [carrot](../entries/carrot-food.yml)（`carrot-food`） | 胡萝卜。 | Slice the carrot and add it to the stew. | stew [`stew-cooking`](../entries/stew-cooking.yml) | 用处理食材的动作帮助记忆。 |
| E127 | [spicy](../entries/spicy-general.yml)（`spicy-general`） | 辛辣的；带香辛料味道的。 | Is the sauce too spicy for you? | sauce [`sauce-food`](../entries/sauce-food.yml) | 用询问口味体现辣度。 |
| E128 | [pepper](../entries/pepper-vegetable.yml)（`pepper-vegetable`） | 辣椒；甜椒；这里不指胡椒粉。 | I sliced a red pepper for the omelet. | omelet [`omelet-cooking`](../entries/omelet-cooking.yml) | 使用可切片的甜椒场景与胡椒粉区分。 |
| E129 | [honey](../entries/honey-food.yml)（`honey-food`） | 蜂蜜。 | Stir a spoonful of honey into the sauce. | sauce [`sauce-food`](../entries/sauce-food.yml) | 练习 honey 作不可数配料。 |
| E130 | [egg](../entries/egg-food.yml)（`egg-food`） | 蛋。 | Beat two eggs before you make the omelet. | omelet [`omelet-cooking`](../entries/omelet-cooking.yml) | 用复数和打蛋动作体现食材。 |
| E131 | [apple](../entries/apple-food.yml)（`apple-food`） | 苹果。 | She cut an apple into slices for the meal. | meal [`meal-cooking`](../entries/meal-cooking.yml) | 用切片和用餐场景体现普通水果义。 |
| E132 | [banana](../entries/banana-food.yml)（`banana-food`） | 香蕉。 | I had a banana with my porridge. | porridge [`porridge-cooking`](../entries/porridge-cooking.yml) | 用早餐场景串联自然搭配。 |
| E133 | [cheese](../entries/cheese-food.yml)（`cheese-food`） | 奶酪。 | I added cheese to the omelet just before serving it. | omelet [`omelet-cooking`](../entries/omelet-cooking.yml) | 用常见食材练习不可数用法。 |
| E134 | [fruit](../entries/fruit-food.yml)（`fruit-food`） | 水果。 | We had fresh fruit after the meal. | meal [`meal-cooking`](../entries/meal-cooking.yml) | 用 fresh fruit 体现集合义。 |
| E135 | [milk](../entries/milk-food.yml)（`milk-food`） | 奶；乳汁。 | Pour a little milk into the porridge. | porridge [`porridge-cooking`](../entries/porridge-cooking.yml) | 用液体用量体现不可数名词。 |
| E136 | [meat](../entries/meat-food.yml)（`meat-food`） | 肉；供食用的肉类。 | Cook the meat before adding it to the stew. | cook [`cook-cooking`](../entries/cook-cooking.yml)、stew [`stew-cooking`](../entries/stew-cooking.yml) | 用处理食材体现不可数名词。 |
| E137 | [radish](../entries/radish-food.yml)（`radish-food`） | 萝卜。 | She sliced a radish and a carrot for the salad. | carrot [`carrot-food`](../entries/carrot-food.yml) | 在常见食材场景中体现 radish 的可数用法。 |
| E138 | [spice](../entries/spice-food.yml)（`spice-food`） | 香辛料；调味香料。 | Add a little spice to the stew. | stew [`stew-cooking`](../entries/stew-cooking.yml) | 用调味动作练习 spice 的用法。 |

### 界面、地图与任务操作

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 拟补理由 |
| --- | --- | --- | --- | --- | --- |
| E139 | [menu](../entries/menu-ui.yml)（`menu-ui`） | 菜单；可供选择的项目列表。 | Open the menu to check your inventory. | inventory [`inventory-ui`](../entries/inventory-ui.yml) | 用界面入口和目标操作练习 menu。 |
| E140 | [inventory](../entries/inventory-ui.yml)（`inventory-ui`） | 物品清单；库存；游戏中的物品栏。 | Check your inventory before you buy more equipment. | equipment [`equipment-equipment`](../entries/equipment-equipment.yml) | 用购物前检查说明物品栏用途。 |
| E141 | [map](../entries/map-ui.yml)（`map-ui`） | 地图。 | Check the map before you cross the bridge. | bridge [`bridge-architecture`](../entries/bridge-architecture.yml) | 用路前确认体现 map 的使用。 |
| E142 | [pouch](../entries/pouch-ui.yml)（`pouch-ui`） | 小袋；随身袋。 | Keep the key in a small pouch. | — | 用携带小物的用途体现随身袋义。 |
| E143 | [quest](../entries/quest-game.yml)（`quest-game`） | 任务；追寻或探索。 | Select a quest to see where you need to go. | select [`select-general`](../entries/select-general.yml) | 把泛指任务放入选择目标的场景。 |
| E144 | [album](../entries/album-ui.yml)（`album-ui`） | 相册；收集照片或图片的册子。 | Open the album to find the photo you took in the cave. | find [`find-general`](../entries/find-general.yml)、cave [`cave-architecture`](../entries/cave-architecture.yml) | 用回看照片明确相册义。 |
| E145 | [profile](../entries/profile-ui.yml)（`profile-ui`） | 简介；概况。 | Read her profile to learn more about her research. | — | 用人物简介说明 profile 的义项。 |
| E146 | [system](../entries/system-ui.yml)（`system-ui`） | 系统；由相互联系的部分组成的整体。 | Open the system menu to check the settings. | menu [`menu-ui`](../entries/menu-ui.yml) | 用系统菜单辨认 system 的界面用法。 |
| E147 | [Adventure Log](../entries/adventure-log-zelda.yml)（`adventure-log-zelda`） | 冒险笔记；《王国之泪》中的界面类别或功能名称。 | Open the Adventure Log and select a quest. | select [`select-general`](../entries/select-general.yml)、quest [`quest-game`](../entries/quest-game.yml) | 用已有玩法 Notes 支持的操作辨认界面。 |
| E148 | [Main Quests](../entries/main-quests-zelda.yml)（`main-quests-zelda`） | 主剧情挑战；《王国之泪》中的界面类别或功能名称。 | Open Main Quests in the Adventure Log to review your current objective. | Adventure Log [`adventure-log-zelda`](../entries/adventure-log-zelda.yml) | 区分类别和具体任务。 |
| E149 | [Side Quests](../entries/side-quests-zelda.yml)（`side-quests-zelda`） | 迷你挑战；《王国之泪》中的界面类别或功能名称。 | Check Side Quests in the Adventure Log before leaving the village. | Adventure Log [`adventure-log-zelda`](../entries/adventure-log-zelda.yml)、village [`village-architecture`](../entries/village-architecture.yml) | 用菜单位置帮助辨认标签。 |
| E150 | [Character Profiles](../entries/character-profiles-zelda.yml)（`character-profiles-zelda`） | 人物名录；《王国之泪》中的界面类别或功能名称。 | Open Character Profiles to read about a character you met. | — | 用界面用途帮助认读名称。 |
| E151 | [Special Controls](../entries/special-controls-zelda.yml)（`special-controls-zelda`） | 特殊动作；《王国之泪》中的界面类别或功能名称。 | Check Special Controls in the System menu if you forget a move. | system [`system-ui`](../entries/system-ui.yml)、menu [`menu-ui`](../entries/menu-ui.yml)、forget [`forget-general`](../entries/forget-general.yml) | 用已有操作路径辨认标签。 |
| E152 | [Hyrule Compendium](../entries/hyrule-compendium-zelda.yml)（`hyrule-compendium-zelda`） | 海拉鲁图鉴；《王国之泪》中的界面类别或功能名称。 | Take a photo of a monster to add it to the Hyrule Compendium. | — | 用拍照登记场景补充专名。 |

### 少量高价值专名与任务标题

| 编号 | 词条（稳定 ID） | 当前义项 | 拟补 Example | 复用词与稳定 ID | 拟补理由 |
| --- | --- | --- | --- | --- | --- |
| E153 | [Purah Pad](../entries/purah-pad-zelda.yml)（`purah-pad-zelda`） | 普尔亚平板；林克使用的多功能装置。 | Use the Purah Pad to check the map. | map [`map-ui`](../entries/map-ui.yml) | 把装置名和常用操作相连。 |
| E154 | [Paraglider](../entries/paraglider-zelda.yml)（`paraglider-zelda`） | 滑翔帆；本作用于空中滑翔的装备。 | Open the Paraglider to glide down from the cliff. | glide [`glide-general`](../entries/glide-general.yml)、cliff [`cliff-terrain`](../entries/cliff-terrain.yml) | 把装备名和动作区分开。 |
| E155 | [Lightroot](../entries/lightroot-zelda.yml)（`lightroot-zelda`） | 破魔之根；地底可激活并照亮周围的特殊根状地点。 | Activate the Lightroot to light up the area. | — | 用名称对应游戏内辨认动作和效果。 |
| E156 | [Skyview Tower](../entries/skyview-tower-zelda.yml)（`skyview-tower-zelda`） | 鸟望台；用于调查区域地图的塔状设施。 | Look for a Skyview Tower when you want to fill in more of the map. | map [`map-ui`](../entries/map-ui.yml) | 用探索目标体现设施的实用性。 |
| E157 | [Hestu](../entries/hestu-zelda.yml)（`hestu-zelda`） | 伯库林；帮助扩充背包容量的克洛格。 | Give Hestu a Korok Seed to expand your inventory. | Korok Seed [`korok-seed-zelda`](../entries/korok-seed-zelda.yml)、inventory [`inventory-ui`](../entries/inventory-ui.yml) | 用经 Notes 记录的交换帮助辨认人物。 |
| E158 | [Korok Seed](../entries/korok-seed-zelda.yml)（`korok-seed-zelda`） | 克洛格的果实；与克洛格和背包扩充有关的收集物品。 | Take your Korok Seeds to Hestu when you need more inventory space. | Hestu [`hestu-zelda`](../entries/hestu-zelda.yml)、inventory [`inventory-ui`](../entries/inventory-ui.yml) | 用可执行的目的说明种子用途。 |
| E159 | [Josha](../entries/josha-zelda.yml)（`josha-zelda`） | 乔舒亚；研究地底的调查人员。 | Show Josha the photo of the statue. | statue [`statue-architecture`](../entries/statue-architecture.yml) | 用地底调查回报说明人物和任务的联系。 |
| E160 | [Impa](../entries/impa-zelda.yml)（`impa-zelda`） | 英帕；希卡族长者。 | Talk to Impa near New Serenne Stable about the geoglyph. | New Serenne Stable [`new-serenne-stable-zelda`](../entries/new-serenne-stable-zelda.yml)、geoglyph [`geoglyph-game`](../entries/geoglyph-game.yml) | 用初次调查场景辨认人物、地名与任务线索。 |
| E161 | [New Serenne Stable](../entries/new-serenne-stable-zelda.yml)（`new-serenne-stable-zelda`） | 新玛丽塔驿站；从海拉鲁平原向西北旅行时可经过的驿站 | Look for Impa in the field near New Serenne Stable. | Impa [`impa-zelda`](../entries/impa-zelda.yml) | 用附近的任务人物帮助辨认驿站。 |
| E162 | [Lookout Landing](../entries/lookout-landing-zelda.yml)（`lookout-landing-zelda`） | 监视堡垒；《王国之泪》中的地点或设施。 | Return to Lookout Landing to speak with Purah. | Purah [`purah-zelda`](../entries/purah-zelda.yml) | 用与人物交谈的目的辨认据点。 |
| E163 | [Tulin of Rito Village](../entries/tulin-of-rito-village-zelda.yml)（`tulin-of-rito-village-zelda`） | 利特村的丘栗；《王国之泪》的主线任务名称 | Select “Tulin of Rito Village” in the Adventure Log to view the quest objective. | select [`select-general`](../entries/select-general.yml)、Adventure Log [`adventure-log-zelda`](../entries/adventure-log-zelda.yml)、quest [`quest-game`](../entries/quest-game.yml) | 呈现完整标题和辨认位置。 |
| E164 | [Potential Princess Sightings!](../entries/potential-princess-sightings-zelda.yml)（`potential-princess-sightings-zelda`） | 塞尔达公主的疑似目击传闻；在各驿站寻找线索的支线冒险 | Talk to Traysi at the Lucky Clover Gazette to begin “Potential Princess Sightings!” | Lucky Clover Gazette [`lucky-clover-gazette-zelda`](../entries/lucky-clover-gazette-zelda.yml) | 保留标点，说明从哪里接到任务。 |
| E165 | [Gatakis Shrine](../entries/gatakis-shrine-zelda.yml)（`gatakis-shrine-zelda`） | 利特村的神庙；挑战主题为 Ride the Winds | Use the updraft to glide through Gatakis Shrine. | updraft [`updraft-flight`](../entries/updraft-flight.yml)、glide [`glide-general`](../entries/glide-general.yml) | 把地名与可查证的上升气流关卡联系起来。 |
| E166 | [Great Abandoned Central Mine](../entries/great-abandoned-central-mine-zelda.yml)（`great-abandoned-central-mine-zelda`） | 中央大废矿；《王国之泪》中的地点或设施。 | Look for a Construct at the Great Abandoned Central Mine. | Construct [`construct-being-zelda`](../entries/construct-being-zelda.yml) | 用当地魔像帮助识别完整地图地名。 |
| E167 | [Makurukis Shrine](../entries/makurukis-shrine-zelda.yml)（`makurukis-shrine-zelda`） | 《王国之泪》中的神庙；挑战主题为 Combat Training: Archery | Practice archery in Makurukis Shrine. | archery [`archery-combat`](../entries/archery-combat.yml) | 把地点名与射箭训练主题相连。 |
| E168 | [Rito Village](../entries/rito-village-zelda.yml)（`rito-village-zelda`） | 利特村；《王国之泪》中的地点或设施。 | Follow the main road toward Rito Village. | — | 用行进方向练习地名。 |

## 游戏语境核对

- Adventure Log、Main Quests、Side Quests、Character Profiles 和 Special Controls 的例句取材于对应词条的玩法 Notes。对话和路线句用于帮助辨认界面或地点。
- 参考游戏任务流程核对了乔舒亚收照片、白诘报社接任务和 Gatakis Shrine 的上升气流。中央大废矿的 Construct 来自已有词条 Notes。[地底拍照任务](https://www.zeldadungeon.net/wiki/Camera_Work_in_the_Depths) · [报社任务](https://www.zeldadungeon.net/wiki/Potential_Princess_Sightings!) · [Gatakis Shrine](https://questfern.com/totk/shrines/gatakis-shrine/) · [中央大废矿](../entries/great-abandoned-central-mine-zelda.yml)

## 未拟补清单

240 条空缺本轮保留。待审项目已按稳定 ID 归档，尚未拟写逐条可批准的文本。

### 待审通用词与术语（74 条）

有些词可补通用用法。下一批先复核其义项及与本批示例的重叠，再选自然的搭配。

[`armored-combat`](../entries/armored-combat.yml) · [`armory-architecture`](../entries/armory-architecture.yml) · [`arowana-general`](../entries/arowana-general.yml) · [`bandanna-clothing`](../entries/bandanna-clothing.yml) · [`bass-food`](../entries/bass-food.yml) · [`blessing-general`](../entries/blessing-general.yml) · [`bomb-weapon`](../entries/bomb-weapon.yml)

[`boomerang-weapon`](../entries/boomerang-weapon.yml) · [`broadsword-weapon`](../entries/broadsword-weapon.yml) · [`calamity-story`](../entries/calamity-story.yml) · [`cannon-engineering`](../entries/cannon-engineering.yml) · [`champion-general`](../entries/champion-general.yml) · [`citadel-architecture`](../entries/citadel-architecture.yml) · [`civilization-general`](../entries/civilization-general.yml)

[`club-weapon`](../entries/club-weapon.yml) · [`colossal-combat`](../entries/colossal-combat.yml) · [`compendium-general`](../entries/compendium-general.yml) · [`corrupted-combat`](../entries/corrupted-combat.yml) · [`decayed-general`](../entries/decayed-general.yml) · [`demon-story`](../entries/demon-story.yml) · [`depths-terrain`](../entries/depths-terrain.yml)

[`dispenser-engineering`](../entries/dispenser-engineering.yml) · [`dragon-story`](../entries/dragon-story.yml) · [`energize-general`](../entries/energize-general.yml) · [`enhancement-general`](../entries/enhancement-general.yml) · [`enormous-combat`](../entries/enormous-combat.yml) · [`factory-architecture`](../entries/factory-architecture.yml) · [`forge-architecture`](../entries/forge-architecture.yml)

[`fortress-architecture`](../entries/fortress-architecture.yml) · [`fountain-architecture`](../entries/fountain-architecture.yml) · [`frog-general`](../entries/frog-general.yml) · [`geoglyph-game`](../entries/geoglyph-game.yml) · [`guardian-general`](../entries/guardian-general.yml) · [`halberd-weapon`](../entries/halberd-weapon.yml) · [`hand-general`](../entries/hand-general.yml)

[`head-general`](../entries/head-general.yml) · [`headdress-clothing`](../entries/headdress-clothing.yml) · [`heat-resistance-combat`](../entries/heat-resistance-combat.yml) · [`helm-clothing`](../entries/helm-clothing.yml) · [`hero-general`](../entries/hero-general.yml) · [`hideout-architecture`](../entries/hideout-architecture.yml) · [`homing-engineering`](../entries/homing-engineering.yml)

[`hydrant-engineering`](../entries/hydrant-engineering.yml) · [`jar-general`](../entries/jar-general.yml) · [`king-general`](../entries/king-general.yml) · [`knight-general`](../entries/knight-general.yml) · [`leggings-clothing`](../entries/leggings-clothing.yml) · [`light-engineering`](../entries/light-engineering.yml) · [`lightning-terrain`](../entries/lightning-terrain.yml)

[`lookout-general`](../entries/lookout-general.yml) · [`mighty-general`](../entries/mighty-general.yml) · [`mine-architecture`](../entries/mine-architecture.yml) · [`pad-general`](../entries/pad-general.yml) · [`pot-general`](../entries/pot-general.yml) · [`prince-general`](../entries/prince-general.yml) · [`princess-general`](../entries/princess-general.yml)

[`queen-general`](../entries/queen-general.yml) · [`resistance-general`](../entries/resistance-general.yml) · [`ring-general`](../entries/ring-general.yml) · [`rod-general`](../entries/rod-general.yml) · [`rupee-game`](../entries/rupee-game.yml) · [`sage-general`](../entries/sage-general.yml) · [`shock-resistance-combat`](../entries/shock-resistance-combat.yml)

[`sneaky-general`](../entries/sneaky-general.yml) · [`soldier-general`](../entries/soldier-general.yml) · [`spirit-story`](../entries/spirit-story.yml) · [`stabilizer-engineering`](../entries/stabilizer-engineering.yml) · [`stone-general`](../entries/stone-general.yml) · [`tights-clothing`](../entries/tights-clothing.yml) · [`trident-weapon`](../entries/trident-weapon.yml)

[`undead-combat`](../entries/undead-combat.yml) · [`upheaval-story`](../entries/upheaval-story.yml) · [`warrior-general`](../entries/warrior-general.yml) · [`wing-engineering`](../entries/wing-engineering.yml)

### 待审游戏名称与专门用语（162 条）

包含装备、材料、敌人、地点、能力等名称。通用的 “I found X” 存在学习价值有限的问题。有可辨认的正规拼写、用途或任务位置时再选。

[`aerocuda-zelda`](../entries/aerocuda-zelda.yml) · [`ancient-arowana-zelda`](../entries/ancient-arowana-zelda.yml) · [`attack-up-zelda`](../entries/attack-up-zelda.yml) · [`autobuild-zelda`](../entries/autobuild-zelda.yml) · [`beam-emitter-zelda`](../entries/beam-emitter-zelda.yml) · [`big-battery-zelda`](../entries/big-battery-zelda.yml) · [`big-wheel-zelda`](../entries/big-wheel-zelda.yml)

[`bokoblin-zelda`](../entries/bokoblin-zelda.yml) · [`boss-bokoblin-zelda`](../entries/boss-bokoblin-zelda.yml) · [`brightcap-zelda`](../entries/brightcap-zelda.yml) · [`captain-construct-zelda`](../entries/captain-construct-zelda.yml) · [`chuchu-zelda`](../entries/chuchu-zelda.yml) · [`climbing-gear-zelda`](../entries/climbing-gear-zelda.yml) · [`colgera-zelda`](../entries/colgera-zelda.yml)

[`construct-being-zelda`](../entries/construct-being-zelda.yml) · [`construct-factory-zelda`](../entries/construct-factory-zelda.yml) · [`construct-head-zelda`](../entries/construct-head-zelda.yml) · [`courser-bee-honey-zelda`](../entries/courser-bee-honey-zelda.yml) · [`crystal-refinery-zelda`](../entries/crystal-refinery-zelda.yml) · [`death-mountain-zelda`](../entries/death-mountain-zelda.yml) · [`defense-up-zelda`](../entries/defense-up-zelda.yml)

[`demon-dragon-zelda`](../entries/demon-dragon-zelda.yml) · [`demon-king-ganondorf-zelda`](../entries/demon-king-ganondorf-zelda.yml) · [`demon-king-zelda`](../entries/demon-king-zelda.yml) · [`demon-kings-bow-zelda`](../entries/demon-kings-bow-zelda.yml) · [`device-dispenser-zelda`](../entries/device-dispenser-zelda.yml) · [`draconification-zelda`](../entries/draconification-zelda.yml) · [`endura-carrot-zelda`](../entries/endura-carrot-zelda.yml)

[`endura-shroom-zelda`](../entries/endura-shroom-zelda.yml) · [`evermean-zelda`](../entries/evermean-zelda.yml) · [`fierce-deity-armor-zelda`](../entries/fierce-deity-armor-zelda.yml) · [`fire-temple-zelda`](../entries/fire-temple-zelda.yml) · [`flame-emitter-zelda`](../entries/flame-emitter-zelda.yml) · [`flamebreaker-armor-zelda`](../entries/flamebreaker-armor-zelda.yml) · [`flux-construct-zelda`](../entries/flux-construct-zelda.yml)

[`forgotten-temple-zelda`](../entries/forgotten-temple-zelda.yml) · [`froggy-sleeve-zelda`](../entries/froggy-sleeve-zelda.yml) · [`frost-emitter-zelda`](../entries/frost-emitter-zelda.yml) · [`frox-zelda`](../entries/frox-zelda.yml) · [`ganondorf-zelda`](../entries/ganondorf-zelda.yml) · [`gerudo-desert-zelda`](../entries/gerudo-desert-zelda.yml) · [`gerudo-town-zelda`](../entries/gerudo-town-zelda.yml)

[`gerudo-zelda`](../entries/gerudo-zelda.yml) · [`gibdo-zelda`](../entries/gibdo-zelda.yml) · [`gleeok-zelda`](../entries/gleeok-zelda.yml) · [`glide-shirt-zelda`](../entries/glide-shirt-zelda.yml) · [`gloom-recovery-zelda`](../entries/gloom-recovery-zelda.yml) · [`gloom-resistance-zelda`](../entries/gloom-resistance-zelda.yml) · [`gloom-spawn-zelda`](../entries/gloom-spawn-zelda.yml)

[`gloom-sword-zelda`](../entries/gloom-sword-zelda.yml) · [`gloom-zelda`](../entries/gloom-zelda.yml) · [`golden-apple-zelda`](../entries/golden-apple-zelda.yml) · [`goron-city-zelda`](../entries/goron-city-zelda.yml) · [`goron-spice-zelda`](../entries/goron-spice-zelda.yml) · [`goron-zelda`](../entries/goron-zelda.yml) · [`great-deku-tree-zelda`](../entries/great-deku-tree-zelda.yml)

[`great-eagle-bow-zelda`](../entries/great-eagle-bow-zelda.yml) · [`great-sky-island-zelda`](../entries/great-sky-island-zelda.yml) · [`hateno-village-zelda`](../entries/hateno-village-zelda.yml) · [`hearty-radish-zelda`](../entries/hearty-radish-zelda.yml) · [`hearty-salmon-zelda`](../entries/hearty-salmon-zelda.yml) · [`hearty-truffle-zelda`](../entries/hearty-truffle-zelda.yml) · [`hinox-zelda`](../entries/hinox-zelda.yml)

[`homing-cart-zelda`](../entries/homing-cart-zelda.yml) · [`horriblin-zelda`](../entries/horriblin-zelda.yml) · [`hover-stone-zelda`](../entries/hover-stone-zelda.yml) · [`hudson-zelda`](../entries/hudson-zelda.yml) · [`hylian-hood-zelda`](../entries/hylian-hood-zelda.yml) · [`hylian-shield-zelda`](../entries/hylian-shield-zelda.yml) · [`hylian-tunic-zelda`](../entries/hylian-tunic-zelda.yml)

[`hylian-zelda`](../entries/hylian-zelda.yml) · [`hyrule-bass-zelda`](../entries/hyrule-bass-zelda.yml) · [`hyrule-castle-zelda`](../entries/hyrule-castle-zelda.yml) · [`hyrule-zelda`](../entries/hyrule-zelda.yml) · [`kakariko-village-zelda`](../entries/kakariko-village-zelda.yml) · [`keese-zelda`](../entries/keese-zelda.yml) · [`key-items-zelda`](../entries/key-items-zelda.yml)

[`king-gleeok-zelda`](../entries/king-gleeok-zelda.yml) · [`knights-broadsword-zelda`](../entries/knights-broadsword-zelda.yml) · [`korok-forest-zelda`](../entries/korok-forest-zelda.yml) · [`korok-zelda`](../entries/korok-zelda.yml) · [`light-dragon-zelda`](../entries/light-dragon-zelda.yml) · [`light-of-blessing-zelda`](../entries/light-of-blessing-zelda.yml) · [`lightning-temple-zelda`](../entries/lightning-temple-zelda.yml)

[`like-like-zelda`](../entries/like-like-zelda.yml) · [`link-zelda`](../entries/link-zelda.yml) · [`lizalfos-zelda`](../entries/lizalfos-zelda.yml) · [`lucky-clover-gazette-zelda`](../entries/lucky-clover-gazette-zelda.yml) · [`lurelin-village-zelda`](../entries/lurelin-village-zelda.yml) · [`lynel-zelda`](../entries/lynel-zelda.yml) · [`magic-rod-zelda`](../entries/magic-rod-zelda.yml)

[`marbled-gohma-zelda`](../entries/marbled-gohma-zelda.yml) · [`master-kohga-zelda`](../entries/master-kohga-zelda.yml) · [`master-sword-zelda`](../entries/master-sword-zelda.yml) · [`mighty-bananas-zelda`](../entries/mighty-bananas-zelda.yml) · [`miners-mask-zelda`](../entries/miners-mask-zelda.yml) · [`mineru-zelda`](../entries/mineru-zelda.yml) · [`moblin-zelda`](../entries/moblin-zelda.yml)

[`mucktorok-zelda`](../entries/mucktorok-zelda.yml) · [`octorok-zelda`](../entries/octorok-zelda.yml) · [`oromuwak-shrine-zelda`](../entries/oromuwak-shrine-zelda.yml) · [`paya-zelda`](../entries/paya-zelda.yml) · [`phantom-ganon-zelda`](../entries/phantom-ganon-zelda.yml) · [`portable-pot-zelda`](../entries/portable-pot-zelda.yml) · [`princess-zelda-zelda`](../entries/princess-zelda-zelda.yml)

[`puffshroom-zelda`](../entries/puffshroom-zelda.yml) · [`purah-zelda`](../entries/purah-zelda.yml) · [`queen-gibdo-zelda`](../entries/queen-gibdo-zelda.yml) · [`rauru-zelda`](../entries/rauru-zelda.yml) · [`raw-gourmet-meat-zelda`](../entries/raw-gourmet-meat-zelda.yml) · [`raw-prime-meat-zelda`](../entries/raw-prime-meat-zelda.yml) · [`riju-zelda`](../entries/riju-zelda.yml)

[`rito-zelda`](../entries/rito-zelda.yml) · [`robbie-zelda`](../entries/robbie-zelda.yml) · [`royal-broadsword-zelda`](../entries/royal-broadsword-zelda.yml) · [`scimitar-of-the-seven-zelda`](../entries/scimitar-of-the-seven-zelda.yml) · [`secret-stone-zelda`](../entries/secret-stone-zelda.yml) · [`seized-construct-zelda`](../entries/seized-construct-zelda.yml) · [`sheikah-zelda`](../entries/sheikah-zelda.yml)

[`shock-emitter-zelda`](../entries/shock-emitter-zelda.yml) · [`shrine-quests-zelda`](../entries/shrine-quests-zelda.yml) · [`side-adventures-zelda`](../entries/side-adventures-zelda.yml) · [`sidon-zelda`](../entries/sidon-zelda.yml) · [`silent-princess-zelda`](../entries/silent-princess-zelda.yml) · [`sky-island-zelda`](../entries/sky-island-zelda.yml) · [`skyshroom-zelda`](../entries/skyshroom-zelda.yml)

[`slip-resistance-zelda`](../entries/slip-resistance-zelda.yml) · [`small-wheel-zelda`](../entries/small-wheel-zelda.yml) · [`snowquill-tunic-zelda`](../entries/snowquill-tunic-zelda.yml) · [`soldier-construct-zelda`](../entries/soldier-construct-zelda.yml) · [`soldiers-broadsword-zelda`](../entries/soldiers-broadsword-zelda.yml) · [`sonia-zelda`](../entries/sonia-zelda.yml) · [`speed-up-zelda`](../entries/speed-up-zelda.yml)

[`spicy-pepper-zelda`](../entries/spicy-pepper-zelda.yml) · [`spirit-temple-zelda`](../entries/spirit-temple-zelda.yml) · [`stealth-mask-zelda`](../entries/stealth-mask-zelda.yml) · [`stealth-up-zelda`](../entries/stealth-up-zelda.yml) · [`steering-stick-zelda`](../entries/steering-stick-zelda.yml) · [`stone-talus-zelda`](../entries/stone-talus-zelda.yml) · [`sundelion-zelda`](../entries/sundelion-zelda.yml)

[`tabantha-bridge-stable-zelda`](../entries/tabantha-bridge-stable-zelda.yml) · [`tabantha-great-bridge-zelda`](../entries/tabantha-great-bridge-zelda.yml) · [`tarrey-town-zelda`](../entries/tarrey-town-zelda.yml) · [`teba-zelda`](../entries/teba-zelda.yml) · [`temple-of-time-zelda`](../entries/temple-of-time-zelda.yml) · [`the-depths-zelda`](../entries/the-depths-zelda.yml) · [`time-bomb-zelda`](../entries/time-bomb-zelda.yml)

[`travelers-sword-zelda`](../entries/travelers-sword-zelda.yml) · [`tulin-zelda`](../entries/tulin-zelda.yml) · [`water-temple-zelda`](../entries/water-temple-zelda.yml) · [`wind-temple-zelda`](../entries/wind-temple-zelda.yml) · [`wizzrobe-zelda`](../entries/wizzrobe-zelda.yml) · [`yiga-clan-hideout-zelda`](../entries/yiga-clan-hideout-zelda.yml) · [`yiga-clan-zelda`](../entries/yiga-clan-zelda.yml)

[`yona-zelda`](../entries/yona-zelda.yml) · [`yunobo-zelda`](../entries/yunobo-zelda.yml) · [`zonai-device-zelda`](../entries/zonai-device-zelda.yml) · [`zonai-zelda`](../entries/zonai-zelda.yml) · [`zonaite-zelda`](../entries/zonaite-zelda.yml) · [`zora-armor-zelda`](../entries/zora-armor-zelda.yml) · [`zora-zelda`](../entries/zora-zelda.yml)

[`zoras-domain-zelda`](../entries/zoras-domain-zelda.yml)

### 建议暂缓（4 条）

这些词条有明确的语境或义项限制。

- [`dagger-weapon`](../entries/dagger-weapon.yml)。保留通用匕首义。现有项目语境没有可核实的独立匕首实例，本轮未拟写泛用句。
- [`eagle-general`](../entries/eagle-general.yml)。保留通用鹰义。本轮未找到可与本作直接对应的鸟种，后续可考虑清楚的通用语境。
- [`electro-cooking`](../entries/electro-cooking.yml)。料理名中的构成成分。先保留现有 Notes，后续有值得辨认的完整料理名再提议。
- [`lex-name-element`](../entries/lex-name-element.yml)。名称片段。现有释义和 Notes 已提供词汇联想，例句若写成 lex 的独立用法会误导。

## 获批后的实施与验证

1. 重查 Git 状态和当前 YAML，确认获批的稳定 ID、Meaning 和空缺状态。记录实施前 YAML、导出和媒体哈希。若已有 Example，先核对变化再处理。
2. 仅向获批词条添加表中的原句，保留其他字段和已有例句。运行以下命令。

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

3. 在同一源码下再次构建并比较字节。按稳定 ID 对照基线，核对获批 Example 的文本、非获批行、其他导出列、StudyOrder、TTSLanguage、媒体引用和媒体哈希。单独检查计划的本地链接和空白。
4. 在计划中记录实际实施项和剩余空缺。分别记录静态导出验证、例句朗读和 Anki 实测情况。计划批准范围限例句增补，不涉及提交、推送或 Anki 数据。

计划阶段已核对 408 条空缺的分配、连续编号、拟补句的全句重复、复用稳定 ID 和本地链接。此次只新增本文。

## 实施结果

- 按批准原文补充了 E001–E168。全库有 Example 的词条从 1,560 条增至 1,728 条。剩余 240 条空缺，其中 236 条待审，4 条暂缓。
- `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go` 和 `git diff --check` 均通过。校验和构建仍报告原有的 46 条同词提示。
- 两次 `go run scripts/build/main.go` 生成的 TSV 字节一致。与实施前的 1,968 条、19 列导出相比，仅获批的 168 个 Example 值发生变化。其余 YAML 字段、媒体文件、StudyOrder、TTSLanguage、音频和图片引用保持原样。前一批的 47 条例句改写均保留。
- 已核对计划链接与实际导出。尚未实测例句朗读或 Anki 导入、显示与播放。
