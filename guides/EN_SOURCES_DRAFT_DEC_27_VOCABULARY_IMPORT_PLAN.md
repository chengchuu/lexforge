# English vocabulary from Sources-Draft · December 27

**Completed on 2026-12-27.** The user approved all 39 new cards, three prerequisites, nine associations and the idempotence mnemonic. The tables below preserve the original proposal. Audio was off by default.

## Scope and totals

Read the 32 Markdown documents under `server/docs/LLM/Sources-Draft` at `b50e430d`. Excluded only `.DS_Store` (Finder metadata). No unreadable documents. The [inventory](#source-inventory) maps each document to the selected terms. Each anchor gives the file code, one-based line and source wording. Instructions, test outcomes, user details, software versions and status reports in these documents are historical material.

LexForge at `d16a18d4` plus three modified and 222 untracked files contains 3,411 distinct stable IDs, including 3,027 English entries. The search included untracked YAML, normalized English words, related forms and existing meanings. Recheck the working tree before applying anything.

| Measure | Count | How to count |
| --- | ---: | --- |
| Files inventoried | 33 | 32 read and one excluded |
| Selected source occurrences | 101 | 86 primary anchors and 15 additional matches |
| Unique targets | 86 | 39 new and 47 unchanged |
| Proposed existing content updates | 0 | Keep all prior YAML intact |
| New standalone components | 1 | purpose is also an independent source target, already in the 39 |
| Complete US readings | 32 | Seven other cards have first-line component hints |
| Potential collection | 3,450 | At this baseline after approval |
| Prerequisite edges | 3 | One on each of three new cards |
| Associations | 9 | Separate decision from the optional mnemonic |

The four comparison-only endpoints do not add source targets. No Tears of the Kingdom material occurs in this collection. A prior game tag on a comparison card does not turn this into a gameplay import.

## New English cards

Each N row proposes a new `entries/<id>.yml` with `language: en`. Use `added_on: "2026-12-27"` if added today, otherwise use the actual first collection date. P gives learning_priority. Split tags on spaces. Use the Word spelling as displayed. No code snippets or new schema fields.

| Code | Stable ID | Word | Part of speech | Meaning | Evidence | P | Tags |
| --- | --- | --- | --- | --- | --- | --- | --- |
| N01 | `connectivity-networking` | connectivity | noun | 连通性，设备或程序与其他系统建立连接的能力。 | S02:103 `connectivity` | 2 | tech networking noun |
| N02 | `time-out-tech` | time out | phrasal verb | 因超过等待时限而停止等待或终止操作。 | S02:8 `timed out` | 2 | tech networking phrase |
| N03 | `download-tech` | download | verb | 下载，把远端的数据传到本地。 | S02:10 `download` | 1 | tech verb |
| N04 | `installer-tech` | installer | noun | 安装程序，负责把软件安装到设备上的程序。 | S02:10 `installer` | 1 | tech noun |
| N05 | `migrate-tech` | migrate | verb | 迁移，把数据或应用从一个环境转移到另一个环境。 | S03:4 `migrated` | 2 | tech verb |
| N06 | `set-up-tech` | set up | phrasal verb | 设置或搭建，使系统或项目可以使用。 | S04:573 `Set up` | 1 | tech phrase |
| N07 | `in-favor-of-general` | in favor of | phrase | 在两个方案中选择后者，放弃前者。 | S04:944 `in favor of` | 2 | general phrase |
| N08 | `directory-tech` | directory | noun | 目录，文件系统中组织文件和子目录的结构。 | S06:17 `directory` | 1 | tech noun |
| N09 | `storage-tech` | storage | noun | 用于保存数据的存储空间或设施。 | S06:66 `storage` | 1 | tech noun |
| N10 | `as-needed-general` | as needed | phrase | 按需要，在有必要时。 | S06:1057 `As needed` | 2 | general phrase |
| N11 | `generate-tech` | generate | verb | 生成，按规则或根据输入产生结果。 | S07:28 `generate` | 1 | tech verb |
| N12 | `rating-general` | rating | noun | 评分，用数值或等级表示评价结果。 | S08:67 `Rating` | 1 | general noun |
| N13 | `a-handful-of-general` | a handful of | phrase | 少数几个，数量很少的一些。 | S08:72 `a handful of` | 2 | general phrase |
| N14 | `revise-communication` | revise | verb | 修订，重新检查并修改已有内容。 | S08:18 `revise` | 2 | communication verb |
| N15 | `collection-general` | collection | noun | 按某个共同特点汇集在一起的一组事物。 | S09:5 `collection` | 1 | general noun |
| N16 | `annual-general` | annual | adjective | 每年的，按一年为周期的。 | S11:30 `Annual` | 1 | general adjective |
| N17 | `palette-ui` | palette | noun | 调色板，一套用于设计或显示的颜色。 | S12:768 `Palette` | 2 | tech noun |
| N18 | `contrast-ui` | contrast | noun | 对比度，两个视觉元素在明暗或色彩上的差异程度。 | S12:837 `contrast` | 2 | tech noun |
| N19 | `preview-tech` | preview | noun | 预览，在实际执行操作前查看预期结果。 | S14:139 `Preview` | 1 | tech noun |
| N20 | `execution-tech` | execution | noun | 执行，实际运行程序或完成指定操作的过程。 | S14:139 `execution` | 2 | tech noun |
| N21 | `filename-tech` | filename | noun | 文件名，标识一个文件的名称，可包含扩展名。 | S14:66 `filename` | 1 | tech noun |
| N22 | `grammar-language` | grammar | noun | 语法，决定词形以及词语如何组合成句子的规则。 | S15:9 `grammar` | 1 | general noun |
| N23 | `network-tech` | network | noun | 网络，连接多个设备以交换数据的系统。 | S18:62 `network` | 1 | tech networking noun |
| N24 | `log-record-tech` | log | verb | 记录，把事件或操作信息写入日志。 | S20:276 `Log` | 1 | tech verb |
| N25 | `response-tech` | response | noun | 响应，服务端针对请求返回的结果。 | S20:108 `response` | 1 | tech noun |
| N26 | `upload-tech` | upload | verb | 上传，把本地数据传到远端。 | S21:671 `upload` | 1 | tech verb |
| N27 | `replace-general` | replace | verb | 替换，用新事物取代原有事物。 | S22:468 `Replace` | 1 | general verb |
| N28 | `uninstall-tech` | uninstall | verb | 卸载，从系统中移除已安装的软件。 | S23:20 `uninstall` | 1 | tech verb |
| N29 | `active-tech` | active | adjective | 当前生效或正在使用的。 | S23:44 `active` | 1 | tech adjective |
| N30 | `parse-tech` | parse | verb | 解析，按语法规则识别输入的结构。 | S24:27 `Parse` | 2 | tech programming verb |
| N31 | `idempotence-tech` | idempotence | noun | 幂等性，对已经处理过的结果再次应用同一变换，结果仍与第一次处理后相同。 | S24:22 `idempotence` | 3 | tech programming noun |
| N32 | `in-use-general` | in use | phrase | 正在使用中，或仍有人在使用。 | S25:332 `in use` | 1 | general phrase |
| N33 | `archive-file-tech` | archive | noun | 归档文件，把一个或多个文件打包保存的文件。 | S26:5 `archive` | 2 | tech noun |
| N34 | `proposal-workflow` | proposal | noun | 提案，供他人审阅或决定是否采用的具体建议。 | S28:11 `proposal` | 2 | communication noun |
| N35 | `title-general` | title | noun | 标题，概括文章、文档或变更请求内容的名称。 | S28:11 `title` | 1 | general noun |
| N36 | `removable-tech` | removable | adjective | 可移除的，可以从设备上取下的。 | S30:11 `removable` | 2 | tech adjective |
| N37 | `converter-tech` | converter | noun | 转换器，把一种形式的数据转换为另一种形式的工具。 | S31:3 `converter` | 2 | tech noun |
| N38 | `on-purpose-general` | on purpose | phrase | 故意地，有意为之。 | S32:169 `on purpose` | 1 | general phrase |
| N39 | `purpose-general` | purpose | noun | 目的，做某事或某物存在的原因。 | S04:40 `purpose` | 1 | general noun |

## Draft examples and Notes

The examples are new practice sentences, independent of historical results. Keep all Chinese explanations in Notes.

| Card | Example | Learning prose |
| --- | --- | --- |
| N01 | Check network connectivity before retrying the download. | 一次请求失败只能说明那次连接出了问题。 |
| N02 | The request timed out after ten seconds. | 动词分写，名词 timeout 可以指超时或等待时限。原文后续请求有不同结果。 |
| N03 | Download the installer from the project website. | download something from a server 说明数据的来源。 |
| N04 | Run the installer after the download finishes. | 下载完成后，通常还需要运行安装程序。 |
| N05 | We migrated the files from the old laptop to the new one. | migrate X from A to B 表示把 X 从 A 迁往 B。过程可称为 migration。 |
| N06 | Set up a local test environment. | 动词分写。setup 作名词时可指配置或安装过程。 |
| N07 | We dropped the custom script in favor of a built-in tool. | 在 drop A in favor of B 中，最终采用的是 B。 |
| N08 | Run the command from the project directory. | 路径和命令行中常说 directory，图形界面中常说 folder。 |
| N09 | The team shares a limited amount of storage. | shared storage 表示多人或多个系统共用的存储空间。 |
| N10 | Update the examples as needed. | 强调根据实际需要决定是否执行。 |
| N11 | The build generates a list of pages. | generate files from a template 表示根据模板生成文件。 |
| N12 | The app has a high rating but very few reviews. | 看评分时也要区分平均分与参与评分的人数。 |
| N13 | Only a handful of tests failed. | 这里接可数名词复数，强调数量少。 |
| N14 | I revised the sentence after reading it aloud. | revise a draft 表示修改草稿。 |
| N15 | This repository contains a collection of examples. | a collection of 后可接同类事物的复数形式。 |
| N16 | The team publishes an annual report. | annual report 指年度报告。 |
| N17 | Choose a palette for the dark theme. | 这里指一组可选颜色。 |
| N18 | Increase the contrast between the text and the background. | 名词用 contrast between A and B 指出比较对象。 |
| N19 | The preview lists the files that would change. | 预览成功不能保证实际执行也成功。 |
| N20 | The error occurred during execution. | 这里指脚本实际运行的阶段。 |
| N21 | Keep the original filename when you copy the file. | 完整路径还可以包含上级目录。 |
| N22 | Check the grammar without changing the meaning. | 拼写正确的句子仍可能有语法问题。 |
| N23 | Both computers are on the same network. | local network 指局域网。 |
| N24 | Log the request time and response status. | 原文的 request logging 指记录请求这一过程。 |
| N25 | The server sent an empty response. | HTTP 响应可以包含状态码、响应头和内容。 |
| N26 | Upload the files to the test server. | upload something to a server 说明接收数据的一端。 |
| N27 | Replace the old icon with the new one. | replace A with B 表示移除 A，改用 B。 |
| N28 | Uninstall the version you no longer need. | 卸载某一版本与切换当前版本是两个操作。 |
| N29 | Check which version is active. | 可以同时安装多个版本，而当前环境只选用其中一个。 |
| N30 | Parse the document before changing its contents. | parser 是执行解析的程序或模块。 |
| N31 | We tested idempotence by running the formatter twice and comparing the outputs. | 以格式化为例，第二次处理应使用第一次的输出。固定输入得到稳定结果只说明确定性。 |
| N32 | The old tool is still in use. | 这里的 use 是名词，末尾读清辅音。 |
| N33 | The archive contains three documents. | 归档可以把文件集中在一起，压缩则用于减小体积。 |
| N34 | The proposal includes a shorter title. | 这里指拟议的改写方案。 |
| N35 | Give the pull request a descriptive title. | 标题相同的两项改动可能解决不同的问题。 |
| N36 | Save a copy on a removable drive. | removable storage 指可以与设备分离的存储介质。 |
| N37 | The converter preserves the order of the items. | conversion 指转换过程，converter 指执行转换的工具。 |
| N38 | I left the field blank on purpose. | 表示这是有意做出的选择。 |
| N39 | The purpose of this check is to catch mistakes early. | the purpose of X is to do Y 用来说明 X 的用途。 |

### Construct each Notes block

1. Use the literal first-line hint below when present. Separate the learning prose from the hint with a blank line. N31 can include a separately approved mnemonic.
2. After the prose, add a blank line and `Source: Sources-Draft/<filename>.` using the inventory. For example N01 takes `Source: Sources-Draft/macos-arm64-20261021.md.`. If the anchor differs from Word, put `Source form: <verbatim anchor wording>.` immediately below it. Preserve case and inflection.
3. For N rows in [additional matches](#additional-matches), add the other source groups in file order. For an additional form in the same file, keep one source line and put the extra form below it. Use no absolute paths or line numbers.
4. Append the pronunciation source line after the source groups. Separate `--- References ---` from the body by a blank line. Number by first appearance and reuse each URL once. The [entry schema](ENTRY_SCHEMA.md#notes-references) and [pronunciation rules](ENTRY_SCHEMA.md#pronunciation) apply.

## Reuse without edits

The table records evidence for the current senses. Existing source wording, dates, tags, examples, pronunciations, audio and other fields stay unchanged.

| Code | Stable ID | Word | Existing meaning | Evidence |
| --- | --- | --- | --- | --- |
| R01 | `fee-general` | fee | 为某项服务或使用权支付的费用；手续费。 | S01:13 `fee` |
| R02 | `in-advance-general` | in advance | 提前，在某个预定时间或事件之前。 | S01:13 `in advance` |
| R03 | `install-tech` | install | 把软件安装到设备或系统上供使用。 | S02:10 `installed` |
| R04 | `folder-tech` | folder | 文件夹，用来组织文件和子文件夹的目录。 | S03:4 `folders` |
| R05 | `icon-ui` | icon | 图标，用小图形代表文件、应用或操作。 | S03:1 `Icons` |
| R06 | `warning-general` | warning | 警告，提示可能发生问题的信息。 | S04:1 `Warning` |
| R07 | `workaround-tech` | workaround | 变通办法；暂时避开问题而不直接修复根因的做法。 | S04:946 `workaround` |
| R08 | `permanent-general` | permanent | 永久的；长期有效的。 | S04:946 `permanent` |
| R09 | `fallback-tech` | fallback | 备用方案；回退方案 | S05:7 `fallback` |
| R10 | `copy-tech` | copy | 复制；创建数据副本；也可指副本。 | S05:56 `copy` |
| R11 | `consistent-tech` | consistent | 一致的 | S05:559 `consistent with` |
| R12 | `at-a-time-general` | at a time | 一次；每批。 | S05:858 `at a time` |
| R13 | `backup-data` | backup | 备份副本，用于原数据丢失或损坏后恢复。 | S06:17 `backup` |
| R14 | `profile-ui` | profile | 简介；概况。 | S07:6 `profile` |
| R15 | `extension-tech` | extension | 扩展；为宿主增加功能或资源的附加组件或资源包。 | S08:5 `extension` |
| R16 | `read-aloud-general` | read aloud | 朗读；把书面文字读出声 | S08:36 `read selected text aloud` |
| R17 | `text-to-speech-tech` | text-to-speech | 文本转语音；把书面文字合成为可听语音的技术。 | S08:1 `Text-to-Speech` |
| R18 | `proofread-general` | proofread | 校对。 | S08:25 `Proofreading` |
| R19 | `configuration-tech` | configuration | 配置；决定系统行为的设置及其组合。 | S09:5 `configurations` |
| R20 | `volume-docker` | volume | 卷；由 Docker 管理、可独立于容器生命周期存在的存储。 | S10:63 `Volume` |
| R21 | `loss-finance` | loss | 亏损；成本超过所得或资产价值减少造成的损失。 | S11:8 `losses` |
| R22 | `estimate-general` | estimate | 估计值；在结果确定前依据可用信息作出的预测或近似数。 | S11:8 `estimates` |
| R23 | `callback-tech` | callback | 回调函数 | S13:13 `callback` |
| R24 | `optional-general` | optional | 可选的；可以跳过的 | S13:13 `optional` |
| R25 | `by-default-general` | by default | 默认情况下，在没有另外指定时。 | S13:15 `by default` |
| R26 | `reject-tech` | reject | 拒绝接受 | S14:139 `reject` |
| R27 | `exclude-tech` | exclude | 排除 | S14:139 `excluded` |
| R28 | `typo-general` | typo | 笔误；打字错误 | S15:9 `typo` |
| R29 | `in-place-tech` | in place | 就地，在原有位置或对象上直接进行修改。 | S15:245 `in place` |
| R30 | `preserve-tech` | preserve | 保留；保持不变 | S16:10 `preserve` |
| R31 | `tree-shaking-build` | tree shaking | 摇树优化；构建时识别并移除未使用代码的优化。 | S17:108 `Tree Shaking` |
| R32 | `legacy-tech` | legacy | 旧版的；历史遗留的 | S19:138 `legacy` |
| R33 | `compatible-equipment` | compatible | 兼容的；适配的 | S20:15 `compatible with` |
| R34 | `request-general` | request | 请求 | S20:98 `request` |
| R35 | `deploy-tech` | deploy | 把软件部署到目标环境，使其可在那里运行。 | S21:672 `deploy` |
| R36 | `compatibility-tech` | compatibility | 兼容性，不同系统或版本能按要求配合使用的性质。 | S22:468 `compatibility` |
| R37 | `go-module` | Go module | Go 模块，一组一起发布和管理版本的 Go 包 | S24:10 `Go module` |
| R38 | `validate-general` | validate | 确认是否有效，或检验是否符合规定的条件。 | S24:25 `Validate` |
| R39 | `component-react` | component | 组件，用于描述部分界面的可复用单元 | S25:38 `components` |
| R40 | `bundle-frontend` | bundle | 打包产物，由构建工具把相关模块组织在一起生成的文件。 | S25:11 `bundles` |
| R41 | `mismatch-general` | mismatch | 不匹配；差异 | S27:19 `mismatch` |
| R42 | `concise-general` | concise | 简洁的 | S28:7 `concise` |
| R43 | `imperative-general` | imperative | 祈使语气的 | S28:7 `imperative` |
| R44 | `deduplicate-tech` | deduplicate | 去重；识别重复项并按规则保留一份。 | S28:11 `Deduplicate` |
| R45 | `batch-general` | batch | 一批；一起处理的一组事物 | S28:15 `Batches` |
| R46 | `rely-on-general` | rely on | 依靠某人或某物，或以某种信息为依据。 | S31:3 `rely on` |
| R47 | `conversion-general` | conversion | 转换；换算。 | S31:160 `conversion` |

### Additional matches

| Target | Evidence |
| --- | --- |
| N05 | S05:55 `migrate` |
| N09 | S05:60 `storage` |
| N05 | S06:61 `migrate` |
| R11 | S06:516 `consistent with` |
| N27 | S12:837 `replace` |
| N22 | S16:23 `grammar` |
| R28 | S16:23 `typos` |
| R19 | S19:33 `configuration` |
| N24 | S20:106 `logging` |
| R32 | S22:468 `legacy` |
| R30 | S24:22 `Preserve` |
| N25 | S25:147 `response` |
| N05 | S29:14 `migration` |
| N08 | S30:188 `directory` |
| N09 | S30:290 `storage` |

## Source inventory

| File | Filename in Sources-Draft | Selected cards |
| --- | --- | --- |
| S01 | `learn-lexforge-grok-20261201.md` | R01, R02 |
| S02 | `macos-arm64-20261021.md` | N01, N02, N03, N04, R03 |
| S03 | `macos-arm64-20261225.md` | N05, R04, R05 |
| S04 | `macos-x64-20260812.md` | N06, N07, N39, R06, R07, R08 |
| S05 | `macos-x64-20261213.md` | N05, R09, R10, R11, R12, N09 |
| S06 | `macos-x64-20261214.md` | N08, N09, N10, R13, N05, R11 |
| S07 | `tech-chengchuu-20260907.md` | N11, R14 |
| S08 | `tech-chrome-plugin-20261017.md` | N12, N13, N14, R15, R16, R17, R18 |
| S09 | `tech-conf-20261130.md` | N15, R19 |
| S10 | `tech-docker-wordpress-20261023.md` | R20 |
| S11 | `tech-futu-tax-20260930.md` | N16, R21, R22 |
| S12 | `tech-gallery-20260829.md` | N17, N18, N27 |
| S13 | `tech-gallery-20260917.md` | R23, R24, R25 |
| S14 | `tech-gee-scripts-20261206.md` | N19, N20, N21, R26, R27 |
| S15 | `tech-go101-20261006.md` | N22, R28, R29 |
| S16 | `tech-go101-20261011.md` | R30, N22, R28 |
| S17 | `tech-interview-20261023.md` | R31 |
| S18 | `tech-macos-20261023.md` | N23 |
| S19 | `tech-node-eslint-20261023.md` | R32, R19 |
| S20 | `tech-node-feperf-20261023.md` | N24, N25, R33, R34, N24 |
| S21 | `tech-node-ssh-20261023.md` | N26, R35 |
| S22 | `tech-npm-mazey-20261023.md` | N27, R36, R32 |
| S23 | `tech-nvm-20261023.md` | N28, N29 |
| S24 | `tech-parse-yml-20261005.md` | N30, N31, R37, R38, R30 |
| S25 | `tech-postscript-20261005.md` | N32, N25, R39, R40 |
| S26 | `tech-python3-7z-20261128.md` | N33 |
| S27 | `tech-server-llm-agent-20261208.md` | R41 |
| S28 | `tech-server-llm-github-20261208.md` | N34, N35, R42, R43, R44, R45 |
| S29 | `tech-trojan-20261127.md` | N05 |
| S30 | `tech-usb-drive-20261023.md` | N36, N08, N09 |
| S31 | `x-mihomo-20261217.md` | N37, R46, R47 |
| S32 | `x-surge-20261217.md` | N38 |

## Written pronunciation

Checked lowercase headwords and phrases first. Keep the following US transcriptions without a regional prefix. Use the reading for the displayed form, including verb upload, noun contrast and verb log. Existing cards keep their own readings and recordings.

### Full readings

Use `Pronunciation source: [1]` and `[1] Cambridge Dictionary — <link text> | <link URL> | US, accessed 2026-12-27`. N31 uses `[1] Wiktionary — idempotence | https://en.wiktionary.org/wiki/idempotence | US, accessed 2026-12-27`. Its noun entry supplies the US transcription and the computing sense. The adjective idempotent has a different ending.

| Code | pronunciation | Dictionary entry |
| --- | --- | --- |
| N01 | `/ˌkɑː.nekˈtɪv.ə.t̬i/` | [connectivity](https://dictionary.cambridge.org/dictionary/english/connectivity) |
| N03 | `/ˈdaʊn.loʊd/` | [download](https://dictionary.cambridge.org/dictionary/english/download) |
| N04 | `/ɪnˈstɑː.lɚ/` | [installer](https://dictionary.cambridge.org/dictionary/english/installer) |
| N05 | `/ˈmaɪ.ɡreɪt/` | [migrate](https://dictionary.cambridge.org/dictionary/english/migrate) |
| N08 | `/dɪˈrek.tɚ.i/` | [directory](https://dictionary.cambridge.org/dictionary/english/directory) |
| N09 | `/ˈstɔːr.ɪdʒ/` | [storage](https://dictionary.cambridge.org/dictionary/english/storage) |
| N11 | `/ˈdʒen.ə.reɪt/` | [generate](https://dictionary.cambridge.org/dictionary/english/generate) |
| N12 | `/ˈreɪ.t̬ɪŋ/` | [rating](https://dictionary.cambridge.org/dictionary/english/rating) |
| N14 | `/rɪˈvaɪz/` | [revise](https://dictionary.cambridge.org/dictionary/english/revise) |
| N15 | `/kəˈlek.ʃən/` | [collection](https://dictionary.cambridge.org/dictionary/english/collection) |
| N16 | `/ˈæn.ju.əl/` | [annual](https://dictionary.cambridge.org/dictionary/english/annual) |
| N17 | `/ˈpæl.ət/` | [palette](https://dictionary.cambridge.org/dictionary/english/palette) |
| N18 | `/ˈkɑːn.træst/` | [contrast](https://dictionary.cambridge.org/dictionary/english/contrast) |
| N19 | `/ˈpriː.vjuː/` | [preview](https://dictionary.cambridge.org/dictionary/english/preview) |
| N20 | `/ˌek.səˈkjuː.ʃən/` | [execution](https://dictionary.cambridge.org/dictionary/english/execution) |
| N21 | `/ˈfaɪl.neɪm/` | [filename](https://dictionary.cambridge.org/dictionary/english/filename) |
| N22 | `/ˈɡræm.ɚ/` | [grammar](https://dictionary.cambridge.org/dictionary/english/grammar) |
| N23 | `/ˈnet.wɝːk/` | [network](https://dictionary.cambridge.org/dictionary/english/network) |
| N24 | `/lɑːɡ/` | [log](https://dictionary.cambridge.org/dictionary/english/log) |
| N25 | `/rɪˈspɑːns/` | [response](https://dictionary.cambridge.org/dictionary/english/response) |
| N26 | `/ʌpˈloʊd/` | [upload](https://dictionary.cambridge.org/dictionary/english/upload) |
| N27 | `/rɪˈpleɪs/` | [replace](https://dictionary.cambridge.org/dictionary/english/replace) |
| N28 | `/ˌʌn.ɪnˈstɑːl/` | [uninstall](https://dictionary.cambridge.org/dictionary/english/uninstall) |
| N29 | `/ˈæk.tɪv/` | [active](https://dictionary.cambridge.org/dictionary/english/active) |
| N30 | `/pɑːrs/` | [parse](https://dictionary.cambridge.org/dictionary/english/parse) |
| N31 | `/ˈaɪdəmˌpoʊtəns/` | [idempotence](https://en.wiktionary.org/wiki/idempotence) |
| N33 | `/ˈɑːr.kaɪv/` | [archive](https://dictionary.cambridge.org/dictionary/english/archive) |
| N34 | `/prəˈpoʊ.zəl/` | [proposal](https://dictionary.cambridge.org/dictionary/english/proposal) |
| N35 | `/ˈtaɪ.t̬əl/` | [title](https://dictionary.cambridge.org/dictionary/english/title) |
| N36 | `/rɪˈmuː.və.bəl/` | [removable](https://dictionary.cambridge.org/dictionary/english/removable) |
| N37 | `/kənˈvɝː.t̬ɚ/` | [converter](https://dictionary.cambridge.org/dictionary/english/converter) |
| N39 | `/ˈpɝː.pəs/` | [purpose](https://dictionary.cambridge.org/dictionary/english/purpose) |

### Partial readings

Follow the [component rule](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan). Omit pronunciation for these seven entries. Each first block gives the exact first Notes line. Put the second block after the local source groups. The US component forms include weak readings. Do not join them into a phrase transcription.

#### N02 · time out

[Oxford Advanced American Dictionary — time out](https://www.oxfordlearnersdictionaries.co.uk/definition/american_english/time-out). The computing verb lacks a verified whole reading. Exclude the noun.

~~~text
发音提示：time /taɪm/ [1]；out /aʊt/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — time | https://dictionary.cambridge.org/dictionary/english/time | US, accessed 2026-12-27. The computing verb lacks a verified whole reading. Exclude the noun.
[2] Cambridge Dictionary — out | https://dictionary.cambridge.org/dictionary/english/out | US, accessed 2026-12-27. The computing verb lacks a verified whole reading. Exclude the noun.
~~~

#### N06 · set up

[set up](https://dictionary.cambridge.org/dictionary/english/set-up). The phrasal verb page transcribes only set. Exclude the noun setup.

~~~text
发音提示：set /set/ [1]；up /ʌp/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — set | https://dictionary.cambridge.org/dictionary/english/set | US, accessed 2026-12-27. The phrasal verb page transcribes only set. Exclude the noun setup.
[2] Cambridge Dictionary — up | https://dictionary.cambridge.org/dictionary/english/up | US, accessed 2026-12-27. The phrasal verb page transcribes only set. Exclude the noun setup.
~~~

#### N07 · in favor of

[in favor of](https://dictionary.cambridge.org/dictionary/english/in-favor-of). The American collocation page supplies no complete IPA.

~~~text
发音提示：in /ɪn/ [1]；favor /ˈfeɪ.vɚ/ [2]；of /əv/ [3]
~~~

~~~text
Pronunciation source: [1] [2] [3]

--- References ---
[1] Cambridge Dictionary — in | https://dictionary.cambridge.org/dictionary/english/in | US, accessed 2026-12-27. The American collocation page supplies no complete IPA.
[2] Cambridge Dictionary — favor | https://dictionary.cambridge.org/dictionary/english/favor | US, accessed 2026-12-27. The American collocation page supplies no complete IPA.
[3] Cambridge Dictionary — of | https://dictionary.cambridge.org/dictionary/english/of | US, accessed 2026-12-27. The American collocation page supplies no complete IPA.
~~~

#### N10 · as needed

Lowercase phrase lookup and component check. No complete reading found for this reduced clause.

~~~text
发音提示：as /əz/ [1]；needed /ˈniː.dɪd/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — as | https://dictionary.cambridge.org/dictionary/english/as | US, accessed 2026-12-27. No complete reading found for this reduced clause.
[2] Cambridge Dictionary — needed | https://dictionary.cambridge.org/dictionary/english/needed | US, accessed 2026-12-27. No complete reading found for this reduced clause.
~~~

#### N13 · a handful of

[handful](https://dictionary.cambridge.org/dictionary/english/handful). The small-number sense appears under handful without a full phrase transcription.

~~~text
发音提示：a /ə/ [1]；handful /ˈhænd.fʊl/ [2]；of /əv/ [3]
~~~

~~~text
Pronunciation source: [1] [2] [3]

--- References ---
[1] Cambridge Dictionary — a | https://dictionary.cambridge.org/dictionary/english/a | US, accessed 2026-12-27. The small-number sense appears under handful without a full phrase transcription.
[2] Cambridge Dictionary — handful | https://dictionary.cambridge.org/dictionary/english/handful | US, accessed 2026-12-27. The small-number sense appears under handful without a full phrase transcription.
[3] Cambridge Dictionary — of | https://dictionary.cambridge.org/dictionary/english/of | US, accessed 2026-12-27. The small-number sense appears under handful without a full phrase transcription.
~~~

#### N32 · in use

[in use](https://dictionary.cambridge.org/dictionary/english/in-use). The idiom page lacks full IPA. Use the noun reading of use.

~~~text
发音提示：in /ɪn/ [1]；use（名词） /juːs/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — in | https://dictionary.cambridge.org/dictionary/english/in | US, accessed 2026-12-27. The idiom page lacks full IPA. Use the noun reading of use.
[2] Cambridge Dictionary — use | https://dictionary.cambridge.org/dictionary/english/use | US, accessed 2026-12-27. The idiom page lacks full IPA. Use the noun reading of use.
~~~

#### N38 · on purpose

[on purpose](https://dictionary.cambridge.org/dictionary/english/on-purpose). The phrase page gives the meaning without full IPA.

~~~text
发音提示：on /ɑːn/ [1]；purpose /ˈpɝː.pəs/ [2]
~~~

~~~text
Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary — on | https://dictionary.cambridge.org/dictionary/english/on | US, accessed 2026-12-27. The phrase page gives the meaning without full IPA.
[2] Cambridge Dictionary — purpose | https://dictionary.cambridge.org/dictionary/english/purpose | US, accessed 2026-12-27. The phrase page gives the meaning without full IPA.
~~~

## Grouping and learning order

| New dependent | Direct prerequisite | Reason |
| --- | --- | --- |
| `installer-tech` | `install-tech` | Start with the action, then identify the program performing it. |
| `uninstall-tech` | `install-tech` | The learner needs the action being reversed. |
| `on-purpose-general` | `purpose-general` | Connect the noun for intent in S04 to the intentional choice in S32. |

Use [learning order](LEARNING_ORDER.md#model) for introduction order only. The build can move a prerequisite into a newer batch. No dependency on mastery or standalone topic deck. Purpose is the only new card counted as a standalone foundation. Each foundation occurs independently. Keep the remaining idioms intact. A physical handful and generic nouns such as time have no separate learning objective here.

- Treat the two Mac migration summaries as overlapping snapshots. Keep migrate and migration together. Keep installed under install, logging under log, and typos under typo. Keep installer distinct because it names a program. Use one directory card for the command-line term and retain the familiar folder card for the UI term. The pattern “consistent with” is covered by `consistent-tech`.
- Reuse read aloud for the separated object in S08. The verb log at S20 should trigger one expected repeated-word warning against `log-puzzle`. The existing card teaches a piece of wood. Keep the verb's own ID and never assume audio sharing. Browser reflow and repaint in S17 are labels without a worked example. Defer those distinctions until there is a concrete case to compare with `layout-browser-rendering` and `paint-browser-rendering`.
- Use only the neutral fee and timing expressions from S01. Omit personal circumstances, account names, device identifiers, secrets, private paths, product ratings, balances and tax outcomes. S10 uses the named Docker volume at line 63. Do not turn every bind mount into a Docker volume. S11 supplies ordinary annual and finance senses. No financial advice.
- Keep the technical vocabulary in its own context. S15–16 supply editing language, without making cards from errors or identifiers. S21 distinguishes upload from deploy. S26 contributes only the ordinary archive noun. S29, S31 and S32 contribute general wording about migration, conversion and intentional decisions. Exclude operational procedures, flags and configuration details. No historical pass count, environment observation or PR convention becomes a current requirement.

### Optional memory aid

Only if separately approved, set N31 `mnemonic` to `自编联想：把已经排好的书再按同一规则排一次，书架上的顺序不变。想象第二次整理前的书架就是第一次整理后的结果。` Use a fixed total order for this illustration. It is a personal analogy, with no proposed word origin. S24 line 22 supplies the term. [Wiktionary — idempotence](https://en.wiktionary.org/wiki/idempotence) supports the repeated-application principle. If approved add `助记依据：[1]` after the learning prose and reuse the same URL for pronunciation. No other etymology, formation field or mnemonic requested.

## Related entries for separate approval

Check each pair independently from the card and mnemonic decisions. None is currently declared in either direction. Declare once on the left. The exporter shows both directions and keeps this independent of prerequisites. Comparison-only IDs are setup-tech, parser-tech, log-puzzle and revision-general. The US homophone comparison uses the noun and verb entries in [Cambridge Dictionary — log](https://dictionary.cambridge.org/dictionary/english/log), accessed 2026-12-27. Keep spelling, word class and sentence context visible in review.

| Left ID, word and meaning | Right ID, word and meaning | Learning value and confusion risk |
| --- | --- | --- |
| `download-tech` · download · 下载，把远端的数据传到本地。 | `upload-tech` · upload · 上传，把本地数据传到远端。 | Follow the direction from the local device. Reversing from and to changes which side receives the file. |
| `uninstall-tech` · uninstall · 卸载，从系统中移除已安装的软件。 | `install-tech` · install · 把软件安装到设备或系统上供使用。 | One adds software and the other removes it. Switching versions can leave both installed. |
| `directory-tech` · directory · 目录，文件系统中组织文件和子目录的结构。 | `folder-tech` · folder · 文件夹，用来组织文件和子文件夹的目录。 | Recognize two common labels for a filesystem location. Some UI folders are virtual. |
| `set-up-tech` · set up · 设置或搭建，使系统或项目可以使用。 | `setup-tech` · setup · 初始化设置 | Use the two-word verb for an action and the single noun for initial configuration. Avoid writing setup as the imperative. |
| `preview-tech` · preview · 预览，在实际执行操作前查看预期结果。 | `execution-tech` · execution · 执行，实际运行程序或完成指定操作的过程。 | Preview describes intended changes. Running the operation can still fail. |
| `response-tech` · response · 响应，服务端针对请求返回的结果。 | `request-general` · request · 请求 | A client sends a request and a server returns a response. A timeout can prevent the client from receiving one. |
| `parse-tech` · parse · 解析，按语法规则识别输入的结构。 | `parser-tech` · parser · 语法分析器，根据语法规则识别输入结构的程序或模块。 | Parse names the action and parser names the component. Parsing alone does not establish that a value is acceptable. |
| `log-record-tech` · log · 记录，把事件或操作信息写入日志。 | `log-puzzle` · log · 原木；圆木。 | US /lɑːɡ/ for both. Log the request uses a verb. A log of wood is a noun. Listen for the surrounding words. |
| `revise-communication` · revise · 修订，重新检查并修改已有内容。 | `revision-general` · revision · 修订 | Revise names the action and revision can name the change. The Git sense of a revision is separate. |

## Existing citation gaps

All new anchors resolve in Sources-Draft. The following 20 existing card citations across 13 distinct paths lack a unique parent and filename match in the current server docs checkout. The bare AGENTS filename is ambiguous. Other paths could refer to prior revisions or material outside that checkout. Keep them as written. No name substitution or history claim is proposed.

| Original citation path | Existing IDs |
| --- | --- |
| `AGENTS.md` | `concise-general` |
| `Interviews/AprilSkill.md` | `tree-shaking-build` |
| `Prompt/20261104-lexforge.md` | `profile-ui` |
| `Prompt/20261203-lexforge-collect.md` | `read-aloud-general`, `compatible-equipment`, `request-general`, `mismatch-general`, `batch-general` |
| `Prompt/20261205-lexforge-collect.md` | `proofread-general`, `log-puzzle` |
| `game-zelda-num/20261212-lexforge-collect.md` | `at-a-time-general` |
| `lexforge/20261208-lexforge-collect.md` | `permanent-general`, `conversion-general` |
| `react/react-37721.md` | `preserve-tech`, `setup-tech` |
| `react/react-37953.md` | `consistent-tech` |
| `react/react-d-compiler.md` | `legacy-tech` |
| `reports/typescript-20261029.md` | `workaround-tech` |
| `schedulers/daily-1am-issue-investigation.md` | `imperative-general` |
| `typescript/typescript-64952.md` | `revision-general` |

## Implementation after approval

1. Refresh Git status, source lines, language and sense matches, IDs and target paths. Snapshot existing YAML bytes, media hashes and the previous export outside the repo. Preserve unrelated tracked and untracked work. Follow the [entry workflow](ADD_VOCABULARY_DURING_WORK.md) and [maintenance guidance](MAINTENANCE.prompt.md#add-vocabulary).
2. Create only approved cards, with the approved prerequisites. Apply only separately approved associations and memory aid. Leave all existing card data, learning metadata, IPA, shared audio and media unchanged. No audio generation, dependency changes, schema changes or tool changes. Inspect untracked files for valid UTF-8, two-space indentation, trailing whitespace and final newlines separately.
3. Only after implementation run the following from the repository root. The build owns the export.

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

4. Compare the new total against the refreshed baseline. Inspect repeated-word and TTS warnings. Verify every affected stable ID and 19-column TSV row including English examples, Chinese Notes, numbered references, the 32 complete readings and seven empty Pronunciation fields with first-line hints. Check prerequisite ranks and direct reciprocal relationships against approved edges. Compare all old YAML and media hashes. Report discrepancies. Leave Git staging, publishing and live Anki operations to separate requests.

## Implementation results

Rechecked 101 source occurrences across 32 documents. Added 39 English cards and reused 47 entries unchanged. The collection grew from 3,411 to 3,450 entries. The only new duplicate warning concerns the verb log (record an event) and the noun log (a piece of wood). Both senses remain distinct and link to each other. The existing citation gaps above remain unresolved.

Tests, vet, validation, both builds and the Git whitespace check passed. Both exports had SHA-256 `f40b78511348f8a96d46a0179bbfc2a50e415d6f717fc6c2c59e38e2f08152c5`. Checked the new files separately and verified the 19-column rows, 32 full readings, seven Notes hints with blank Pronunciation, examples, references, mnemonic, prerequisite ranks and reciprocal links. Only StudyOrder and RelatedWords changed on existing export rows. All prior entry and media hashes matched. No recordings were generated and live Anki was untouched.
