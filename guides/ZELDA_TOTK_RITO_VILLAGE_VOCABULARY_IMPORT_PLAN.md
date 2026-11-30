# 《王国之泪》对话词汇导入审阅计划 · 初始空岛至利特村

状态为已批准并实施。以 2026-11-29 提供的英文版游戏对话整理为来源，起于 Great Sky Island 的 The Closed Door，止于抵达 Rito Village 并决定优先推进主线。英文为学习锚点，释义使用简体中文。括注中文是学习译法。

以当前工作树的 1,833 个词条为基线，其中 613 条带 `zelda-totk` 标签。已读取全库的稳定 ID、词目、语言与义项，并对照同义项和本批已有玩法 Notes。

清单中 §3 与 §6.2 共 284 项。逐项去向见下方核对表。拟新增 106 个英语词条，包含 10 个独立成分及从 §4 提炼的 9 个可复用表达。另复用 115 个现有 ID 并提议补充 5 个现有 ID 的 Notes。关联共 10 对，已随整批批准。新卡中 52 条有可核实的美式 IPA。其余读音留空。本批不安排音频。

## 来源和对话检查点

- 来源为本次聊天提供的《LexForge Vocabulary Collection — The Legend of Zelda: Tears of the Kingdom》。下文以 § 和小节编号定位材料。来源未作为单独文件提供。入库时使用文末的对话来源行，附可核查出处，不引用本机路径。
- 检查点为 `zelda-totk-20261129-rito-village`。玩家明确表示已完成 Makurukis Shrine 和 Oromuwak Shrine，已接取 Potential Princess Sightings!，已穿过断桥到达利特村，已购买 Snowquill Tunic，并持有 Archaic Warm Greaves。报告四颗心发生于拟议升级之前。
- Gatakis Shrine、Tulin of Rito Village、Hebra Trailhead Lodge、后续报社调查和头盔探索均未确认完成。保留对话终点原句「我决定先按照主线剧情走，」。下一批从该决定之后开始，收录新遇到的词或新义项。

## 拟新增词条

每行的稳定 ID 对应 `entries/<id>.yml`。所有词条使用 `language: en`，基础标签为 `game`、`zelda-totk`，另加表中分类标签和词性标签，去重。优先级按学习价值判断。前置 ID 只用于排序。示例为新编练习句。空白示例、Context 和读音字段省略。需要保留的场景写入下方 Notes 草案。

### 战斗与移动

| 编号 | 拟用 ID | Word | Meaning | 词性 / 优先级 | 分类 | 来源 | Example | Pronunciation | 先修 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| V001 | `timing-combat` | timing | 时机；选择或把握动作发生的时间 | noun / 1 | combat | §3.1 | Timing matters when you dodge an attack. | /ˈtaɪmɪŋ/ | — |
| V002 | `reaction-general` | reaction | 反应；对动作或事件作出的回应 | noun / 1 | combat | §3.1 | Her first reaction was to raise her shield. | /riˈækʃən/ | — |
| V003 | `anticipation-combat` | anticipation | 预判；根据先兆预料接下来会发生的事 | noun / 2 | combat | §3.1 | Anticipation helps you dodge before the weapon hits. | /ænˌtɪsəˈpeɪʃən/ | — |
| V004 | `wind-up-combat` | wind-up | 出招前的准备动作；挥击前的蓄力动作 | noun / 2 | combat | §3.1 | Watch the enemy's wind-up before you dodge. | — | — |
| V005 | `impact-physical` | impact | 撞击；物体相撞时产生的冲击 | noun / 1 | combat | §3.1 | The shield cracked on impact. | /ˈɪmpækt/ | — |
| V006 | `horizontal-general` | horizontal | 水平的；横向的 | adjective / 1 | combat | §3.1 | Watch for a horizontal swing. | /ˌhoɹəˈzɑn.təl/ | — |
| V007 | `vertical-general` | vertical | 垂直的；纵向的 | adjective / 1 | combat | §3.1 | The room has a vertical shaft. | /ˈvɜrtɪkəl/ | — |
| V008 | `swing-combat` | swing | 挥动；使武器等划弧线移动 | verb / 1 | combat | §3.1 | The Bokoblin swings its club. | /swɪŋ/ | — |
| V009 | `strike-combat` | strike | 打击；用力击中 | verb / 1 | combat | §3.1 | Step back before the enemy strikes. | /straɪk/ | — |
| V010 | `slash-combat` | slash | 挥砍；用利刃快速劈砍 | verb / 2 | combat | §3.1 | The enemy slashed at Link's shield. | /slæʃ/ | — |
| V011 | `headshot-combat` | headshot | 头部命中；射击游戏中的爆头 | noun / 2 | combat | §3.1 | Aim carefully if you want a headshot. | — | — |
| V012 | `archery-combat` | archery | 射箭；弓箭术 | noun / 2 | combat | §3.1 | The shrine teaches basic archery. | /ˈɑrtʃəri/ | — |
| V013 | `distance-control-combat` | distance control | 距离控制；用移动保持安全间隔并选择接近时机 | noun / 2 | combat | §3.1 | Good distance control gives you room to dodge. | — | — |
| V014 | `survivability-combat` | survivability | 生存能力；在伤害或危险中存活的能力 | noun / 2 | combat | §3.1 | Better armor can improve survivability. | — | — |
| V015 | `rock-octorok-zelda` | Rock Octorok | 岩八爪怪；《王国之泪》中能恢复部分装备耐久的怪物 | noun / 3 | monster | §3.2 | A Rock Octorok can repair some equipment. | — | [`durability-equipment`](../entries/durability-equipment.yml) |
| V016 | `ranged-attack-combat` | ranged attack | 远程攻击；从目标一定距离以外发起的攻击 | noun / 2 | combat | §3.1 | Start with a ranged attack before moving closer. | — | [`ranged-combat`](../entries/ranged-combat.yml) |

### 神庙与机关

| 编号 | 拟用 ID | Word | Meaning | 词性 / 优先级 | 分类 | 来源 | Example | Pronunciation | 先修 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| V017 | `puzzle-game` | puzzle | 谜题；需要推理或试验才能解决的关卡问题 | noun / 1 | engineering | §3.3 | Solve the puzzle to open the gate. | /ˈpʌzəl/ | — |
| V018 | `mechanism-engineering` | mechanism | 机械装置；通过部件配合实现动作的机关 | noun / 1 | engineering | §3.3 | The mechanism opens the gate. | /ˈmɛkəˌnɪzəm/ | — |
| V019 | `pressure-plate-engineering` | pressure plate | 压力板；受到重量或压力时会触发机关的板 | noun / 2 | engineering | §3.3 | Place the block on the pressure plate. | — | — |
| V020 | `switch-engineering` | switch | 开关；切换装置状态的部件 | noun / 1 | engineering | §3.3 | Flip the switch to turn on the device. | /swɪtʃ/ | — |
| V021 | `target-combat` | target | 目标；射击或攻击时瞄准的对象 | noun / 1 | engineering | §3.3 | Aim at the center of the target. | /ˈtɑːrɡɪt/ | — |
| V022 | `ramp-terrain` | ramp | 坡道；供人、车辆或物体上下的倾斜通道 | noun / 2 | engineering | §3.3 | Set the mine cart at the bottom of the ramp. | /ræmp/ | — |
| V023 | `obstacle-general` | obstacle | 障碍物；挡住去路的物体 | noun / 1 | engineering | §3.3 | Move the obstacle out of the way. | /ˈɑbstəkəl/ | — |
| V024 | `melt-physical` | melt | 融化；使固体受热变成液体 | verb / 1 | engineering | §3.3 | Heat will melt the ice. | — | — |
| V025 | `shrink-general` | shrink | 缩小；收缩 | verb / 1 | engineering | §3.3 | The ice block shrinks as it melts. | /ʃrɪŋk/ | — |
| V026 | `candle-general` | candle | 蜡烛 | noun / 1 | engineering | §3.3 | Place the candle beneath the balloon. | /ˈkændl/ | — |
| V027 | `lift-physical` | lift | 升力；使物体升起的向上作用力 | noun / 2 | engineering | §3.3 | The hot-air balloon produces enough lift to carry the load. | /lɪft/ | — |
| V028 | `rail-engineering` | rail | 铁轨；引导车辆或装置移动的单根轨道 | noun / 1 | engineering | §3.3 | Check that the cart is resting on both rails. | — | — |
| V029 | `treasure-chest-game` | treasure chest | 宝箱；存放奖励或道具的箱子 | noun / 2 | engineering | §3.3 | Open the treasure chest before you leave. | — | — |
| V030 | `small-key-zelda` | Small Key | 小钥匙；用于打开对应锁门的道具 | noun / 2 | engineering | §3.3 | Use the Small Key to unlock the door. | — | [`shrine-architecture`](../entries/shrine-architecture.yml) |
| V031 | `makurukis-shrine-zelda` | Makurukis Shrine | 《王国之泪》中的神庙；挑战主题为 Combat Training: Archery | noun / 3 | location | §3.15 | — | — | `archery-combat` |
| V032 | `oromuwak-shrine-zelda` | Oromuwak Shrine | 《王国之泪》中的神庙；挑战主题为 A Launching Device | noun / 3 | location | §3.15 | — | — | [`launch-motion`](../entries/launch-motion.yml) |
| V033 | `gatakis-shrine-zelda` | Gatakis Shrine | 利特村的神庙；挑战主题为 Ride the Winds | noun / 3 | location | §3.15 | — | — | [`glide-general`](../entries/glide-general.yml) |

### 旅行、新闻与任务

