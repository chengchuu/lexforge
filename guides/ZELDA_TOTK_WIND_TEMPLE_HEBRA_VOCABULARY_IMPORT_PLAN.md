# 《王国之泪》增量词汇导入记录 · 风之神殿与海布拉

已按本次实施请求导入。来源为 `Prompt/20261203-lexforge-collect.md`，首次收集日期为 2026-12-03。上批检查点见[利特村导入记录](ZELDA_TOTK_RITO_VILLAGE_VOCABULARY_IMPORT_PLAN.md)。

## 收集边界与结果

本批从决定优先走利特村主线之后开始，到获得神兽兵装、练习 pronounce 并明确旧清单只供参考为止。新词汇检查点为 `zelda-totk-20261203-hebra-divine-helm-english-practice`。较早的对话来自摘要。已完成风之神殿并获得头盔；下一站为 Pikida Stonegrove Skyview Tower，Genli 的支线待办。Gatakis Shrine 的完成状态和头盔面板上的单件防御值仍无定论。

基线 1,969 条，新增 341 条，导出共 2,310 条。8 个原有 ID 增补 Notes，其中 occupied-workflow 同时获得游戏主题标签。新增 58 条先修声明。

| 审阅范围 | 项数 |
| --- | ---: |
| §3 词汇与术语 | 403 |
| §4.1–4.3 表达 | 61 |
| §4.4 纠错案例 | 15 |
| §5 概念 | 25 |
| §6.3 成分与复用指引 | 17 |

表内每行对应来源中的一项。同一张卡可以承接多个搭配或概念。「搭配或场景索引」指适合结合该词学习，原句可在来源的相应小节查到。语音识别错误只作为纠错语境。

| 去向 | 来源行数 |
| --- | ---: |
| 复用 | 69 |
| 新增 | 341 |
| 搭配或场景索引 | 44 |
| 复用并补充 Notes | 9 |
| 保留在来源 | 21 |
| 纠错语境 | 11 |
| 概念归入对应词义 | 25 |
| 复用指引 | 1 |

## 核对依据

- 对照全库英文词目、义项和稳定 ID。gear 的装备义与齿轮义、scope 的作用域与观察镜、hover 的空中悬停与指针悬停分别处理。rotate 承接 rotating；unfuse 的 Notes 区分解除融合的动作和 unfused 描述的装备状态。
- 183 个新增词条附可对应到词形和词性的美式 IPA；具体词典页面、口音与查询日期见各卡。其余读音留待核实。例句用于英语练习。
- 37 个新增游戏名称或标签逐项核对 TotKText 1.2.1 的英文及简体中文字符串。各卡记录固定修订、文件和文本键，可复核翻译。该文本核对仅支持名称；对话中的解谜和战斗经历来自本批来源。
- 全表采用来源的小节编号。§6.1 和 §6.2 是重复词族和义项辨析索引。已遇到新用法的 altitude、survivability、on the way to 和 take a detour 沿用原 ID。飞行时失去高度、地图标记与目标、主动词汇与被动词汇等概念放回对应词条。

## 候选与稳定 ID

### §3.1

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| spear | 复用 | [spear-weapon](../entries/spear-weapon.yml) |
| thrust | 新增 | [thrust-combat](../entries/thrust-combat.yml) |
| stab | 新增 | [stab-combat](../entries/stab-combat.yml) |
| parry | 新增 | [parry-combat](../entries/parry-combat.yml) |
| block | 复用 | [block-general](../entries/block-general.yml) |
| attack range | 新增 | [attack-range-combat](../entries/attack-range-combat.yml) |
| projectile | 新增 | [projectile-combat](../entries/projectile-combat.yml) |
| lethal | 新增 | [lethal-combat](../entries/lethal-combat.yml) |
| one-shot | 新增 | [one-shot-combat](../entries/one-shot-combat.yml) |
| stun | 新增 | [stun-combat](../entries/stun-combat.yml) |
| disarm | 新增 | [disarm-combat](../entries/disarm-combat.yml) |
| strafe | 新增 | [strafe-combat](../entries/strafe-combat.yml) |
| shock | 新增 | [shock-combat](../entries/shock-combat.yml) |
| electrocute | 新增 | [electrocute-combat](../entries/electrocute-combat.yml) |
| electric discharge | 新增 | [electric-discharge-combat](../entries/electric-discharge-combat.yml) |
| insulation | 新增 | [insulation-combat](../entries/insulation-combat.yml) |
| elemental weakness | 新增 | [elemental-weakness-combat](../entries/elemental-weakness-combat.yml) |
| elemental damage | 新增 | [elemental-damage-combat](../entries/elemental-damage-combat.yml) |
| vulnerable | 复用 | [vulnerable-combat](../entries/vulnerable-combat.yml) |
| immobilize | 新增 | [immobilize-combat](../entries/immobilize-combat.yml) |
| crowd control | 新增 | [crowd-control-combat](../entries/crowd-control-combat.yml) |
| stagger | 新增 | [stagger-combat](../entries/stagger-combat.yml) |
| flank | 新增 | [flank-combat](../entries/flank-combat.yml) |
| counterattack | 新增 | [counterattack-combat](../entries/counterattack-combat.yml) |
| retreat | 新增 | [retreat-combat](../entries/retreat-combat.yml) |
| attack telegraph | 搭配或场景索引 | [attack-pattern-combat](../entries/attack-pattern-combat.yml) |
| attack pattern | 新增 | [attack-pattern-combat](../entries/attack-pattern-combat.yml) |
| evasive maneuver | 新增 | [evasive-maneuver-combat](../entries/evasive-maneuver-combat.yml) |
| knockback | 新增 | [knockback-combat](../entries/knockback-combat.yml) |
| self-inflicted damage | 搭配或场景索引 | [knockback-combat](../entries/knockback-combat.yml) |
| weak point | 复用 | [weak-point-combat](../entries/weak-point-combat.yml) |
| phase | 新增 | [phase-combat](../entries/phase-combat.yml) |
| tornado | 新增 | [tornado-combat](../entries/tornado-combat.yml) |
| summon | 复用 | [summon-general](../entries/summon-general.yml) |
| survivability | 复用并补充 Notes | [survivability-combat](../entries/survivability-combat.yml) |

