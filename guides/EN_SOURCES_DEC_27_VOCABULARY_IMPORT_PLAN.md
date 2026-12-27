# English vocabulary from LLM Sources · December 27

**Completed 2026-12-27.** All entry, relationship and mnemonic proposals were approved and implemented. See [implementation results](#implementation-results). Source material is historical, including any embedded prompts, task lists, commands and test results. The initial planning phase authorized this document only. The optional source and audio inputs were placeholders. Audio defaults to no.

## Scope and accounting

Read all 53 Markdown documents under `server/docs/LLM/Sources` at `b50e430d`. Excluded only `.DS_Store` (Finder metadata). No unreadable files. The [inventory](#source-inventory) gives one row per document and maps each selected occurrence to a card. English only, including English terms found in multilingual notes. Source line numbers below are review aids.

LexForge `d16a18d4` plus local changes contains 3,374 distinct IDs including 2,990 English entries. The baseline includes three modified and 75 untracked files. Searched the entire YAML collection by lowercase spelling, variants, meaning and language. Keep the existing tech, interview and PR batches intact.

- 83 selected source anchors across 53 documents map to **73 unique targets**. The 37 new and 36 reused IDs each have one primary occurrence. Ten further anchors reinforce these targets. A line can support several different words.
- 37 new English cards would bring the baseline to 3,411. 30 have complete US IPA and seven have first-line Notes hints. 36 reuse decisions require no edits. Zero existing content updates and zero component-only additions. Directly attested foundations are already counted.
- Three prerequisite edges, seven separately reviewable associations and one optional mnemonic. Comparison-only endpoints outside the source tables do not add import targets. The two Zelda observations share one reused ID.
- The [schema](ENTRY_SCHEMA.md), [entry workflow](ADD_VOCABULARY_DURING_WORK.md), [maintenance prompts](MAINTENANCE.prompt.md#add-vocabulary) and [order model](LEARNING_ORDER.md#model) apply. The loader checks IDs globally. Learning order uses prerequisites and inherited dates. Direct associations are rendered reciprocally. The exporter renders numbered Notes references and does not synthesize pronunciation hints.

## New entries

N codes mean create. Use `entries/<id>.yml`, `language: en` and `added_on: "2026-12-27"` if first added today. If approved later use the actual first collection date. P is learning_priority. Split tags on spaces. Use the literal Word column. Preserve product and proper-name capitalization in examples. All examples are fresh practice material. No runnable code, TTS instructions, personal identifiers or source commands belong on these cards.

| Code | Stable ID | Word | Part of speech | Meaning | Source and form | P | Tags |
| --- | --- | --- | --- | --- | --- | --- | --- |
| N01 | `opportunity-general` | opportunity | noun | 有利于做某事的机会。 | S01:28 `opportunity` | 1 | general noun |
| N02 | `investment-finance` | investment | noun | 为取得未来收益而投入的资金或资产。 | S01:36 `Investment` | 2 | finance noun |
| N03 | `growth-general` | growth | noun | 规模、数量或水平随时间的增长。 | S02:9 `growth` | 1 | general noun |
| N04 | `on-behalf-of-communication` | on behalf of | phrase | 代表某人或某个团体行事。 | S02:842 `on behalf of` | 2 | communication phrase |
| N05 | `fluffy-general` | fluffy | adjective | 蓬松柔软的。 | S07:14 `Fluffy` | 1 | general adjective |
| N06 | `vowel-language` | vowel | noun | 元音，发音时气流通过口腔而不受明显阻碍的语音。 | S07:407 `vowel` | 1 | general noun |
| N07 | `practice-general` | practice | noun | 为提高技能而反复进行的练习。 | S08:9 `practice` | 1 | general noun |
| N08 | `go-out-of-your-way-communication` | go out of your way | phrase | 特意费心或付出额外努力去做某事。 | S09:90 `gone out of their way` | 2 | communication phrase |
| N09 | `surname-general` | surname | noun | 姓，表示家族的姓名部分。 | S09:267 `surname` | 1 | general noun |
| N10 | `given-name-general` | given name | noun phrase | 名字中区别于姓的个人名。 | S09:336 `given name` | 1 | general phrase noun |
| N11 | `translation-general` | translation | noun | 翻译，把内容从一种语言转换到另一种语言的过程或结果。 | S10:3 `Translation` | 1 | general noun |
| N12 | `call-back-communication` | call back | phrasal verb | 回电话，给之前联系过自己的人打回去。 | S11:159 `call … back` | 1 | communication phrase |
| N13 | `ticket-travel` | ticket | noun | 乘坐交通工具的票或乘车凭证。 | S12:614 `Tickets` | 1 | travel noun |
| N14 | `in-practice-general` | in practice | phrase | 在实际操作中，常用于对照理论或预想。 | S12:1363 `in practice` | 2 | general phrase |
| N15 | `reply-communication` | reply | noun | 对消息、问题或评论作出的答复。 | S13:9 `replies` | 1 | communication noun |
| N16 | `comment-communication` | comment | noun | 针对内容发表的评论或意见。 | S13:9 `comment` | 1 | communication noun |
| N17 | `taste-food` | taste | noun | 供品尝的一小口食物或饮料。 | S14:48 `taste` | 1 | food noun |
| N18 | `tender-food` | tender | adjective | 食物软嫩，容易咬开或咀嚼。 | S15:84 `tender` | 2 | food adjective |
| N19 | `broth-food` | broth | noun | 用肉、骨头或蔬菜等煮出的汤汁。 | S15:93 `broth` | 2 | food noun |
| N20 | `install-tech` | install | verb | 把软件安装到设备或系统上供使用。 | S17:5 `install` | 1 | tech verb |
| N21 | `monitor-tech` | monitor | verb | 持续观察并检查变化。 | S20:29 `monitoring` | 1 | tech verb |
| N22 | `continuous-general` | continuous | adjective | 持续不断的，中间没有中断的。 | S20:43 `continuous` | 2 | general adjective |
| N23 | `message-communication` | message | noun | 发送给他人的一条消息。 | S21:26 `message` | 1 | communication noun |
| N24 | `on-demand-tech` | on demand | phrase | 按需，在实际需要时才提供或执行。 | S24:135 `on demand` | 2 | tech phrase |
| N25 | `swap-general` | swap | verb | 交换两个对象的位置或内容。 | S28:18 `swaps` | 1 | general verb |
| N26 | `bubble-sort-algorithm` | bubble sort | noun phrase | 冒泡排序，反复比较相邻元素并在顺序错误时交换，直到整轮无需交换。 | S28:18 `Bubble Sort` | 2 | tech algorithm noun phrase |
| N27 | `database-tech` | database | noun | 按一定方式组织、可供查询和更新的数据集合。 | S32:30 `database` | 1 | tech database noun |
| N28 | `client-networking` | client | noun | 向服务器请求服务的程序或设备。 | S32:30 `client` | 1 | tech networking noun |
| N29 | `renew-general` | renew | verb | 续期，使有期限的事物在到期后仍可继续使用。 | S40:10 `renew` | 2 | general verb |
| N30 | `domain-web` | domain | noun | 域，互联网名称体系中由特定域名标识的命名范围。 | S40:5 `domain` | 2 | tech networking noun |
| N31 | `proxy-networking` | proxy | noun | 代理，代替客户端向其他服务转发请求的中间程序或服务器。 | S41:7 `Proxy` | 2 | tech networking noun |
| N32 | `shutdown-tech` | shutdown | noun | 程序或系统停止运行的过程。 | S43:48 `shutdown` | 2 | tech noun |
| N33 | `in-place-tech` | in place | phrase | 就地，在原有位置或对象上直接进行修改。 | S43:39 `in place` | 2 | tech phrase |
| N34 | `deploy-tech` | deploy | verb | 把软件部署到目标环境，使其可在那里运行。 | S46:43 `deploy` | 2 | tech verb |
| N35 | `folder-tech` | folder | noun | 文件夹，用来组织文件和子文件夹的目录。 | S47:9 `folder` | 1 | tech noun |
| N36 | `startup-tech` | startup | noun | 计算机或程序从启动到准备运行的过程。 | S48:8 `startup` | 2 | tech noun |
| N37 | `backup-data` | backup | noun | 备份副本，用于原数据丢失或损坏后恢复。 | S52:1371 `backups` | 1 | tech noun |

## Examples and Notes

| Card | Example | Chinese learning prose |
| --- | --- | --- |
| N01 | The review gave us an opportunity to improve the design. | 常用 an opportunity to do something。 |
| N02 | She keeps a record of each investment. | 可数时指一笔具体投资。 |
| N03 | The chart shows growth in sales over five years. | growth 是增长本身，growth rate 才是增长率。 |
| N04 | I’m writing on behalf of the team. | of 后接所代表的人或组织。 |
| N05 | The cat has a fluffy tail. | 形容毛发时强调蓬松的质感。 |
| N06 | The first vowel in “ship” differs from the one in “sheep.” | 这里讨论语音。一个元音可以由多个字母表示。 |
| N07 | Speaking takes practice. | 表示练习活动时通常不可数。 |
| N08 | Thanks for going out of your way to help me. | 物主限定词随主语变化，如 she went out of her way to help。 |
| N09 | Please enter your surname here. | 跨语言填写表格时按姓名成分判断，不能只看顺序。 |
| N10 | My given name is Alex. | 表格上的 given name 可以包含多个词。 |
| N11 | This translation keeps the original tone. | translation of a label 指某个标签的译文。 |
| N12 | Could you call me back this afternoon? | 用代词时说 call me back。原文的号码省略。 |
| N13 | Where can I pick up my train ticket? | pick up a ticket 指取票。 |
| N14 | It sounds simple, but it’s hard in practice. | 这里的 practice 表示实际应用。 |
| N15 | I received a reply to my question. | 用 a reply to a comment 表示对评论的回复。 |
| N16 | She left a comment on the video. | comment 可以开启讨论，reply 回应已有内容。 |
| N17 | Can I have a taste of the soup? | a taste of 强调尝一点。 |
| N18 | The meat was tender and juicy. | 形容肉质时强调容易咀嚼。 |
| N19 | The dumplings are filled with hot broth. | 原文描述小笼包里的汤汁。 |
| N20 | Install the app on a test device. | install 是动作，installation 可指安装过程。 |
| N21 | Monitor the logs for errors. | monitor X for Y 表示观察 X，留意是否出现 Y。 |
| N22 | The test requires continuous monitoring. | 区别于每隔一段时间检查一次。 |
| N23 | The message includes a timestamp. | message content 指消息内容。 |
| N24 | The client fetches missing files on demand. | 动词后写 on demand。名词前常写 on-demand。 |
| N25 | Swap the first two rows. | swap A and B 表示将两者互换。 |
| N26 | Bubble sort moved the largest value to the end on the first pass. | 例句采用从左向右扫描的升序版本。 |
| N27 | The database stores order history. | database 指数据集合，数据库管理系统负责管理它。 |
| N28 | The database client opened a connection. | 原文指访问数据库的工具。 |
| N29 | We need to renew the certificate before it expires. | renewal 是名词，automatic renewal 表示自动续期。 |
| N30 | Both sites use the same domain. | 域名标识域，完整网址还可以包含协议和路径。 |
| N31 | The client sends requests through a proxy. | 这里只学习网络中的中间角色。 |
| N32 | The server closed its connections during shutdown. | 名词合写，动词短语写作 shut down。 |
| N33 | We updated the document in place. | 原文指直接修改已有文档。 |
| N34 | We deploy the service to a test environment. | deployment 是名词。部署与对用户开放可以分开进行。 |
| N35 | Save both files in the same folder. | 文件管理器常用 folder 表示目录。 |
| N36 | The app checks for updates at startup. | startup application 指系统启动时运行的应用。 |
| N37 | Keep a backup of the database. | 名词 backup 合写，动词 back up 分写。 |

Use the following Notes order, leaving out unused lines.

1. Exact hint if listed below, then a blank line and the learning prose above. For bubble sort see the optional mnemonic decision below.
2. A blank line and `Source: Sources/<filename>.` using the filename in the inventory for the primary anchor. For example, N01 uses `Source: Sources/finance-20260423.md.`. Append `Source form: <form>.` on the next line when the cited form differs from Word. Preserve inflection and case. N12 uses `Source form: call … back (number omitted).` with an editorial ellipsis. Never include the number.
3. For a new card with secondary evidence, add the same source group for each different file in the secondary table. Preserve the secondary form. No line numbers or absolute paths in Notes.
4. A blank line, the pronunciation source line, a blank line and `--- References ---` followed by numbered records. Cite each URL once per card, in first-use order. No change to existing IPA or recordings.

## Reuse without edits

R codes keep the current YAML unchanged. The current ID governs even when the filename differs. Textual variants here identify evidence only.

| Code | ID | Word | Existing meaning | Anchor |
| --- | --- | --- | --- | --- |
| R01 | `risk-general` | risk | 风险；发生损失的可能性。 | S01:28 `Risk` |
| R02 | `volatility-finance` | volatility | 波动性；价格或收益在一段时间内变化的程度。 | S02:394 `volatility` |
| R03 | `raft-watercraft` | raft | 木筏；筏子 | S03:64 `raft` |
| R04 | `symptom-general` | symptom | 症状或表象，提示背后可能有更深层的问题。 | S05:198 `Symptoms` |
| R05 | `rule-out-communication` | rule out | 排除一种可能性。 | S06:181 `rule out` |
| R06 | `syllable-general` | syllable | 音节 | S07:407 `syllable` |
| R07 | `would-you-like-a-or-b` | Would you like A or B? | 您想要 A 还是 B？ | S08:20 `Would you like chicken with rice or beef with noodles?` |
| R08 | `at-a-time-general` | at a time | 一次；每批。 | S08:13 `at a time` |
| R09 | `verify-general` | verify | 核实，确认信息是否真实或结果是否正确。 | S11:62 `verify` |
| R10 | `infer-tech` | infer | 推断 | S16:5 `infer` |
| R11 | `grill-cooking` | grill | 炙烤；在烤架上烹饪。 | S16:31 `Grilled` |
| R12 | `configuration-tech` | configuration | 配置；决定系统行为的设置及其组合。 | S18:270 `configuration` |
| R13 | `hook-tech` | hook | 钩子；在预定生命周期事件发生时触发配置动作的扩展点。 | S19:14 `Hook` |
| R14 | `webhook-tech` | webhook | 事件发生时，发送方主动向预先配置的网址发送 HTTP 请求的通知机制。 | S21:18 `Webhook` |
| R15 | `by-default-general` | by default | 默认情况下，在没有另外指定时。 | S21:2286 `by default` |
| R16 | `symlink-tech` | symlink | 符号链接 | S23:28 `symbolic link` |
| R17 | `repository-git` | repository | 仓库；保存项目文件及其版本历史的集合。 | S24:20 `repository` |
| R18 | `partial-clone-git` | partial clone | 部分克隆；最初只获取部分 Git 对象，并按需要补取其余对象的克隆方式。 | S24:32 `Partial clone` |
| R19 | `commit-git` | commit | 提交；记录一次项目快照，也可指这次记录。 | S26:1 `Commit` |
| R20 | `replacement-general` | replacement | 替换，或用来取代原有内容的新内容。 | S27:8 `replacements` |
| R21 | `reusable-tech` | reusable | 可复用的，能在其他场景再次使用的。 | S27:11 `reusable` |
| R22 | `adjacent-tech` | adjacent | 相邻的 | S28:18 `adjacent` |
| R23 | `sort-general` | sort | 排序 | S28:114 `sort` |
| R24 | `quicksort-algorithm` | quicksort | 快速排序；按基准值分区，再递归排序各分区。 | S28:106 `Quick Sort` |
| R25 | `audio-general` | audio | 音频；录制或传输的声音。 | S29:38 `Audio` |
| R26 | `fixture-tech` | fixture | 测试或演示样例 | S30:107 `fixture` |
| R27 | `preserve-tech` | preserve | 保留；保持不变 | S31:12 `Preserve` |
| R28 | `static-file-web` | static file | 静态文件，服务器可以直接读取并返回其内容的现成文件。 | S33:1 `Static File` |
| R29 | `prevent-tech` | prevent | 防止 | S34:162 `prevents` |
| R30 | `fatal-tech` | fatal | 严重到使当前操作无法继续的。 | S35:34 `Fatal` |
| R31 | `signed-zero-tech` | signed zero | 带符号的零 | S36:1 `Signed Zero` |
| R32 | `reproduction-testing` | reproduction | 复现，按照一定条件重现问题的过程，也可指能重现问题的示例。 | S37:1 `Reproduction` |
| R33 | `diagnostic-tech` | diagnostic | 诊断信息 | S42:31 `diagnostics` |
| R34 | `threshold-general` | threshold | 阈值；门槛。 | S49:112 `thresholds` |
| R35 | `fallback-tech` | fallback | 备用方案；回退方案 | S51:325 `fallback` |
| R36 | `cache-tech` | cache | 缓存；暂存数据或计算结果以供后续复用的机制。 | S53:71 `cache` |

### Secondary evidence

| Target | Additional anchor |
| --- | --- |
| R03 | S04:106 `raft` |
| N16 | S22:478 `comments` |
| R18 | S25:7 `partial clone` |
| R26 | S38:86 `fixtures` |
| N27 | S39:68 `database` |
| R27 | S44:6 `preserve` |
| N34 | S45:43 `Deployment` |
| R22 | S49:1 `adjacent` |
| N25 | S49:1 `swaps` |
| N27 | S50:8 `database` |

## Source inventory

| File | Relative filename | Selected targets |
| --- | --- | --- |
| S01 | `finance-20260423.md` | N01, N02, R01 |
| S02 | `finance-20260809.md` | N03, N04, R02 |
| S03 | `game-zelda-20261114.md` | R03 |
| S04 | `game-zelda-20261120.md` | R03 |
| S05 | `health-20260503.md` | R04 |
| S06 | `health-20260809.md` | R05 |
| S07 | `learn-en-20260809.md` | N05, N06, R06 |
| S08 | `learn-en-20261028.md` | N07, R07, R08 |
| S09 | `learn-jp-20260801.md` | N08, N09, N10 |
| S10 | `learn-jp-20261028.md` | N11 |
| S11 | `learn-jp-20261029.md` | N12, R09 |
| S12 | `note-attraction-20260503.md` | N13, N14 |
| S13 | `note-attraction-20260812.md` | N15, N16 |
| S14 | `note-dudu-20260809.md` | N17 |
| S15 | `note-restaurant-20260427.md` | N18, N19 |
| S16 | `note-restaurant-20260812.md` | R10, R11 |
| S17 | `tech-android-20261023.md` | N20 |
| S18 | `tech-brew-20260812.md` | R12 |
| S19 | `tech-certbot-20261023.md` | R13 |
| S20 | `tech-debian-20261023.md` | N21, N22 |
| S21 | `tech-frontend-20260812.md` | N23, R14, R15 |
| S22 | `tech-giscus-20261023.md` | N16 |
| S23 | `tech-git-20260817.md` | R16 |
| S24 | `tech-git-20261011.md` | N24, R17, R18 |
| S25 | `tech-git-20261024.md` | R18 |
| S26 | `tech-github-20260418.md` | R19 |
| S27 | `tech-gulp-20260812.md` | R20, R21 |
| S28 | `tech-javascript-20260812.md` | N25, N26, R22, R23, R24 |
| S29 | `tech-lexforge-20261028.md` | R25 |
| S30 | `tech-lexforge-20261029.md` | R26 |
| S31 | `tech-lexforge-20261118.md` | R27 |
| S32 | `tech-mysql-20260812.md` | N27, N28 |
| S33 | `tech-nginx-20260812.md` | R28 |
| S34 | `tech-node.js-20260812.md` | R29 |
| S35 | `tech-php-20261023.md` | R30 |
| S36 | `tech-react-20261025.md` | R31 |
| S37 | `tech-react-20261029.md` | R32 |
| S38 | `tech-react-20261113.md` | R26 |
| S39 | `tech-sqlite-20261027.md` | N27 |
| S40 | `tech-ssl-20260812.md` | N29, N30 |
| S41 | `tech-trojan-20261023.md` | N31 |
| S42 | `tech-typescript-20261113.md` | R33 |
| S43 | `tech-typescript-20261126.md` | N32, N33 |
| S44 | `tech-typescript-20261202.md` | R27 |
| S45 | `tech-webdocker-20260908.md` | N34 |
| S46 | `tech-webdocker-20261023.md` | N34 |
| S47 | `tech-windows-20260423.md` | N35 |
| S48 | `tech-windows-20261023.md` | N36 |
| S49 | `tech-windows-20261121.md` | R22, R34, N25 |
| S50 | `tech-wordpress-20260812.md` | N27 |
| S51 | `tech-wordpress-20260815.md` | R35 |
| S52 | `tech-wordpress-20260817.md` | N37 |
| S53 | `tech-workbox-20260812.md` | R36 |

## Pronunciation drafts

Checked lowercase headwords and complete phrases in Cambridge Dictionary, matching the US form and grammatical use. Use [pronunciation conventions](ENTRY_SCHEMA.md#pronunciation). Links below give the exact reference title after “Cambridge Dictionary —” and its URL. Access date 2026-12-27. All full readings are US, without a prefix. No accent fallback. For example, given name has a complete transcription. Monitor is the verb, reply the noun and startup the computer noun.

### Full readings

Use `Pronunciation source: [1]` and `[1] Cambridge Dictionary — <link text> | <link URL> | US, accessed 2026-12-27`.

| Code | pronunciation | Cambridge Dictionary |
| --- | --- | --- |
| N01 | `/ˌɑː.pɚˈtuː.nə.t̬i/` | [opportunity](https://dictionary.cambridge.org/dictionary/english/opportunity) |
| N02 | `/ɪnˈvest.mənt/` | [investment](https://dictionary.cambridge.org/dictionary/english/investment) |
| N03 | `/ɡroʊθ/` | [growth](https://dictionary.cambridge.org/dictionary/english/growth) |
| N05 | `/ˈflʌf.i/` | [fluffy](https://dictionary.cambridge.org/dictionary/english/fluffy) |
| N06 | `/ˈvaʊ.əl/` | [vowel](https://dictionary.cambridge.org/dictionary/english/vowel) |
| N07 | `/ˈpræk.tɪs/` | [practice](https://dictionary.cambridge.org/dictionary/english/practice) |
| N09 | `/ˈsɝː.neɪm/` | [surname](https://dictionary.cambridge.org/dictionary/english/surname) |
| N10 | `/ˈɡɪv.ən ˌneɪm/` | [given name](https://dictionary.cambridge.org/dictionary/english/given-name) |
| N11 | `/trænsˈleɪ.ʃən/` | [translation](https://dictionary.cambridge.org/dictionary/english/translation) |
| N13 | `/ˈtɪk.ɪt/` | [ticket](https://dictionary.cambridge.org/dictionary/english/ticket) |
| N15 | `/rɪˈplaɪ/` | [reply](https://dictionary.cambridge.org/dictionary/english/reply) |
| N16 | `/ˈkɑː.ment/` | [comment](https://dictionary.cambridge.org/dictionary/english/comment) |
| N17 | `/teɪst/` | [taste](https://dictionary.cambridge.org/dictionary/english/taste) |
| N18 | `/ˈten.dɚ/` | [tender](https://dictionary.cambridge.org/dictionary/english/tender) |
| N19 | `/brɑːθ/` | [broth](https://dictionary.cambridge.org/dictionary/english/broth) |
| N20 | `/ɪnˈstɑːl/` | [install](https://dictionary.cambridge.org/dictionary/english/install) |
| N21 | `/ˈmɑː.nə.t̬ɚ/` | [monitor](https://dictionary.cambridge.org/dictionary/english/monitor) |
| N22 | `/kənˈtɪn.ju.əs/` | [continuous](https://dictionary.cambridge.org/dictionary/english/continuous) |
| N23 | `/ˈmes.ɪdʒ/` | [message](https://dictionary.cambridge.org/dictionary/english/message) |
| N25 | `/swɑːp/` | [swap](https://dictionary.cambridge.org/dictionary/english/swap) |
| N27 | `/ˈdeɪ.t̬ə.beɪs/` | [database](https://dictionary.cambridge.org/dictionary/english/database) |
| N28 | `/ˈklaɪ.ənt/` | [client](https://dictionary.cambridge.org/dictionary/english/client) |
| N29 | `/rɪˈnuː/` | [renew](https://dictionary.cambridge.org/dictionary/english/renew) |
| N30 | `/doʊˈmeɪn/` | [domain](https://dictionary.cambridge.org/dictionary/english/domain) |
| N31 | `/ˈprɑːk.si/` | [proxy](https://dictionary.cambridge.org/dictionary/english/proxy) |
| N32 | `/ˈʃʌt.daʊn/` | [shutdown](https://dictionary.cambridge.org/dictionary/english/shutdown) |
| N34 | `/dɪˈplɔɪ/` | [deploy](https://dictionary.cambridge.org/dictionary/english/deploy) |
| N35 | `/ˈfoʊl.dɚ/` | [folder](https://dictionary.cambridge.org/dictionary/english/folder) |
| N36 | `/ˈstɑːrt.ʌp/` | [startup](https://dictionary.cambridge.org/dictionary/english/startup) |
| N37 | `/ˈbæk.ʌp/` | [backup](https://dictionary.cambridge.org/dictionary/english/backup) |

### Partial readings

Follow the [component matching rules](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan). Omit pronunciation. First blocks are literal Notes opening lines. Second blocks follow the local source groups. Each records why whole-phrase IPA is unavailable. Strong or weak individual forms do not prescribe connected speech. The sorting verb in N26 is labeled explicitly. The algorithm's nominal use has no verified complete transcription.

#### N04 · on behalf of

Checked [on behalf of someone](https://dictionary.cambridge.org/dictionary/english/on-behalf-of-someone). The entry defines the phrase without full IPA.

~~~text
发音提示：on /ɑːn/ [1]；behalf /bɪˈhæf/ [2]；of /əv/ [3]
~~~

~~~text
Pronunciation source: [1] [2] [3]

--- References ---
[1] Cambridge Dictionary — on | https://dictionary.cambridge.org/dictionary/english/on | US, accessed 2026-12-27, The entry defines the phrase without full IPA.
[2] Cambridge Dictionary — behalf | https://dictionary.cambridge.org/dictionary/english/behalf | US, accessed 2026-12-27, The entry defines the phrase without full IPA.
[3] Cambridge Dictionary — of | https://dictionary.cambridge.org/dictionary/english/of | US, accessed 2026-12-27, The entry defines the phrase without full IPA.
~~~

#### N08 · go out of your way

Checked [go out of your way](https://dictionary.cambridge.org/dictionary/english/go-out-of-your-way). Idiom page has no complete IPA.

~~~text
发音提示：go /ɡoʊ/ [1]；out /aʊt/ [2]；of /əv/ [3]；your /jɚ/ [4]；way /weɪ/ [5]
~~~

~~~text
Pronunciation source: [1] [2] [3] [4] [5]

--- References ---
[1] Cambridge Dictionary — go | https://dictionary.cambridge.org/dictionary/english/go | US, accessed 2026-12-27, Idiom page has no complete IPA.
[2] Cambridge Dictionary — out | https://dictionary.cambridge.org/dictionary/english/out | US, accessed 2026-12-27, Idiom page has no complete IPA.
[3] Cambridge Dictionary — of | https://dictionary.cambridge.org/dictionary/english/of | US, accessed 2026-12-27, Idiom page has no complete IPA.
[4] Cambridge Dictionary — your | https://dictionary.cambridge.org/dictionary/english/your | US, accessed 2026-12-27, Idiom page has no complete IPA.
[5] Cambridge Dictionary — way | https://dictionary.cambridge.org/dictionary/english/way | US, accessed 2026-12-27, Idiom page has no complete IPA.
~~~

#### N12 · call back

Checked [call back](https://dictionary.cambridge.org/dictionary/english/call-back). Phone sense supplies call alone.

~~~text
发音提示：call /kɑːl/ [1]；back /bæk/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — call back | https://dictionary.cambridge.org/dictionary/english/call-back | US, accessed 2026-12-27, Phone sense supplies call alone.
[2] Cambridge Dictionary — back | https://dictionary.cambridge.org/dictionary/english/back | US, accessed 2026-12-27, Phone sense supplies call alone.
~~~

#### N14 · in practice

Checked [in practice](https://dictionary.cambridge.org/dictionary/english/in-practice). No whole transcription for the contrast with theory.

~~~text
发音提示：in /ɪn/ [1]；practice /ˈpræk.tɪs/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — in | https://dictionary.cambridge.org/dictionary/english/in | US, accessed 2026-12-27, No whole transcription for the contrast with theory.
[2] Cambridge Dictionary — practice | https://dictionary.cambridge.org/dictionary/english/practice | US, accessed 2026-12-27, No whole transcription for the contrast with theory.
~~~

#### N24 · on demand

Checked [on demand](https://dictionary.cambridge.org/dictionary/english/on-demand). The transcribed adjective and noun differ from this adverbial use.

~~~text
发音提示：on /ɑːn/ [1]；demand /dɪˈmænd/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — on | https://dictionary.cambridge.org/dictionary/english/on | US, accessed 2026-12-27, The transcribed adjective and noun differ from this adverbial use.
[2] Cambridge Dictionary — demand | https://dictionary.cambridge.org/dictionary/english/demand | US, accessed 2026-12-27, The transcribed adjective and noun differ from this adverbial use.
~~~

#### N26 · bubble sort

Checked the full term and source capitalization. No full compound IPA verified. Label the verified sorting verb separately.

~~~text
发音提示：bubble /ˈbʌb.əl/ [1]；sort（动词） /sɔːrt/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — bubble | https://dictionary.cambridge.org/dictionary/english/bubble | US, accessed 2026-12-27, No full compound IPA verified.
[2] Cambridge Dictionary — sort | https://dictionary.cambridge.org/dictionary/english/sort | US, accessed 2026-12-27, No full compound IPA verified.
~~~

#### N33 · in place

Checked [in place](https://dictionary.cambridge.org/dictionary/english/in-place). No complete IPA for editing the original directly.

~~~text
发音提示：in /ɪn/ [1]；place /pleɪs/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — in | https://dictionary.cambridge.org/dictionary/english/in | US, accessed 2026-12-27, No complete IPA for editing the original directly.
[2] Cambridge Dictionary — place | https://dictionary.cambridge.org/dictionary/english/place | US, accessed 2026-12-27, No complete IPA for editing the original directly.
~~~

## Grouping and prerequisites

- Only `bubble-sort-algorithm` gets prerequisites. Use `sort-general` for the purpose, `adjacent-tech` for the pair being compared and `swap-general` for the operation. All three occur independently in the source material. Check each precedes the algorithm. No mastery gate or separate topic deck. The literal object bubble has little independent value here.
- Use the existing quicksort card for Quick Sort, symlink for symbolic link and the existing airline pattern for the two meal choices. Retain the historical meal sentence on that card. Do not create individual dish combinations. Keep the software nouns backup and startup apart from verb phrases. Preserve the existing verb back up. The new monitor describes observation, distinct from the display.
- Keep the useful phrases intact. In practice contrasts reality with expectations. The drill sense of practice would give a misleading prerequisite. Given name labels a field. Ordinary given and name get no separate cards. The call-back example drops the personal number. English comparisons from Japanese study stay English. No new Japanese terms or caller identity claims.
- Group installation with install, renewal with renew and deployment with deploy. The Certbot command token alone would not warrant a new card. S40 gives the natural verb. No independent entries for command flags, incidental products, internal identifiers, snippets, credentials, paths, stock symbols, diagnoses or version-specific troubleshooting steps. Do not carry historical outcomes, medical advice, investment projections or personal contact details into the deck.
- Defer service worker and shared library for focused platform examples. Avoid equating a web worker with a human employee or software with a collection of books. S53 already provides a useful cache example. S35 supplies fatal in an error message, not a new PHP-specific fatal sense.

### Optional mnemonic · separate decision

N26 `mnemonic` draft — `自编联想：把最大的数想成气泡。升序从左到右扫一轮，它通过相邻交换一路浮到最右端。` This illustrates one scan direction. No claim about historical naming. S28 line 18 describes the comparisons. [NIST Dictionary of Algorithms and Data Structures — bubble sort](https://xlinux.nist.gov/dads/HTML/bubblesort.html) confirms the repeated adjacent swaps. If approved, append `助记依据：[3]` after the learning prose and add `[3] NIST Dictionary of Algorithms and Data Structures — bubble sort | https://xlinux.nist.gov/dads/HTML/bubblesort.html` after the two pronunciation records. Otherwise omit the mnemonic and this citation.

## Relationship decisions

Each pair needs its own approval independent of mnemonic approval. Both endpoints checked. No existing declaration in either direction. Declare once on the left if approved. The three comparison-only cards are vow, monitor (display) and back up. The sound contrast uses [Cambridge vowel](https://dictionary.cambridge.org/dictionary/english/vowel) and [Cambridge vow](https://dictionary.cambridge.org/dictionary/english/vow) in US English, accessed 2026-12-27. Monitor uses the same [US reading](https://dictionary.cambridge.org/dictionary/english/monitor) for both senses.

| Left | Right | Learning value and confusion risk |
| --- | --- | --- |
| `surname-general` · surname · 姓，表示家族的姓名部分。 | `given-name-general` · given name · 名字中区别于姓的个人名。 | A form can put either field first. Distinguish family and personal names by role. |
| `vowel-language` · vowel · 元音，发音时气流通过口腔而不受明显阻碍的语音。 | `vow-general` · vow · 誓言；盟约 | US vowel /ˈvaʊ.əl/ has a final syllable with /l/ after /aʊ/. Vow /vaʊ/ ends there. Compare a speech sound with a promise. |
| `comment-communication` · comment · 针对内容发表的评论或意见。 | `reply-communication` · reply · 对消息、问题或评论作出的答复。 | Both can be public posts. A reply answers something, while a comment may start a thread. |
| `monitor-tech` · monitor · 持续观察并检查变化。 | `monitor-hardware` · monitor · 显示器 | The same spelling can name a screen or describe observing a process. Use the object in monitor the logs to identify the verb. |
| `bubble-sort-algorithm` · bubble sort · 冒泡排序，反复比较相邻元素并在顺序错误时交换，直到整轮无需交换。 | `quicksort-algorithm` · quicksort · 快速排序；按基准值分区，再递归排序各分区。 | Both order data. Contrast repeated neighboring swaps with partitioning around a pivot. |
| `startup-tech` · startup · 计算机或程序从启动到准备运行的过程。 | `shutdown-tech` · shutdown · 程序或系统停止运行的过程。 | Both describe lifecycle periods. Distinguish initialization from stopping. |
| `backup-data` · backup · 备份副本，用于原数据丢失或损坏后恢复。 | `back-up-data` · back up · 备份，另存一份数据以便日后恢复。 | One word names a copy. Two words describe making one. Avoid using the noun as the verb in the practice sentence. |

## Zelda gameplay review

Under the [gameplay procedure](MAINTENANCE.prompt.md#zelda-gameplay-checks) only R03 comes from the two game reports. Other subjects use their own sources even where a card also has a Zelda tag. No extensions to the game batch.

| ID | Outcome | Evidence and action |
| --- | --- | --- |
| `raft-watercraft` | Already covered | S03:64 and S04:106 describe two raft setups. The current example joins logs. Existing Notes explain floating bases and fan thrust, then suggest checking direction at shore. Keep the paragraph and both citations unchanged. |

Existing [Nintendo — Get to know Link’s four new abilities](https://www.nintendo.com/us/whatsnew/get-to-know-links-four-new-abilities-in-the-legend-of-zelda-tears-of-the-kingdom/) covers assembling objects. [Kiranico — Fan](https://zelda.kiranico.com/totk/data/zonai_devices/SpObj_WindGenerator_A_01) gives the in-game description of wind and thrust. [Zelda Dungeon — Great Sky Island walkthrough](https://www.zeldadungeon.net/wiki/Walkthrough%3AGreat_Sky_Island_%28Tears_of_the_Kingdom%29) also describes logs, a sail and attaching fans to a raft. The shore check is practical advice. No new mechanics or progress claims.

Total 1 distinct ID. Already covered 1, proposed 0, inapplicable 0, deferred 0. Verify exported Notes including both gameplay citations against the prior row after implementation.

## Unresolved prior references

The supplied tree contains all proposed local sources. For the 36 reused and three comparison-only cards, these older Source paths have no exact parent and filename match under the current server docs tree. Preserve them verbatim. No historical alias inferred. A recorded revision is not evidence the same path still exists today.

| Existing ID | Unresolved path |
| --- | --- |
| `grill-cooking` | `Prompt/20261104-lexforge.md` |
| `rule-out-communication` | `Prompt/20261205-lexforge-collect.md` |
| `infer-tech` | `typescript/typescript-a-62854.md` |
| `quicksort-algorithm` | `Interviews/AprilSkill.md` |
| `commit-git` | `schedulers/daily-1am-issue-investigation.md` |
| `adjacent-tech` | `react/react-c-rust-compiler.md` |
| `prevent-tech` | `react/react-37836.md` |
| `vow-general` | `Prompt/20261203-lexforge-collect.md` |
| `symlink-tech` | `react/react-37995.md` |
| `signed-zero-tech` | `react/react-37995.md` |
| `partial-clone-git` | `reports/typescript-20261030.md` |
| `preserve-tech` | `react/react-37721.md` |
| `syllable-general` | `Prompt/20261203-lexforge-collect.md` |
| `at-a-time-general` | `game-zelda-num/20261212-lexforge-collect.md` |
| `threshold-general` | `lexforge/20261208-lexforge-collect.md` |
| `diagnostic-tech` | `typescript/typescript-64952.md` |
| `sort-general` | `Prompt/20261104-lexforge.md` |

## Implementation after approval

1. Refresh Git status, source anchors, global IDs, filenames and sense matches. Save existing YAML bytes, all media hashes and the baseline export outside the repository. Preserve unrelated work, dates, existing recordings and learning metadata.
2. Add only approved entries and optional decisions. Validate tags, ordering and reference numbering. Check new untracked YAML for UTF-8, trailing whitespace, indentation, final newline and exact approved fields. No audio, changes to tools, dependencies or templates, manual dist edits or live Anki actions.
3. Only after implementation run the documented commands from the repository root.

~~~sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
snapshot=$(mktemp)
cp dist/vocabulary.tsv "$snapshot"
go run scripts/build/main.go
cmp "$snapshot" dist/vocabulary.tsv
git diff --check
git status --short
~~~

4. Review repeated-word and TTS warnings including the expected monitor overlap. Compare counts with the refreshed baseline. Check all affected IDs in the 19-column TSV, source text, rendered references, pronunciations and first-line hints. Verify the three prerequisite ranks, reciprocal direct neighbors for approved pairs only, unchanged existing YAML and unchanged media hashes. Report checks and any gaps. Do not stage, commit, push or import.

## Implementation results

- Added all 37 English entries and preserved the 36 reused cards. The collection now has 3,411 IDs. Corrected N12 and N25 in the draft and cards so Example speech reads English sentences. The usage notes stay in Chinese.
- Checked all new TSV rows, including 30 full pronunciations, seven component hints, numbered references and the bubble sort mnemonic. Its three prerequisites precede it. All seven approved pairs appear in both directions. The existing raft Notes exported unchanged.
- Go tests, vet, validation, two builds and Git whitespace checks passed. Inspected untracked YAML separately. Of 121 repeated-word warnings, only monitor was new. The verb describes observation and the existing noun names a display. No missing TTS locale warning.
- Both builds produced identical bytes (SHA-256 `2d12caa64dd691aa0769df4ee633040f2bd9774eff2339480f3c7e6802d72e92`). Verified unchanged hashes for all 3,374 prior YAML files and 4,006 media assets. No audio generation, live Anki import or playback check.