| 编号 | 拟用 ID | Word | Meaning | 词性 / 优先级 | 分类 | 来源 | Example | Pronunciation | 先修 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| V034 | `board-horse` | board | 寄养马匹；让马厩代为照料马 | verb / 2 | general | §3.5 | You can board your horse at the stable. | /bɔrd/ | — |
| V035 | `retrieve-general` | retrieve | 取回；找回原先存放或遗失的东西 | verb / 1 | general | §3.5 | Return to the stable to retrieve your horse. | /ɹɪˈtɹiv/ | — |
| V036 | `horseback-travel` | horseback | 马背；on horseback 表示骑马 | noun / 2 | general | §3.5 | We traveled on horseback. | /ˈhɔrsˌbæk/ | — |
| V037 | `shore-terrain` | shore | 岸；水域与陆地相接的一带 | noun / 1 | terrain | §3.5 | Steer the raft toward the opposite shore. | /ʃɔr/ | — |
| V038 | `trailhead-terrain` | trailhead | 步道入口；徒步路线的起点 | noun / 2 | terrain | §3.5 | Meet the guide at the trailhead. | — | — |
| V039 | `lodge-building` | lodge | 旅舍；供游客或户外活动者暂住的小屋 | noun / 2 | general | §3.5 | We stayed at a mountain lodge. | /lɑdʒ/ | — |
| V040 | `coordinate-map` | coordinate | 坐标；用于确定位置的数值 | noun / 1 | general | §3.5 | The first coordinate shows the east–west position. | — | — |
| V041 | `gazette-news` | gazette | 报纸；公报，常见于出版物名称 | noun / 2 | general | §3.6 | The announcement appeared in the local gazette. | — | — |
| V042 | `journalist-news` | journalist | 新闻记者；从事新闻采集或报道的人 | noun / 1 | general | §3.6 | The journalist interviewed several witnesses. | /ˈdʒɜːrnlɪst/ | — |
| V043 | `reporter-news` | reporter | 记者；采访并报道事件的人 | noun / 1 | general | §3.6 | Speak to the reporter at the stable. | /rɪˈpɔrtər/ | — |
| V044 | `editor-news` | editor | 编辑；负责审阅、修改或安排出版内容的人 | noun / 1 | general | §3.6 | The editor assigned the story to a reporter. | — | — |
| V045 | `rumor-general` | rumor | 传闻；尚未证实的消息 | noun / 1 | general | §3.6 | The reporter is investigating a rumor. | /ˈɹumɚ/ | — |
| V046 | `sighting-general` | sighting | 目击；发现某人或某物的报告 | noun / 2 | general | §3.6 | Penn followed up on a possible sighting of Princess Zelda. | /ˈsaɪtɪŋ/ | — |
| V047 | `potential-general` | potential | 潜在的；有可能发生或成立的 | adjective / 1 | general | §3.6 | The reporter followed up on a potential sighting. | — | — |
| V048 | `investigation-general` | investigation | 调查；为查明情况而搜集和核查信息 | noun / 1 | general | §3.6 | The investigation began with a report from a stable. | /ɪnˌvɛstəˈɡeɪʃən/ | — |
| V049 | `side-adventure-zelda` | side adventure | 支线冒险；《王国之泪》的独立任务类别，界面显示为 Side Adventures | noun / 2 | story | §3.6 | You can return to the side adventure later. | — | — |
| V050 | `new-serenne-stable-zelda` | New Serenne Stable | 新玛丽塔驿站；从海拉鲁平原向西北旅行时可经过的驿站 | noun / 3 | location | §3.13 | — | — | [`stable-architecture`](../entries/stable-architecture.yml) |
| V051 | `tabantha-bridge-stable-zelda` | Tabantha Bridge Stable | 塔邦挞大桥驿站；塔邦挞大桥旁的驿站 | noun / 3 | location | §3.13 | — | — | [`stable-architecture`](../entries/stable-architecture.yml) |
| V052 | `tabantha-great-bridge-zelda` | Tabantha Great Bridge | 塔邦挞大桥；横跨峡谷的大桥 | noun / 3 | location | §3.13 | — | — | [`bridge-architecture`](../entries/bridge-architecture.yml) |
| V053 | `lucky-clover-gazette-zelda` | Lucky Clover Gazette | 白诘报社；接取塞尔达公主目击调查的地点 | noun / 3 | location | §3.13 | — | — | `gazette-news` |
| V054 | `potential-princess-sightings-zelda` | Potential Princess Sightings! | 塞尔达公主的疑似目击传闻；在各驿站寻找线索的支线冒险 | noun / 3 | story | §3.16 | — | — | `sighting-general` |
| V055 | `tulin-of-rito-village-zelda` | Tulin of Rito Village | 利特村的丘栗；《王国之泪》的主线任务名称 | noun / 3 | story | §3.16 | — | — | [`tulin-zelda`](../entries/tulin-zelda.yml)、[`rito-village-zelda`](../entries/rito-village-zelda.yml) |

### 装备、成长与防寒

| 编号 | 拟用 ID | Word | Meaning | 词性 / 优先级 | 分类 | 来源 | Example | Pronunciation | 先修 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| V056 | `damaged-general` | damaged | 受损的；已受破坏或磨损的 | adjective / 1 | equipment | §3.7 | Set the damaged shield aside for now. | — | — |
| V057 | `repair-general` | repair | 修理；使损坏的物件恢复可用 | verb / 1 | equipment | §3.7 | Can you repair this shield? | /rɪˈpɛər/ | — |
| V058 | `pray-general` | pray | 祈祷；向神灵祈求或表达敬意 | verb / 1 | equipment | §3.8 | Pray at the statue to offer the blessings. | — | — |
| V059 | `goddess-general` | goddess | 女神；女性神祇 | noun / 1 | equipment | §3.8 | The statue depicts a goddess. | /ˈɡɑdɪs/ | — |
| V060 | `goddess-statue-zelda` | Goddess Statue | 女神像；可用祝福之光换取成长奖励的地点 | noun / 2 | architecture | §3.8 | Offer your Lights of Blessing at a Goddess Statue. | — | `goddess-general`、[`statue-architecture`](../entries/statue-architecture.yml) |
| V061 | `heart-health-game` | heart | 心形生命值单位；以红心显示的角色生命值 | noun / 1 | equipment | §3.8 | The meal restores several hearts. | — | — |
| V062 | `container-receptacle` | container | 容器；用来盛放物品的物件 | noun / 1 | equipment | §3.8 | Put the dry ingredients in a container. | — | — |
| V063 | `vessel-container` | vessel | 容器；器皿 | noun / 2 | equipment | §3.8 | Pour the liquid into a clean vessel. | — | — |
| V064 | `stamina-vessel-zelda` | Stamina Vessel | 精力容器；用于提高最大精力的奖励 | noun / 2 | equipment | §3.8 | A Stamina Vessel increases maximum stamina. | — | [`stamina-general`](../entries/stamina-general.yml)、`vessel-container` |
| V065 | `archaic-general` | archaic | 古老的；在语言中也可指已不再通行的 | adjective / 2 | equipment | §3.9 | The passage uses an archaic expression for a sword. | /ɑɹˈkeɪ.ɪk/ | — |
| V066 | `cold-resistant-general` | cold-resistant | 耐寒的；能抵御低温影响的 | adjective / 2 | equipment | §3.9 | Wear cold-resistant clothing in the mountains. | — | — |
| V067 | `freezing-temperature` | freezing | 极冷的；冷得让人难以忍受的 | adjective / 1 | equipment | §3.9 | The air outside is freezing. | /ˈfrizɪŋ/ | — |
| V068 | `severe-general` | severe | 严重的；程度很高的 | adjective / 1 | equipment | §3.9 | Prepare for severe cold before you leave. | /səˈvɪər/ | — |
| V069 | `archaic-warm-greaves-zelda` | Archaic Warm Greaves | 古代防寒裤；初始空岛可获得的防寒腿部装备 | noun / 3 | armor | §3.9 | Equip the Archaic Warm Greaves before heading into the snow. | — | `archaic-general`、[`greaves-clothing`](../entries/greaves-clothing.yml) |
| V070 | `pelison-zelda` | Pelison | 一始村负责拆分融合装备的鼓隆人 | noun / 3 | character | §3.14 | Visit Pelison to separate the fused parts. | — | — |

### 交易、食材与素材

| 编号 | 拟用 ID | Word | Meaning | 词性 / 优先级 | 分类 | 来源 | Example | Pronunciation | 先修 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| V071 | `dubious-general` | dubious | 可疑的；可信度或质量令人怀疑的 | adjective / 2 | general | §3.10 | The claim sounds dubious. | /ˈduːbiəs/ | — |
| V072 | `surplus-general` | surplus | 多余的；超出当前所需的 | adjective / 2 | general | §3.10 | Sell your surplus ingredients. | /ˈsɝˌplʌs/ | — |
| V073 | `consume-general` | consume | 消耗；使用掉资源。也可指吃下或喝下 | verb / 1 | general | §3.10 | The device consumes energy while it runs. | /kənˈsuːm/ | — |
| V074 | `purchase-general` | purchase | 购买；付钱取得 | verb / 1 | general | §3.10 | You can purchase the tunic in Rito Village. | /ˈpɜːrtʃəs/ | — |
| V075 | `sell-general` | sell | 出售；以货币换出物品 | verb / 1 | general | §3.10 | Sell the cooked meals to earn Rupees. | /sɛl/ | — |
| V076 | `selling-price-commerce` | selling price | 售价；商品按此金额出售 | noun / 2 | general | §3.10 | Check the selling price before you trade. | — | — |
| V077 | `multiplier-general` | multiplier | 乘数；与基准值相乘以得到结果的系数 | noun / 2 | general | §3.10 | A multiplier changes the final amount. | /ˈmʌltəˌplaɪər/ | — |
| V078 | `fire-fruit-zelda` | Fire Fruit | 火焰果；可附在箭上用于点燃目标的素材 | noun / 3 | food | §3.11 | Attach a Fire Fruit to an arrow. | — | [`fuse-general`](../entries/fuse-general.yml) |
| V079 | `hylian-pine-cone-zelda` | Hylian Pine Cone | 海拉鲁松果；投入火中可形成上升气流的素材 | noun / 3 | general | §3.11 | Throw a Hylian Pine Cone into the campfire. | — | `pine-cone-plant` |
| V080 | `bomb-flower-zelda` | Bomb Flower | 炸弹花；可用于炸开障碍或攻击敌人的素材 | noun / 3 | general | §3.12 | Use a Bomb Flower to break the rocks. | — | — |
| V081 | `gem-mineral` | gem | 宝石；可用作首饰或其他用途的珍贵石料 | noun / 1 | general | §3.12 | Save a few gems for later. | /dʒɛm/ | — |
| V082 | `flint-material` | flint | 燧石；可打出火花的石料 | noun / 2 | general | §3.12 | Strike the flint to start a fire. | /flɪnt/ | — |
| V083 | `horn-anatomy` | horn | 角；长在动物头上的硬质突起 | noun / 1 | general | §3.12 | The monster dropped a horn. | /hɔrn/ | — |
| V084 | `fang-anatomy` | fang | 尖牙；獠牙 | noun / 2 | general | §3.12 | The creature bared its fangs. | /fæŋ/ | — |
| V085 | `raw-meat-zelda` | Raw Meat | 生肉；《王国之泪》中区别于 Raw Prime Meat 和 Raw Gourmet Meat 的素材名称 | noun / 2 | food | §3.11 | Add some Raw Meat to the cooking pot. | — | — |
| V086 | `sunshroom-zelda` | Sunshroom | 暖暖蘑菇；可用于制作耐寒料理的蘑菇 | noun / 3 | food | §3.11 | Save the Sunshrooms for a cold area. | — | — |
| V087 | `dubious-food-zelda` | Dubious Food | 可疑料理；不合适的食材组合可能做出的料理 | noun / 3 | food | §3.11 | Adding the wrong ingredient can result in Dubious Food. | — | `dubious-general` |

### 独立成分