### §3.2

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| loot | 新增 | [loot-equipment](../entries/loot-equipment.yml) |
| drop | 新增 | [drop-loot](../entries/drop-loot.yml) |
| monster part | 新增 | [monster-part-equipment](../entries/monster-part-equipment.yml) |
| guts | 新增 | [guts-equipment](../entries/guts-equipment.yml) |
| eyeball | 新增 | [eyeball-equipment](../entries/eyeball-equipment.yml) |
| wing | 复用 | [wing-engineering](../entries/wing-engineering.yml) |
| homing | 复用 | [homing-engineering](../entries/homing-engineering.yml) |
| skeletal | 新增 | [skeletal-equipment](../entries/skeletal-equipment.yml) |
| critter | 新增 | [critter-equipment](../entries/critter-equipment.yml) |
| potency | 新增 | [potency-equipment](../entries/potency-equipment.yml) |
| duration | 新增 | [duration-equipment](../entries/duration-equipment.yml) |
| one-handed | 复用 | [one-handed-combat](../entries/one-handed-combat.yml) |
| two-handed | 复用 | [two-handed-combat](../entries/two-handed-combat.yml) |
| claymore | 复用 | [claymore-weapon](../entries/claymore-weapon.yml) |
| wield | 复用 | [wield-story](../entries/wield-story.yml) |
| sheathe | 新增 | [sheathe-equipment](../entries/sheathe-equipment.yml) |
| stash | 新增 | [stash-equipment](../entries/stash-equipment.yml) |
| inventory slot | 新增 | [inventory-slot-equipment](../entries/inventory-slot-equipment.yml) |
| resonate | 新增 | [resonate-equipment](../entries/resonate-equipment.yml) |
| resonance | 新增 | [resonance-equipment](../entries/resonance-equipment.yml) |
| synergy | 新增 | [synergy-equipment](../entries/synergy-equipment.yml) |
| amplify | 新增 | [amplify-equipment](../entries/amplify-equipment.yml) |
| compatible | 新增 | [compatible-equipment](../entries/compatible-equipment.yml) |
| passive ability | 新增 | [passive-ability-equipment](../entries/passive-ability-equipment.yml) |
| weapon trait | 新增 | [weapon-trait-equipment](../entries/weapon-trait-equipment.yml) |
| base attack | 新增 | [base-attack-equipment](../entries/base-attack-equipment.yml) |
| attack bonus | 新增 | [attack-bonus-equipment](../entries/attack-bonus-equipment.yml) |
| damage output | 新增 | [damage-output-equipment](../entries/damage-output-equipment.yml) |
| core | 复用 | [core-general](../entries/core-general.yml) |
| luminous | 新增 | [luminous-equipment](../entries/luminous-equipment.yml) |
| gemstone | 新增 | [gemstone-equipment](../entries/gemstone-equipment.yml) |
| spellcaster | 新增 | [spellcaster-equipment](../entries/spellcaster-equipment.yml) |
| spell | 新增 | [spell-equipment](../entries/spell-equipment.yml) |
| hover | 新增 | [hover-ui](../entries/hover-ui.yml) |
| levitate | 新增 | [levitate-equipment](../entries/levitate-equipment.yml) |
| explosive | 新增 | [explosive-equipment](../entries/explosive-equipment.yml) |
| detonate | 新增 | [detonate-equipment](../entries/detonate-equipment.yml) |
| blast radius | 新增 | [blast-radius-equipment](../entries/blast-radius-equipment.yml) |
| ammunition | 新增 | [ammunition-equipment](../entries/ammunition-equipment.yml) |
| consumable | 新增 | [consumable-equipment](../entries/consumable-equipment.yml) |
| stockpile | 新增 | [stockpile-equipment](../entries/stockpile-equipment.yml) |
| replenish | 新增 | [replenish-equipment](../entries/replenish-equipment.yml) |
| respawn | 新增 | [respawn-equipment](../entries/respawn-equipment.yml) |
| farm resources | 搭配或场景索引 | [respawn-equipment](../entries/respawn-equipment.yml) |
| barrel | 新增 | [barrel-equipment](../entries/barrel-equipment.yml) |
| gunpowder | 新增 | [gunpowder-equipment](../entries/gunpowder-equipment.yml) |
| chain reaction | 新增 | [chain-reaction-equipment](../entries/chain-reaction-equipment.yml) |
| volatile | 新增 | [volatile-equipment](../entries/volatile-equipment.yml) |
| single-use | 新增 | [single-use-equipment](../entries/single-use-equipment.yml) |
| disposable | 新增 | [disposable-equipment](../entries/disposable-equipment.yml) |
| unfused | 复用并补充 Notes | [unfuse-general](../entries/unfuse-general.yml) |

### §3.3

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| summit | 复用 | [summit-terrain](../entries/summit-terrain.yml) |
| peak | 新增 | [peak-navigation](../entries/peak-navigation.yml) |
| cedar | 新增 | [cedar-navigation](../entries/cedar-navigation.yml) |
| lone | 新增 | [lone-navigation](../entries/lone-navigation.yml) |
| whereabouts | 新增 | [whereabouts-navigation](../entries/whereabouts-navigation.yml) |
| trail | 复用 | [trail-path](../entries/trail-path.yml) |
| signpost | 新增 | [signpost-navigation](../entries/signpost-navigation.yml) |
| waypoint | 新增 | [waypoint-navigation](../entries/waypoint-navigation.yml) |
| quest marker | 新增 | [quest-marker-navigation](../entries/quest-marker-navigation.yml) |
| quest giver | 新增 | [quest-giver-navigation](../entries/quest-giver-navigation.yml) |
| objective | 复用 | [objective-ui](../entries/objective-ui.yml) |
| side quest | 新增 | [side-quest-navigation](../entries/side-quest-navigation.yml) |
| optional | 复用 | [optional-general](../entries/optional-general.yml) |
| landmark | 新增 | [landmark-navigation](../entries/landmark-navigation.yml) |
| pin | 新增 | [pin-navigation](../entries/pin-navigation.yml) |
| stamp | 新增 | [stamp-navigation](../entries/stamp-navigation.yml) |
| skull | 新增 | [skull-navigation](../entries/skull-navigation.yml) |
| beacon | 新增 | [beacon-navigation](../entries/beacon-navigation.yml) |
| point of interest | 新增 | [point-of-interest-navigation](../entries/point-of-interest-navigation.yml) |
| map legend | 新增 | [map-legend-navigation](../entries/map-legend-navigation.yml) |
| map layer | 新增 | [map-layer-navigation](../entries/map-layer-navigation.yml) |
| scope | 新增 | [scope-navigation](../entries/scope-navigation.yml) |
| cursor | 新增 | [cursor-ui](../entries/cursor-ui.yml) |
| grayed out | 新增 | [grayed-out-navigation](../entries/grayed-out-navigation.yml) |
| occupied | 复用并补充 Notes | [occupied-workflow](../entries/occupied-workflow.yml) |
| redundant | 新增 | [redundant-navigation](../entries/redundant-navigation.yml) |
| built-in | 新增 | [built-in-navigation](../entries/built-in-navigation.yml) |
| clutter | 新增 | [clutter-navigation](../entries/clutter-navigation.yml) |
| survey | 新增 | [survey-navigation](../entries/survey-navigation.yml) |
| backtrack | 新增 | [backtrack-navigation](../entries/backtrack-navigation.yml) |
| completionist | 新增 | [completionist-navigation](../entries/completionist-navigation.yml) |
| floating island | 搭配或场景索引 | [island-chain-navigation](../entries/island-chain-navigation.yml) |
| island chain | 新增 | [island-chain-navigation](../entries/island-chain-navigation.yml) |
| archipelago | 复用 | [archipelago-terrain](../entries/archipelago-terrain.yml) |
| elevation | 新增 | [elevation-navigation](../entries/elevation-navigation.yml) |
| altitude | 复用并补充 Notes | [altitude-general](../entries/altitude-general.yml) |
| horizontal distance | 搭配或场景索引 | [elevation-navigation](../entries/elevation-navigation.yml) |
| vicinity | 新增 | [vicinity-navigation](../entries/vicinity-navigation.yml) |
| mountainside | 新增 | [mountainside-navigation](../entries/mountainside-navigation.yml) |
| cliff face | 新增 | [cliff-face-navigation](../entries/cliff-face-navigation.yml) |
| north-northwest | 新增 | [north-northwest-navigation](../entries/north-northwest-navigation.yml) |
| descend | 复用 | [descend-general](../entries/descend-general.yml) |
| descent | 复用 | [descent-flight](../entries/descent-flight.yml) |
| ledge | 新增 | [ledge-navigation](../entries/ledge-navigation.yml) |
| rest stop | 新增 | [rest-stop-navigation](../entries/rest-stop-navigation.yml) |
| archway | 新增 | [archway-navigation](../entries/archway-navigation.yml) |
| crumble | 新增 | [crumble-navigation](../entries/crumble-navigation.yml) |
| collapsed bridge | 搭配或场景索引 | [crumble-navigation](../entries/crumble-navigation.yml) |
| bypass | 新增 | [bypass-travel](../entries/bypass-travel.yml) |
| winding | 新增 | [winding-navigation](../entries/winding-navigation.yml) |
| time-consuming | 新增 | [time-consuming-navigation](../entries/time-consuming-navigation.yml) |
| worthwhile | 新增 | [worthwhile-navigation](../entries/worthwhile-navigation.yml) |
| intuitive | 新增 | [intuitive-navigation](../entries/intuitive-navigation.yml) |
| counterintuitive | 新增 | [counterintuitive-navigation](../entries/counterintuitive-navigation.yml) |
| unintuitive | 新增 | [unintuitive-navigation](../entries/unintuitive-navigation.yml) |
| walkthrough | 新增 | [walkthrough-navigation](../entries/walkthrough-navigation.yml) |
| spatial reasoning | 新增 | [spatial-reasoning-navigation](../entries/spatial-reasoning-navigation.yml) |
| spatial awareness | 新增 | [spatial-awareness-navigation](../entries/spatial-awareness-navigation.yml) |
| nonlinear | 新增 | [nonlinear-navigation](../entries/nonlinear-navigation.yml) |
| frustrating | 新增 | [frustrating-navigation](../entries/frustrating-navigation.yml) |

