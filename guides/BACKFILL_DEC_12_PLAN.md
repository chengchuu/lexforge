# Written pronunciation backfill · 2026-12-12

**Status:** Batch P implemented on 2026-12-12. All 43 proposals were approved and applied. The sections through Planning check keep the planning baseline. Results are in [Implementation results](#implementation-results).

## Baseline

The current YAML is the baseline. `HEAD` is `c840dddf`. The worktree also has uncommitted pronunciation audio for 15 English cards and an untracked `.gitattributes`. Those files are outside this plan. A later pronunciation edit keeps their `audio` lines and MP3 bytes.

`vocabulary.Load` reads 3,053 entries and reports the existing 89 repeated-word warnings. The collection has two languages.

| Language | Entries | Pronunciation present | Pronunciation missing |
| --- | ---: | ---: | ---: |
| English (`en`) | 2,670 | 1,639 | 1,031 |
| Japanese (`ja`) | 383 | 379 | 4 |
| Total | 3,053 | 2,018 | 1,035 |

Present English transcriptions are 1,594 unlabeled American forms, written `/…/`, and 45 `UK /…/` forms. Present Japanese readings are kana. This plan preserves every populated field.

A format scan of populated fields found no value to change. English values are one slash-delimited transcription, with a `UK` label on the 45 British forms. No populated English value uses a `US` prefix. `bed`, `left`, and `spend` use IPA whose letters match the spelling. [ippen-shinde-miru](../entries/ippen-shinde-miru.yml) includes a kana comma and question mark in `いっぺん、しんでみる？`. That punctuation stays in the phrase reading.

## Rules for this plan

The written form follows [Pronunciation](ENTRY_SCHEMA.md#pronunciation). American IPA is written `/…/` without a `US` prefix. A phrase needs one transcription of the whole expression from a page that labels that transcription as US. Component readings stay in Notes under [Partial pronunciation hints](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan). A missing page, a page whose IPA belongs to a different form, or a page with no IPA leaves that item unresolved.

The source for the proposed batch is the Cambridge pronunciation page, region label `US`, accessed 2026-12-12. The Notes line cites the next free reference number in that entry. An existing reference keeps its number.

## Account of every missing ID

| Status | Count | Where |
| --- | ---: | --- |
| Proposed, individually sourced | 43 | [Review batch P](#review-batch-p) |
| Researched and deferred | 19 | [Deferred after lookup](#deferred-after-lookup) |
| Pending research | 973 | [Pending research](#pending-research) |
| Total missing | 1,035 | 43 + 19 + 973 |

## Review batch P

These 43 cards are common words or the everyday phrase `have to`. Each Cambridge page shows the US transcription quoted below. Existing recordings stay, including where an older card uses a different notation for the same word.

Older cards that already have a pronunciation stay unchanged. Their notation differs from the Cambridge string proposed here:

| Proposed card | Proposed US form | Existing card and value |
| --- | --- | --- |
| [bypass-travel](../entries/bypass-travel.yml) | `/ˈbaɪ.pæs/` | [bypass-tech](../entries/bypass-tech.yml) `/ˈbaɪpæs/` |
| [deposit-terrain](../entries/deposit-terrain.yml) | `/dɪˈpɑː.zɪt/` | [deposit-finance](../entries/deposit-finance.yml) `/diˈpɑzɪt/` |
| [drop-loot](../entries/drop-loot.yml) | `/drɑːp/` | [drop-general](../entries/drop-general.yml) `/drɑp/`. [drop-connection](../entries/drop-connection.yml) and [drop-fall-general](../entries/drop-fall-general.yml) already use `/drɑːp/`. |
| [head-direction](../entries/head-direction.yml) | `/hed/` | [head-general](../entries/head-general.yml) `/hɛd/` |
| [hover-ui](../entries/hover-ui.yml) | `/ˈhʌ.vɚ/` | [hover-general](../entries/hover-general.yml) `/ˈhʌvər/` |
| [linear-puzzle](../entries/linear-puzzle.yml) | `/ˈlɪn.i.ɚ/` | [linear-tech](../entries/linear-tech.yml) `/ˈlɪniər/` |
| [trigger-exploration](../entries/trigger-exploration.yml) | `/ˈtrɪɡ.ɚ/` | [trigger-tech](../entries/trigger-tech.yml) `/ˈtrɪɡər/` |

[attribute-html](../entries/attribute-html.yml), [capacity-go](../entries/capacity-go.yml), [container-bootstrap](../entries/container-bootstrap.yml), [container-docker](../entries/container-docker.yml), and [mine-architecture](../entries/mine-architecture.yml) already use the same string proposed for the matching empty card.

The citation column is only the reference number. The two Notes lines are in [Exact Notes lines](#exact-notes-lines).

| Review | Stable ID | Word | Part of speech | Meaning | Pronunciation | Citation | Selection |
| --- | --- | --- | --- | --- | --- | --- | --- |
| P01 | [anticipate-general](../entries/anticipate-general.yml) | anticipate | verb | 预料；预判并为可能发生的事情做准备 | `/ænˈtɪs.ə.peɪt/` | `[2]` | The page gives one US form. |
| P02 | [ark-general](../entries/ark-general.yml) | ark | noun | 方舟 | `/ɑːrk/` | `[1]` | Use the headword ark. The same page also lists the ark and the abbreviation Ark. |
| P03 | [attribute-general](../entries/attribute-general.yml) | attribute | noun | （人物或装备的）属性；特征。 | `/ˈæt.rɪ.bjuːt/` | `[1]` | Use the noun. The page also gives the verb /əˈtrɪb.juːt/. |
| P04 | [bypass-travel](../entries/bypass-travel.yml) | bypass | verb | 绕过；从障碍物或地点旁边通过 | `/ˈbaɪ.pæs/` | `[1]` | The page gives one US form. |
| P05 | [capacity-equipment](../entries/capacity-equipment.yml) | capacity | noun | 容量；能容纳的数量或上限。 | `/kəˈpæs.ə.t̬i/` | `[1]` | The page gives one US form. |
| P06 | [catalog-interface](../entries/catalog-interface.yml) | catalog | verb | 编目；将物品或资料系统地列入目录。 | `/ˈkæt̬.əl.ɑːɡ/` | `[1]` | The page gives one US form for the American spelling catalog. |
| P07 | [clockwise-puzzle](../entries/clockwise-puzzle.yml) | clockwise | adverb | 顺时针地。 | `/ˈklɑːk.waɪz/` | `[3]` | The page gives one US form. |
| P08 | [concealed-puzzle](../entries/concealed-puzzle.yml) | concealed | adjective | 隐藏的 | `/kənˈsiːld/` | `[1]` | The page gives one US form. |
| P09 | [container-receptacle](../entries/container-receptacle.yml) | container | noun | 容器；用来盛放物品的物件 | `/kənˈteɪ.nɚ/` | `[2]` | The page gives one US form. |
| P10 | [coordinate-map](../entries/coordinate-map.yml) | coordinate | noun | 坐标；用于确定位置的数值 | `/koʊˈɔːr.dən.ət/` | `[2]` | Use the noun. The page also gives the verb /koʊˈɔːr.dən.eɪt/. |
| P11 | [damaged-general](../entries/damaged-general.yml) | damaged | adjective | 受损的；已受破坏或磨损的 | `/ˈdæm.ɪdʒd/` | `[2]` | The page gives one US form. |
| P12 | [deck-general](../entries/deck-general.yml) | deck | noun | 甲板 | `/dek/` | `[1]` | The page gives one US form. |
| P13 | [deposit-terrain](../entries/deposit-terrain.yml) | deposit | noun | 矿床；自然聚集在地下的矿物。 | `/dɪˈpɑː.zɪt/` | `[1]` | The page gives one US form. |
| P14 | [drop-loot](../entries/drop-loot.yml) | drop | noun | 掉落物；游戏中击败敌人后获得的物品 | `/drɑːp/` | `[1]` | The page gives one US form. |
| P15 | [editor-news](../entries/editor-news.yml) | editor | noun | 编辑；负责审阅、修改或安排出版内容的人 | `/ˈed.ɪ.t̬ɚ/` | `[2]` | The page gives one US form. |
| P16 | [flow-motion](../entries/flow-motion.yml) | flow | verb | 流动；持续地移动。 | `/floʊ/` | `[1]` | The page gives one US form. |
| P17 | [fly-communication](../entries/fly-communication.yml) | fly | verb | 飞行。 | `/flaɪ/` | `[1]` | The page gives one US form. |
| P18 | [forgotten-history](../entries/forgotten-history.yml) | forgotten | adjective | 被遗忘的。 | `/fɚˈɡɑː.tən/` | `[1]` | The page gives one US form. |
| P19 | [glow-equipment](../entries/glow-equipment.yml) | glow | verb | 发光；光亮。 | `/ɡloʊ/` | `[1]` | The page gives one US form. |
| P20 | [have-to-communication](../entries/have-to-communication.yml) | have to | verb | 不得不；必须。 | `/ˈhæf.tu/` | `[1]` | The phrase page prints one US transcription of the whole expression. |
| P21 | [head-direction](../entries/head-direction.yml) | head | verb | 朝某个方向前进 | `/hed/` | `[1]` | Use the headword head. The same page also lists the suffix -head. |
| P22 | [heart-health-game](../entries/heart-health-game.yml) | heart | noun | 心形生命值单位；以红心显示的角色生命值 | `/hɑːrt/` | `[2]` | The page gives one US form. |
| P23 | [hitch-travel](../entries/hitch-travel.yml) | hitch | verb | 拴住；连接牵引装置。 | `/hɪtʃ/` | `[1]` | The page gives one US form. |
| P24 | [hover-ui](../entries/hover-ui.yml) | hover | verb | 将指针悬停在界面元素上 | `/ˈhʌ.vɚ/` | `[1]` | The page gives one US form. |
| P25 | [intended-general](../entries/intended-general.yml) | intended | adjective | 预期的；原本设计的。 | `/ɪnˈten.dɪd/` | `[1]` | The page gives one US form. |
| P26 | [jam-recovery](../entries/jam-recovery.yml) | jam | verb | 卡住；使机械装置无法运转。 | `/dʒæm/` | `[1]` | Use the headword jam. The same page also lists the name Jam. |
| P27 | [linear-puzzle](../entries/linear-puzzle.yml) | linear | adjective | 直线的；沿直线运动的。 | `/ˈlɪn.i.ɚ/` | `[1]` | The page gives one US form. The card is the adjective. |
| P28 | [maintain-general](../entries/maintain-general.yml) | maintain | verb | 维护，使某物持续运作或维持良好状态。 | `/meɪnˈteɪn/` | `[2]` | The page gives one US form. |
| P29 | [melt-physical](../entries/melt-physical.yml) | melt | verb | 融化；使固体受热变成液体 | `/melt/` | `[2]` | The page gives one US form. |
| P30 | [mine-extract](../entries/mine-extract.yml) | mine | verb | 采矿，从地下开采矿石等资源。 | `/maɪn/` | `[3]` | The page gives one US form. The card is the verb. |
| P31 | [moderate-general](../entries/moderate-general.yml) | moderate | adjective | 适度的；中等的。 | `/ˈmɑː.dɚ.ət/` | `[1]` | Use the adjective. The page also gives the verb /ˈmɑː.də.reɪt/. |
| P32 | [pin-navigation](../entries/pin-navigation.yml) | pin | noun | 图钉；导航标记 | `/pɪn/` | `[3]` | The page gives the same US form for pin and for PIN. |
| P33 | [potential-general](../entries/potential-general.yml) | potential | adjective | 潜在的；有可能发生或成立的 | `/poʊˈten.ʃəl/` | `[2]` | The page gives one US form. The card is the adjective. |
| P34 | [pray-general](../entries/pray-general.yml) | pray | verb | 祈祷；向神灵祈求或表达敬意 | `/preɪ/` | `[2]` | The page gives one US form. |
| P35 | [read-communication](../entries/read-communication.yml) | read | verb | 阅读；读取文字。 | `/riːd/` | `[1]` | Use the present verb and noun. The page also gives the past /red/. |
| P36 | [refine-engineering](../entries/refine-engineering.yml) | refine | verb | 提炼；改进；优化。 | `/rɪˈfaɪn/` | `[1]` | The page gives one US form. |
| P37 | [ruby-gem](../entries/ruby-gem.yml) | ruby | noun | 红宝石。 | `/ˈruː.bi/` | `[1]` | The page gives one US form. |
| P38 | [spiral-puzzle](../entries/spiral-puzzle.yml) | spiral | verb | 盘旋；沿螺旋形路线前进 | `/ˈspaɪr.əl/` | `[1]` | The page gives one US form. The card is the verb. |
| P39 | [trigger-exploration](../entries/trigger-exploration.yml) | trigger | verb | 触发；使任务或事件开始。 | `/ˈtrɪɡ.ɚ/` | `[1]` | The page gives one US form. The card is the verb. |
| P40 | [uphill-travel](../entries/uphill-travel.yml) | uphill | adverb | 上坡；向山上。 | `/ˌʌpˈhɪl/` | `[1]` | The page gives one US form. |
| P41 | [upward-puzzle](../entries/upward-puzzle.yml) | upward | adverb | 向上的；向上 | `/ˈʌp.wɚd/` | `[1]` | The page gives one US form. |
| P42 | [validate-general](../entries/validate-general.yml) | validate | verb | 确认是否有效，或检验是否符合规定的条件。 | `/ˈvæl.ə.deɪt/` | `[2]` | The page gives one US form. |
| P43 | [verify-general](../entries/verify-general.yml) | verify | verb | 核实，确认信息是否真实或结果是否正确。 | `/ˈver.ə.faɪ/` | `[2]` | The page gives one US form. |

## Exact Notes lines

Each block is the pair of lines to add for that review ID. The number is the next free reference in that entry. Place `Pronunciation source` with the other Notes metadata, before `--- References ---`, and append the record inside an existing block. An entry with no block gets the pointer, a blank line, the marker, and the record. Do not duplicate a URL or drop earlier notes.

### P01 [anticipate-general](../entries/anticipate-general.yml) anticipate

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — anticipate | https://dictionary.cambridge.org/us/pronunciation/english/anticipate | US, accessed 2026-12-12
```

### P02 [ark-general](../entries/ark-general.yml) ark

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — ark | https://dictionary.cambridge.org/us/pronunciation/english/ark | US, headword ark; accessed 2026-12-12
```

### P03 [attribute-general](../entries/attribute-general.yml) attribute

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — attribute | https://dictionary.cambridge.org/us/pronunciation/english/attribute | US, noun; accessed 2026-12-12
```

### P04 [bypass-travel](../entries/bypass-travel.yml) bypass

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — bypass | https://dictionary.cambridge.org/us/pronunciation/english/bypass | US, accessed 2026-12-12
```

### P05 [capacity-equipment](../entries/capacity-equipment.yml) capacity

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — capacity | https://dictionary.cambridge.org/us/pronunciation/english/capacity | US, accessed 2026-12-12
```

### P06 [catalog-interface](../entries/catalog-interface.yml) catalog

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — catalog | https://dictionary.cambridge.org/us/pronunciation/english/catalog | US, accessed 2026-12-12
```

### P07 [clockwise-puzzle](../entries/clockwise-puzzle.yml) clockwise

```text
Pronunciation source: [3]
[3] Cambridge Dictionary — clockwise | https://dictionary.cambridge.org/us/pronunciation/english/clockwise | US, accessed 2026-12-12
```

### P08 [concealed-puzzle](../entries/concealed-puzzle.yml) concealed

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — concealed | https://dictionary.cambridge.org/us/pronunciation/english/concealed | US, accessed 2026-12-12
```

### P09 [container-receptacle](../entries/container-receptacle.yml) container

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — container | https://dictionary.cambridge.org/us/pronunciation/english/container | US, accessed 2026-12-12
```

### P10 [coordinate-map](../entries/coordinate-map.yml) coordinate

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — coordinate | https://dictionary.cambridge.org/us/pronunciation/english/coordinate | US, noun; accessed 2026-12-12
```

### P11 [damaged-general](../entries/damaged-general.yml) damaged

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — damaged | https://dictionary.cambridge.org/us/pronunciation/english/damaged | US, accessed 2026-12-12
```

### P12 [deck-general](../entries/deck-general.yml) deck

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — deck | https://dictionary.cambridge.org/us/pronunciation/english/deck | US, accessed 2026-12-12
```

### P13 [deposit-terrain](../entries/deposit-terrain.yml) deposit

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — deposit | https://dictionary.cambridge.org/us/pronunciation/english/deposit | US, accessed 2026-12-12
```

### P14 [drop-loot](../entries/drop-loot.yml) drop

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — drop | https://dictionary.cambridge.org/us/pronunciation/english/drop | US, accessed 2026-12-12
```

### P15 [editor-news](../entries/editor-news.yml) editor

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — editor | https://dictionary.cambridge.org/us/pronunciation/english/editor | US, accessed 2026-12-12
```

### P16 [flow-motion](../entries/flow-motion.yml) flow

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — flow | https://dictionary.cambridge.org/us/pronunciation/english/flow | US, accessed 2026-12-12
```

### P17 [fly-communication](../entries/fly-communication.yml) fly

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — fly | https://dictionary.cambridge.org/us/pronunciation/english/fly | US, accessed 2026-12-12
```

### P18 [forgotten-history](../entries/forgotten-history.yml) forgotten

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — forgotten | https://dictionary.cambridge.org/us/pronunciation/english/forgotten | US, accessed 2026-12-12
```

### P19 [glow-equipment](../entries/glow-equipment.yml) glow

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — glow | https://dictionary.cambridge.org/us/pronunciation/english/glow | US, accessed 2026-12-12
```

### P20 [have-to-communication](../entries/have-to-communication.yml) have to

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — have to | https://dictionary.cambridge.org/us/pronunciation/english/have-to | US, accessed 2026-12-12
```

### P21 [head-direction](../entries/head-direction.yml) head

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — head | https://dictionary.cambridge.org/us/pronunciation/english/head | US, headword head; accessed 2026-12-12
```

### P22 [heart-health-game](../entries/heart-health-game.yml) heart

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — heart | https://dictionary.cambridge.org/us/pronunciation/english/heart | US, accessed 2026-12-12
```

### P23 [hitch-travel](../entries/hitch-travel.yml) hitch

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — hitch | https://dictionary.cambridge.org/us/pronunciation/english/hitch | US, accessed 2026-12-12
```

### P24 [hover-ui](../entries/hover-ui.yml) hover

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — hover | https://dictionary.cambridge.org/us/pronunciation/english/hover | US, accessed 2026-12-12
```

### P25 [intended-general](../entries/intended-general.yml) intended

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — intended | https://dictionary.cambridge.org/us/pronunciation/english/intended | US, accessed 2026-12-12
```

### P26 [jam-recovery](../entries/jam-recovery.yml) jam

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — jam | https://dictionary.cambridge.org/us/pronunciation/english/jam | US, headword jam; accessed 2026-12-12
```

### P27 [linear-puzzle](../entries/linear-puzzle.yml) linear

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — linear | https://dictionary.cambridge.org/us/pronunciation/english/linear | US, accessed 2026-12-12
```

### P28 [maintain-general](../entries/maintain-general.yml) maintain

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — maintain | https://dictionary.cambridge.org/us/pronunciation/english/maintain | US, accessed 2026-12-12
```

### P29 [melt-physical](../entries/melt-physical.yml) melt

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — melt | https://dictionary.cambridge.org/us/pronunciation/english/melt | US, accessed 2026-12-12
```

### P30 [mine-extract](../entries/mine-extract.yml) mine

```text
Pronunciation source: [3]
[3] Cambridge Dictionary — mine | https://dictionary.cambridge.org/us/pronunciation/english/mine | US, accessed 2026-12-12
```

### P31 [moderate-general](../entries/moderate-general.yml) moderate

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — moderate | https://dictionary.cambridge.org/us/pronunciation/english/moderate | US, adjective; accessed 2026-12-12
```

### P32 [pin-navigation](../entries/pin-navigation.yml) pin

```text
Pronunciation source: [3]
[3] Cambridge Dictionary — pin | https://dictionary.cambridge.org/us/pronunciation/english/pin | US, accessed 2026-12-12
```

### P33 [potential-general](../entries/potential-general.yml) potential

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — potential | https://dictionary.cambridge.org/us/pronunciation/english/potential | US, accessed 2026-12-12
```

### P34 [pray-general](../entries/pray-general.yml) pray

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — pray | https://dictionary.cambridge.org/us/pronunciation/english/pray | US, accessed 2026-12-12
```

### P35 [read-communication](../entries/read-communication.yml) read

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — read | https://dictionary.cambridge.org/us/pronunciation/english/read | US, present verb and noun; accessed 2026-12-12
```

### P36 [refine-engineering](../entries/refine-engineering.yml) refine

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — refine | https://dictionary.cambridge.org/us/pronunciation/english/refine | US, accessed 2026-12-12
```

### P37 [ruby-gem](../entries/ruby-gem.yml) ruby

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — ruby | https://dictionary.cambridge.org/us/pronunciation/english/ruby | US, accessed 2026-12-12
```

### P38 [spiral-puzzle](../entries/spiral-puzzle.yml) spiral

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — spiral | https://dictionary.cambridge.org/us/pronunciation/english/spiral | US, accessed 2026-12-12
```

### P39 [trigger-exploration](../entries/trigger-exploration.yml) trigger

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — trigger | https://dictionary.cambridge.org/us/pronunciation/english/trigger | US, accessed 2026-12-12
```

### P40 [uphill-travel](../entries/uphill-travel.yml) uphill

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — uphill | https://dictionary.cambridge.org/us/pronunciation/english/uphill | US, accessed 2026-12-12
```

### P41 [upward-puzzle](../entries/upward-puzzle.yml) upward

```text
Pronunciation source: [1]
[1] Cambridge Dictionary — upward | https://dictionary.cambridge.org/us/pronunciation/english/upward | US, accessed 2026-12-12
```

### P42 [validate-general](../entries/validate-general.yml) validate

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — validate | https://dictionary.cambridge.org/us/pronunciation/english/validate | US, accessed 2026-12-12
```

### P43 [verify-general](../entries/verify-general.yml) verify

```text
Pronunciation source: [2]
[2] Cambridge Dictionary — verify | https://dictionary.cambridge.org/us/pronunciation/english/verify | US, accessed 2026-12-12
```

## Deferred after lookup

These 19 IDs were opened. None receives a pronunciation in this plan.

| Stable ID | Lookup | Reason |
| --- | --- | --- |
| [allowed](../entries/allowed.yml) | [allow / allowed](https://dictionary.cambridge.org/us/dictionary/english/allowed) | The written IPA on the page is `/əˈlaʊ/`, attached to `allow`. The pronunciation URL for `allowed` returned 404. |
| [trapped-general](../entries/trapped-general.yml) | [trapped](https://dictionary.cambridge.org/us/dictionary/english/trapped) | The dictionary page has the headword and no IPA. The pronunciation URL returned 404. |
| [by-the-way-navigation](../entries/by-the-way-navigation.yml) | [by the way](https://dictionary.cambridge.org/us/dictionary/english/by-the-way) | The idiom page has no phrase IPA. The pronunciation URL returned 404. |
| [at-a-time-general](../entries/at-a-time-general.yml) | [at a time](https://dictionary.cambridge.org/us/dictionary/english/at-a-time) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [at-the-same-time-general](../entries/at-the-same-time-general.yml) | [at the same time](https://dictionary.cambridge.org/us/dictionary/english/at-the-same-time) | The idiom page has no phrase IPA. The pronunciation URL returned 404. |
| [even-if-communication](../entries/even-if-communication.yml) | [even if](https://dictionary.cambridge.org/us/dictionary/english/even-if) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [every-time-general](../entries/every-time-general.yml) | [every time](https://dictionary.cambridge.org/us/dictionary/english/every-time) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [from-now-on-communication](../entries/from-now-on-communication.yml) | [from now on](https://dictionary.cambridge.org/us/dictionary/english/from-now-on) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [in-the-long-term-communication](../entries/in-the-long-term-communication.yml) | [in the long term](https://dictionary.cambridge.org/us/dictionary/english/in-the-long-term) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [look-for-general](../entries/look-for-general.yml) | [look for](https://dictionary.cambridge.org/us/dictionary/english/look-for) | The collocation page has no phrase IPA. The pronunciation URL returned 404. |
| [not-necessarily-communication](../entries/not-necessarily-communication.yml) | [not necessarily](https://dictionary.cambridge.org/us/dictionary/english/not-necessarily) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [on-my-own-communication](../entries/on-my-own-communication.yml) | [on my own](https://dictionary.cambridge.org/us/dictionary/english/on-my-own) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [would-rather-communication](../entries/would-rather-communication.yml) | [would rather](https://dictionary.cambridge.org/us/dictionary/english/would-rather) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [start-with-communication](../entries/start-with-communication.yml) | [start with](https://dictionary.cambridge.org/us/dictionary/english/start-with) | The phrase page has no phrase IPA. The pronunciation URL returned 404. |
| [come-back-communication](../entries/come-back-communication.yml) | [come](https://dictionary.cambridge.org/us/dictionary/english/come-back) | The dictionary page gives `come` and `came`. It does not give a transcription of `come back`. The pronunciation URL returned 404. |
| [start-over-communication](../entries/start-over-communication.yml) | [start](https://dictionary.cambridge.org/us/dictionary/english/start-over) | The dictionary page gives `start`. It does not give a transcription of `start over`. The pronunciation URL returned 404. |
| [call-it-a-day-navigation](../entries/call-it-a-day-navigation.yml) | pronunciation URL returned 404; the dictionary fetch returned no page | No complete-phrase transcription was retrieved. |
| [line-up-general](../entries/line-up-general.yml) | [line-up](https://dictionary.cambridge.org/us/pronunciation/english/line-up) | The page headword is `line-up`, US `/ˈlaɪn.ʌp/`. This card's word is `line up`, and its Notes treat the noun `line-up` as a different use. |
| [prefix-priority-nginx](../entries/prefix-priority-nginx.yml) | the word is the symbol `^~` | This plan does not invent a spoken form for the modifier. |

## Pending research

These 973 IDs were not opened individually. They stay without a proposed pronunciation.

### Multiword English with a component hint (483)

Each card already opens Notes with `发音提示`. A later whole-phrase source can fill `pronunciation`. The hint stays out of that field.

- [a-deal-with-the-statue-zelda](../entries/a-deal-with-the-statue-zelda.yml)
- [a-mystery-in-the-depths-zelda](../entries/a-mystery-in-the-depths-zelda.yml)
- [abstract-syntax-tree-compiler](../entries/abstract-syntax-tree-compiler.yml)
- [accessible-name-html](../entries/accessible-name-html.yml)
- [adventure-log-zelda](../entries/adventure-log-zelda.yml)
- [air-current-puzzle](../entries/air-current-puzzle.yml)
- [alternative-text-html](../entries/alternative-text-html.yml)
- [ancient-arowana-zelda](../entries/ancient-arowana-zelda.yml)
- [angular-momentum-puzzle](../entries/angular-momentum-puzzle.yml)
- [archaic-warm-greaves-zelda](../entries/archaic-warm-greaves-zelda.yml)
- [array-hole-javascript](../entries/array-hole-javascript.yml)
- [as-a-reward-communication](../entries/as-a-reward-communication.yml)
- [attack-bonus-equipment](../entries/attack-bonus-equipment.yml)
- [attack-pattern-combat](../entries/attack-pattern-combat.yml)
- [attack-power-combat](../entries/attack-power-combat.yml)
- [attack-range-combat](../entries/attack-range-combat.yml)
- [attack-up-zelda](../entries/attack-up-zelda.yml)
- [attribute-selector-css](../entries/attribute-selector-css.yml)
- [backend-server-nginx](../entries/backend-server-nginx.yml)
- [backing-array-go](../entries/backing-array-go.yml)
- [bargainer-statue-zelda](../entries/bargainer-statue-zelda.yml)
- [base-attack-equipment](../entries/base-attack-equipment.yml)
- [base-image-docker](../entries/base-image-docker.yml)
- [batch-cooking-survival](../entries/batch-cooking-survival.yml)
- [beam-emitter-zelda](../entries/beam-emitter-zelda.yml)
- [beat-estimates-finance](../entries/beat-estimates-finance.yml)
- [big-battery-zelda](../entries/big-battery-zelda.yml)
- [big-wheel-zelda](../entries/big-wheel-zelda.yml)
- [bind-mount-docker](../entries/bind-mount-docker.yml)
- [birth-of-the-demon-king-zelda](../entries/birth-of-the-demon-king-zelda.yml)
- [block-formatting-context-css](../entries/block-formatting-context-css.yml)
- [blue-moblin-horn-game](../entries/blue-moblin-horn-game.yml)
- [bokoblin-mask-zelda](../entries/bokoblin-mask-zelda.yml)
- [bomb-flower-zelda](../entries/bomb-flower-zelda.yml)
- [boolean-attribute-html](../entries/boolean-attribute-html.yml)
- [box-model-css](../entries/box-model-css.yml)
- [branch-off-from-communication](../entries/branch-off-from-communication.yml)
- [brightbloom-seed-zelda](../entries/brightbloom-seed-zelda.yml)
- [bubbul-gem-zelda](../entries/bubbul-gem-zelda.yml)
- [buffered-channel-go](../entries/buffered-channel-go.yml)
- [build-cache-docker](../entries/build-cache-docker.yml)
- [build-context-docker](../entries/build-context-docker.yml)
- [button-group-bootstrap](../entries/button-group-bootstrap.yml)
- [cache-invalidation-tech](../entries/cache-invalidation-tech.yml)
- [cache-revalidation-web](../entries/cache-revalidation-web.yml)
- [call-stack-javascript](../entries/call-stack-javascript.yml)
- [camera-work-in-the-depths-zelda](../entries/camera-work-in-the-depths-zelda.yml)
- [cascade-layer-css](../entries/cascade-layer-css.yml)
- [cash-sweep-finance](../entries/cash-sweep-finance.yml)
- [chronological-order-history](../entries/chronological-order-history.yml)
- [class-selector-css](../entries/class-selector-css.yml)
- [cliff-face-navigation](../entries/cliff-face-navigation.yml)
- [cold-resistance-combat](../entries/cold-resistance-combat.yml)
- [column-offset-bootstrap](../entries/column-offset-bootstrap.yml)
- [column-span-html](../entries/column-span-html.yml)
- [come-across-navigation](../entries/come-across-navigation.yml)
- [come-out-of-communication](../entries/come-out-of-communication.yml)
- [commit-phase-react](../entries/commit-phase-react.yml)
- [component-identity-react](../entries/component-identity-react.yml)
- [conditional-type-typescript](../entries/conditional-type-typescript.yml)
- [configuration-test-nginx](../entries/configuration-test-nginx.yml)
- [constraint-validation-html](../entries/constraint-validation-html.yml)
- [construct-factory-zelda](../entries/construct-factory-zelda.yml)
- [construct-head-zelda](../entries/construct-head-zelda.yml)
- [contact-surface-general](../entries/contact-surface-general.yml)
- [container-query-css](../entries/container-query-css.yml)
- [containing-block-css](../entries/containing-block-css.yml)
- [content-model-html](../entries/content-model-html.yml)
- [context-provider-react](../entries/context-provider-react.yml)
- [controlled-component-react](../entries/controlled-component-react.yml)
- [conversion-rate-general](../entries/conversion-rate-general.yml)
- [courser-bee-honey-zelda](../entries/courser-bee-honey-zelda.yml)
- [cross-axis-css](../entries/cross-axis-css.yml)
- [crowd-control-combat](../entries/crowd-control-combat.yml)
- [crystal-refinery-zelda](../entries/crystal-refinery-zelda.yml)
- [crystal-switch-puzzle](../entries/crystal-switch-puzzle.yml)
- [crystallized-charge-zelda](../entries/crystallized-charge-zelda.yml)
- [cumulative-cost-equipment](../entries/cumulative-cost-equipment.yml)
- [custom-hook-react](../entries/custom-hook-react.yml)
- [custom-property-css](../entries/custom-property-css.yml)
- [damage-output-equipment](../entries/damage-output-equipment.yml)
- [dark-tunic-zelda](../entries/dark-tunic-zelda.yml)
- [data-attribute-bootstrap](../entries/data-attribute-bootstrap.yml)
- [death-mountain-zelda](../entries/death-mountain-zelda.yml)
- [declaration-file-typescript](../entries/declaration-file-typescript.yml)
- [decorative-image-html](../entries/decorative-image-html.yml)
- [deep-copy-javascript](../entries/deep-copy-javascript.yml)
- [defense-up-zelda](../entries/defense-up-zelda.yml)
- [demon-dragon-zelda](../entries/demon-dragon-zelda.yml)
- [demon-king-ganondorf-zelda](../entries/demon-king-ganondorf-zelda.yml)
- [demon-king-zelda](../entries/demon-king-zelda.yml)
- [demon-kings-bow-zelda](../entries/demon-kings-bow-zelda.yml)
- [dependency-array-react](../entries/dependency-array-react.yml)
- [derived-state-react](../entries/derived-state-react.yml)
- [device-dispenser-zelda](../entries/device-dispenser-zelda.yml)
- [disabled-control-html](../entries/disabled-control-html.yml)
- [display-utility-bootstrap](../entries/display-utility-bootstrap.yml)
- [distance-control-combat](../entries/distance-control-combat.yml)
- [document-title-html](../entries/document-title-html.yml)
- [dubious-food-zelda](../entries/dubious-food-zelda.yml)
- [dueling-peaks-stable-zelda](../entries/dueling-peaks-stable-zelda.yml)
- [effect-cleanup-react](../entries/effect-cleanup-react.yml)
- [ekochiu-shrine-zelda](../entries/ekochiu-shrine-zelda.yml)
- [eldin-canyon-skyview-tower-zelda](../entries/eldin-canyon-skyview-tower-zelda.yml)
- [elemental-damage-combat](../entries/elemental-damage-combat.yml)
- [emergency-landing-survival](../entries/emergency-landing-survival.yml)
- [emergency-shelter-zelda](../entries/emergency-shelter-zelda.yml)
- [end-tag-html](../entries/end-tag-html.yml)
- [endura-carrot-zelda](../entries/endura-carrot-zelda.yml)
- [energizing-elixir-zelda](../entries/energizing-elixir-zelda.yml)
- [energy-well-zelda](../entries/energy-well-zelda.yml)
- [error-boundary-react](../entries/error-boundary-react.yml)
- [error-log-nginx](../entries/error-log-nginx.yml)
- [error-wrapping-go](../entries/error-wrapping-go.yml)
- [event-bubbling-dom](../entries/event-bubbling-dom.yml)
- [event-capturing-dom](../entries/event-capturing-dom.yml)
- [event-delegation-dom](../entries/event-delegation-dom.yml)
- [event-loop-javascript](../entries/event-loop-javascript.yml)
- [exchange-for-general](../entries/exchange-for-general.yml)
- [fall-damage-game](../entries/fall-damage-game.yml)
- [fall-to-one-s-death-combat](../entries/fall-to-one-s-death-combat.yml)
- [fancy-feast-pet-food](../entries/fancy-feast-pet-food.yml)
- [fear-and-greed-index-finance](../entries/fear-and-greed-index-finance.yml)
- [fierce-deity-armor-zelda](../entries/fierce-deity-armor-zelda.yml)
- [fire-fruit-zelda](../entries/fire-fruit-zelda.yml)
- [fire-temple-zelda](../entries/fire-temple-zelda.yml)
- [fish-pie-survival](../entries/fish-pie-survival.yml)
- [flame-emitter-zelda](../entries/flame-emitter-zelda.yml)
- [flame-guard-terrain](../entries/flame-guard-terrain.yml)
- [flamebreaker-armor-zelda](../entries/flamebreaker-armor-zelda.yml)
- [floor-switch-puzzle](../entries/floor-switch-puzzle.yml)
- [flurry-rush-zelda](../entries/flurry-rush-zelda.yml)
- [font-stack-css](../entries/font-stack-css.yml)
- [food-supply-survival](../entries/food-supply-survival.yml)
- [forgotten-temple-zelda](../entries/forgotten-temple-zelda.yml)
- [fork-in-the-road-travel](../entries/fork-in-the-road-travel.yml)
- [form-control-bootstrap](../entries/form-control-bootstrap.yml)
- [form-submission-html](../entries/form-submission-html.yml)
- [fragment-identifier-html](../entries/fragment-identifier-html.yml)
- [froggy-sleeve-zelda](../entries/froggy-sleeve-zelda.yml)
- [frost-emitter-zelda](../entries/frost-emitter-zelda.yml)
- [frost-talus-zelda](../entries/frost-talus-zelda.yml)
- [function-component-react](../entries/function-component-react.yml)
- [function-signature-typescript](../entries/function-signature-typescript.yml)
- [funds-on-hold-finance](../entries/funds-on-hold-finance.yml)
- [fuse-attack-power-equipment](../entries/fuse-attack-power-equipment.yml)
- [gatakis-shrine-zelda](../entries/gatakis-shrine-zelda.yml)
- [generic-constraint-typescript](../entries/generic-constraint-typescript.yml)
- [gerudo-desert-zelda](../entries/gerudo-desert-zelda.yml)
- [get-back-on-track-communication](../entries/get-back-on-track-communication.yml)
- [get-back-to-navigation](../entries/get-back-to-navigation.yml)
- [glide-shirt-zelda](../entries/glide-shirt-zelda.yml)
- [gliding-range-navigation](../entries/gliding-range-navigation.yml)
- [global-attribute-html](../entries/global-attribute-html.yml)
- [gloom-recovery-zelda](../entries/gloom-recovery-zelda.yml)
- [gloom-resistance-zelda](../entries/gloom-resistance-zelda.yml)
- [gloom-spawn-zelda](../entries/gloom-spawn-zelda.yml)
- [gloom-sword-zelda](../entries/gloom-sword-zelda.yml)
- [go-module](../entries/go-module.yml)
- [goddess-statue-zelda](../entries/goddess-statue-zelda.yml)
- [goflam-s-secret-hot-spring-zelda](../entries/goflam-s-secret-hot-spring-zelda.yml)
- [golden-apple-zelda](../entries/golden-apple-zelda.yml)
- [goron-spice-zelda](../entries/goron-spice-zelda.yml)
- [great-abandoned-central-mine-zelda](../entries/great-abandoned-central-mine-zelda.yml)
- [great-deku-tree-zelda](../entries/great-deku-tree-zelda.yml)
- [great-eagle-bow-zelda](../entries/great-eagle-bow-zelda.yml)
- [great-sky-island-zelda](../entries/great-sky-island-zelda.yml)
- [grid-layout-css](../entries/grid-layout-css.yml)
- [grid-system-bootstrap](../entries/grid-system-bootstrap.yml)
- [grid-track-css](../entries/grid-track-css.yml)
- [hand-something-over-communication](../entries/hand-something-over-communication.yml)
- [hateno-village-research-lab-zelda](../entries/hateno-village-research-lab-zelda.yml)
- [hateno-village-zelda](../entries/hateno-village-zelda.yml)
- [have-never-done-something-communication](../entries/have-never-done-something-communication.yml)
- [have-something-left-communication](../entries/have-something-left-communication.yml)
- [hdmi-cable-hardware](../entries/hdmi-cable-hardware.yml)
- [hdmi-type-a-connector](../entries/hdmi-type-a-connector.yml)
- [heading-level-html](../entries/heading-level-html.yml)
- [heap-memory-javascript](../entries/heap-memory-javascript.yml)
- [hearty-radish-zelda](../entries/hearty-radish-zelda.yml)
- [hearty-salmon-zelda](../entries/hearty-salmon-zelda.yml)
- [hearty-truffle-zelda](../entries/hearty-truffle-zelda.yml)
- [heat-resistance-combat](../entries/heat-resistance-combat.yml)
- [hebra-peak-zelda](../entries/hebra-peak-zelda.yml)
- [hebra-south-summit-cave-zelda](../entries/hebra-south-summit-cave-zelda.yml)
- [higher-order-function-javascript](../entries/higher-order-function-javascript.yml)
- [highland-stable-zelda](../entries/highland-stable-zelda.yml)
- [hills-science-diet-pet-food](../entries/hills-science-diet-pet-food.yml)
- [homing-cart-zelda](../entries/homing-cart-zelda.yml)
- [horned-statue-zelda](../entries/horned-statue-zelda.yml)
- [horse-god-fabric-zelda](../entries/horse-god-fabric-zelda.yml)
- [hot-spring-terrain](../entries/hot-spring-terrain.yml)
- [hover-stone-zelda](../entries/hover-stone-zelda.yml)
- [huge-crystallized-charge-zelda](../entries/huge-crystallized-charge-zelda.yml)
- [hylian-hood-zelda](../entries/hylian-hood-zelda.yml)
- [hylian-shield-zelda](../entries/hylian-shield-zelda.yml)
- [hylian-tunic-zelda](../entries/hylian-tunic-zelda.yml)
- [hyrule-bass-zelda](../entries/hyrule-bass-zelda.yml)
- [hyrule-castle-zelda](../entries/hyrule-castle-zelda.yml)
- [hyrule-compendium-zelda](../entries/hyrule-compendium-zelda.yml)
- [hyrule-field-chasm-zelda](../entries/hyrule-field-chasm-zelda.yml)
- [hyrule-field-skyview-tower-zelda](../entries/hyrule-field-skyview-tower-zelda.yml)
- [id-selector-css](../entries/id-selector-css.yml)
- [ijo-o-shrine-zelda](../entries/ijo-o-shrine-zelda.yml)
- [image-digest-docker](../entries/image-digest-docker.yml)
- [image-layer-docker](../entries/image-layer-docker.yml)
- [image-repository-docker](../entries/image-repository-docker.yml)
- [image-tag-docker](../entries/image-tag-docker.yml)
- [in-parallel-communication](../entries/in-parallel-communication.yml)
- [incremental-cost-equipment](../entries/incremental-cost-equipment.yml)
- [indexed-access-type-typescript](../entries/indexed-access-type-typescript.yml)
- [input-type-html](../entries/input-type-html.yml)
- [intersection-type-typescript](../entries/intersection-type-typescript.yml)
- [invalid-state-bootstrap](../entries/invalid-state-bootstrap.yml)
- [inventory-slot-equipment](../entries/inventory-slot-equipment.yml)
- [island-chain-navigation](../entries/island-chain-navigation.yml)
- [javascript-plugin-bootstrap](../entries/javascript-plugin-bootstrap.yml)
- [jiosin-shrine-zelda](../entries/jiosin-shrine-zelda.yml)
- [kadaunar-shrine-zelda](../entries/kadaunar-shrine-zelda.yml)
- [kahatanaum-shrine-zelda](../entries/kahatanaum-shrine-zelda.yml)
- [kakariko-village-zelda](../entries/kakariko-village-zelda.yml)
- [keep-track-of-navigation](../entries/keep-track-of-navigation.yml)
- [keese-eyeball-zelda](../entries/keese-eyeball-zelda.yml)
- [keese-wing-zelda](../entries/keese-wing-zelda.yml)
- [keyboard-shortcut-general](../entries/keyboard-shortcut-general.yml)
- [king-gleeok-zelda](../entries/king-gleeok-zelda.yml)
- [knights-broadsword-zelda](../entries/knights-broadsword-zelda.yml)
- [korok-forest-zelda](../entries/korok-forest-zelda.yml)
- [korok-seed-zelda](../entries/korok-seed-zelda.yml)
- [lake-totori-zelda](../entries/lake-totori-zelda.yml)
- [large-crystallized-charge-zelda](../entries/large-crystallized-charge-zelda.yml)
- [laser-beam-puzzle](../entries/laser-beam-puzzle.yml)
- [lay-the-groundwork-general](../entries/lay-the-groundwork-general.yml)
- [least-recently-used-cache](../entries/least-recently-used-cache.yml)
- [leave-behind-general](../entries/leave-behind-general.yml)
- [lifting-state-up-react](../entries/lifting-state-up-react.yml)
- [light-dragon-zelda](../entries/light-dragon-zelda.yml)
- [light-of-blessing-zelda](../entries/light-of-blessing-zelda.yml)
- [lightning-temple-zelda](../entries/lightning-temple-zelda.yml)
- [linked-list-merge-algorithm](../entries/linked-list-merge-algorithm.yml)
- [literal-type-typescript](../entries/literal-type-typescript.yml)
- [load-balancing-nginx](../entries/load-balancing-nginx.yml)
- [lock-on-to-combat](../entries/lock-on-to-combat.yml)
- [longhand-property-css](../entries/longhand-property-css.yml)
- [lookout-landing-zelda](../entries/lookout-landing-zelda.yml)
- [lose-one-s-bearings-navigation](../entries/lose-one-s-bearings-navigation.yml)
- [loyalty-program-rewards](../entries/loyalty-program-rewards.yml)
- [lucky-clover-gazette-fabric-zelda](../entries/lucky-clover-gazette-fabric-zelda.yml)
- [lucky-clover-gazette-zelda](../entries/lucky-clover-gazette-zelda.yml)
- [lurelin-village-zelda](../entries/lurelin-village-zelda.yml)
- [magic-rod-zelda](../entries/magic-rod-zelda.yml)
- [main-quest-game](../entries/main-quest-game.yml)
- [make-contact-with-communication](../entries/make-contact-with-communication.yml)
- [make-it-across-navigation](../entries/make-it-across-navigation.yml)
- [makurukis-shrine-zelda](../entries/makurukis-shrine-zelda.yml)
- [malanya-bed-zelda](../entries/malanya-bed-zelda.yml)
- [manual-save-game](../entries/manual-save-game.yml)
- [mapped-type-typescript](../entries/mapped-type-typescript.yml)
- [marakuguc-shrine-zelda](../entries/marakuguc-shrine-zelda.yml)
- [margin-account-finance](../entries/margin-account-finance.yml)
- [master-sword-zelda](../entries/master-sword-zelda.yml)
- [mayachin-shrine-zelda](../entries/mayachin-shrine-zelda.yml)
- [mayaumekis-shrine-zelda](../entries/mayaumekis-shrine-zelda.yml)
- [mayausiy-shrine-zelda](../entries/mayausiy-shrine-zelda.yml)
- [media-query-css](../entries/media-query-css.yml)
- [meet-the-requirements-communication](../entries/meet-the-requirements-communication.yml)
- [messages-from-an-ancient-era-zelda](../entries/messages-from-an-ancient-era-zelda.yml)
- [method-set-go](../entries/method-set-go.yml)
- [mighty-bananas-zelda](../entries/mighty-bananas-zelda.yml)
- [mine-cart-engineering](../entries/mine-cart-engineering.yml)
- [miners-mask-zelda](../entries/miners-mask-zelda.yml)
- [mineru-s-counsel-zelda](../entries/mineru-s-counsel-zelda.yml)
- [mini-stable-zelda](../entries/mini-stable-zelda.yml)
- [module-path-go](../entries/module-path-go.yml)
- [module-specifier-tech](../entries/module-specifier-tech.yml)
- [monster-part-equipment](../entries/monster-part-equipment.yml)
- [mount-point-docker](../entries/mount-point-docker.yml)
- [multiple-return-values-go](../entries/multiple-return-values-go.yml)
- [named-result-parameter-go](../entries/named-result-parameter-go.yml)
- [new-serenne-stable-zelda](../entries/new-serenne-stable-zelda.yml)
- [observation-tower-general](../entries/observation-tower-general.yml)
- [on-board-travel](../entries/on-board-travel.yml)
- [onion-model-koa](../entries/onion-model-koa.yml)
- [opposite-shore-terrain](../entries/opposite-shore-terrain.yml)
- [option-chain-finance](../entries/option-chain-finance.yml)
- [optional-parameter-typescript](../entries/optional-parameter-typescript.yml)
- [optional-property-typescript](../entries/optional-property-typescript.yml)
- [orochium-shrine-zelda](../entries/orochium-shrine-zelda.yml)
- [oromuwak-shrine-zelda](../entries/oromuwak-shrine-zelda.yml)
- [oshozan-u-shrine-zelda](../entries/oshozan-u-shrine-zelda.yml)
- [out-of-range-general](../entries/out-of-range-general.yml)
- [outskirt-stable-zelda](../entries/outskirt-stable-zelda.yml)
- [own-property-javascript](../entries/own-property-javascript.yml)
- [perfect-dodge-zelda](../entries/perfect-dodge-zelda.yml)
- [perfect-guard-zelda](../entries/perfect-guard-zelda.yml)
- [pick-up-where-one-left-off-navigation](../entries/pick-up-where-one-left-off-navigation.yml)
- [pico-pond-cave-zelda](../entries/pico-pond-cave-zelda.yml)
- [pico-pond-zelda](../entries/pico-pond-zelda.yml)
- [pikida-stonegrove-skyview-tower-zelda](../entries/pikida-stonegrove-skyview-tower-zelda.yml)
- [point-of-interest-navigation](../entries/point-of-interest-navigation.yml)
- [pointer-receiver-go](../entries/pointer-receiver-go.yml)
- [pony-points-ledger-zelda](../entries/pony-points-ledger-zelda.yml)
- [port-publishing-docker](../entries/port-publishing-docker.yml)
- [portable-pot-zelda](../entries/portable-pot-zelda.yml)
- [pot-lid-zelda](../entries/pot-lid-zelda.yml)
- [potential-princess-sightings-zelda](../entries/potential-princess-sightings-zelda.yml)
- [preflight-request-web](../entries/preflight-request-web.yml)
- [princess-zelda-zelda](../entries/princess-zelda-zelda.yml)
- [progressive-enhancement-web](../entries/progressive-enhancement-web.yml)
- [property-css](../entries/property-css.yml)
- [property-descriptor-javascript](../entries/property-descriptor-javascript.yml)
- [property-value-css](../entries/property-value-css.yml)
- [prototype-chain-javascript](../entries/prototype-chain-javascript.yml)
- [prototype-setter-javascript](../entries/prototype-setter-javascript.yml)
- [purah-pad-zelda](../entries/purah-pad-zelda.yml)
- [pure-component-react](../entries/pure-component-react.yml)
- [purina-pro-plan-pet-food](../entries/purina-pro-plan-pet-food.yml)
- [put-something-on-hold-communication](../entries/put-something-on-hold-communication.yml)
- [queen-gibdo-zelda](../entries/queen-gibdo-zelda.yml)
- [quest-giver-navigation](../entries/quest-giver-navigation.yml)
- [quest-marker-navigation](../entries/quest-marker-navigation.yml)
- [quest-objective-exploration](../entries/quest-objective-exploration.yml)
- [quest-state-exploration](../entries/quest-state-exploration.yml)
- [ranged-attack-combat](../entries/ranged-attack-combat.yml)
- [rauru-s-blessing-zelda](../entries/rauru-s-blessing-zelda.yml)
- [raw-gourmet-meat-zelda](../entries/raw-gourmet-meat-zelda.yml)
- [raw-meat-zelda](../entries/raw-meat-zelda.yml)
- [raw-prime-meat-zelda](../entries/raw-prime-meat-zelda.yml)
- [reactive-dependency-react](../entries/reactive-dependency-react.yml)
- [read-only-control-html](../entries/read-only-control-html.yml)
- [regional-phenomena-zelda](../entries/regional-phenomena-zelda.yml)
- [ren-iz-shrine-zelda](../entries/ren-iz-shrine-zelda.yml)
- [renewable-resource-survival](../entries/renewable-resource-survival.yml)
- [report-back-to-communication](../entries/report-back-to-communication.yml)
- [resource-allocation-equipment](../entries/resource-allocation-equipment.yml)
- [responsive-image-html](../entries/responsive-image-html.yml)
- [rest-parameter-typescript](../entries/rest-parameter-typescript.yml)
- [return-type-tech](../entries/return-type-tech.yml)
- [reverse-proxy-nginx](../entries/reverse-proxy-nginx.yml)
- [rise-and-fall-zelda](../entries/rise-and-fall-zelda.yml)
- [rising-island-chain-zelda](../entries/rising-island-chain-zelda.yml)
- [rito-village-zelda](../entries/rito-village-zelda.yml)
- [rocket-shield-survival](../entries/rocket-shield-survival.yml)
- [rospro-pass-skyview-tower-zelda](../entries/rospro-pass-skyview-tower-zelda.yml)
- [rotation-axis-puzzle](../entries/rotation-axis-puzzle.yml)
- [rotational-motion-puzzle](../entries/rotational-motion-puzzle.yml)
- [row-span-html](../entries/row-span-html.yml)
- [royal-bridle-zelda](../entries/royal-bridle-zelda.yml)
- [royal-broadsword-zelda](../entries/royal-broadsword-zelda.yml)
- [royal-canin-pet-food](../entries/royal-canin-pet-food.yml)
- [royal-hidden-passage-zelda](../entries/royal-hidden-passage-zelda.yml)
- [royal-saddle-zelda](../entries/royal-saddle-zelda.yml)
- [rubber-armor-zelda](../entries/rubber-armor-zelda.yml)
- [rule-out-communication](../entries/rule-out-communication.yml)
- [rusty-shield-zelda](../entries/rusty-shield-zelda.yml)
- [sahirow-shrine-zelda](../entries/sahirow-shrine-zelda.yml)
- [same-origin-policy-web](../entries/same-origin-policy-web.yml)
- [sass-variable-bootstrap](../entries/sass-variable-bootstrap.yml)
- [satori-mountain-zelda](../entries/satori-mountain-zelda.yml)
- [save-file-recovery](../entries/save-file-recovery.yml)
- [save-up-for-general](../entries/save-up-for-general.yml)
- [schema-stone-zelda](../entries/schema-stone-zelda.yml)
- [scimitar-of-the-seven-zelda](../entries/scimitar-of-the-seven-zelda.yml)
- [secret-stone-zelda](../entries/secret-stone-zelda.yml)
- [semantic-html](../entries/semantic-html.yml)
- [sensor-plus-zelda](../entries/sensor-plus-zelda.yml)
- [sentinel-error-go](../entries/sentinel-error-go.yml)
- [sepapa-shrine-zelda](../entries/sepapa-shrine-zelda.yml)
- [serenade-to-a-great-fairy-zelda](../entries/serenade-to-a-great-fairy-zelda.yml)
- [serenade-to-kaysa-zelda](../entries/serenade-to-kaysa-zelda.yml)
- [serenade-to-mija-zelda](../entries/serenade-to-mija-zelda.yml)
- [server-rendering-react](../entries/server-rendering-react.yml)
- [shallow-copy-javascript](../entries/shallow-copy-javascript.yml)
- [shallow-water-survival](../entries/shallow-water-survival.yml)
- [sherfin-s-secret-hot-spring-zelda](../entries/sherfin-s-secret-hot-spring-zelda.yml)
- [shield-guard-equipment](../entries/shield-guard-equipment.yml)
- [shock-emitter-zelda](../entries/shock-emitter-zelda.yml)
- [shock-fruit-zelda](../entries/shock-fruit-zelda.yml)
- [shock-resistance-combat](../entries/shock-resistance-combat.yml)
- [short-variable-declaration-go](../entries/short-variable-declaration-go.yml)
- [shorthand-property-css](../entries/shorthand-property-css.yml)
- [shrine-quests-zelda](../entries/shrine-quests-zelda.yml)
- [side-adventure-zelda](../entries/side-adventure-zelda.yml)
- [silent-princess-zelda](../entries/silent-princess-zelda.yml)
- [sky-island-zelda](../entries/sky-island-zelda.yml)
- [skyview-tower-zelda](../entries/skyview-tower-zelda.yml)
- [slip-resistance-zelda](../entries/slip-resistance-zelda.yml)
- [small-wheel-zelda](../entries/small-wheel-zelda.yml)
- [snowquill-tunic-zelda](../entries/snowquill-tunic-zelda.yml)
- [soldier-construct-zelda](../entries/soldier-construct-zelda.yml)
- [soldiers-broadsword-zelda](../entries/soldiers-broadsword-zelda.yml)
- [sonapan-shrine-zelda](../entries/sonapan-shrine-zelda.yml)
- [source-order-css](../entries/source-order-css.yml)
- [spatial-reasoning-navigation](../entries/spatial-reasoning-navigation.yml)
- [spicy-pepper-zelda](../entries/spicy-pepper-zelda.yml)
- [spirit-temple-zelda](../entries/spirit-temple-zelda.yml)
- [stable-trotters-zelda](../entries/stable-trotters-zelda.yml)
- [stack-trace-tech](../entries/stack-trace-tech.yml)
- [stamina-management-survival](../entries/stamina-management-survival.yml)
- [stamina-vessel-zelda](../entries/stamina-vessel-zelda.yml)
- [staminoka-bass-zelda](../entries/staminoka-bass-zelda.yml)
- [star-method-interview](../entries/star-method-interview.yml)
- [start-tag-html](../entries/start-tag-html.yml)
- [state-preservation-react](../entries/state-preservation-react.yml)
- [state-setter-react](../entries/state-setter-react.yml)
- [state-snapshot-react](../entries/state-snapshot-react.yml)
- [state-transition-exploration](../entries/state-transition-exploration.yml)
- [stealth-mask-zelda](../entries/stealth-mask-zelda.yml)
- [stealth-up-zelda](../entries/stealth-up-zelda.yml)
- [steering-stick-zelda](../entries/steering-stick-zelda.yml)
- [stick-to-a-plan-communication](../entries/stick-to-a-plan-communication.yml)
- [sticky-positioning-css](../entries/sticky-positioning-css.yml)
- [stock-up-on-combat](../entries/stock-up-on-combat.yml)
- [stone-talus-zelda](../entries/stone-talus-zelda.yml)
- [storage-event-browser](../entries/storage-event-browser.yml)
- [strike-price-finance](../entries/strike-price-finance.yml)
- [sturdy-thick-stick-zelda](../entries/sturdy-thick-stick-zelda.yml)
- [sturnida-secret-hot-spring-zelda](../entries/sturnida-secret-hot-spring-zelda.yml)
- [style-rule-css](../entries/style-rule-css.yml)
- [sunset-firefly-zelda](../entries/sunset-firefly-zelda.yml)
- [susuyai-shrine-zelda](../entries/susuyai-shrine-zelda.yml)
- [switch-to-communication](../entries/switch-to-communication.yml)
- [system-prompt-ai](../entries/system-prompt-ai.yml)
- [tabantha-bridge-stable-zelda](../entries/tabantha-bridge-stable-zelda.yml)
- [tabantha-great-bridge-zelda](../entries/tabantha-great-bridge-zelda.yml)
- [table-driven-test-go](../entries/table-driven-test-go.yml)
- [table-row-html](../entries/table-row-html.yml)
- [take-a-detour-travel](../entries/take-a-detour-travel.yml)
- [talonto-peak-zelda](../entries/talonto-peak-zelda.yml)
- [tangential-force-puzzle](../entries/tangential-force-puzzle.yml)
- [template-literal-type-typescript](../entries/template-literal-type-typescript.yml)
- [temple-of-time-zelda](../entries/temple-of-time-zelda.yml)
- [the-depths-zelda](../entries/the-depths-zelda.yml)
- [the-flute-player-s-plan-zelda](../entries/the-flute-player-s-plan-zelda.yml)
- [the-hornist-s-dramatic-escape-zelda](../entries/the-hornist-s-dramatic-escape-zelda.yml)
- [the-incomplete-stable-zelda](../entries/the-incomplete-stable-zelda.yml)
- [tool-call-ai](../entries/tool-call-ai.yml)
- [tool-result-ai](../entries/tool-result-ai.yml)
- [towing-harness-zelda](../entries/towing-harness-zelda.yml)
- [travel-medallion-zelda](../entries/travel-medallion-zelda.yml)
- [travelers-sword-zelda](../entries/travelers-sword-zelda.yml)
- [treasure-chest-game](../entries/treasure-chest-game.yml)
- [tree-shaking-build](../entries/tree-shaking-build.yml)
- [trial-and-error-navigation](../entries/trial-and-error-navigation.yml)
- [tts-language-tech](../entries/tts-language-tech.yml)
- [tulin-of-rito-village-zelda](../entries/tulin-of-rito-village-zelda.yml)
- [tunic-of-the-depths-zelda](../entries/tunic-of-the-depths-zelda.yml)
- [type-alias-go](../entries/type-alias-go.yml)
- [type-alias-typescript](../entries/type-alias-typescript.yml)
- [type-annotation-typescript](../entries/type-annotation-typescript.yml)
- [type-assertion-go](../entries/type-assertion-go.yml)
- [type-constraint-go](../entries/type-constraint-go.yml)
- [type-guard-typescript](../entries/type-guard-typescript.yml)
- [type-inference-typescript](../entries/type-inference-typescript.yml)
- [type-instantiation-tech](../entries/type-instantiation-tech.yml)
- [type-parameter-typescript](../entries/type-parameter-typescript.yml)
- [type-predicate-typescript](../entries/type-predicate-typescript.yml)
- [type-selector-css](../entries/type-selector-css.yml)
- [type-switch-go](../entries/type-switch-go.yml)
- [typeof-type-operator-typescript](../entries/typeof-type-operator-typescript.yml)
- [uncontrolled-component-react](../entries/uncontrolled-component-react.yml)
- [updater-function-react](../entries/updater-function-react.yml)
- [utility-type-typescript](../entries/utility-type-typescript.yml)
- [vah-rudania-divine-helm-zelda](../entries/vah-rudania-divine-helm-zelda.yml)
- [valid-state-bootstrap](../entries/valid-state-bootstrap.yml)
- [vertical-mobility-navigation](../entries/vertical-mobility-navigation.yml)
- [visually-hidden-bootstrap](../entries/visually-hidden-bootstrap.yml)
- [void-element-html](../entries/void-element-html.yml)
- [vow-of-tulin-sage-of-wind-zelda](../entries/vow-of-tulin-sage-of-wind-zelda.yml)
- [vow-of-yunobo-sage-of-fire-zelda](../entries/vow-of-yunobo-sage-of-fire-zelda.yml)
- [wait-group-go](../entries/wait-group-go.yml)
- [water-source-puzzle](../entries/water-source-puzzle.yml)
- [water-temple-zelda](../entries/water-temple-zelda.yml)
- [weapon-trait-equipment](../entries/weapon-trait-equipment.yml)
- [west-hebra-sky-archipelago-zelda](../entries/west-hebra-sky-archipelago-zelda.yml)
- [wind-temple-zelda](../entries/wind-temple-zelda.yml)
- [woodland-stable-zelda](../entries/woodland-stable-zelda.yml)
- [yamiyo-shrine-zelda](../entries/yamiyo-shrine-zelda.yml)
- [yiga-clan-hideout-zelda](../entries/yiga-clan-hideout-zelda.yml)
- [zonai-device-zelda](../entries/zonai-device-zelda.yml)
- [zonai-survey-team-fabric-zelda](../entries/zonai-survey-team-fabric-zelda.yml)
- [zonaite-spear-zelda](../entries/zonaite-spear-zelda.yml)
- [zora-armor-zelda](../entries/zora-armor-zelda.yml)

### Multiword English without a whole-phrase lookup (241)

- [a-long-way-to-go-navigation](../entries/a-long-way-to-go-navigation.yml)
- [absolute-positioning-css](../entries/absolute-positioning-css.yml)
- [active-vocabulary-general](../entries/active-vocabulary-general.yml)
- [add-a-to-b-navigation](../entries/add-a-to-b-navigation.yml)
- [all-set-rewards](../entries/all-set-rewards.yml)
- [along-the-way-navigation](../entries/along-the-way-navigation.yml)
- [annual-percentage-yield-finance](../entries/annual-percentage-yield-finance.yml)
- [ask-price-finance](../entries/ask-price-finance.yml)
- [at-least-communication](../entries/at-least-communication.yml)
- [battle-talus-game](../entries/battle-talus-game.yml)
- [be-about-to-general](../entries/be-about-to-general.yml)
- [be-worth-doing-communication](../entries/be-worth-doing-communication.yml)
- [blast-radius-equipment](../entries/blast-radius-equipment.yml)
- [blend-in-trading](../entries/blend-in-trading.yml)
- [block-level-box-css](../entries/block-level-box-css.yml)
- [blood-moon-game](../entries/blood-moon-game.yml)
- [blue-moblin-game](../entries/blue-moblin-game.yml)
- [bokoblin-arm-zelda](../entries/bokoblin-arm-zelda.yml)
- [boss-bokoblin-zelda](../entries/boss-bokoblin-zelda.yml)
- [break-through-navigation](../entries/break-through-navigation.yml)
- [captain-construct-zelda](../entries/captain-construct-zelda.yml)
- [central-hub-general](../entries/central-hub-general.yml)
- [character-encoding-html](../entries/character-encoding-html.yml)
- [character-profiles-zelda](../entries/character-profiles-zelda.yml)
- [character-reference-html](../entries/character-reference-html.yml)
- [chop-down-equipment](../entries/chop-down-equipment.yml)
- [climbing-gear-zelda](../entries/climbing-gear-zelda.yml)
- [close-in-combat](../entries/close-in-combat.yml)
- [color-mode-bootstrap](../entries/color-mode-bootstrap.yml)
- [combat-readiness-equipment](../entries/combat-readiness-equipment.yml)
- [conditional-rendering-react](../entries/conditional-rendering-react.yml)
- [content-box-css](../entries/content-box-css.yml)
- [context-window-ai](../entries/context-window-ai.yml)
- [cost-someone-something-communication](../entries/cost-someone-something-communication.yml)
- [critical-hit-combat](../entries/critical-hit-combat.yml)
- [cross-functional-collaboration-workflow](../entries/cross-functional-collaboration-workflow.yml)
- [cross-origin-resource-sharing-web](../entries/cross-origin-resource-sharing-web.yml)
- [curl-up-combat](../entries/curl-up-combat.yml)
- [dark-clump-zelda](../entries/dark-clump-zelda.yml)
- [data-cell-html](../entries/data-cell-html.yml)
- [data-race-go](../entries/data-race-go.yml)
- [data-table-html](../entries/data-table-html.yml)
- [detached-mode-docker](../entries/detached-mode-docker.yml)
- [discriminated-union-typescript](../entries/discriminated-union-typescript.yml)
- [docker-compose-docker](../entries/docker-compose-docker.yml)
- [electric-discharge-combat](../entries/electric-discharge-combat.yml)
- [elemental-weakness-combat](../entries/elemental-weakness-combat.yml)
- [end-to-end-communication](../entries/end-to-end-communication.yml)
- [end-with-communication](../entries/end-with-communication.yml)
- [endura-shroom-zelda](../entries/endura-shroom-zelda.yml)
- [energy-cell-zelda](../entries/energy-cell-zelda.yml)
- [energy-storage-engineering](../entries/energy-storage-engineering.yml)
- [evasive-maneuver-combat](../entries/evasive-maneuver-combat.yml)
- [exact-match-nginx](../entries/exact-match-nginx.yml)
- [exhaustiveness-checking-typescript](../entries/exhaustiveness-checking-typescript.yml)
- [expected-move-finance](../entries/expected-move-finance.yml)
- [express-oneself-clearly-communication](../entries/express-oneself-clearly-communication.yml)
- [eye-of-the-storm-puzzle](../entries/eye-of-the-storm-puzzle.yml)
- [fallback-ui-react](../entries/fallback-ui-react.yml)
- [fallback-value-css](../entries/fallback-value-css.yml)
- [fast-travel-point-navigation](../entries/fast-travel-point-navigation.yml)
- [figure-something-out-communication](../entries/figure-something-out-communication.yml)
- [fit-into-navigation](../entries/fit-into-navigation.yml)
- [fixed-positioning-css](../entries/fixed-positioning-css.yml)
- [flex-container-css](../entries/flex-container-css.yml)
- [flex-item-css](../entries/flex-item-css.yml)
- [floating-point-precision-javascript](../entries/floating-point-precision-javascript.yml)
- [fluid-container-bootstrap](../entries/fluid-container-bootstrap.yml)
- [flux-construct-zelda](../entries/flux-construct-zelda.yml)
- [focus-indicator-css](../entries/focus-indicator-css.yml)
- [focus-on-doing-something-communication](../entries/focus-on-doing-something-communication.yml)
- [force-transmission-general](../entries/force-transmission-general.yml)
- [forge-construct-zelda](../entries/forge-construct-zelda.yml)
- [fuzz-testing-go](../entries/fuzz-testing-go.yml)
- [garbage-collection-javascript](../entries/garbage-collection-javascript.yml)
- [genli-s-home-cooking-zelda](../entries/genli-s-home-cooking-zelda.yml)
- [gerudo-town-zelda](../entries/gerudo-town-zelda.yml)
- [get-into-communication](../entries/get-into-communication.yml)
- [get-past-communication](../entries/get-past-communication.yml)
- [global-augmentation-typescript](../entries/global-augmentation-typescript.yml)
- [goron-city-zelda](../entries/goron-city-zelda.yml)
- [graceful-degradation-web](../entries/graceful-degradation-web.yml)
- [grand-poe-zelda](../entries/grand-poe-zelda.yml)
- [grayed-out-navigation](../entries/grayed-out-navigation.yml)
- [great-fairy-cotera-zelda](../entries/great-fairy-cotera-zelda.yml)
- [great-fairy-kaysa-zelda](../entries/great-fairy-kaysa-zelda.yml)
- [great-fairy-mija-zelda](../entries/great-fairy-mija-zelda.yml)
- [great-fairy-tera-zelda](../entries/great-fairy-tera-zelda.yml)
- [great-fairy-zelda](../entries/great-fairy-zelda.yml)
- [grid-area-css](../entries/grid-area-css.yml)
- [grid-container-css](../entries/grid-container-css.yml)
- [header-cell-html](../entries/header-cell-html.yml)
- [heart-container-zelda](../entries/heart-container-zelda.yml)
- [heat-source-puzzle](../entries/heat-source-puzzle.yml)
- [hero-s-path-mode-zelda](../entries/hero-s-path-mode-zelda.yml)
- [home-cooking-survival](../entries/home-cooking-survival.yml)
- [http-caching-web](../entries/http-caching-web.yml)
- [hunt-for-trading](../entries/hunt-for-trading.yml)
- [hylian-pine-cone-zelda](../entries/hylian-pine-cone-zelda.yml)
- [iayusus-lightroot-zelda](../entries/iayusus-lightroot-zelda.yml)
- [ice-wizzrobe-zelda](../entries/ice-wizzrobe-zelda.yml)
- [implicit-implementation-go](../entries/implicit-implementation-go.yml)
- [in-bulk-survival](../entries/in-bulk-survival.yml)
- [inline-box-css](../entries/inline-box-css.yml)
- [inline-frame-html](../entries/inline-frame-html.yml)
- [input-group-bootstrap](../entries/input-group-bootstrap.yml)
- [interactive-content-html](../entries/interactive-content-html.yml)
- [interactive-map-navigation](../entries/interactive-map-navigation.yml)
- [internal-redirect-nginx](../entries/internal-redirect-nginx.yml)
- [keep-doing-something-communication](../entries/keep-doing-something-communication.yml)
- [keep-your-distance-general](../entries/keep-your-distance-general.yml)
- [key-items-zelda](../entries/key-items-zelda.yml)
- [kochi-dye-shop-zelda](../entries/kochi-dye-shop-zelda.yml)
- [large-poe-zelda](../entries/large-poe-zelda.yml)
- [large-zonai-charge-zelda](../entries/large-zonai-charge-zelda.yml)
- [large-zonaite-zelda](../entries/large-zonaite-zelda.yml)
- [lazy-loading-html](../entries/lazy-loading-html.yml)
- [leave-something-alone-communication](../entries/leave-something-alone-communication.yml)
- [let-go-navigation](../entries/let-go-navigation.yml)
- [like-like-zelda](../entries/like-like-zelda.yml)
- [line-height-css](../entries/line-height-css.yml)
- [linear-motion-puzzle](../entries/linear-motion-puzzle.yml)
- [list-group-bootstrap](../entries/list-group-bootstrap.yml)
- [list-item-html](../entries/list-item-html.yml)
- [list-rendering-react](../entries/list-rendering-react.yml)
- [longest-prefix-nginx](../entries/longest-prefix-nginx.yml)
- [main-axis-css](../entries/main-axis-css.yml)
- [main-quests-zelda](../entries/main-quests-zelda.yml)
- [map-layer-navigation](../entries/map-layer-navigation.yml)
- [map-legend-navigation](../entries/map-legend-navigation.yml)
- [marbled-gohma-zelda](../entries/marbled-gohma-zelda.yml)
- [margin-collapsing-css](../entries/margin-collapsing-css.yml)
- [master-kohga-of-the-yiga-clan-zelda](../entries/master-kohga-of-the-yiga-clan-zelda.yml)
- [master-kohga-zelda](../entries/master-kohga-zelda.yml)
- [mechanical-linkage-puzzle](../entries/mechanical-linkage-puzzle.yml)
- [melt-away-navigation](../entries/melt-away-navigation.yml)
- [muddle-bud-zelda](../entries/muddle-bud-zelda.yml)
- [nisoij-lightroot-zelda](../entries/nisoij-lightroot-zelda.yml)
- [normal-flow-css](../entries/normal-flow-css.yml)
- [north-tabantha-snowfield-zelda](../entries/north-tabantha-snowfield-zelda.yml)
- [nothing-happened-communication](../entries/nothing-happened-communication.yml)
- [on-foot-navigation](../entries/on-foot-navigation.yml)
- [on-the-verge-of-breaking-combat](../entries/on-the-verge-of-breaking-combat.yml)
- [on-the-way-to-general](../entries/on-the-way-to-general.yml)
- [once-i-ve-done-x-i-ll-do-y-communication](../entries/once-i-ve-done-x-i-ll-do-y-communication.yml)
- [one-way-data-flow-frontend](../entries/one-way-data-flow-frontend.yml)
- [ordered-list-html](../entries/ordered-list-html.yml)
- [partial-clone-git](../entries/partial-clone-git.yml)
- [passive-ability-equipment](../entries/passive-ability-equipment.yml)
- [passive-vocabulary-general](../entries/passive-vocabulary-general.yml)
- [persistent-data-docker](../entries/persistent-data-docker.yml)
- [phantom-ganon-zelda](../entries/phantom-ganon-zelda.yml)
- [pine-cone-plant](../entries/pine-cone-plant.yml)
- [pony-points-card-zelda](../entries/pony-points-card-zelda.yml)
- [pony-points-zelda](../entries/pony-points-zelda.yml)
- [postorder-traversal-tree](../entries/postorder-traversal-tree.yml)
- [prefix-match-nginx](../entries/prefix-match-nginx.yml)
- [present-perfect-communication](../entries/present-perfect-communication.yml)
- [pressure-plate-engineering](../entries/pressure-plate-engineering.yml)
- [proceed-with-communication](../entries/proceed-with-communication.yml)
- [project-onboarding-workflow](../entries/project-onboarding-workflow.yml)
- [race-detector-go](../entries/race-detector-go.yml)
- [read-aloud-general](../entries/read-aloud-general.yml)
- [reduced-motion-css](../entries/reduced-motion-css.yml)
- [regex-match-nginx](../entries/regex-match-nginx.yml)
- [related-words-language](../entries/related-words-language.yml)
- [relative-positioning-css](../entries/relative-positioning-css.yml)
- [relative-unit-css](../entries/relative-unit-css.yml)
- [required-field-html](../entries/required-field-html.yml)
- [resource-efficiency-survival](../entries/resource-efficiency-survival.yml)
- [resource-farming-survival](../entries/resource-farming-survival.yml)
- [resource-gathering-survival](../entries/resource-gathering-survival.yml)
- [responsive-container-bootstrap](../entries/responsive-container-bootstrap.yml)
- [responsive-design-css](../entries/responsive-design-css.yml)
- [responsive-utility-bootstrap](../entries/responsive-utility-bootstrap.yml)
- [rest-stop-navigation](../entries/rest-stop-navigation.yml)
- [restless-cricket-zelda](../entries/restless-cricket-zelda.yml)
- [rist-peninsula-zelda](../entries/rist-peninsula-zelda.yml)
- [rock-octorok-zelda](../entries/rock-octorok-zelda.yml)
- [root-ven-vent](../entries/root-ven-vent.yml)
- [root-vers-vert](../entries/root-vers-vert.yml)
- [rules-of-hooks-react](../entries/rules-of-hooks-react.yml)
- [run-low-on-combat](../entries/run-low-on-combat.yml)
- [sass-mixin-bootstrap](../entries/sass-mixin-bootstrap.yml)
- [seized-construct-zelda](../entries/seized-construct-zelda.yml)
- [selling-price-commerce](../entries/selling-price-commerce.yml)
- [semantic-versioning-software](../entries/semantic-versioning-software.yml)
- [serve-as-general](../entries/serve-as-general.yml)
- [shoot-down-combat](../entries/shoot-down-combat.yml)
- [show-up-navigation](../entries/show-up-navigation.yml)
- [side-adventures-zelda](../entries/side-adventures-zelda.yml)
- [side-hop-combat](../entries/side-hop-combat.yml)
- [side-quests-zelda](../entries/side-quests-zelda.yml)
- [small-key-zelda](../entries/small-key-zelda.yml)
- [source-set-html](../entries/source-set-html.yml)
- [spacing-utility-bootstrap](../entries/spacing-utility-bootstrap.yml)
- [spatial-awareness-navigation](../entries/spatial-awareness-navigation.yml)
- [special-controls-zelda](../entries/special-controls-zelda.yml)
- [speed-up-zelda](../entries/speed-up-zelda.yml)
- [stacking-context-css](../entries/stacking-context-css.yml)
- [stamella-shroom-zelda](../entries/stamella-shroom-zelda.yml)
- [start-all-over-again-combat](../entries/start-all-over-again-combat.yml)
- [steep-learning-curve-navigation](../entries/steep-learning-curve-navigation.yml)
- [steward-construct-zelda](../entries/steward-construct-zelda.yml)
- [stormwind-ark-zelda](../entries/stormwind-ark-zelda.yml)
- [strict-mode-react](../entries/strict-mode-react.yml)
- [structural-check-tech](../entries/structural-check-tech.yml)
- [structural-support-puzzle](../entries/structural-support-puzzle.yml)
- [structural-typing-typescript](../entries/structural-typing-typescript.yml)
- [supply-point-survival](../entries/supply-point-survival.yml)
- [take-a-picture-of-communication](../entries/take-a-picture-of-communication.yml)
- [take-cover-combat](../entries/take-cover-combat.yml)
- [take-down-combat](../entries/take-down-combat.yml)
- [tarrey-town-zelda](../entries/tarrey-town-zelda.yml)
- [temporal-dead-zone-javascript](../entries/temporal-dead-zone-javascript.yml)
- [text-wrapping-css](../entries/text-wrapping-css.yml)
- [the-dragon-s-tears-zelda](../entries/the-dragon-s-tears-zelda.yml)
- [the-hunt-for-bubbul-gems-zelda](../entries/the-hunt-for-bubbul-gems-zelda.yml)
- [the-search-for-koltin-zelda](../entries/the-search-for-koltin-zelda.yml)
- [toggle-trigger-bootstrap](../entries/toggle-trigger-bootstrap.yml)
- [topple-over-navigation](../entries/topple-over-navigation.yml)
- [tv-mode-switch](../entries/tv-mode-switch.yml)
- [two-way-binding-frontend](../entries/two-way-binding-frontend.yml)
- [type-only-import-typescript](../entries/type-only-import-typescript.yml)
- [unordered-list-html](../entries/unordered-list-html.yml)
- [utility-api-bootstrap](../entries/utility-api-bootstrap.yml)
- [utility-class-bootstrap](../entries/utility-class-bootstrap.yml)
- [validation-feedback-bootstrap](../entries/validation-feedback-bootstrap.yml)
- [virtual-dom-frontend](../entries/virtual-dom-frontend.yml)
- [wear-out-combat](../entries/wear-out-combat.yml)
- [web-storage-browser](../entries/web-storage-browser.yml)
- [who-goes-there-zelda](../entries/who-goes-there-zelda.yml)
- [worker-pool-concurrency](../entries/worker-pool-concurrency.yml)
- [would-you-like-a-or-b](../entries/would-you-like-a-or-b.yml)
- [wrap-up-navigation](../entries/wrap-up-navigation.yml)
- [yiga-clan-zelda](../entries/yiga-clan-zelda.yml)
- [yunobo-of-goron-city-zelda](../entries/yunobo-of-goron-city-zelda.yml)
- [yunoboco-hq-zelda](../entries/yunoboco-hq-zelda.yml)
- [zero-value-go](../entries/zero-value-go.yml)
- [zonai-charge-zelda](../entries/zonai-charge-zelda.yml)
- [zoras-domain-zelda](../entries/zoras-domain-zelda.yml)

### Single-word names and brands (42)

- [acana-pet-food](../entries/acana-pet-food.yml)
- [addison-zelda](../entries/addison-zelda.yml)
- [amber-zelda](../entries/amber-zelda.yml)
- [breezer-zelda](../entries/breezer-zelda.yml)
- [bubbulfrog-zelda](../entries/bubbulfrog-zelda.yml)
- [cado-zelda](../entries/cado-zelda.yml)
- [camera-zelda](../entries/camera-zelda.yml)
- [claude-ai](../entries/claude-ai.yml)
- [codex-ai](../entries/codex-ai.yml)
- [copilot-ai](../entries/copilot-ai.yml)
- [cursor-ai](../entries/cursor-ai.yml)
- [deepseek-ai](../entries/deepseek-ai.yml)
- [docker-platform](../entries/docker-platform.yml)
- [dots-ai](../entries/dots-ai.yml)
- [eustus-zelda](../entries/eustus-zelda.yml)
- [fanplane-zelda](../entries/fanplane-zelda.yml)
- [fregate-pet-food](../entries/fregate-pet-food.yml)
- [gemini-ai](../entries/gemini-ai.yml)
- [genli-zelda](../entries/genli-zelda.yml)
- [grok-ai](../entries/grok-ai.yml)
- [hermes-agent-ai](../entries/hermes-agent-ai.yml)
- [instinct-pet-food](../entries/instinct-pet-food.yml)
- [jerrin-zelda](../entries/jerrin-zelda.yml)
- [karson-zelda](../entries/karson-zelda.yml)
- [kilton-zelda](../entries/kilton-zelda.yml)
- [koltin-zelda](../entries/koltin-zelda.yml)
- [legendsandy-pet-food](../entries/legendsandy-pet-food.yml)
- [lexforge-project](../entries/lexforge-project.yml)
- [mastro-zelda](../entries/mastro-zelda.yml)
- [moragia-zelda](../entries/moragia-zelda.yml)
- [muse-ai](../entries/muse-ai.yml)
- [myfoodie-pet-food](../entries/myfoodie-pet-food.yml)
- [nutro-pet-food](../entries/nutro-pet-food.yml)
- [openclaw-ai](../entries/openclaw-ai.yml)
- [orijen-pet-food](../entries/orijen-pet-food.yml)
- [poe-zelda](../entries/poe-zelda.yml)
- [pyper-zelda](../entries/pyper-zelda.yml)
- [sensor-zelda](../entries/sensor-zelda.yml)
- [sheba-pet-food](../entries/sheba-pet-food.yml)
- [violynne-zelda](../entries/violynne-zelda.yml)
- [whiskas-pet-food](../entries/whiskas-pet-food.yml)
- [wortsworth-zelda](../entries/wortsworth-zelda.yml)

### Symbols, affixes, and technical identifiers (24)

- [bool-go](../entries/bool-go.yml)
- [box-sizing-css](../entries/box-sizing-css.yml)
- [comparable-go](../entries/comparable-go.yml)
- [electro-cooking](../entries/electro-cooking.yml)
- [fr-css](../entries/fr-css.yml)
- [important-css](../entries/important-css.yml)
- [int-go](../entries/int-go.yml)
- [keyof-typescript](../entries/keyof-typescript.yml)
- [new-go](../entries/new-go.yml)
- [prefix-multi-many](../entries/prefix-multi-many.yml)
- [prefix-pre-before](../entries/prefix-pre-before.yml)
- [prefix-re-again](../entries/prefix-re-again.yml)
- [prefix-un-negative](../entries/prefix-un-negative.yml)
- [prefix-un-reversal](../entries/prefix-un-reversal.yml)
- [proxy-pass-nginx](../entries/proxy-pass-nginx.yml)
- [readonly-typescript](../entries/readonly-typescript.yml)
- [rem-css](../entries/rem-css.yml)
- [struct-go](../entries/struct-go.yml)
- [suffix-able-capacity](../entries/suffix-able-capacity.yml)
- [suffix-less-without](../entries/suffix-less-without.yml)
- [transform-css](../entries/transform-css.yml)
- [try-files-nginx](../entries/try-files-nginx.yml)
- [var-function-css](../entries/var-function-css.yml)
- [z-index-css](../entries/z-index-css.yml)

### Other single words (179)

- [aerocuda-zelda](../entries/aerocuda-zelda.yml)
- [arowana-general](../entries/arowana-general.yml)
- [artifact-history](../entries/artifact-history.yml)
- [assembly-puzzle](../entries/assembly-puzzle.yml)
- [assignability-typescript](../entries/assignability-typescript.yml)
- [async-await-javascript](../entries/async-await-javascript.yml)
- [at-rule-css](../entries/at-rule-css.yml)
- [auto-play-general](../entries/auto-play-general.yml)
- [autobuild-zelda](../entries/autobuild-zelda.yml)
- [autosave-recovery](../entries/autosave-recovery.yml)
- [bargain-trading](../entries/bargain-trading.yml)
- [batching-react](../entries/batching-react.yml)
- [bigint-javascript](../entries/bigint-javascript.yml)
- [bokoblin-zelda](../entries/bokoblin-zelda.yml)
- [bootstrap-framework](../entries/bootstrap-framework.yml)
- [brightcap-zelda](../entries/brightcap-zelda.yml)
- [cheese-game](../entries/cheese-game.yml)
- [chuchu-zelda](../entries/chuchu-zelda.yml)
- [cold-resistant-general](../entries/cold-resistant-general.yml)
- [colgera-zelda](../entries/colgera-zelda.yml)
- [combinator-css](../entries/combinator-css.yml)
- [community-made-navigation](../entries/community-made-navigation.yml)
- [completionist-navigation](../entries/completionist-navigation.yml)
- [compose-yaml-docker](../entries/compose-yaml-docker.yml)
- [conditional-general](../entries/conditional-general.yml)
- [conductor-music](../entries/conductor-music.yml)
- [constructor-general](../entries/constructor-general.yml)
- [conveyor-puzzle](../entries/conveyor-puzzle.yml)
- [cooldown-survival](../entries/cooldown-survival.yml)
- [counterattack-combat](../entries/counterattack-combat.yml)
- [counterclockwise-puzzle](../entries/counterclockwise-puzzle.yml)
- [counterintuitive-navigation](../entries/counterintuitive-navigation.yml)
- [customize-general](../entries/customize-general.yml)
- [debounce-javascript](../entries/debounce-javascript.yml)
- [deliverable-general](../entries/deliverable-general.yml)
- [dependency-general](../entries/dependency-general.yml)
- [diamond-shaped-puzzle](../entries/diamond-shaped-puzzle.yml)
- [dockerfile-docker](../entries/dockerfile-docker.yml)
- [doctype-html](../entries/doctype-html.yml)
- [documentation-history](../entries/documentation-history.yml)
- [dom-html](../entries/dom-html.yml)
- [downstream-motion](../entries/downstream-motion.yml)
- [draconification-zelda](../entries/draconification-zelda.yml)
- [dropdown-bootstrap](../entries/dropdown-bootstrap.yml)
- [elevation-navigation](../entries/elevation-navigation.yml)
- [eligibility-general](../entries/eligibility-general.yml)
- [essence-equipment](../entries/essence-equipment.yml)
- [evermean-zelda](../entries/evermean-zelda.yml)
- [flexbox-css](../entries/flexbox-css.yml)
- [frox-zelda](../entries/frox-zelda.yml)
- [ganondorf-zelda](../entries/ganondorf-zelda.yml)
- [gazette-news](../entries/gazette-news.yml)
- [gemstone-equipment](../entries/gemstone-equipment.yml)
- [gerudo-zelda](../entries/gerudo-zelda.yml)
- [gibdo-zelda](../entries/gibdo-zelda.yml)
- [gleeok-zelda](../entries/gleeok-zelda.yml)
- [go-mod-go](../entries/go-mod-go.yml)
- [go-sum-go](../entries/go-sum-go.yml)
- [goron-zelda](../entries/goron-zelda.yml)
- [goroutine-go](../entries/goroutine-go.yml)
- [greaves-clothing](../entries/greaves-clothing.yml)
- [guts-equipment](../entries/guts-equipment.yml)
- [happens-before-go](../entries/happens-before-go.yml)
- [header-general](../entries/header-general.yml)
- [headshot-combat](../entries/headshot-combat.yml)
- [hestu-zelda](../entries/hestu-zelda.yml)
- [hinox-zelda](../entries/hinox-zelda.yml)
- [hoisting-javascript](../entries/hoisting-javascript.yml)
- [horriblin-zelda](../entries/horriblin-zelda.yml)
- [hudson-zelda](../entries/hudson-zelda.yml)
- [hylian-zelda](../entries/hylian-zelda.yml)
- [hyrule-zelda](../entries/hyrule-zelda.yml)
- [impa-zelda](../entries/impa-zelda.yml)
- [impracticality-general](../entries/impracticality-general.yml)
- [iterable-tech](../entries/iterable-tech.yml)
- [jammed-recovery](../entries/jammed-recovery.yml)
- [josha-zelda](../entries/josha-zelda.yml)
- [jsx-react](../entries/jsx-react.yml)
- [keese-zelda](../entries/keese-zelda.yml)
- [knockback-combat](../entries/knockback-combat.yml)
- [korok-zelda](../entries/korok-zelda.yml)
- [lex-name-element](../entries/lex-name-element.yml)
- [lightroot-zelda](../entries/lightroot-zelda.yml)
- [link-zelda](../entries/link-zelda.yml)
- [lizalfos-zelda](../entries/lizalfos-zelda.yml)
- [loadout-equipment](../entries/loadout-equipment.yml)
- [low-value-game](../entries/low-value-game.yml)
- [lynel-zelda](../entries/lynel-zelda.yml)
- [male-to-male-hardware](../entries/male-to-male-hardware.yml)
- [microtask-javascript](../entries/microtask-javascript.yml)
- [midair-puzzle](../entries/midair-puzzle.yml)
- [mineru-zelda](../entries/mineru-zelda.yml)
- [miniboss-general](../entries/miniboss-general.yml)
- [moblin-zelda](../entries/moblin-zelda.yml)
- [mucktorok-zelda](../entries/mucktorok-zelda.yml)
- [navbar-bootstrap](../entries/navbar-bootstrap.yml)
- [nonlinear-navigation](../entries/nonlinear-navigation.yml)
- [north-northwest-navigation](../entries/north-northwest-navigation.yml)
- [npc-exploration](../entries/npc-exploration.yml)
- [octorok-zelda](../entries/octorok-zelda.yml)
- [offcanvas-bootstrap](../entries/offcanvas-bootstrap.yml)
- [omit-utility-type-typescript](../entries/omit-utility-type-typescript.yml)
- [one-shot-combat](../entries/one-shot-combat.yml)
- [outskirts-navigation](../entries/outskirts-navigation.yml)
- [parry-combat](../entries/parry-combat.yml)
- [partial-utility-type-typescript](../entries/partial-utility-type-typescript.yml)
- [paya-zelda](../entries/paya-zelda.yml)
- [pelison-zelda](../entries/pelison-zelda.yml)
- [phase-combat](../entries/phase-combat.yml)
- [pick-utility-type-typescript](../entries/pick-utility-type-typescript.yml)
- [pitch-dark-exploration](../entries/pitch-dark-exploration.yml)
- [popover-bootstrap](../entries/popover-bootstrap.yml)
- [pre-market-finance](../entries/pre-market-finance.yml)
- [projection-general](../entries/projection-general.yml)
- [promise-all-javascript](../entries/promise-all-javascript.yml)
- [props-react](../entries/props-react.yml)
- [provisions-survival](../entries/provisions-survival.yml)
- [pseudo-class-css](../entries/pseudo-class-css.yml)
- [pseudo-element-css](../entries/pseudo-element-css.yml)
- [puffshroom-zelda](../entries/puffshroom-zelda.yml)
- [purah-zelda](../entries/purah-zelda.yml)
- [rage-quit-navigation](../entries/rage-quit-navigation.yml)
- [rail-engineering](../entries/rail-engineering.yml)
- [ranged-combat](../entries/ranged-combat.yml)
- [rauru-zelda](../entries/rauru-zelda.yml)
- [react-library](../entries/react-library.yml)
- [record-utility-type-typescript](../entries/record-utility-type-typescript.yml)
- [ref-react](../entries/ref-react.yml)
- [reins-travel](../entries/reins-travel.yml)
- [replenishable-general](../entries/replenishable-general.yml)
- [rerender-react](../entries/rerender-react.yml)
- [respec-equipment](../entries/respec-equipment.yml)
- [returntype-utility-type-typescript](../entries/returntype-utility-type-typescript.yml)
- [riju-zelda](../entries/riju-zelda.yml)
- [rito-zelda](../entries/rito-zelda.yml)
- [robbie-zelda](../entries/robbie-zelda.yml)
- [rocket-propelled-general](../entries/rocket-propelled-general.yml)
- [sheikah-zelda](../entries/sheikah-zelda.yml)
- [sidon-zelda](../entries/sidon-zelda.yml)
- [skyshroom-zelda](../entries/skyshroom-zelda.yml)
- [sonia-zelda](../entries/sonia-zelda.yml)
- [speech-to-text-general](../entries/speech-to-text-general.yml)
- [spellcaster-equipment](../entries/spellcaster-equipment.yml)
- [stackable-puzzle](../entries/stackable-puzzle.yml)
- [stalkoblin-zelda](../entries/stalkoblin-zelda.yml)
- [stamper-general](../entries/stamper-general.yml)
- [standalone-puzzle](../entries/standalone-puzzle.yml)
- [strafe-combat](../entries/strafe-combat.yml)
- [submerged-puzzle](../entries/submerged-puzzle.yml)
- [subtest-go](../entries/subtest-go.yml)
- [sundelion-zelda](../entries/sundelion-zelda.yml)
- [sunshroom-zelda](../entries/sunshroom-zelda.yml)
- [support-puzzle](../entries/support-puzzle.yml)
- [survivability-combat](../entries/survivability-combat.yml)
- [suspension-puzzle](../entries/suspension-puzzle.yml)
- [symlink-tech](../entries/symlink-tech.yml)
- [synchronize-motion](../entries/synchronize-motion.yml)
- [teba-zelda](../entries/teba-zelda.yml)
- [theming-bootstrap](../entries/theming-bootstrap.yml)
- [trailhead-terrain](../entries/trailhead-terrain.yml)
- [transmit-puzzle](../entries/transmit-puzzle.yml)
- [traversal-navigation](../entries/traversal-navigation.yml)
- [tulin-zelda](../entries/tulin-zelda.yml)
- [ultrahand-zelda](../entries/ultrahand-zelda.yml)
- [unfuse-general](../entries/unfuse-general.yml)
- [unintuitive-navigation](../entries/unintuitive-navigation.yml)
- [vessel-container](../entries/vessel-container.yml)
- [waistguard-clothing](../entries/waistguard-clothing.yml)
- [walkthrough-navigation](../entries/walkthrough-navigation.yml)
- [wind-up-combat](../entries/wind-up-combat.yml)
- [withdrawable-finance](../entries/withdrawable-finance.yml)
- [wizzrobe-zelda](../entries/wizzrobe-zelda.yml)
- [year-over-year-finance](../entries/year-over-year-finance.yml)
- [yona-zelda](../entries/yona-zelda.yml)
- [yunobo-zelda](../entries/yunobo-zelda.yml)
- [zonai-zelda](../entries/zonai-zelda.yml)
- [zonaite-powered-zelda](../entries/zonaite-powered-zelda.yml)
- [zonaite-zelda](../entries/zonaite-zelda.yml)
- [zora-zelda](../entries/zora-zelda.yml)

### Japanese (4)

These cards have no kana reading. This pass did not open a kana source, so no reading is proposed.

- [gochuumon-wa-okimari-desu-ka](../entries/gochuumon-wa-okimari-desu-ka.yml)
- [line-de-yoyaku-shimashita](../entries/line-de-yoyaku-shimashita.yml)
- [nanmei-sama-desu-ka](../entries/nanmei-sama-desu-ka.yml)
- [ng-desu](../entries/ng-desu.yml)

`ng-desu` and `line-de-yoyaku-shimashita` also stay excluded from pronunciation audio, together with [prefix-priority-nginx](../entries/prefix-priority-nginx.yml).

## After approval

Recheck the approved IDs against the YAML at that time. Snapshot the original YAML, `dist/vocabulary.tsv`, and media hashes. Apply only the approved pronunciation values and the Notes source lines above. Keep every other field, the stable IDs, and the existing recordings. Then run:

```bash
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

Those commands were not run for this planning request. Confirm the approved values in the rebuilt export, and compare the source, recording hashes, and export with the snapshot. `StudyOrder` and unrelated fields stay in place. Export checks are separate from listening and from live Anki playback.

## Planning check

Checked against the current `entries/` files, the saved Cambridge pages, and this plan:

- The inventory has 3,053 entries. 2,018 have a pronunciation and 1,035 do not. English is 2,670 entries, 1,639 present and 1,031 missing. Japanese is 383 entries, 379 present and 4 missing.
- Present English forms are 1,594 unlabeled `/…/` values and 45 `UK /…/` values. Present Japanese forms are kana. Every populated field stays as it is.
- The status lists are disjoint and cover every missing ID: 43 proposed, 19 deferred, and 973 pending.
- Pending lists match their headings: 483, 241, 42, 24, 179, 4.
- Every linked entry file exists. [Pronunciation](ENTRY_SCHEMA.md#pronunciation) matches `## Pronunciation`. [Collection scan](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan) matches `## Collection scan`.
- Each proposal row has eight cells. The citation cell is the reference number. The two Notes lines are in a fenced block, and each pronunciation matches the primary US form on the saved Cambridge page for that word, sense, and part of speech.
- Seven proposed IDs are named again in the notation comparison. [prefix-priority-nginx](../entries/prefix-priority-nginx.yml) is named again beside the audio exclusions. Each still has one status.
- `go run scripts/validate/main.go`, `go run scripts/build/main.go`, and `git diff --check` were not run. No entry, recording, or export was edited for this plan.

## Implementation results

Applied on 2026-12-12 after approval of every proposal in [Review batch P](#review-batch-p).

- Each of the 43 entries gained the approved `pronunciation` value and one `Pronunciation source` citation at the next free reference number. Existing reference numbers, recordings, images, and every other field on those entries stayed in place.
- SHA-256 hashes changed for those 43 entry files only. All 3,748 media files kept the same hashes.
- `go run scripts/validate/main.go` finished with `Validation successful: 3053 entries` and the existing 89 repeated-word warnings.
- `go run scripts/build/main.go` wrote `dist/vocabulary.tsv` with 3,053 entries. A second build produced the same bytes.
- `git diff --check` passed.
- Against the pre-edit export, row order is the same and every column other than Pronunciation and Notes is unchanged, including Audio and StudyOrder. The 43 Pronunciation cells equal the approved IPA, including U+0261 in `catalog`, `forgotten`, `glow`, and `trigger`, and U+032C in `capacity` and `editor`. Their Notes contain the Cambridge pronunciation URL. Every other row matches the snapshot in Pronunciation and Notes.
- After the edit, English has 1,682 pronunciations present and 988 missing. Japanese stays at 379 present and 4 missing. The remaining gaps are the 19 deferred IDs and the 973 pending IDs, 992 in total.
- This check covers the written fields and the export text. It does not include listening to the recordings or updating Anki.