| 编号 | 拟用 ID | Word | Meaning | 词性 / 优先级 | 分类 | 来源 | Example | Pronunciation | 先修 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| V088 | `anticipate-general` | anticipate | 预料；预判并为可能发生的事情做准备 | verb / 1 | general | §6.2 | Anticipate the enemy's next move. | — | — |
| V089 | `react-general` | react | 作出反应；受到刺激后采取行动或发生变化 | verb / 1 | general | §6.2 | React to the warning before the next attack. | /riˈækt/ | — |
| V090 | `flurry-general` | flurry | 一阵；短时间内密集连续的动作 | noun / 2 | general | §6.2 | A flurry of attacks followed. | /ˈflɜːri/ | — |
| V091 | `buoyancy-physics` | buoyancy | 浮力；流体对浸在其中的物体提供的向上作用力 | noun / 2 | general | §6.2 | Buoyancy helps the balloon rise. | /ˈbɔiənsi/ | — |
| V092 | `altitude-general` | altitude | 高度；物体或地点相对于参考面的高程 | noun / 2 | general | §6.2 | The updraft helps you gain altitude. | /ˈæltɪˌtuːd/ | — |
| V093 | `clover-plant` | clover | 三叶草；叶片通常由三片小叶组成的植物 | noun / 2 | general | §6.2 | She found a four-leaf clover. | /ˈkloʊvər/ | — |
| V094 | `pine-cone-plant` | pine cone | 松果；松树结出的球果 | noun / 2 | general | §6.2 | Pick up the pine cone near the tree. | — | — |
| V095 | `resist-general` | resist | 抵抗；抵御外来作用 | verb / 1 | general | §6.2 | This clothing helps you resist the cold. | /rɪˈzɪst/ | — |
| V096 | `afford-general` | afford | 买得起；有足够的金钱或其他资源承担某事 | verb / 1 | general | §6.2 | I can afford the tunic now. | /əˈfoɹd/ | — |
| V097 | `stack-effects-game` | stack | 叠加；多个效果同时生效并按规则累积 | verb / 2 | general | §6.2 | Some cold-resistance effects can stack. | /stæk/ | — |

### 可复用表达

| 编号 | 拟用 ID | Word | Meaning | 词性 / 优先级 | 分类 | 来源 | Example | Pronunciation | 先修 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| V098 | `lock-on-to-combat` | lock on to | 锁定；持续把瞄准或注意指向移动目标 | phrase / 2 | phrase | §4 | Lock on to the enemy before you raise your shield. | — | — |
| V099 | `keep-your-distance-general` | keep your distance | 保持距离；避免靠得过近 | phrase / 1 | phrase | §4 | Keep your distance until the enemy finishes its attack. | — | — |
| V100 | `out-of-range-general` | out of range | 超出范围；距离远到某种动作或设备无法触及 | phrase / 2 | phrase | §4 | Stay out of range of the enemy's attacks. | — | — |
| V101 | `on-the-way-to-general` | on the way to | 在去往某地的途中 | phrase / 1 | phrase | §4 | We stopped at a stable on the way to Rito Village. | — | — |
| V102 | `leave-behind-general` | leave behind | 把人或物留在原处；离开时未带走 | phrase / 1 | phrase | §4 | We left the horse behind at the stable. | — | — |
| V103 | `take-a-detour-travel` | take a detour | 绕行；改走偏离原路线的一段路 | phrase / 2 | phrase | §4 | We took a detour to avoid the broken bridge. | — | [`detour-general`](../entries/detour-general.yml) |
| V104 | `exchange-for-general` | exchange A for B | 用 A 交换或兑换 B；A 是交出的一方 | phrase / 2 | phrase | §4 | You can exchange four Lights of Blessing for a Heart Container. | — | — |
| V105 | `be-about-to-general` | be about to | 即将；马上要做某事或发生某事 | phrase / 1 | phrase | §4 | My shield is about to break. | — | — |
| V106 | `save-up-for-general` | save up for | 为某项目的攒钱 | phrase / 1 | phrase | §4 | I’m saving up for the Snowquill Tunic. | — | — |

## 拟追加到现有 Notes

以下 5 项保留原有 Notes、词义、例句、音标、音频和稳定 ID。新段落追加到引用区块之前。

| 编号 | 现有 ID | 对话出处 | 增量价值 | 拟追加的 Notes 原文 | 出处 |
| --- | --- | --- | --- | --- | --- |
| U01 | [`register-tech`](../entries/register-tech.yml) | §2.4、§3.5 | 补充日常登记义，保留原有技术 Context、Example 和助记。 | register 也可用于正式登记。例如 Register your horse at the stable. | [STABLE][STABLE] |
| U02 | [`investigate-tech`](../entries/investigate-tech.yml) | §2.5、§3.6 | 补充报社调查语境，保留原有技术用法。 | 在报社任务中，也可用 investigate 描述核查传闻。例句：Investigate the rumor before you report it. | [PPS][PPS] |
| U03 | [`cold-resistance-combat`](../entries/cold-resistance-combat.yml) | §2.8、§5.6 | 补充两件已讨论防具的组合及耐寒的适用范围。 | 同时穿戴 Archaic Warm Greaves 与 Snowquill Tunic 时，两件防具各提供一级耐寒，合计二级。耐寒用于应对低温环境。冰属性攻击和冰冷水域有各自的伤害规则。 | [GRE][GRE] · [SQ][SQ] · [COLD][COLD] |
| U04 | [`fuse-general`](../entries/fuse-general.yml) | §2.6、§5.5 | 补充现有装备融合卡中缺少的两种拆分结果。 | 物品栏的 Destroy fused material 会销毁附加物。想保留底材和附加物时，可以去一始村找 Pelison 付费拆分。 | [STABLE][STABLE] · [PEL][PEL] |
| U05 | [`updraft-flight`](../entries/updraft-flight.yml) | §2.4、§5.8 | 补充具体的主动造风与过桥用法。 | 到利特村入口处的断桥时，可把 Hylian Pine Cone 扔进营火。气流升起后打开滑翔帆，越过缺口。 | [CROSS][CROSS] |

## 新词条的 Notes 和构词草案

新增卡片的对话出处行采用 `Source: User-supplied TOTK gameplay conversation collection (2026-11-29), §<编号>.`。编号取新增表中的对话出处。下表的游戏出处按所列顺序编号，接在正文后。已有相同 URL 时复用原编号。

| 拟用 ID | 拟追加的 Notes 原文 | 出处 |
| --- | --- | --- |
| `rock-octorok-zelda` | 把尚未损坏到消失的普通装备放在地上，等岩八爪怪吸入后吐出来。部分特殊装备无法这样直接修复。 | [ROCK][ROCK] |
| `archery-combat` | 在 Makurukis Shrine 的弓箭训练里，瞄准训练魔像的头部完成挑战。 | [MAK][MAK] |
| `makurukis-shrine-zelda` | 训练要求用弓箭命中魔像头部。 | [MAK][MAK] |
| `oromuwak-shrine-zelda` | 把火箭装到矿车上，再启动火箭让矿车沿轨道前进。 | [ORO][ORO] |
| `gatakis-shrine-zelda` | Ride the Winds 是这座神庙的挑战标题。 | [GAT][GAT] |
| `small-key-zelda` | Small Key 是特定道具名。用小钥匙打开对应的锁门。 | [NY][NY] |
| `board-horse` | 这里的 board 指把马寄养在驿站，用法不同于登船的 board a ship。 | [STABLE][STABLE] |
| `new-serenne-stable-zelda` | 地点名中的 Stable 对应为旅行者提供登记与寄养服务的驿站。 | [NST][NST] |
| `tabantha-bridge-stable-zelda` | Stable 是驿站，Tabantha Great Bridge 是桥本身。 | [TBS][TBS] |
| `tabantha-great-bridge-zelda` | 这座桥用于辨认通往塔邦挞一带的路线。利特村入口处的断桥见松果词条。 | [TBG][TBG] |
| `lucky-clover-gazette-zelda` | gazette 是报纸或公报。这里的全名指报纸及对话中前往的报社地点。 | [CLV][CLV] · [PPS][PPS] |
| `potential-princess-sightings-zelda` | 在报社与 Penn 和 Traysi 对话后，可到各驿站调查线索。保留标题中的叹号。 | [PPS][PPS] |
| `side-adventure-zelda` | Potential Princess Sightings! 属于 Side Adventure。冒险日志里的 Side Adventures 指这一任务类别。 | [PPS][PPS] |
| `tulin-of-rito-village-zelda` | 用完整任务名在冒险日志确认目标。 | [TUL][TUL] |
| `goddess-statue-zelda` | 一般用 4 个 Lights of Blessing 换取心之容器或精力容器。初始空岛时之神殿的首次兑换固定为心之容器。 | [GOD][GOD] |
| `stamina-vessel-zelda` | 兑换后提高精力上限。用 stamina 区分精力资源，用 vessel 记住容器这一物品名。 | [GOD][GOD] |
| `archaic-warm-greaves-zelda` | 这件腿部装备提供一级耐寒。archaic 表示古老，greaves 指腿部护具。 | [GRE][GRE] |
| `pelison-zelda` | 在一始村付费拆分融合装备时，可以保留底材与附加物。 | [PEL][PEL] · [STABLE][STABLE] |
| `fire-fruit-zelda` | 在 In-isa Shrine，把 Fire Fruit 附在箭上，再射向枯叶以点燃它们。 | [NY][NY] · [FIRE][FIRE] |
| `hylian-pine-cone-zelda` | 把海拉鲁松果投入营火可产生强上升气流。在利特村入口处，可借其升空后用滑翔帆越过断桥。 | [PINE][PINE] · [CROSS][CROSS] |
| `bomb-flower-zelda` | 可用来炸开部分障碍。 | [BOMB][BOMB] |
| `raw-meat-zelda` | 名称中的 raw 指生的。Raw Prime Meat 和 Raw Gourmet Meat 都在 Meat 前加上修饰语，分别用 Prime 和 Gourmet 区分品质。 | [RAW][RAW] |
| `sunshroom-zelda` | 料理中加入这种蘑菇可获得耐寒效果。 | [SUN2][SUN2] |
| `dubious-food-zelda` | dubious 带有可疑或让人没把握的语气。这里是特定料理名。 | [DUB2][DUB2] |

| 拟用 ID | word_formation 草案 |
| --- | --- |
| `headshot-combat` | head（头部）+ shot（一次射击），合起来指打中头部的一枪或一箭。 |
| `wind-up-combat` | 动词短语 wind up 可指为投掷或挥击做准备。带连字符的名词 wind-up 可指整个准备动作。 |
| `trailhead-terrain` | trail（步道）+ head（起点），指进入一条徒步路线的起始地点。 |
| `anticipation-combat` | anticipate 是动词，anticipation 是名词。前者描述预料某事，后者描述预判这一过程。 |
| `cold-resistant-general` | cold（寒冷）+ resistant（有抵抗力的），cold-resistant 修饰具备耐寒能力的装备或材料。 |
| `sighting-general` | 从 sight（看见、发现）到 sighting，后者指一次目击或关于这次目击的报告。 |
| `distance-control-combat` | distance（距离）+ control（控制）。记住先拉开距离，再决定接近时机。 |

构词段落只解释现代词形和用法。未提出历史词源或新增 mnemonic。

## 书面发音出处