### §3.4

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| gust | 复用 | [gust-weather](../entries/gust-weather.yml) |
| air current | 新增 | [air-current-puzzle](../entries/air-current-puzzle.yml) |
| laser beam | 新增 | [laser-beam-puzzle](../entries/laser-beam-puzzle.yml) |
| infrared | 新增 | [infrared-puzzle](../entries/infrared-puzzle.yml) |
| free fall | 复用 | [free-fall-flight](../entries/free-fall-flight.yml) |
| dive | 复用 | [dive-general](../entries/dive-general.yml) |
| momentum | 新增 | [momentum-puzzle](../entries/momentum-puzzle.yml) |
| cracked ice | 搭配或场景索引 | [shatter-puzzle](../entries/shatter-puzzle.yml) |
| shatter | 新增 | [shatter-puzzle](../entries/shatter-puzzle.yml) |
| crate | 新增 | [crate-puzzle](../entries/crate-puzzle.yml) |
| cube | 新增 | [cube-puzzle](../entries/cube-puzzle.yml) |
| solid | 新增 | [solid-puzzle](../entries/solid-puzzle.yml) |
| indestructible | 新增 | [indestructible-puzzle](../entries/indestructible-puzzle.yml) |
| stackable | 新增 | [stackable-puzzle](../entries/stackable-puzzle.yml) |
| overhead | 新增 | [overhead-puzzle](../entries/overhead-puzzle.yml) |
| trampoline | 新增 | [trampoline-puzzle](../entries/trampoline-puzzle.yml) |
| bounce | 新增 | [bounce-puzzle](../entries/bounce-puzzle.yml) |
| rebound | 新增 | [rebound-puzzle](../entries/rebound-puzzle.yml) |
| propel | 新增 | [propel-puzzle](../entries/propel-puzzle.yml) |
| soar | 新增 | [soar-puzzle](../entries/soar-puzzle.yml) |
| upward | 新增 | [upward-puzzle](../entries/upward-puzzle.yml) |
| downward force | 搭配或场景索引 | [momentum-puzzle](../entries/momentum-puzzle.yml) |
| iron bars | 搭配或场景索引 | [lattice-puzzle](../entries/lattice-puzzle.yml) |
| midair | 新增 | [midair-puzzle](../entries/midair-puzzle.yml) |
| slow motion | 新增 | [slow-motion-puzzle](../entries/slow-motion-puzzle.yml) |
| moving platform | 搭配或场景索引 | [ledge-navigation](../entries/ledge-navigation.yml) |
| ice sheet | 新增 | [ice-sheet-puzzle](../entries/ice-sheet-puzzle.yml) |
| icicle | 新增 | [icicle-puzzle](../entries/icicle-puzzle.yml) |
| brittle | 新增 | [brittle-puzzle](../entries/brittle-puzzle.yml) |
| crack | 新增 | [crack-puzzle](../entries/crack-puzzle.yml) |
| unlit | 新增 | [unlit-puzzle](../entries/unlit-puzzle.yml) |
| extinguish | 新增 | [extinguish-puzzle](../entries/extinguish-puzzle.yml) |
| lattice | 新增 | [lattice-puzzle](../entries/lattice-puzzle.yml) |
| spiral | 新增 | [spiral-puzzle](../entries/spiral-puzzle.yml) |
| orbit | 新增 | [orbit-puzzle](../entries/orbit-puzzle.yml) |
| penetrate | 新增 | [penetrate-puzzle](../entries/penetrate-puzzle.yml) |
| vortex | 新增 | [vortex-puzzle](../entries/vortex-puzzle.yml) |
| eye of the storm | 新增 | [eye-of-the-storm-puzzle](../entries/eye-of-the-storm-puzzle.yml) |
| hatch | 新增 | [hatch-puzzle](../entries/hatch-puzzle.yml) |
| lever | 新增 | [lever-puzzle](../entries/lever-puzzle.yml) |
| turbine | 新增 | [turbine-puzzle](../entries/turbine-puzzle.yml) |
| propeller | 新增 | [propeller-puzzle](../entries/propeller-puzzle.yml) |
| compartment | 新增 | [compartment-puzzle](../entries/compartment-puzzle.yml) |
| underside | 新增 | [underside-puzzle](../entries/underside-puzzle.yml) |
| hull | 新增 | [hull-puzzle](../entries/hull-puzzle.yml) |
| lantern | 新增 | [lantern-puzzle](../entries/lantern-puzzle.yml) |
| gear | 新增 | [gear-mechanism](../entries/gear-mechanism.yml) |
| rotating | 复用 | [rotate-general](../entries/rotate-general.yml) |
| stationary | 新增 | [stationary-puzzle](../entries/stationary-puzzle.yml) |
| mechanical linkage | 新增 | [mechanical-linkage-puzzle](../entries/mechanical-linkage-puzzle.yml) |
| synchronize | 新增 | [synchronize-motion](../entries/synchronize-motion.yml) |
| transmit | 新增 | [transmit-puzzle](../entries/transmit-puzzle.yml) |
| axle | 新增 | [axle-puzzle](../entries/axle-puzzle.yml) |
| rotating shaft | 搭配或场景索引 | [axle-puzzle](../entries/axle-puzzle.yml) |
| corridor | 复用 | [corridor-architecture](../entries/corridor-architecture.yml) |
| crouch | 复用 | [crouch-general](../entries/crouch-general.yml) |
| icy surface | 搭配或场景索引 | [slippery-puzzle](../entries/slippery-puzzle.yml) |
| slippery | 新增 | [slippery-puzzle](../entries/slippery-puzzle.yml) |
| piston | 新增 | [piston-puzzle](../entries/piston-puzzle.yml) |
| launcher | 新增 | [launcher-puzzle](../entries/launcher-puzzle.yml) |
| catapult | 新增 | [catapult-puzzle](../entries/catapult-puzzle.yml) |
| crank | 新增 | [crank-puzzle](../entries/crank-puzzle.yml) |
| cannon | 复用 | [cannon-engineering](../entries/cannon-engineering.yml) |
| trajectory | 新增 | [trajectory-puzzle](../entries/trajectory-puzzle.yml) |
| rotation | 新增 | [rotation-puzzle](../entries/rotation-puzzle.yml) |
| orientation | 新增 | [orientation-puzzle](../entries/orientation-puzzle.yml) |
| align | 新增 | [align-puzzle](../entries/align-puzzle.yml) |
| missing piece | 搭配或场景索引 | [align-puzzle](../entries/align-puzzle.yml) |
| loose block | 搭配或场景索引 | [align-puzzle](../entries/align-puzzle.yml) |
| riddle | 新增 | [riddle-puzzle](../entries/riddle-puzzle.yml) |
| rubble | 新增 | [rubble-puzzle](../entries/rubble-puzzle.yml) |
| debris | 新增 | [debris-puzzle](../entries/debris-puzzle.yml) |
| obstruct | 新增 | [obstruct-puzzle](../entries/obstruct-puzzle.yml) |
| concealed | 新增 | [concealed-puzzle](../entries/concealed-puzzle.yml) |
| thaw | 新增 | [thaw-puzzle](../entries/thaw-puzzle.yml) |
| heat source | 新增 | [heat-source-puzzle](../entries/heat-source-puzzle.yml) |
| sustained heat | 搭配或场景索引 | [heat-source-puzzle](../entries/heat-source-puzzle.yml) |
| standalone | 新增 | [standalone-puzzle](../entries/standalone-puzzle.yml) |
| prolonged | 新增 | [prolonged-puzzle](../entries/prolonged-puzzle.yml) |
| underground chamber | 搭配或场景索引 | [compartment-puzzle](../entries/compartment-puzzle.yml) |
| submerged | 新增 | [submerged-puzzle](../entries/submerged-puzzle.yml) |
| waterfall | 复用 | [waterfall-terrain](../entries/waterfall-terrain.yml) |
| water source | 新增 | [water-source-puzzle](../entries/water-source-puzzle.yml) |
| unblock | 新增 | [unblock-puzzle](../entries/unblock-puzzle.yml) |
| unclog | 新增 | [unclog-puzzle](../entries/unclog-puzzle.yml) |
| water level | 新增 | [water-level-puzzle](../entries/water-level-puzzle.yml) |
| flood | 新增 | [flood-puzzle](../entries/flood-puzzle.yml) |
| drainage | 新增 | [drainage-puzzle](../entries/drainage-puzzle.yml) |