下表列出可核实的美式 IPA。音标使用词典给出的转写，不加 US 前缀。以下记录中用反斜线保护 Markdown 表格的分隔符。写入 YAML 时使用真正的 ` | ` 分隔，并按首次引用顺序编号。正文在对应位置附 `Pronunciation source: [n]`。

| 拟用 ID | IPA | 拟写的引用记录，不含编号 |
| --- | --- | --- |
| `timing-combat` | /ˈtaɪmɪŋ/ | Collins English Dictionary — timing (American English) \| https://www.collinsdictionary.com/dictionary/english/timing \| accent: US; accessed 2026-11-29. |
| `reaction-general` | /riˈækʃən/ | Collins English Dictionary — reaction (American English) \| https://www.collinsdictionary.com/dictionary/english/reaction \| accent: US; accessed 2026-11-29. |
| `anticipation-combat` | /ænˌtɪsəˈpeɪʃən/ | Collins English Dictionary — anticipation (American English) \| https://www.collinsdictionary.com/dictionary/english/anticipation \| accent: US; accessed 2026-11-29. |
| `impact-physical` | /ˈɪmpækt/ | Collins English Dictionary — impact (impact in American English（名词）) \| https://www.collinsdictionary.com/dictionary/english/impact \| accent: US; accessed 2026-11-29. |
| `horizontal-general` | /ˌhoɹəˈzɑn.təl/ | Wiktionary — horizontal (English Pronunciation, General American) \| https://en.wiktionary.org/wiki/horizontal \| accent: US (General American); accessed 2026-11-29. |
| `vertical-general` | /ˈvɜrtɪkəl/ | Collins English Dictionary — vertical (American English) \| https://www.collinsdictionary.com/dictionary/english/vertical \| accent: US; accessed 2026-11-29. |
| `swing-combat` | /swɪŋ/ | Collins English Dictionary — swing (American English) \| https://www.collinsdictionary.com/dictionary/english/swing \| accent: US; accessed 2026-11-29. |
| `strike-combat` | /straɪk/ | Collins English Dictionary — strike (American English) \| https://www.collinsdictionary.com/dictionary/english/strike \| accent: US; accessed 2026-11-29. |
| `slash-combat` | /slæʃ/ | Collins English Dictionary — slash (American English) \| https://www.collinsdictionary.com/dictionary/english/slash \| accent: US; accessed 2026-11-29. |
| `archery-combat` | /ˈɑrtʃəri/ | Collins English Dictionary — archery (American English) \| https://www.collinsdictionary.com/dictionary/english/archery \| accent: US; accessed 2026-11-29. |
| `puzzle-game` | /ˈpʌzəl/ | Collins English Dictionary — puzzle (American English) \| https://www.collinsdictionary.com/dictionary/english/puzzle \| accent: US; accessed 2026-11-29. |
| `mechanism-engineering` | /ˈmɛkəˌnɪzəm/ | Collins English Dictionary — mechanism (American English) \| https://www.collinsdictionary.com/dictionary/english/mechanism \| accent: US; accessed 2026-11-29. |
| `switch-engineering` | /swɪtʃ/ | Collins English Dictionary — switch (American English) \| https://www.collinsdictionary.com/dictionary/english/switch \| accent: US; accessed 2026-11-29. |
| `target-combat` | /ˈtɑːrɡɪt/ | Collins English Dictionary — target (American English) \| https://www.collinsdictionary.com/dictionary/english/target \| accent: US; accessed 2026-11-29. |
| `ramp-terrain` | /ræmp/ | Collins English Dictionary — ramp (American English) \| https://www.collinsdictionary.com/dictionary/english/ramp \| accent: US; accessed 2026-11-29. |
| `obstacle-general` | /ˈɑbstəkəl/ | Wiktionary — obstacle (English Pronunciation, General American) \| https://en.wiktionary.org/wiki/obstacle \| accent: US (General American); accessed 2026-11-29. |
| `shrink-general` | /ʃrɪŋk/ | Collins English Dictionary — shrink (American English) \| https://www.collinsdictionary.com/dictionary/english/shrink \| accent: US; accessed 2026-11-29. |
| `candle-general` | /ˈkændl/ | Collins English Dictionary — candle (American English) \| https://www.collinsdictionary.com/dictionary/english/candle \| accent: US; accessed 2026-11-29. |
| `lift-physical` | /lɪft/ | Collins English Dictionary — lift (American English) \| https://www.collinsdictionary.com/dictionary/english/lift \| accent: US; accessed 2026-11-29. |
| `board-horse` | /bɔrd/ | Collins English Dictionary — board (American English) \| https://www.collinsdictionary.com/dictionary/english/board \| accent: US; accessed 2026-11-29. |
| `retrieve-general` | /ɹɪˈtɹiv/ | Wiktionary — retrieve (English Pronunciation, General American) \| https://en.wiktionary.org/wiki/retrieve \| accent: US (General American); accessed 2026-11-29. |
| `horseback-travel` | /ˈhɔrsˌbæk/ | Collins English Dictionary — horseback (American English) \| https://www.collinsdictionary.com/dictionary/english/horseback \| accent: US; accessed 2026-11-29. |
| `shore-terrain` | /ʃɔr/ | Collins English Dictionary — shore (American English) \| https://www.collinsdictionary.com/dictionary/english/shore \| accent: US; accessed 2026-11-29. |
| `lodge-building` | /lɑdʒ/ | Collins English Dictionary — lodge (American English) \| https://www.collinsdictionary.com/dictionary/english/lodge \| accent: US; accessed 2026-11-29. |
| `journalist-news` | /ˈdʒɜːrnlɪst/ | Collins English Dictionary — journalist (American English) \| https://www.collinsdictionary.com/dictionary/english/journalist \| accent: US; accessed 2026-11-29. |
| `reporter-news` | /rɪˈpɔrtər/ | Collins English Dictionary — reporter (American English) \| https://www.collinsdictionary.com/dictionary/english/reporter \| accent: US; accessed 2026-11-29. |
| `rumor-general` | /ˈɹumɚ/ | Wiktionary — rumor (English Pronunciation, General American) \| https://en.wiktionary.org/wiki/rumor \| accent: US (General American); accessed 2026-11-29. |
| `sighting-general` | /ˈsaɪtɪŋ/ | Collins English Dictionary — sighting (American English) \| https://www.collinsdictionary.com/dictionary/english/sighting \| accent: US; accessed 2026-11-29. |
| `investigation-general` | /ɪnˌvɛstəˈɡeɪʃən/ | Collins English Dictionary — investigation (American English) \| https://www.collinsdictionary.com/dictionary/english/investigation \| accent: US; accessed 2026-11-29. |
| `repair-general` | /rɪˈpɛər/ | Collins English Dictionary — repair (repair in American English 1（修理义）) \| https://www.collinsdictionary.com/dictionary/english/repair \| accent: US; accessed 2026-11-29. |
| `goddess-general` | /ˈɡɑdɪs/ | Collins English Dictionary — goddess (American English) \| https://www.collinsdictionary.com/dictionary/english/goddess \| accent: US; accessed 2026-11-29. |
| `archaic-general` | /ɑɹˈkeɪ.ɪk/ | Wiktionary — archaic (English Pronunciation, General American) \| https://en.wiktionary.org/wiki/archaic \| accent: US (General American); accessed 2026-11-29. |
| `freezing-temperature` | /ˈfrizɪŋ/ | Collins English Dictionary — freezing (American English) \| https://www.collinsdictionary.com/dictionary/english/freezing \| accent: US; accessed 2026-11-29. |
| `severe-general` | /səˈvɪər/ | Collins English Dictionary — severe (American English) \| https://www.collinsdictionary.com/dictionary/english/severe \| accent: US; accessed 2026-11-29. |
| `dubious-general` | /ˈduːbiəs/ | Collins English Dictionary — dubious (American English) \| https://www.collinsdictionary.com/dictionary/english/dubious \| accent: US; accessed 2026-11-29. |
| `surplus-general` | /ˈsɝˌplʌs/ | Wiktionary — surplus (English Pronunciation, General American) \| https://en.wiktionary.org/wiki/surplus \| accent: US (General American); accessed 2026-11-29. |
| `consume-general` | /kənˈsuːm/ | Collins English Dictionary — consume (American English) \| https://www.collinsdictionary.com/dictionary/english/consume \| accent: US; accessed 2026-11-29. |
| `purchase-general` | /ˈpɜːrtʃəs/ | Collins English Dictionary — purchase (American English) \| https://www.collinsdictionary.com/dictionary/english/purchase \| accent: US; accessed 2026-11-29. |
| `sell-general` | /sɛl/ | Collins English Dictionary — sell (American English) \| https://www.collinsdictionary.com/dictionary/english/sell \| accent: US; accessed 2026-11-29. |
| `multiplier-general` | /ˈmʌltəˌplaɪər/ | Collins English Dictionary — multiplier (American English) \| https://www.collinsdictionary.com/dictionary/english/multiplier \| accent: US; accessed 2026-11-29. |
| `gem-mineral` | /dʒɛm/ | Collins English Dictionary — gem (American English) \| https://www.collinsdictionary.com/dictionary/english/gem \| accent: US; accessed 2026-11-29. |
| `flint-material` | /flɪnt/ | Collins English Dictionary — flint (American English) \| https://www.collinsdictionary.com/dictionary/english/flint \| accent: US; accessed 2026-11-29. |
| `horn-anatomy` | /hɔrn/ | Collins English Dictionary — horn (American English) \| https://www.collinsdictionary.com/dictionary/english/horn \| accent: US; accessed 2026-11-29. |
| `fang-anatomy` | /fæŋ/ | Collins English Dictionary — fang (fang in American English 1（尖牙义）) \| https://www.collinsdictionary.com/dictionary/english/fang \| accent: US; accessed 2026-11-29. |
| `react-general` | /riˈækt/ | Collins English Dictionary — react (American English) \| https://www.collinsdictionary.com/dictionary/english/react \| accent: US; accessed 2026-11-29. |
| `flurry-general` | /ˈflɜːri/ | Collins English Dictionary — flurry (American English) \| https://www.collinsdictionary.com/dictionary/english/flurry \| accent: US; accessed 2026-11-29. |
| `buoyancy-physics` | /ˈbɔiənsi/ | Collins English Dictionary — buoyancy (American English) \| https://www.collinsdictionary.com/dictionary/english/buoyancy \| accent: US; accessed 2026-11-29. |
| `altitude-general` | /ˈæltɪˌtuːd/ | Collins English Dictionary — altitude (American English) \| https://www.collinsdictionary.com/dictionary/english/altitude \| accent: US; accessed 2026-11-29. |
| `clover-plant` | /ˈkloʊvər/ | Collins English Dictionary — clover (American English) \| https://www.collinsdictionary.com/dictionary/english/clover \| accent: US; accessed 2026-11-29. |
| `resist-general` | /rɪˈzɪst/ | Collins English Dictionary — resist (American English) \| https://www.collinsdictionary.com/dictionary/english/resist \| accent: US; accessed 2026-11-29. |
| `afford-general` | /əˈfoɹd/ | Wiktionary — afford (English Pronunciation, General American) \| https://en.wiktionary.org/wiki/afford \| accent: US (General American); accessed 2026-11-29. |
| `stack-effects-game` | /stæk/ | Collins English Dictionary — stack (American English) \| https://www.collinsdictionary.com/dictionary/english/stack \| accent: US; accessed 2026-11-29. |