### §3.5

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| batch cooking | 新增 | [batch-cooking-survival](../entries/batch-cooking-survival.yml) |
| in bulk | 新增 | [in-bulk-survival](../entries/in-bulk-survival.yml) |
| roast | 新增 | [roast-cooking](../entries/roast-cooking.yml) |
| recipe | 复用 | [recipe-cooking](../entries/recipe-cooking.yml) |
| repetitive | 新增 | [repetitive-survival](../entries/repetitive-survival.yml) |
| tedious | 新增 | [tedious-survival](../entries/tedious-survival.yml) |
| deplete | 新增 | [deplete-survival](../entries/deplete-survival.yml) |
| exhaustion | 新增 | [exhaustion-survival](../entries/exhaustion-survival.yml) |
| endurance | 新增 | [endurance-survival](../entries/endurance-survival.yml) |
| fall damage | 复用 | [fall-damage-game](../entries/fall-damage-game.yml) |
| emergency landing | 新增 | [emergency-landing-survival](../entries/emergency-landing-survival.yml) |
| stamina management | 新增 | [stamina-management-survival](../entries/stamina-management-survival.yml) |
| cooldown | 新增 | [cooldown-survival](../entries/cooldown-survival.yml) |
| portable | 新增 | [portable-survival](../entries/portable-survival.yml) |
| home cooking | 新增 | [home-cooking-survival](../entries/home-cooking-survival.yml) |
| culinary | 新增 | [culinary-survival](../entries/culinary-survival.yml) |
| bass | 复用 | [bass-food](../entries/bass-food.yml) |
| pond | 新增 | [pond-survival](../entries/pond-survival.yml) |
| fish pie | 新增 | [fish-pie-survival](../entries/fish-pie-survival.yml) |
| provisions | 新增 | [provisions-survival](../entries/provisions-survival.yml) |
| scavenge | 新增 | [scavenge-survival](../entries/scavenge-survival.yml) |
| restock | 新增 | [restock-survival](../entries/restock-survival.yml) |

### §3.6

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| Hestu | 复用 | [hestu-zelda](../entries/hestu-zelda.yml) |
| Korok | 复用 | [korok-zelda](../entries/korok-zelda.yml) |
| Korok Seed | 复用 | [korok-seed-zelda](../entries/korok-seed-zelda.yml) |
| Keese | 复用 | [keese-zelda](../entries/keese-zelda.yml) |
| Stalkoblin | 新增 | [stalkoblin-zelda](../entries/stalkoblin-zelda.yml) |
| Ice Wizzrobe | 新增 | [ice-wizzrobe-zelda](../entries/ice-wizzrobe-zelda.yml) |
| Shock Arrow | 保留在来源 | 对话描述电属性箭矢，不能据此确认本作有同名独立物品。 |
| Shock Fruit | 新增 | [shock-fruit-zelda](../entries/shock-fruit-zelda.yml) |
| Shock Resistance | 复用 | [shock-resistance-combat](../entries/shock-resistance-combat.yml) |
| Rubber Armor | 新增 | [rubber-armor-zelda](../entries/rubber-armor-zelda.yml) |
| Keese Eyeball | 新增 | [keese-eyeball-zelda](../entries/keese-eyeball-zelda.yml) |
| Keese Wing | 新增 | [keese-wing-zelda](../entries/keese-wing-zelda.yml) |
| Bokoblin Arm | 新增 | [bokoblin-arm-zelda](../entries/bokoblin-arm-zelda.yml) |
| Construct Horn | 保留在来源 | 魔像角是素材统称，各具体材料有自己的名称。 |
| Zonaite-Powered | 新增 | [zonaite-powered-zelda](../entries/zonaite-powered-zelda.yml) |
| Zonaite Spear | 新增 | [zonaite-spear-zelda](../entries/zonaite-spear-zelda.yml) |
| Beam Emitter | 复用 | [beam-emitter-zelda](../entries/beam-emitter-zelda.yml) |
| Flux Construct Core | 保留在来源 | 名称缺少具体型号；保留核心素材的场景。 |
| Sapphire Sword | 保留在来源 | 宝石与武器的组合描述，保留在会话来源。 |
| Magic Rod | 复用 | [magic-rod-zelda](../entries/magic-rod-zelda.yml) |
| Gesane | 保留在来源 | 仅用于辨认支线人物，保留在来源。 |
| Laissa | 保留在来源 | 仅用于辨认路线人物，保留在来源。 |
| Aerocuda | 复用 | [aerocuda-zelda](../entries/aerocuda-zelda.yml) |
| Addison | 新增 | [addison-zelda](../entries/addison-zelda.yml) |
| President Hudson Sign | 保留在来源 | 对话中的招牌描述，留在卡邦达的场景。 |
| Hebra South Summit Cave | 新增 | [hebra-south-summit-cave-zelda](../entries/hebra-south-summit-cave-zelda.yml) |
| Talonto Peak | 新增 | [talonto-peak-zelda](../entries/talonto-peak-zelda.yml) |
| Hebra Peak | 新增 | [hebra-peak-zelda](../entries/hebra-peak-zelda.yml) |
| Rising Island Chain | 新增 | [rising-island-chain-zelda](../entries/rising-island-chain-zelda.yml) |
| Mayaumekis Shrine | 新增 | [mayaumekis-shrine-zelda](../entries/mayaumekis-shrine-zelda.yml) |
| Kahatanaum Shrine | 新增 | [kahatanaum-shrine-zelda](../entries/kahatanaum-shrine-zelda.yml) |
| Rauru's Blessing | 新增 | [rauru-s-blessing-zelda](../entries/rauru-s-blessing-zelda.yml) |
| Stormwind Ark | 新增 | [stormwind-ark-zelda](../entries/stormwind-ark-zelda.yml) |
| Colgera | 复用 | [colgera-zelda](../entries/colgera-zelda.yml) |
| Scourge of the Wind Temple | 搭配或场景索引 | [scourge-general](../entries/scourge-general.yml) |
| Secret Stone | 复用 | [secret-stone-zelda](../entries/secret-stone-zelda.yml) |
| Vow of Tulin, Sage of Wind | 新增 | [vow-of-tulin-sage-of-wind-zelda](../entries/vow-of-tulin-sage-of-wind-zelda.yml) |
| Tulin's Gust | 保留在来源 | 对话对能力的称呼，保留在阵风的场景。 |
| Skyview Tower | 复用 | [skyview-tower-zelda](../entries/skyview-tower-zelda.yml) |
| Rospro Pass Skyview Tower | 新增 | [rospro-pass-skyview-tower-zelda](../entries/rospro-pass-skyview-tower-zelda.yml) |
| Pikida Stonegrove Skyview Tower | 新增 | [pikida-stonegrove-skyview-tower-zelda](../entries/pikida-stonegrove-skyview-tower-zelda.yml) |
| West Hebra Sky Archipelago | 新增 | [west-hebra-sky-archipelago-zelda](../entries/west-hebra-sky-archipelago-zelda.yml) |
| Ijo-o Shrine | 新增 | [ijo-o-shrine-zelda](../entries/ijo-o-shrine-zelda.yml) |
| More than Defense | 搭配或场景索引 | [ijo-o-shrine-zelda](../entries/ijo-o-shrine-zelda.yml) |
| Revali's Landing | 保留在来源 | 未匹配独立地图标签。 |
| Lake Totori | 新增 | [lake-totori-zelda](../entries/lake-totori-zelda.yml) |
| Sturnida Secret Hot Spring | 新增 | [sturnida-secret-hot-spring-zelda](../entries/sturnida-secret-hot-spring-zelda.yml) |
| Goflam's Secret Hot Spring | 新增 | [goflam-s-secret-hot-spring-zelda](../entries/goflam-s-secret-hot-spring-zelda.yml) |
| Sherfin's Secret Hot Spring | 新增 | [sherfin-s-secret-hot-spring-zelda](../entries/sherfin-s-secret-hot-spring-zelda.yml) |
| Hinox | 复用 | [hinox-zelda](../entries/hinox-zelda.yml) |
| Stone Talus | 复用 | [stone-talus-zelda](../entries/stone-talus-zelda.yml) |
| Frost Talus | 新增 | [frost-talus-zelda](../entries/frost-talus-zelda.yml) |
| Gleeok | 复用 | [gleeok-zelda](../entries/gleeok-zelda.yml) |
| Lynel | 复用 | [lynel-zelda](../entries/lynel-zelda.yml) |
| Molduga | 保留在来源 | 仅作潜在标记示例，未确认遭遇。 |
| Device Dispenser | 复用 | [device-dispenser-zelda](../entries/device-dispenser-zelda.yml) |
| Zonai Charge | 新增 | [zonai-charge-zelda](../entries/zonai-charge-zelda.yml) |
| Large Zonai Charge | 新增 | [large-zonai-charge-zelda](../entries/large-zonai-charge-zelda.yml) |
| Portable Pot | 复用 | [portable-pot-zelda](../entries/portable-pot-zelda.yml) |
| Time Bomb | 复用 | [time-bomb-zelda](../entries/time-bomb-zelda.yml) |
| Rocket Shield | 保留在来源 | 装备融合组合，保留在原文的火箭盾例句。 |
| Flame-Emitter Shield | 保留在来源 | 装备融合组合，保留在原文的盾牌耐久场景。 |
| Stone-Slab Shield | 保留在来源 | 装备组合描述，保留在原文的防守场景。 |
| Rusty Shield | 新增 | [rusty-shield-zelda](../entries/rusty-shield-zelda.yml) |
| Stamella Shroom | 新增 | [stamella-shroom-zelda](../entries/stamella-shroom-zelda.yml) |
| Staminoka Bass | 新增 | [staminoka-bass-zelda](../entries/staminoka-bass-zelda.yml) |
| Restless Cricket | 新增 | [restless-cricket-zelda](../entries/restless-cricket-zelda.yml) |
| Energizing Elixir | 新增 | [energizing-elixir-zelda](../entries/energizing-elixir-zelda.yml) |
| Energizing Mushroom Skewer | 保留在来源 | 组合料理名尚未按完整文本核实。 |
| Genli | 新增 | [genli-zelda](../entries/genli-zelda.yml) |
| Genli's Home Cooking | 新增 | [genli-s-home-cooking-zelda](../entries/genli-s-home-cooking-zelda.yml) |
| The Slippery Falcon | 保留在来源 | 未匹配完整英文店名。 |
| Biting Simmered Fruit | 保留在来源 | 料理名称、效果及任务奖励的对应关系尚待核实。 |
| Key Items | 复用 | [key-items-zelda](../entries/key-items-zelda.yml) |
| Stamp Box | 搭配或场景索引 | [stamp-navigation](../entries/stamp-navigation.yml) |
| Select for Recipe | 搭配或场景索引 | [recipe-cooking](../entries/recipe-cooking.yml) |
| Bullet Time | 搭配或场景索引 | [slow-motion-puzzle](../entries/slow-motion-puzzle.yml) |