其余 54 项读音留空。长短语和游戏专名需要完整词组或本作名称的可靠转写。Cambridge 部分页在本次访问中返回 403，Wiktionary 的 puzzle 返回 429 后改用可读的 Collins。其余普通词仍有部分缺少可用证据或尚待进一步查证。词典读音与游戏录音是两项不同的证据。

## 概念和表达的收录方式

§4 的固定结构选出 9 个作为独立词条。其余普通搭配和 13 条句型练习留在对话材料中，其中可复用的搭配已用于新卡例句。表中所有英文例句都可作为复习材料。未提议用它们替换已有例句。

| 对话部分 | 归并和保留决定 |
| --- | --- |
| §4.1 战斗 | 单独收录 lock on to、keep your distance 和 out of range。raise your shield、dodge an attack、aim for the head 等放在相关动作词的练习中。 |
| §4.2 神庙 | attach A to B、detach A from B、trigger a switch、hit the target 等跟随现有动词或新增机关词。 |
| §4.3 旅行 | 单独收录 on the way to、leave behind 和 take a detour。骑马、登记、取回和滑翔搭配跟随相应词条。 |
| §4.4 任务 | accept a quest、look for clues 和 check the Adventure Log 跟随任务和调查词汇。 |
| §4.5 装备 | 单独收录 be about to。restore durability 等组合用原有词汇理解。Destroy fused material 保留为界面原文。 |
| §4.6 成长 | 单独收录 exchange A for B。restore health、increase maximum stamina 等组合用于语境。 |
| §4.7 交易 | 单独收录 save up for。earn Rupees、sell cooked food 和 preserve rare materials 作为学习搭配。 |
| §4.8 句型 | 完成、到达、困难和决定类句子保留为会话练习，不单独立卡。 |
| §5.1 预判与反应 | 使用 anticipation 和 reaction 两张卡。对应关联可单独批准。 |
| §5.2 闪避与突击 | 复用 perfect-dodge-zelda、flurry-rush-zelda，两者保留不同的触发动作。 |
| §5.3 距离控制 | 归入 distance-control-combat，不再新增同名概念。 |
| §5.4 耐久 | 沿用 durability-equipment。装备修理另用 repair 和 Rock Octorok 说明。 |
| §5.5 装备融合 | 归入 fuse-general 的 U04，保留与一始村拆分服务的区别。 |
| §5.6 抗寒叠加 | 归入 cold-resistance-combat 的 U03，另用 stack-effects-game 学习叠加义。 |
| §5.7 烹饪获利 | 采用 surplus、sell、selling price、afford 和 save up for。保留此次通过出售料理筹钱的经历，不列固定倍率或通用最优方法。 |
| §5.8 上升气流 | 归入 updraft-flight 的 U05，并新增 Hylian Pine Cone。 |
| §5.9 冰块融化 | 用 melt、shrink 描述材料变化。神庙解法暂留在对话材料。 |
| §5.10 气球升力 | 用 lift 和 buoyancy 分别解释向上提升和流体浮力。复用 balloon-engineering。 |
| §5.11 红心与精力 | 使用 Goddess Statue、Heart Container 和 Stamina Vessel。玩家实际选择暂未确认。 |
| §5.12 资源管理 | 保留为对话策略。普通材料、交易和装备词各自复用，不再制作概括型卡片。 |

## §3 与 §6.2 的逐项核对

按对话源清单计数。同形不同义的现有词条保留。标为归并的词只在对应语境或既有卡片理解，本计划仅实施明确列出的新增和更新草案。

### 3.1 战斗与移动

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| dodge | 复用 | [`dodge-general`](../entries/dodge-general.yml) · 闪避。已有玩法出处 |
| backflip | 复用 | [`backflip-movement`](../entries/backflip-movement.yml) · 后空翻。已有玩法出处 |
| side hop | 复用 | [`side-hop-combat`](../entries/side-hop-combat.yml) · 侧跳；向一侧跳开。已有玩法出处 |
| perfect dodge | 复用 | [`perfect-dodge-zelda`](../entries/perfect-dodge-zelda.yml) · 完美回避；在恰当时机跳开躲过攻击。已有玩法出处 |
| Flurry Rush | 复用 | [`flurry-rush-zelda`](../entries/flurry-rush-zelda.yml) · 突击；完美回避后可发动的一连串快速攻击。已有玩法出处 |
| timing | 新增 | `timing-combat` |
| reaction | 新增 | `reaction-general` |
| anticipation | 新增 | `anticipation-combat` |
| wind-up | 新增 | `wind-up-combat` |
| release | 归并 | `archery-combat`。保留 Release the arrow. 作练习。现有 release-workflow 讲释放资源，避免把两处搭配混写。 |
| impact | 新增 | `impact-physical` |
| horizontal | 新增 | `horizontal-general` |
| vertical | 新增 | `vertical-general` |
| swing | 新增 | `swing-combat` |
| strike | 新增 | `strike-combat` |
| slash | 新增 | `slash-combat` |
| guard | 复用 | [`guard-combat`](../entries/guard-combat.yml) · 防御；格挡。已有玩法出处 |
| Perfect Guard | 复用 | [`perfect-guard-zelda`](../entries/perfect-guard-zelda.yml) · 完美防御；在攻击命中前一刻用盾牌弹开攻击。已有玩法出处 |
| headshot | 新增 | `headshot-combat` |
| archery | 新增 | `archery-combat` |
| ranged attack | 新增 | `ranged-attack-combat` |
| melee | 复用 | [`melee-combat`](../entries/melee-combat.yml) · 近战。已有玩法出处 |
| distance control | 新增 | `distance-control-combat` |
| survivability | 新增 | `survivability-combat` |

### 3.2 敌人

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| Bokoblin | 复用 | [`bokoblin-zelda`](../entries/bokoblin-zelda.yml) · 波克布林；《王国之泪》中的怪物或首领名称。。已有玩法出处 |
| Soldier Construct | 复用 | [`soldier-construct-zelda`](../entries/soldier-construct-zelda.yml) · 兵队魔像；《王国之泪》中的怪物或首领名称。。已有玩法出处 |
| Captain Construct | 复用 | [`captain-construct-zelda`](../entries/captain-construct-zelda.yml) · 队长魔像；《王国之泪》中的怪物或首领名称。。已有玩法出处 |
| Rock Octorok | 新增 | `rock-octorok-zelda` |

### 3.3 神庙与机关

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| shrine | 复用 | [`shrine-architecture`](../entries/shrine-architecture.yml) · 神龛；圣祠；供奉或祭祀的场所。。已有玩法出处 |
| puzzle | 新增 | `puzzle-game` |
| device | 复用 | [`device-engineering`](../entries/device-engineering.yml) · 装置；设备；为某种用途设计的器具。。已有玩法出处 |
| mechanism | 新增 | `mechanism-engineering` |
| altar | 复用 | [`altar-architecture`](../entries/altar-architecture.yml) · 祭坛 |
| platform | 复用 | [`platform-architecture`](../entries/platform-architecture.yml) · 平台。已有玩法出处 |
| pressure plate | 新增 | `pressure-plate-engineering` |
| switch | 新增 | `switch-engineering` |
| target | 新增 | `target-combat` |
| ramp | 新增 | `ramp-terrain` |
| slope | 复用 | [`slope-terrain`](../entries/slope-terrain.yml) · 斜坡。已有玩法出处 |
| spike | 归并 | `puzzle-game`。可作为机关障碍的普通搭配。 |
| groove | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |
| obstacle | 新增 | `obstacle-general` |
| ice block | 归并 | `melt-physical`。可作为例句中的受热物体。 |
| stone slab | 归并 | `obstacle-general`。保留在 Kiuyoyou 场景描述中。 |
| stone ball | 归并 | `pressure-plate-engineering`。保留在神庙机关场景中。 |
| melt | 新增 | `melt-physical` |
| shrink | 新增 | `shrink-general` |
| balloon | 复用 | [`balloon-engineering`](../entries/balloon-engineering.yml) · 气球。。已有玩法出处 |
| candle | 新增 | `candle-general` |
| flame | 复用 | [`flame-general`](../entries/flame-general.yml) · 火焰。。已有玩法出处 |
| fire source | 归并 | `candle-general`。作为火源搭配理解。 |
| updraft | 复用并补充 | [`updraft-flight`](../entries/updraft-flight.yml) · 上升气流。已有玩法出处 |
| lift | 新增 | `lift-physical` |
| rocket | 复用 | [`rocket-engineering`](../entries/rocket-engineering.yml) · 火箭。。已有玩法出处 |
| launching device | 归并 | `oromuwak-shrine-zelda`。保留挑战标题 A Launching Device，动词另复用 launch-motion。 |
| propulsion | 复用 | [`propulsion-engineering`](../entries/propulsion-engineering.yml) · 推进；推动交通工具前进的动力。已有玩法出处 |
| mine cart | 复用 | [`mine-cart-engineering`](../entries/mine-cart-engineering.yml) · 矿车；沿轨道运送矿石或材料的小车。已有玩法出处 |
| rail | 新增 | `rail-engineering` |
| attach | 复用 | [`attach-general`](../entries/attach-general.yml) · 连接、附加。已有玩法出处 |
| detach | 复用 | [`detach-general`](../entries/detach-general.yml) · 分离、拆卸。已有玩法出处 |
| activate | 复用 | [`activate-general`](../entries/activate-general.yml) · 激活、启动。已有玩法出处 |
| treasure chest | 新增 | `treasure-chest-game` |
| Small Key | 新增 | `small-key-zelda` |
| vine | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |

### 3.4 能力与装置

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| Ultrahand | 复用 | [`ultrahand-zelda`](../entries/ultrahand-zelda.yml) · 究极手；可抓取、移动和粘接许多物体的能力。。已有玩法出处 |
| Fuse | 复用并补充 | [`fuse-general`](../entries/fuse-general.yml) · 融合；结合；使物体连接成为一体。。已有玩法出处 |
| Ascend | 复用 | [`ascend-general`](../entries/ascend-general.yml) · 上升；向高处移动。。已有玩法出处 |
| Zonai Device | 复用 | [`zonai-device-zelda`](../entries/zonai-device-zelda.yml) · 左纳乌装置；使用左纳乌技术的功能装置。。已有玩法出处 |
| Fan | 复用 | [`fan-engineering`](../entries/fan-engineering.yml) · 风扇；扇子。。已有玩法出处 |
| Flame Emitter | 复用 | [`flame-emitter-zelda`](../entries/flame-emitter-zelda.yml) · 火龙头；《王国之泪》中的左纳乌装置。。已有玩法出处 |
| Zonaite | 复用 | [`zonaite-zelda`](../entries/zonaite-zelda.yml) · 左纳尼乌姆；用于左纳乌技术相关制作和交换的矿石材料。。已有玩法出处 |
| Zonai Energy | 归并 | [`energy-cell-zelda`](../entries/energy-cell-zelda.yml)。在随身电池语境识别。Zonai Energy 可作说明用语，未核实为独立游戏标签。 |

### 3.5 旅行与地形

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| stable | 复用 | [`stable-architecture`](../entries/stable-architecture.yml) · 马厩；用于安置马匹的建筑。。已有玩法出处 |
| register | 复用并补充 | [`register-tech`](../entries/register-tech.yml) · 注册 |
| board | 新增 | `board-horse` |
| retrieve | 新增 | `retrieve-general` |
| horseback | 新增 | `horseback-travel` |
| raft | 复用 | [`raft-watercraft`](../entries/raft-watercraft.yml) · 木筏；筏子。已有玩法出处 |
| sail | 复用 | [`sail-watercraft`](../entries/sail-watercraft.yml) · 帆；利用风力推动船只的布面 |
| shore | 新增 | `shore-terrain` |
| bridge | 复用 | [`bridge-architecture`](../entries/bridge-architecture.yml) · 桥梁。已有玩法出处 |
| paraglider | 复用 | [`paraglider-zelda`](../entries/paraglider-zelda.yml) · 滑翔帆；本作用于空中滑翔的装备。。已有玩法出处 |
| glide | 复用 | [`glide-general`](../entries/glide-general.yml) · 滑翔。已有玩法出处 |
| canyon | 复用 | [`canyon-terrain`](../entries/canyon-terrain.yml) · 峡谷。已有玩法出处 |
| ridge | 复用 | [`ridge-terrain`](../entries/ridge-terrain.yml) · 山脊 |
| cave | 复用 | [`cave-architecture`](../entries/cave-architecture.yml) · 洞穴。已有玩法出处 |
| trailhead | 新增 | `trailhead-terrain` |
| lodge | 新增 | `lodge-building` |
| spring | 复用 | [`spring-water`](../entries/spring-water.yml) · 泉；泉水；地下水自然涌出之处。 |
| detour | 复用 | [`detour-general`](../entries/detour-general.yml) · 绕行；绕行路线。已有玩法出处 |
| destination | 复用 | [`destination-ui`](../entries/destination-ui.yml) · 目的地。已有玩法出处 |
| coordinate | 新增 | `coordinate-map` |
| fast travel | 复用 | [`fast-travel-game`](../entries/fast-travel-game.yml) · 快速旅行；传送至已开放的地点。已有玩法出处 |

### 3.6 新闻与调查

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| gazette | 新增 | `gazette-news` |
| journalist | 新增 | `journalist-news` |
| reporter | 新增 | `reporter-news` |
| editor | 新增 | `editor-news` |
| clue | 复用 | [`clue-story`](../entries/clue-story.yml) · 线索。已有玩法出处 |
| rumor | 新增 | `rumor-general` |
| sighting | 新增 | `sighting-general` |
| potential | 新增 | `potential-general` |
| investigate | 复用并补充 | [`investigate-tech`](../entries/investigate-tech.yml) · 调查；研究问题 |
| investigation | 新增 | `investigation-general` |
| quest | 复用 | [`quest-game`](../entries/quest-game.yml) · 任务；追寻或探索。。已有玩法出处 |
| main quest | 复用 | [`main-quest-game`](../entries/main-quest-game.yml) · 主线任务；推进主要剧情的任务。已有玩法出处 |
| side adventure | 新增 | `side-adventure-zelda` |
| Adventure Log | 复用 | [`adventure-log-zelda`](../entries/adventure-log-zelda.yml) · 冒险笔记；《王国之泪》中的界面类别或功能名称。。已有玩法出处 |
| phenomenon | 复用 | [`phenomenon-story`](../entries/phenomenon-story.yml) · 现象 |
| phenomena | 归并 | [`phenomenon-story`](../entries/phenomenon-story.yml)。现有构词已解释不规则复数。 |
| regional | 复用 | [`regional-general`](../entries/regional-general.yml) · 地区性的 |
| geoglyph | 复用 | [`geoglyph-game`](../entries/geoglyph-game.yml) · 地上绘；通过地表图案或线条形成的大型图像。。已有玩法出处 |
| tear | 复用 | [`tear-general`](../entries/tear-general.yml) · 眼泪；泪水。。已有玩法出处 |
| missing | 归并 | `investigation-general`。保留 missing goats 搭配。 |

### 3.7 装备与耐久

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| weapon | 复用 | [`weapon-weapon`](../entries/weapon-weapon.yml) · 武器。。已有玩法出处 |
| shield | 复用 | [`shield-weapon`](../entries/shield-weapon.yml) · 盾牌。已有玩法出处 |
| torch | 复用 | [`torch-weapon`](../entries/torch-weapon.yml) · 火把。已有玩法出处 |
| bow | 复用 | [`bow-weapon`](../entries/bow-weapon.yml) · 弓。已有玩法出处 |
| arrow | 复用 | [`arrow-weapon`](../entries/arrow-weapon.yml) · 箭。已有玩法出处 |
| club | 复用 | [`club-weapon`](../entries/club-weapon.yml) · 棍棒。已有玩法出处 |
| durability | 复用 | [`durability-equipment`](../entries/durability-equipment.yml) · 耐用性；耐久度。。已有玩法出处 |
| durable | 复用 | [`durable-general`](../entries/durable-general.yml) · 耐用的；能经受使用而不易损坏的。。已有玩法出处 |
| damaged | 新增 | `damaged-general` |
| repair | 新增 | `repair-general` |
| restore | 复用 | [`restore-tech`](../entries/restore-tech.yml) · 恢复。已有玩法出处 |
| modifier | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |
| fused material | 归并 | [`fuse-general`](../entries/fuse-general.yml)。放入物品栏指令 Destroy fused material。 |
| armor | 复用 | [`armor-equipment`](../entries/armor-equipment.yml) · 护甲。已有玩法出处 |
| equip | 复用 | [`equip-general`](../entries/equip-general.yml) · 装备。已有玩法出处 |
| inventory | 复用 | [`inventory-ui`](../entries/inventory-ui.yml) · 物品清单；库存；游戏中的物品栏。。已有玩法出处 |
| upgrade | 复用 | [`upgrade-general`](../entries/upgrade-general.yml) · 升级、强化。已有玩法出处 |

### 3.8 角色成长

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| pray | 新增 | `pray-general` |
| goddess | 新增 | `goddess-general` |
| statue | 复用 | [`statue-architecture`](../entries/statue-architecture.yml) · 雕像。已有玩法出处 |
| Goddess Statue | 新增 | `goddess-statue-zelda` |
| blessing | 复用 | [`blessing-general`](../entries/blessing-general.yml) · 祝福；被视为有益或带来幸福的事物。。已有玩法出处 |
| Light of Blessing | 复用 | [`light-of-blessing-zelda`](../entries/light-of-blessing-zelda.yml) · 祝福之光；通过神庙挑战后获得的重要物品。。已有玩法出处 |
| heart | 新增 | `heart-health-game` |
| container | 新增 | `container-receptacle`。现有同形义项 [`container-bootstrap`](../entries/container-bootstrap.yml)、[`container-docker`](../entries/container-docker.yml) |
| Heart Container | 复用 | [`heart-container-zelda`](../entries/heart-container-zelda.yml) · 心之容器；提升生命上限的道具。已有玩法出处 |
| stamina | 复用 | [`stamina-general`](../entries/stamina-general.yml) · 耐力；持续活动的体力；游戏中对应精力。。已有玩法出处 |
| vessel | 新增 | `vessel-container` |
| Stamina Vessel | 新增 | `stamina-vessel-zelda` |
| Master Sword | 复用 | [`master-sword-zelda`](../entries/master-sword-zelda.yml) · 大师之剑；《王国之泪》中的装备名称。。已有玩法出处 |

### 3.9 服装与抗寒

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| archaic | 新增 | `archaic-general` |
| greaves | 复用 | [`greaves-clothing`](../entries/greaves-clothing.yml) · 护胫 |
| tunic | 复用 | [`tunic-clothing`](../entries/tunic-clothing.yml) · 束腰上衣、短袍。已有玩法出处 |
| headdress | 复用 | [`headdress-clothing`](../entries/headdress-clothing.yml) · 头饰。已有玩法出处 |
| trousers | 复用 | [`trousers-clothing`](../entries/trousers-clothing.yml) · 长裤。已有玩法出处 |
| helm | 复用 | [`helm-clothing`](../entries/helm-clothing.yml) · 头盔 |
| divine | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |
| resistance | 复用 | [`resistance-general`](../entries/resistance-general.yml) · 抵抗；抵抗力。。已有玩法出处 |
| cold resistance | 复用并补充 | [`cold-resistance-combat`](../entries/cold-resistance-combat.yml) · 耐寒；承受寒冷环境影响的能力。。已有玩法出处 |
| cold-resistant | 新增 | `cold-resistant-general` |
| freezing | 新增 | `freezing-temperature` |
| severe | 新增 | `severe-general` |
| Archaic Warm Greaves | 新增 | `archaic-warm-greaves-zelda` |
| Snowquill Tunic | 复用 | [`snowquill-tunic-zelda`](../entries/snowquill-tunic-zelda.yml) · 利特的羽绒服；《王国之泪》中的防具名称。。已有玩法出处 |
| Snowquill Headdress | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| Snowquill Trousers | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| Vah Medoh Divine Helm | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |

### 3.10 烹饪与交易

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| cook | 复用 | [`cook-cooking`](../entries/cook-cooking.yml) · 烹饪。已有玩法出处 |
| cooking pot | 复用 | [`cooking-pot-cooking`](../entries/cooking-pot-cooking.yml) · 烹饪锅。已有玩法出处 |
| ingredient | 复用 | [`ingredient-cooking`](../entries/ingredient-cooking.yml) · 食材、原料。已有玩法出处 |
| raw | 复用 | [`raw-food`](../entries/raw-food.yml) · 生的；未烹饪的。。已有玩法出处 |
| prime | 复用 | [`prime-food`](../entries/prime-food.yml) · 上等的；优质的。。已有玩法出处 |
| gourmet | 复用 | [`gourmet-food`](../entries/gourmet-food.yml) · 美食的；讲究精美饮食的。。已有玩法出处 |
| skewer | 复用 | [`skewer-cooking`](../entries/skewer-cooking.yml) · 串食物用的签；串在签上烹饪的食物。。已有玩法出处 |
| simmer | 复用 | [`simmer-cooking`](../entries/simmer-cooking.yml) · 小火慢煮；使液体保持轻微沸腾。。已有玩法出处 |
| meal | 复用 | [`meal-cooking`](../entries/meal-cooking.yml) · 一餐、料理。已有玩法出处 |
| elixir | 复用 | [`elixir-cooking`](../entries/elixir-cooking.yml) · 药剂。已有玩法出处 |
| dubious | 新增 | `dubious-general` |
| surplus | 新增 | `surplus-general` |
| material | 复用 | [`material-general`](../entries/material-general.yml) · 材料；用于制作物品的原料。。已有玩法出处 |
| consume | 新增 | `consume-general`。现有同形义项 [`consume-tech`](../entries/consume-tech.yml) |
| purchase | 新增 | `purchase-general` |
| sell | 新增 | `sell-general` |
| selling price | 新增 | `selling-price-commerce` |
| multiplier | 新增 | `multiplier-general` |
| Rupee | 复用 | [`rupee-game`](../entries/rupee-game.yml) · 卢比；本作的货币单位。。已有玩法出处 |