### §3.7

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| bonfire | 新增 | [bonfire-general](../entries/bonfire-general.yml) |
| campfire | 复用 | [campfire-general](../entries/campfire-general.yml) |
| flame jet | 搭配或场景索引 | [deflect-general](../entries/deflect-general.yml) |
| versatile | 新增 | [versatile-general](../entries/versatile-general.yml) |
| deflect | 新增 | [deflect-general](../entries/deflect-general.yml) |
| rocket-propelled | 新增 | [rocket-propelled-general](../entries/rocket-propelled-general.yml) |
| hood | 复用 | [hood-clothing](../entries/hood-clothing.yml) |
| robe | 复用 | [robe-clothing](../entries/robe-clothing.yml) |
| wizard | 新增 | [wizard-general](../entries/wizard-general.yml) |
| header | 新增 | [header-general](../entries/header-general.yml) |
| heading | 复用 | [heading-html](../entries/heading-html.yml) |
| headline | 新增 | [headline-general](../entries/headline-general.yml) |
| forehead | 新增 | [forehead-general](../entries/forehead-general.yml) |
| headgear | 新增 | [headgear-general](../entries/headgear-general.yml) |
| helmet | 复用 | [helmet-clothing](../entries/helmet-clothing.yml) |
| head | 新增 | [head-direction](../entries/head-direction.yml) |
| metadata | 复用 | [metadata-html](../entries/metadata-html.yml) |
| sanctuary | 新增 | [sanctuary-general](../entries/sanctuary-general.yml) |
| sacred | 复用 | [sacred-general](../entries/sacred-general.yml) |
| monastery | 新增 | [monastery-general](../entries/monastery-general.yml) |
| pagoda | 新增 | [pagoda-general](../entries/pagoda-general.yml) |
| observation tower | 新增 | [observation-tower-general](../entries/observation-tower-general.yml) |
| watchtower | 新增 | [watchtower-general](../entries/watchtower-general.yml) |
| milestone | 新增 | [milestone-general](../entries/milestone-general.yml) |
| checkpoint | 复用 | [checkpoint-tech](../entries/checkpoint-tech.yml) |
| pause | 复用 | [pause-workflow](../entries/pause-workflow.yml) |
| resume | 复用 | [resume-workflow](../entries/resume-workflow.yml) |
| reset | 新增 | [reset-general](../entries/reset-general.yml) |
| obscure | 新增 | [obscure-general](../entries/obscure-general.yml) |
| overlook | 新增 | [overlook-general](../entries/overlook-general.yml) |
| blind spot | 新增 | [blind-spot-general](../entries/blind-spot-general.yml) |
| perspective | 新增 | [perspective-general](../entries/perspective-general.yml) |
| mismatch | 新增 | [mismatch-general](../entries/mismatch-general.yml) |
| fourth | 新增 | [fourth-general](../entries/fourth-general.yml) |
| forth | 新增 | [forth-general](../entries/forth-general.yml) |
| construct | 复用 | [construct-being-zelda](../entries/construct-being-zelda.yml) |
| constructor | 新增 | [constructor-general](../entries/constructor-general.yml) |
| request | 新增 | [request-general](../entries/request-general.yml) |
| question | 新增 | [question-general](../entries/question-general.yml) |
| stamper | 新增 | [stamper-general](../entries/stamper-general.yml) |
| formidable | 新增 | [formidable-general](../entries/formidable-general.yml) |
| miniboss | 新增 | [miniboss-general](../entries/miniboss-general.yml) |
| encounter | 新增 | [encounter-general](../entries/encounter-general.yml) |
| revisit | 新增 | [revisit-general](../entries/revisit-general.yml) |
| outstanding | 复用 | [outstanding-tech](../entries/outstanding-tech.yml) |
| remaining | 新增 | [remaining-general](../entries/remaining-general.yml) |
| branch | 复用并补充 Notes | [fork-session-tech](../entries/fork-session-tech.yml) |
| fork | 复用并补充 Notes | [fork-session-tech](../entries/fork-session-tech.yml) |
| retain | 复用 | [retain-tech](../entries/retain-tech.yml) |
| inherit | 复用 | [inherit-story](../entries/inherit-story.yml) |
| context window | 复用并补充 Notes | [context-window-ai](../entries/context-window-ai.yml) |
| deliverable | 新增 | [deliverable-general](../entries/deliverable-general.yml) |
| dictation | 新增 | [dictation-general](../entries/dictation-general.yml) |
| dictate | 新增 | [dictate-general](../entries/dictate-general.yml) |
| transcription | 新增 | [transcription-general](../entries/transcription-general.yml) |
| speech recognition | 新增 | [speech-recognition-general](../entries/speech-recognition-general.yml) |
| speech-to-text | 新增 | [speech-to-text-general](../entries/speech-to-text-general.yml) |
| text-to-speech | 复用 | [text-to-speech-tech](../entries/text-to-speech-tech.yml) |
| keyboard shortcut | 新增 | [keyboard-shortcut-general](../entries/keyboard-shortcut-general.yml) |
| auto-play | 新增 | [auto-play-general](../entries/auto-play-general.yml) |
| pronounce | 新增 | [pronounce-general](../entries/pronounce-general.yml) |
| pronunciation | 复用 | [pronunciation-general](../entries/pronunciation.yml) |
| read aloud | 新增 | [read-aloud-general](../entries/read-aloud-general.yml) |
| syllable | 新增 | [syllable-general](../entries/syllable-general.yml) |
| stress | 新增 | [stress-general](../entries/stress-general.yml) |
| fluency | 新增 | [fluency-general](../entries/fluency-general.yml) |
| accuracy | 新增 | [accuracy-general](../entries/accuracy-general.yml) |
| immersion | 新增 | [immersion-general](../entries/immersion-general.yml) |
| passive vocabulary | 新增 | [passive-vocabulary-general](../entries/passive-vocabulary-general.yml) |
| active vocabulary | 新增 | [active-vocabulary-general](../entries/active-vocabulary-general.yml) |

### §4.1

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| take cover | 新增 | [take-cover-combat](../entries/take-cover-combat.yml) |
| exploit a weakness | 搭配或场景索引 | [elemental-weakness-combat](../entries/elemental-weakness-combat.yml) |
| take down | 新增 | [take-down-combat](../entries/take-down-combat.yml) |
| shoot down | 新增 | [shoot-down-combat](../entries/shoot-down-combat.yml) |
| close in | 新增 | [close-in-combat](../entries/close-in-combat.yml) |
| conserve durability | 搭配或场景索引 | [survivability-combat](../entries/survivability-combat.yml) |
| deal massive damage | 搭配或场景索引 | [tornado-combat](../entries/tornado-combat.yml) |
| wait for an opening | 搭配或场景索引 | [retreat-combat](../entries/retreat-combat.yml) |
| prioritize survival | 搭配或场景索引 | [survivability-combat](../entries/survivability-combat.yml) |
| one hit away from | 搭配或场景索引 | [weak-point-combat](../entries/weak-point-combat.yml) |
| start all over again | 新增 | [start-all-over-again-combat](../entries/start-all-over-again-combat.yml) |
| run low on | 新增 | [run-low-on-combat](../entries/run-low-on-combat.yml) |
| stock up on | 新增 | [stock-up-on-combat](../entries/stock-up-on-combat.yml) |
| run out of stamina | 搭配或场景索引 | [stamina-management-survival](../entries/stamina-management-survival.yml) |
| lose altitude | 搭配或场景索引 | [altitude-general](../entries/altitude-general.yml) |
| fall to one's death | 新增 | [fall-to-one-s-death-combat](../entries/fall-to-one-s-death-combat.yml) |
| stay airborne | 搭配或场景索引 | [paraglider-zelda](../entries/paraglider-zelda.yml) |
| on the verge of breaking | 新增 | [on-the-verge-of-breaking-combat](../entries/on-the-verge-of-breaking-combat.yml) |
| wear out | 新增 | [wear-out-combat](../entries/wear-out-combat.yml) |
| explode on impact | 搭配或场景索引 | [detonate-equipment](../entries/detonate-equipment.yml) |

### §4.2

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| follow the trail | 搭配或场景索引 | [trail-path](../entries/trail-path.yml) |
| head north | 搭配或场景索引 | [head-direction](../entries/head-direction.yml) |
| come across | 新增 | [come-across-navigation](../entries/come-across-navigation.yml) |
| lose one's bearings | 新增 | [lose-one-s-bearings-navigation](../entries/lose-one-s-bearings-navigation.yml) |
| a long way to go | 新增 | [a-long-way-to-go-navigation](../entries/a-long-way-to-go-navigation.yml) |
| far from straightforward | 搭配或场景索引 | [counterintuitive-navigation](../entries/counterintuitive-navigation.yml) |
| trial and error | 新增 | [trial-and-error-navigation](../entries/trial-and-error-navigation.yml) |
| steep learning curve | 新增 | [steep-learning-curve-navigation](../entries/steep-learning-curve-navigation.yml) |
| rage-quit | 新增 | [rage-quit-navigation](../entries/rage-quit-navigation.yml) |
| show up | 新增 | [show-up-navigation](../entries/show-up-navigation.yml) |
| on my way | 复用并补充 Notes | [on-the-way-to-general](../entries/on-the-way-to-general.yml) |
| let go | 新增 | [let-go-navigation](../entries/let-go-navigation.yml) |
| topple over | 新增 | [topple-over-navigation](../entries/topple-over-navigation.yml) |
| shoot through | 搭配或场景索引 | [lattice-puzzle](../entries/lattice-puzzle.yml) |
| break through | 新增 | [break-through-navigation](../entries/break-through-navigation.yml) |
| blast open | 搭配或场景索引 | [rubble-puzzle](../entries/rubble-puzzle.yml) |
| melt away | 新增 | [melt-away-navigation](../entries/melt-away-navigation.yml) |
| fit into | 新增 | [fit-into-navigation](../entries/fit-into-navigation.yml) |
| place a pin | 搭配或场景索引 | [pin-navigation](../entries/pin-navigation.yml) |
| keep track of | 新增 | [keep-track-of-navigation](../entries/keep-track-of-navigation.yml) |
| hover over | 搭配或场景索引 | [hover-ui](../entries/hover-ui.yml) |
| clear the path | 搭配或场景索引 | [rubble-puzzle](../entries/rubble-puzzle.yml) |
| get back to | 新增 | [get-back-to-navigation](../entries/get-back-to-navigation.yml) |
| along the way | 新增 | [along-the-way-navigation](../entries/along-the-way-navigation.yml) |
| make a detour | 复用并补充 Notes | [take-a-detour-travel](../entries/take-a-detour-travel.yml) |
| by the way | 新增 | [by-the-way-navigation](../entries/by-the-way-navigation.yml) |
| add A to B | 新增 | [add-a-to-b-navigation](../entries/add-a-to-b-navigation.yml) |
| call it a day | 新增 | [call-it-a-day-navigation](../entries/call-it-a-day-navigation.yml) |
| pick up where one left off | 新增 | [pick-up-where-one-left-off-navigation](../entries/pick-up-where-one-left-off-navigation.yml) |
| wrap up | 新增 | [wrap-up-navigation](../entries/wrap-up-navigation.yml) |

### §4.3

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| whenever I can | 搭配或场景索引 | [fluency-general](../entries/fluency-general.yml) |
| even if | 新增 | [even-if-communication](../entries/even-if-communication.yml) |
| struggle to express oneself | 搭配或场景索引 | [express-oneself-clearly-communication](../entries/express-oneself-clearly-communication.yml) |
| switch to | 新增 | [switch-to-communication](../entries/switch-to-communication.yml) |
| express oneself clearly | 新增 | [express-oneself-clearly-communication](../entries/express-oneself-clearly-communication.yml) |
| from now on | 新增 | [from-now-on-communication](../entries/from-now-on-communication.yml) |
| whereas | 新增 | [whereas-communication](../entries/whereas-communication.yml) |
| not necessarily | 新增 | [not-necessarily-communication](../entries/not-necessarily-communication.yml) |
| reach the maximum length | 搭配或场景索引 | [context-window-ai](../entries/context-window-ai.yml) |
| branch off from | 新增 | [branch-off-from-communication](../entries/branch-off-from-communication.yml) |
| read something aloud | 搭配或场景索引 | [read-aloud-general](../entries/read-aloud-general.yml) |

### §4.4

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| Ready for the forth lock. | 纠错语境 | [fourth-general](../entries/fourth-general.yml) |
| Many people happened. | 纠错语境 | [show-up-navigation](../entries/show-up-navigation.yml) |
| Unlocked this lock! / Unlocked all locks! | 保留在来源 | 完整句或语音识别推测，供回看，不独立制卡。 |
| Lockheed the Skyview Talk | 保留在来源 | 完整句或语音识别推测，供回看，不独立制卡。 |
| ljo-o Shrine | 纠错语境 | [ijo-o-shrine-zelda](../entries/ijo-o-shrine-zelda.yml) |
| constructor / コンストラクター | 纠错语境 | [constructor-general](../entries/constructor-general.yml) |
| infrared（描述可见红光） | 纠错语境 | [infrared-puzzle](../entries/infrared-puzzle.yml) |
| stamper | 纠错语境 | [stamp-navigation](../entries/stamp-navigation.yml) |
| side question / Jenny's home cooking | 纠错语境 | [genli-s-home-cooking-zelda](../entries/genli-s-home-cooking-zelda.yml) |
| add the request into my to-do list | 纠错语境 | [add-a-to-b-navigation](../entries/add-a-to-b-navigation.yml) |
| I will complete it by the way. | 纠错语境 | [along-the-way-navigation](../entries/along-the-way-navigation.yml) |
| It fork from a past chat, Can you read the chat history? | 纠错语境 | [fork-session-tech](../entries/fork-session-tech.yml) |
| It confused me for the previous conversation. | 保留在来源 | 完整句或语音识别推测，供回看，不独立制卡。 |
| Partners I'm okay. Are you right? | 保留在来源 | 完整句或语音识别推测，供回看，不独立制卡。 |
| Pronounce | 纠错语境 | [pronounce-general](../entries/pronounce-general.yml) |