### 3.11 食材与料理

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| Apple | 复用 | [`apple-food`](../entries/apple-food.yml) · 苹果。。已有玩法出处 |
| Raw Meat | 新增 | `raw-meat-zelda` |
| Raw Prime Meat | 复用 | [`raw-prime-meat-zelda`](../entries/raw-prime-meat-zelda.yml) · 高级兽肉；《王国之泪》中的材料名称。。已有玩法出处 |
| Raw Gourmet Meat | 复用 | [`raw-gourmet-meat-zelda`](../entries/raw-gourmet-meat-zelda.yml) · 顶级兽肉；《王国之泪》中的材料名称。。已有玩法出处 |
| Meat Skewer | 归并 | [`skewer-cooking`](../entries/skewer-cooking.yml)。用现有烤串词条理解普通菜名。 |
| Simmered Fruit | 归并 | [`simmer-cooking`](../entries/simmer-cooking.yml)。现有玩法 Notes 已有 Simmered Fruit。 |
| Dubious Food | 新增 | `dubious-food-zelda` |
| Spicy Pepper | 复用 | [`spicy-pepper-zelda`](../entries/spicy-pepper-zelda.yml) · 暖暖草果；《王国之泪》中的材料名称。。已有玩法出处 |
| Sunshroom | 新增 | `sunshroom-zelda` |
| Fire Fruit | 新增 | `fire-fruit-zelda` |
| Hearty Radish | 复用 | [`hearty-radish-zelda`](../entries/hearty-radish-zelda.yml) · 生命小萝卜；《王国之泪》中的材料名称。。已有玩法出处 |
| Sundelion | 复用 | [`sundelion-zelda`](../entries/sundelion-zelda.yml) · 向阳草；《王国之泪》中的材料名称。。已有玩法出处 |
| Hylian Pine Cone | 新增 | `hylian-pine-cone-zelda` |

### 3.12 矿物与素材

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| gem | 新增 | `gem-mineral` |
| amber | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| opal | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| topaz | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| ruby | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| sapphire | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| diamond | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| Luminous Stone | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| flint | 新增 | `flint-material` |
| Star Fragment | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| horn | 新增 | `horn-anatomy` |
| fang | 新增 | `fang-anatomy` |
| Bokoblin Horn | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| Bokoblin Fang | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| Chuchu Jelly | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |
| Brightbloom Seed | 复用 | [`brightbloom-seed-zelda`](../entries/brightbloom-seed-zelda.yml) · 光亮花的种子；开花后可照亮周围的道具。已有玩法出处 |
| Bomb Flower | 新增 | `bomb-flower-zelda` |
| Fairy | 暂缓 | 保留在素材或装备清单。本批优先处理反复使用的路线、操作和高复用词。 |

### 3.13 地点

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| Great Sky Island | 复用 | [`great-sky-island-zelda`](../entries/great-sky-island-zelda.yml) · 初始空岛；《王国之泪》中的地点或设施。。已有玩法出处 |
| Temple of Time | 复用 | [`temple-of-time-zelda`](../entries/temple-of-time-zelda.yml) · 时之神殿；《王国之泪》中的地点或设施。。已有玩法出处 |
| Hyrule | 复用 | [`hyrule-zelda`](../entries/hyrule-zelda.yml) · 海拉鲁；海拉鲁王国，本作冒险的主要舞台。 |
| Lookout Landing | 复用 | [`lookout-landing-zelda`](../entries/lookout-landing-zelda.yml) · 监视堡垒；《王国之泪》中的地点或设施。。已有玩法出处 |
| New Serenne Stable | 新增 | `new-serenne-stable-zelda` |
| Tabantha Bridge Stable | 新增 | `tabantha-bridge-stable-zelda` |
| Tabantha Great Bridge | 新增 | `tabantha-great-bridge-zelda` |
| Lucky Clover Gazette | 新增 | `lucky-clover-gazette-zelda` |
| Rito Village | 复用 | [`rito-village-zelda`](../entries/rito-village-zelda.yml) · 利特村；《王国之泪》中的地点或设施。。已有玩法出处 |
| Hebra | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Hebra Mountains | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Hebra Trailhead Lodge | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Wind Temple | 复用 | [`wind-temple-zelda`](../entries/wind-temple-zelda.yml) · 风之神殿；《王国之泪》中的地点或设施。。已有玩法出处 |
| Forgotten Temple | 复用 | [`forgotten-temple-zelda`](../entries/forgotten-temple-zelda.yml) · 忘却神殿；《王国之泪》中的地点或设施。。已有玩法出处 |
| Tanagar Canyon | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Mining Cave | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Pit Cave | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Bottomless Cave | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| North Biron Snowshelf Cave | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Snowfield Stable | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Tarrey Town | 复用 | [`tarrey-town-zelda`](../entries/tarrey-town-zelda.yml) · 一始村；《王国之泪》中的地点或设施。。已有玩法出处 |
| Eldin | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Death Mountain | 复用 | [`death-mountain-zelda`](../entries/death-mountain-zelda.yml) · 死亡之山；《王国之泪》中的地点或设施。。已有玩法出处 |

### 3.14 人物与族群

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| Link | 复用 | [`link-zelda`](../entries/link-zelda.yml) · 林克；《王国之泪》的主角。 |
| Princess Zelda | 复用 | [`princess-zelda-zelda`](../entries/princess-zelda-zelda.yml) · 塞尔达公主；海拉鲁的公主。 |
| Impa | 复用 | [`impa-zelda`](../entries/impa-zelda.yml) · 英帕；希卡族长者。。已有玩法出处 |
| Penn | 归并 | `potential-princess-sightings-zelda`。保留在任务 Notes 和 sighting 例句中。 |
| Traysi | 归并 | `potential-princess-sightings-zelda`。保留在任务 Notes 中。 |
| Tulin | 复用 | [`tulin-zelda`](../entries/tulin-zelda.yml) · 丘栗；利特族青年，风之贤者。。已有玩法出处 |
| Teba | 复用 | [`teba-zelda`](../entries/teba-zelda.yml) · 特巴；利特族战士，丘栗的父亲。。已有玩法出处 |
| Saki | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Harth | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Pelison | 新增 | `pelison-zelda` |
| Rito | 复用 | [`rito-zelda`](../entries/rito-zelda.yml) · 利特族；《王国之泪》中的族群或组织。。已有玩法出处 |

### 3.15 神庙名

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| Ukouh Shrine | 归并 | [`ultrahand-zelda`](../entries/ultrahand-zelda.yml)。保留在究极手场景中。 |
| In-isa Shrine | 归并 | `fire-fruit-zelda`。保留在点燃枯叶的游戏场景中。 |
| Gutanbac Shrine | 归并 | [`ascend-general`](../entries/ascend-general.yml)。保留在通天术场景中。 |
| Nachoyah Shrine | 归并 | [`closed-general`](../entries/closed-general.yml)。现有玩法 Notes 已覆盖机关门。 |
| Sinakawak Shrine | 归并 | `lift-physical`。保留挑战标题 An Uplifting Device 作为气球场景。 |
| Kiuyoyou Shrine | 归并 | `melt-physical`。保留挑战标题 Fire and Ice 作为冷热场景。 |
| Makurukis Shrine | 新增 | `makurukis-shrine-zelda` |
| Oromuwak Shrine | 新增 | `oromuwak-shrine-zelda` |
| Gatakis Shrine | 新增 | `gatakis-shrine-zelda` |
| Kyononis Shrine | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Runakit Shrine | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Iun-orok Shrine | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |

### 3.16 任务名

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| Find Princess Zelda | 归并 | [`princess-zelda-zelda`](../entries/princess-zelda-zelda.yml)。保留任务标题供辨认。 |
| The Closed Door | 归并 | [`temple-of-time-zelda`](../entries/temple-of-time-zelda.yml)。保留任务标题供辨认，避免与机关门重复。 |
| Regional Phenomena | 复用 | [`regional-phenomena-zelda`](../entries/regional-phenomena-zelda.yml) · 调查四地区的异变；《王国之泪》的主剧情挑战。已有玩法出处 |
| Impa and the Geoglyphs | 归并 | [`impa-zelda`](../entries/impa-zelda.yml)。现有玩法 Notes 已覆盖任务起点。 |
| The Dragon's Tears | 归并 | [`geoglyph-game`](../entries/geoglyph-game.yml)。保留任务标题并复用 geoglyph-game、tear-general。 |
| Potential Princess Sightings! | 新增 | `potential-princess-sightings-zelda` |
| White Goats Gone Missing | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Zelda's Golden Horse | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |
| Tulin of Rito Village | 新增 | `tulin-of-rito-village-zelda` |
| Treasure of the Secret Springs | 暂缓 | 保留在对话记录。后续实际需要导航或重复辨认时再审。 |

### 6.2 独立成分

| 原候选 | 处理 | 目标或理由 |
| --- | --- | --- |
| anticipate | 新增成分 | `anticipate-general` |
| react | 新增成分 | `react-general`。现有同形义项 [`react-library`](../entries/react-library.yml) |
| flurry | 新增成分 | `flurry-general` |
| rush | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |
| downward | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |
| emitter | 复用 | [`emitter-engineering`](../entries/emitter-engineering.yml) · 发射器、发出装置。已有玩法出处 |
| emit | 复用 | [`emit-physical`](../entries/emit-physical.yml) · 发出；释放光、热、声音等。已有玩法出处 |
| launch | 复用 | [`launch-motion`](../entries/launch-motion.yml) · 发射；使升空。已有玩法出处 |
| buoyancy | 新增成分 | `buoyancy-physics` |
| altitude | 新增成分 | `altitude-general` |
| clover | 新增成分 | `clover-plant` |
| pine cone | 新增成分 | `pine-cone-plant` |
| quill | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |
| resist | 新增成分 | `resist-general` |
| afford | 新增成分 | `afford-general` |
| stack | 新增成分 | `stack-effects-game`。现有同形义项 [`stack-data-structure`](../entries/stack-data-structure.yml) |
| profitability | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |
| snowshelf | 暂缓 | 首批优先采用具体玩法和可复用的词语。此项暂不单独建卡。 |

清单统计为新增 87 项、新增独立成分 10 项、复用 115 项、复用并补充 5 项、归并 25 项、暂缓 42 项。另有 §4 的 9 项独立表达。§5 的 12 个概念均有去向，未重复计入新增。

## 拟关联词条 · 单独审批

两端均进入词库后才可新增关联。左端声明一次即可双向显示。每对都检查了现有正向和反向声明。

| 编号 | 声明端 | 显示对端 | 联系 | 易混点 |
| --- | --- | --- | --- | --- |
| R01 | `anticipation-combat` · anticipation · 预判；根据先兆预料接下来会发生的事 | `reaction-general` · reaction · 反应；对动作或事件作出的回应 | 区分攻击发生前的预判与观察到信号后的反应。 | 预判也可以基于已出现的先兆，区别在于所针对的动作是否发生。 |
| R02 | [`dodge-general`](../entries/dodge-general.yml) · dodge · 闪避 | [`guard-combat`](../entries/guard-combat.yml) · guard · 防御；格挡 | 对照让攻击落空和用防御动作应对命中。 | guard 的防守义不局限于格挡动作，保留现有词条语义。 |
| R03 | [`backflip-movement`](../entries/backflip-movement.yml) · backflip · 后空翻 | [`side-hop-combat`](../entries/side-hop-combat.yml) · side hop · 侧跳；向一侧跳开 | 对照向后翻跳和向侧面跳。 | 招式名称本身不保证触发完美闪避。 |
| R04 | `ramp-terrain` · ramp · 坡道；供人、车辆或物体上下的倾斜通道 | [`slope-terrain`](../entries/slope-terrain.yml) · slope · 斜坡 | 对照用于通行或发射的坡道与一般地形坡面。 | ramp 可以是斜面，是否供通过或装卸取决于用法。 |
| R05 | `headshot-combat` · headshot · 头部命中；射击游戏中的爆头 | `archery-combat` · archery · 射箭；弓箭术 | 把命中部位和射箭技能分开。 | headshot 也可用于别的射击场景或表示头像照片，本卡只取命中义。 |
| R06 | [`clue-story`](../entries/clue-story.yml) · clue · 线索 | `rumor-general` · rumor · 传闻；尚未证实的消息 | 区分能帮助查明情况的线索和未经证实的传闻。 | 传闻可能提供调查方向，但仍需核实。 |
| R07 | `journalist-news` · journalist · 新闻记者；从事新闻采集或报道的人 | `reporter-news` · reporter · 记者；采访并报道事件的人 | 对照新闻工作者与承担报道任务的记者。 | 很多语境下可指同一个人，职业范围有重叠。 |
| R08 | `container-receptacle` · container · 容器；用来盛放物品的物件 | `vessel-container` · vessel · 容器；器皿 | 对照常用容器词与较正式的器皿用语。 | vessel 还可指船或血管，此处只关联容器义。 |
| R09 | `heart-health-game` · heart · 心形生命值单位；以红心显示的角色生命值 | [`stamina-general`](../entries/stamina-general.yml) · stamina · 耐力；持续活动的体力；游戏中对应精力。 | 区分生命值单位与活动精力。 | 两者用途不同，兑换方向由玩家当时的需要决定。 |
| R10 | [`prime-food`](../entries/prime-food.yml) · prime · 上等的；优质的。 | [`gourmet-food`](../entries/gourmet-food.yml) · gourmet · 美食的；讲究精美饮食的。 | 对照游戏两档兽肉名称中的品质词。 | 真实食品分类中的 prime 和 gourmet 并不构成统一等级。 |

关联审批不包括改写助记、先修方向或补建未获批的词条。sighting/sightseeing 暂不立关联，后者不在本批拟新增范围。

## 待确认和核查边界

- 装备升级选项、个别神庙完成状态及后续主线仍以对话确认为准。Gatakis 的地点和挑战名称可学习，完成状态保持待挑战。
- In-isa Shrine 的任天堂示例燃烧的是枯叶。vine 暂缓，避免把这个障碍写成已核实的藤蔓。
- 暂不把火把取暖、极冷水域、特定武器修理例外或料理价格的泛化结论当作卡片事实。当前的防寒 Notes 只描述已核实的防具组合与适用范围。
- 日语命名来源和官方简中名称未独立核实。对话讨论的专名保留英文拼写，卡片中文用学习释义。攻略的情节和机关细节未在游戏里重新实测。

## 获批后实施和验证

1. 分别确认新增、更新和 R 组关联。核对已审批的稳定 ID 和当前工作树，备份现有 YAML、导出和媒体哈希，保留其他批次的在途改动。
2. 按[条目规范](ENTRY_SCHEMA.md#notes-references)写入获批内容，复用同一 URL 的已有引用编号。保持已有音标、音频、图片和稳定 ID。不生成新媒体。
3. 检查先修图和 `zelda-totk` 的直接及间接前置关系。新增草案的前置检查未发现需要从主题外引入的依赖。已有问题单独报告。
4. 运行 `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go`、`go run scripts/build/main.go` 和 `git diff --check`，单独检查新文件的空白字符。重复构建并比较字节。
5. 对照 [Anki 字段契约](../README.md#set-up-anki-once)核对新增行、获批 Notes 和关联的双向展示。新词条可能改变现有的 StudyOrder 数字。检查原有 ID、现有条目的相对顺序、媒体和非获批字段。游戏实测与真实 Anki 导入单独记录。

## 实施核对

- 已实施 V001–V106、U01–U05、7 项构词说明和 R01–R10。新增 106 个 YAML 文件。另更新 9 个现有 YAML，其中 5 个追加 Notes，4 个声明关联。共写入 88 条引用记录。52 条新词附美式 IPA。
- Go 测试、`go vet`、词库验证和 `git diff --check` 均通过。新增文件另行检查了空白字符。词库验证报告 4 条新增同形提示，对应 consume、container、React/react 和 stack，分别保留不同义项。
- 两次正式构建与临时核对构建的 TSV 字节一致。导出共 1,939 条记录，19 列。核对了 10 对关联的双向展示和全部新词的写入。已有词条维持相对顺序，导出差异限于批准的新行、Notes、派生 RelatedWords 和 StudyOrder。
- `zelda-totk` 共 719 条词条。240 条直接先修链接的两端都在主题中，且先修词条排在依赖词条之前。递归检查未发现缺失的间接先修。
- 保留其他在途改动。2,446 个现有媒体文件的 SHA-256 均保持一致。本批未生成新媒体。游戏内实测及真实 Anki 导入、显示和播放尚未验证。

## 游戏来源

- **ROCK** [Rock Octorok（Zelda Dungeon Wiki）][ROCK]
- **MAK** [Makurukis Shrine（QuestFern）][MAK]
- **ORO** [Oromuwak Shrine（Zelda Dungeon Wiki）][ORO]
- **GAT** [Gatakis Shrine（Zelda Dungeon Wiki）][GAT]
- **NY** [任天堂《王国之泪》入门指南][NY]
- **STABLE** [任天堂 · More tips for your The Legend of Zelda: Tears of the Kingdom adventures!][STABLE]
- **NST** [New Serenne Stable（Zelda Dungeon Wiki）][NST]
- **TBS** [Tabantha Bridge Stable（Zelda Dungeon Wiki）][TBS]
- **TBG** [Tabantha Great Bridge（Zelda Dungeon Wiki）][TBG]
- **CLV** [Lucky Clover Gazette（Zelda Dungeon Wiki）][CLV]
- **PPS** [Potential Princess Sightings!（Zelda Dungeon Wiki）][PPS]
- **TUL** [Tulin of Rito Village（Zelda Dungeon Wiki）][TUL]
- **GOD** [Goddess Statue（Zelda Dungeon Wiki）][GOD]
- **GRE** [Archaic Warm Greaves（Zelda Dungeon Wiki）][GRE]
- **PEL** [Pelison（Zelda Dungeon Wiki）][PEL]
- **FIRE** [Fire Fruit（Zelda Dungeon Wiki）][FIRE]
- **PINE** [Hylian Pine Cone（Zelda Dungeon Wiki）][PINE]
- **CROSS** [Walkthrough: Rito Village（Zelda Dungeon Wiki）][CROSS]
- **BOMB** [Bomb Flower（Zelda Dungeon Wiki）][BOMB]
- **RAW** [Raw Meat（Zelda Dungeon Wiki）][RAW]
- **SUN2** [Sunshroom（Kiranico 游戏内说明）][SUN2]
- **DUB2** [Dubious Food（Kiranico 游戏内说明）][DUB2]
- **SQ** [Snowquill Tunic（Zelda Dungeon Wiki）][SQ]
- **COLD** [Chill-Proof（Zelda Wiki，《王国之泪》段落）][COLD]

[ROCK]: https://www.zeldadungeon.net/wiki/Rock_Octorok
[MAK]: https://questfern.com/totk/shrines/makurukis-shrine/
[ORO]: https://www.zeldadungeon.net/wiki/Oromuwak_Shrine
[GAT]: https://www.zeldadungeon.net/wiki/Gatakis_Shrine
[NY]: https://www.nintendo.com/jp/zelda/totk/guide/en/index.html
[STABLE]: https://www.nintendo.com/en-gb/News/2023/July/More-tips-for-your-The-Legend-of-Zelda-Tears-of-the-Kingdom-adventures--2411783.html
[NST]: https://www.zeldadungeon.net/wiki/New_Serenne_Stable
[TBS]: https://www.zeldadungeon.net/wiki/Tabantha_Bridge_Stable
[TBG]: https://www.zeldadungeon.net/wiki/Tabantha_Great_Bridge
[CLV]: https://www.zeldadungeon.net/wiki/Lucky_Clover_Gazette
[PPS]: https://www.zeldadungeon.net/wiki/Potential_Princess_Sightings!
[TUL]: https://www.zeldadungeon.net/wiki/Tulin_of_Rito_Village
[GOD]: https://www.zeldadungeon.net/wiki/Goddess_Statue
[GRE]: https://www.zeldadungeon.net/wiki/Archaic_Warm_Greaves
[PEL]: https://www.zeldadungeon.net/wiki/Pelison
[FIRE]: https://www.zeldadungeon.net/wiki/Fire_Fruit
[PINE]: https://www.zeldadungeon.net/wiki/Hylian_Pine_Cone
[CROSS]: https://www.zeldadungeon.net/wiki/index.php?mobileaction=toggle_view_desktop&title=Walkthrough%3ARito_Village_%28Tears_of_the_Kingdom%29
[BOMB]: https://www.zeldadungeon.net/wiki/Bomb_Flower
[RAW]: https://www.zeldadungeon.net/wiki/Raw_Meat
[SUN2]: https://zelda.kiranico.com/totk/data/materials/Item_Mushroom_C
[DUB2]: https://zelda.kiranico.com/totk/data/food/Item_Cook_O_01
[SQ]: https://www.zeldadungeon.net/wiki/Snowquill_Tunic
[COLD]: https://zeldawiki.wiki/wiki/Chill-Proof#Tears_of_the_Kingdom