### §5

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| Thrust vs. slash | 概念归入对应词义 | [thrust-combat](../entries/thrust-combat.yml) |
| Elemental resistance vs. physical damage | 概念归入对应词义 | [elemental-damage-combat](../entries/elemental-damage-combat.yml) |
| Elemental counter | 概念归入对应词义 | [elemental-weakness-combat](../entries/elemental-weakness-combat.yml) |
| Base attack vs. fusion bonus | 概念归入对应词义 | [base-attack-equipment](../entries/base-attack-equipment.yml) |
| Material opportunity cost | 概念归入对应词义 | [monster-part-equipment](../entries/monster-part-equipment.yml) |
| Homing vs. range extension | 概念归入对应词义 | [keese-eyeball-zelda](../entries/keese-eyeball-zelda.yml) |
| Two-handed weapon and shield availability | 概念归入对应词义 | [sheathe-equipment](../entries/sheathe-equipment.yml) |
| Safe landing and stamina budget | 概念归入对应词义 | [stamina-management-survival](../entries/stamina-management-survival.yml) |
| Updraft-assisted travel | 概念归入对应词义 | [air-current-puzzle](../entries/air-current-puzzle.yml) |
| Projectile trajectory | 概念归入对应词义 | [trajectory-puzzle](../entries/trajectory-puzzle.yml) |
| Heat source vs. durability | 概念归入对应词义 | [heat-source-puzzle](../entries/heat-source-puzzle.yml) |
| Rotational transmission | 概念归入对应词义 | [mechanical-linkage-puzzle](../entries/mechanical-linkage-puzzle.yml) |
| Spatial alignment | 概念归入对应词义 | [align-puzzle](../entries/align-puzzle.yml) |
| Water-level puzzle | 概念归入对应词义 | [water-level-puzzle](../entries/water-level-puzzle.yml) |
| Temporary navigation vs. persistent annotation | 概念归入对应词义 | [pin-navigation](../entries/pin-navigation.yml) |
| Quest marker vs. actual objective | 概念归入对应词义 | [quest-marker-navigation](../entries/quest-marker-navigation.yml) |
| Coordinate-based navigation | 概念归入对应词义 | [elevation-navigation](../entries/elevation-navigation.yml) |
| Resource batching | 概念归入对应词义 | [batch-general](../entries/batch-general.yml) |
| Single-use fusion and durability | 概念归入对应词义 | [single-use-equipment](../entries/single-use-equipment.yml) |
| Main quest vs. optional exploration | 概念归入对应词义 | [along-the-way-navigation](../entries/along-the-way-navigation.yml) |
| Boss phase and reset | 概念归入对应词义 | [phase-combat](../entries/phase-combat.yml) |
| Immersive language learning | 概念归入对应词义 | [immersion-general](../entries/immersion-general.yml) |
| Active vs. passive vocabulary | 概念归入对应词义 | [active-vocabulary-general](../entries/active-vocabulary-general.yml) |
| Dictation vs. pronunciation playback | 概念归入对应词义 | [dictation-general](../entries/dictation-general.yml) |
| Conversation branch vs. context limit | 概念归入对应词义 | [context-window-ai](../entries/context-window-ai.yml) |

### §6.3

| 来源目标 | 处理 | 稳定 ID 或依据 |
| --- | --- | --- |
| dismiss | 新增 | [dismiss-general](../entries/dismiss-general.yml) |
| vow | 新增 | [vow-general](../entries/vow-general.yml) |
| sage | 复用 | [sage-general](../entries/sage-general.yml) |
| avatar | 新增 | [avatar-general](../entries/avatar-general.yml) |
| companion | 新增 | [companion-general](../entries/companion-general.yml) |
| dispenser | 复用 | [dispenser-engineering](../entries/dispenser-engineering.yml) |
| dispense | 复用 | [dispense-general](../entries/dispense-general.yml) |
| capsule | 复用 | [capsule-general](../entries/capsule-general.yml) |
| insert | 新增 | [insert-general](../entries/insert-general.yml) |
| cost-effective | 新增 | [cost-effective-general](../entries/cost-effective-general.yml) |
| batch | 新增 | [batch-general](../entries/batch-general.yml) |
| terminal | 新增 | [terminal-general](../entries/terminal-general.yml) |
| deck | 新增 | [deck-general](../entries/deck-general.yml) |
| ark | 新增 | [ark-general](../entries/ark-general.yml) |
| scourge | 新增 | [scourge-general](../entries/scourge-general.yml) |
| snag | 保留在来源 | 补充举例，当前场景没有独立用例。 |
| waterfall / water source | 复用指引 | [waterfall-terrain](../entries/waterfall-terrain.yml)、[water-source-puzzle](../entries/water-source-puzzle.yml) |

## 可单独审阅的关联

这些对照保留供后续选择，本批没有写入关联声明。两端的现有释义有助于判断是否需要在卡背双向显示。

| 词条 A | 词条 B | 辨析价值 |
| --- | --- | --- |
| [fourth-general](../entries/fourth-general.yml) · fourth · 第四 | [forth-general](../entries/forth-general.yml) · forth · 向前；向外（常见于固定搭配或书面语） | 序数与方向副词拼写相近。 |
| [along-the-way-navigation](../entries/along-the-way-navigation.yml) · along the way · 沿途；顺路 | [by-the-way-navigation](../entries/by-the-way-navigation.yml) · by the way · 顺便提一句；引出新话题 | 沿途与转换话题用途不同。 |
| [pronounce-general](../entries/pronounce-general.yml) · pronounce · 发音；读出 | [pronunciation-general](../entries/pronunciation.yml) · pronunciation · 发音；读音 | 动词与名词的拼写和重音。 |
| [pin-navigation](../entries/pin-navigation.yml) · pin · 图钉；导航标记 | [stamp-navigation](../entries/stamp-navigation.yml) · stamp · 图章；用图形标出的印记 | 地图导航点与长期标记的用途。 |
| [passive-vocabulary-general](../entries/passive-vocabulary-general.yml) · passive vocabulary · 被动词汇；能听懂或读懂，但还不熟于主动使用的词 | [active-vocabulary-general](../entries/active-vocabulary-general.yml) · active vocabulary · 主动词汇；说话或写作时能自行调用的词 | 认得词与能主动用词。 |
| [dictation-general](../entries/dictation-general.yml) · dictation · 口述输入；对着设备说话以录入文字 | [text-to-speech-tech](../entries/text-to-speech-tech.yml) · text-to-speech · 文本转语音；把书面文字合成为可听语音的技术。 | 口述输入与朗读的输入、输出方向相反。 |
| [constructor-general](../entries/constructor-general.yml) · constructor · 构造器；创建对象时负责初始化的程序结构 | [construct-being-zelda](../entries/construct-being-zelda.yml) · Construct · 魔像；本作中由左纳乌技术造出的人工生命体或机械实体。 | 软件构造器与游戏中的魔像。 |
| [quest-marker-navigation](../entries/quest-marker-navigation.yml) · quest marker · 任务标记；地图上与当前任务有关的位置提示 | [objective-ui](../entries/objective-ui.yml) · objective · 当前目标 | 图示位置可能指发布者，任务目标则说明要做的事。 |

## 首次导入验证

- 已运行 `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go` 和 `git diff --check`。10 个新增词目的同形警告已逐项按词义、词性或指代对象核对。
- 已连续运行两次 `go run scripts/build/main.go`，两份 2,310 行数据的 TSV 字节一致。逐 ID 对照新增卡的 Word、Meaning、Context、Example、词性、音标和标签。1,969 个旧 ID 全部保留；旧卡导出差异限于派生排序、7 条 Notes 和 1 条标签。
- 全库每个直接先修的导出排名均早于依赖项。对 1,039 个带 `zelda-totk` 的条目逐条检查，其先修也在主题内，包含间接先修。逐项核对了清单的 521 行、相对链接和新增文件的末尾换行及行尾空白。
- 验证范围为仓库与导出。实际 Anki 导入、显示和播放留待设备验证。词条约定见[词条规范](ENTRY_SCHEMA.md)与[学习顺序](LEARNING_ORDER.md)。

## 审阅修订验证

已核对 220 张新卡的来源顺序，逐卡比较了导出中的 References 区块，编号和链接均与修订前一致。另在 unfuse 的原卡补充了装备状态辨析和本批来源。全库仍为 2,310 条，224 行导出内容有变化，涉及 Notes、stress 的 Meaning 和 resonance 的 Context。两次重建字节一致。
