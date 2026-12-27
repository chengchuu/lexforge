# English interview vocabulary · December 27, 2026

**Implemented on 2026-12-27 after full approval.** Added 37 entries, updated Notes on bridge-tech, and applied five prerequisites and six relationships. Corrected the draft Tags column, which repeated priority numbers. The active-use table now matches the topic and grammar tags in YAML. Priorities remain unchanged.

Go tests, vet, validation and git diff --check passed. Both builds produced identical 3,362-row exports. Checked all 19 columns against the 3,325-entry baseline, both directions of each relationship, all five prerequisite ranks, all new files and all 4,007 existing media hashes. Seven additional repeated-word warnings matched the distinct senses below. No audio generation, Anki import or live playback test was performed.

## Original scope

The English examples are new practice sentences. The initial request authorized only a plan. The subsequent approval covered this import. They make no claims about the interviewee’s employment, performance or current intentions. No additional path was supplied. Audio defaults to no, including after content approval.

## Source and coverage

Read the entire directory `/Users/mazey/Web/web/server/docs/Archive/interview`. Its only file, `interview-20260606.md`, is a June 2026 interview preparation document in Chinese with some English headings and technical terms. All 309 lines were readable. No file was excluded. The title mentions games, but the document concerns work in game publishing and travel. It contains no Tears of the Kingdom gameplay.

The candidate tables select 75 distinct source lines with 99 line-to-target mappings. Multiple lines may support one card. A line such as L142 supports two cards. The review identifies 56 unique targets against 3,325 current entries, including the uncommitted tech batch. There are 37 new entries, 18 unchanged reuses and one Notes update among 19 reused IDs. The resulting collection has 3,362 entries. No extra component-only cards. Three optional comparison endpoints outside the 56 do not affect the count.

| Lines   | Source section                  | Review decision                                                            |
| :------ | :------------------------------ | :------------------------------------------------------------------------- |
| 1–12    | Title and contents              | Use the self-introduction heading once. Skip repeated navigation.          |
| 13–38   | Career summary                  | Translate responsibilities, cross-platform work and reuse. Omit names.     |
| 39–67   | Project narrative               | Separate the deadline, effort, launch and intended retention. Omit counts. |
| 68–93   | Role alignment and changes      | Expand JD cautiously. Keep neutral alternatives for job changes.           |
| 94–131  | Pressure, SDK and collaboration | Retain trade-offs and team boundaries. Omit personal judgments.            |
| 132–169 | Web and app integration         | Distinguish the view, the bridge and the interface.                        |
| 170–194 | AI workflow                     | Use prompt structure and accessibility. Treat views on AI as opinions.     |
| 195–221 | Outcomes and strengths          | Contrast conversion with retention. Avoid causal claims.                   |
| 222–266 | Compensation and career plans   | Practice salary questions, flexibility and fit without disclosing pay.     |
| 267–309 | Reasons for moving              | Group repeated motivations under career, fit and build on.                 |

**Evidence key.** A means the English form occurs in the document, allowing capitalization and heading normalization. E expands an abbreviation from context. T is an editorial English rendering of Chinese, including the proposed collocations. In each row the source cue occurs on at least one listed line. Other lines provide context. L numbers are for review only.

## New cards

Each N row proposes one new `entries/<stable-id>.yml` with `language: en`. Use `added_on: "2026-12-27"` if added that day, otherwise quote the actual first inclusion date. P is learning_priority. For each new entry, use the English word exactly as shown. Omit unlisted optional fields.

| ID   | Stable ID                    | Word            | Meaning                                                        | P    | Evidence                | Source cue        |
| :--- | :--------------------------- | :-------------- | :------------------------------------------------------------- | :--- | :---------------------- | :---------------- |
| N01  | `introduction-communication` | introduction    | 自我介绍，简短说明自己的身份和背景。                           | 1    | A L1, L12               | Self Introduction |
| N02  | `job-description-career`     | job description | 职位描述，说明一个岗位的职责和要求的文字。                     | 1    | E L68, L70              | JD Alignment      |
| N03  | `alignment-career`           | alignment       | 契合，经验、目标或方向彼此一致的程度。                         | 2    | A L68, L70              | Alignment         |
| N04  | `campaign-marketing`         | campaign        | 为实现特定目标而组织的一系列推广活动。                         | 1    | T L43, L59, L209        | 预约裂变活动      |
| N05  | `launch-product`             | launch          | 推出产品或服务，使其首次面向用户开放。                         | 1    | T L46, L62              | 上线              |
| N06  | `alliance-general`           | alliance        | 联盟，为了共同目标而合作的团体或组织。                         | 2    | T L42, L43              | 联盟              |
| N07  | `deadline-workflow`          | deadline        | 截止时间，必须完成或交付工作的最晚时间。                       | 1    | T L46, L58              | 按时交付          |
| N08  | `workload-career`            | workload        | 工作量，个人或团队在一定时间内需要完成的工作总量。             | 1    | T L47, L289             | 工作量            |
| N09  | `multilingual-general`       | multilingual    | 使用或支持多种语言的。                                         | 2    | T L24                   | 多语言社区        |
| N10  | `cross-platform-tech`        | cross-platform  | 跨平台的，能在多种系统或运行环境中使用的。                     | 2    | T L35, L47, L56         | 跨端              |
| N11  | `reusable-tech`              | reusable        | 可复用的，能在其他场景再次使用的。                             | 1    | T L37, L60, L217        | 可复用            |
| N12  | `sdk-tech`                   | SDK             | 软件开发工具包，提供接入某个平台或功能所需的工具、库或示例等。 | 2    | A L27, L113, L115, L164 | SDK               |
| N13  | `url-scheme-web`             | URL scheme      | URL 中开头冒号前的部分，用来标明地址的解释方式。               | 2    | A L137                  | URL Scheme        |
| N14  | `webview-mobile`             | WebView         | 嵌入应用、用于加载和显示网页的组件。                           | 2    | A L138                  | WebView           |
| N15  | `infrastructure-tech`        | infrastructure  | 基础设施，为多个项目提供运行或开发支持的底层系统与服务。       | 2    | T L167                  | 基础设施          |
| N16  | `accessibility-web`          | accessibility   | 无障碍性，让有不同能力和使用需求的人也能使用产品的程度。       | 2    | T L184                  | 可访问性          |
| N17  | `boilerplate-programming`    | boilerplate     | 样板代码，能在多处套用、只需少量改动的固定代码。               | 2    | T L191                  | 样板代码          |
| N18  | `metric-product`             | metric          | 指标，用来衡量表现或结果的量化标准。                           | 1    | T L198, L211            | 指标              |
| N19  | `conversion-rate-product`    | conversion rate | 转化率，统计范围内完成目标行为的用户占符合统计条件用户的比例。 | 2    | T L199, L200, L211      | 转化率            |
| N20  | `retention-product`          | retention       | 用户留存，已有用户在一段时间后仍继续使用产品的情况。           | 2    | T L42, L199, L211       | 留存              |
| N21  | `hypothesis-general`         | hypothesis      | 假设，能用观察或实验检验的暂定解释或预测。                     | 2    | T L203                  | 假设              |
| N22  | `salary-career`              | salary          | 薪资，雇主定期支付的固定工作报酬。                             | 1    | A L223, L225, L227      | Salary            |
| N23  | `expectation-general`        | expectation     | 预期，对可能发生的事情或应达到的水平的看法。                   | 1    | A L223, L229            | Expectation       |
| N24  | `compensation-career`        | compensation    | 薪酬，雇员因工作获得的报酬，可包括基本工资和奖金等。           | 2    | T L229, L230            | 薪酬              |
| N25  | `flexible-general`           | flexible        | 灵活的，愿意根据具体情况调整的。                               | 1    | T L229, L235            | 有一定弹性        |
| N26  | `career-general`             | career          | 职业生涯，一个人在工作中长期积累和发展的历程。                 | 1    | T L76, L282             | 职业方向          |
| N27  | `fit-career`                 | fit             | 匹配程度，某人或某事物与具体需要相适合的程度。                 | 1    | T L79, L270             | 匹配度            |
| N28  | `job-hopping-career`         | job hopping     | 频繁跳槽，短期内多次更换工作的行为。                           | 2    | T L85, L87              | 频繁换工作        |
| N29  | `on-time-general`            | on time         | 准时，按照预定时间或计划完成。                                 | 1    | T L58                   | 按时交付          |
| N30  | `in-advance-general`         | in advance      | 提前，在某个预定时间或事件之前。                               | 1    | T L127                  | 提前定义接口      |
| N31  | `from-scratch-general`       | from scratch    | 从头开始，没有直接沿用现成的成果。                             | 2    | T L65                   | 从 0 到 1         |
| N32  | `build-on-general`           | build on        | 以已有成果或经验为基础继续发展。                               | 1    | T L219, L276            | 持续发展          |
| N33  | `under-pressure-general`     | under pressure  | 承受压力，在时间紧张或要求很高的情况下。                       | 1    | T L97, L264             | 高压周期          |
| N34  | `platform-tech`              | platform        | 技术平台，为应用提供运行环境或一组共用能力的系统。             | 2    | T L116, L119, L164      | 平台              |
| N35  | `interface-integration`      | interface       | 软件系统之间约定的交互方式，包括可调用的操作和传递的数据。     | 2    | T L116, L127            | 接口              |
| N36  | `ai-tech`                    | AI              | 人工智能，利用计算机系统执行通常需要人类智能的任务的技术。     | 1    | A L171, L188            | AI                |
| N37  | `responsibility-career`      | responsibility  | 职责，某人需要承担并对结果负责的工作。                         | 1    | T L49, L128             | 职责              |

## Active use

| ID  | Part of speech       | Tags                             | Example                                                                     |
| :-- | :------------------- | :------------------------------- | :-------------------------------------------------------------------------- |
| N01 | noun                 | communication, interview, noun   | I kept my introduction short and focused on one project.                    |
| N02 | noun phrase          | communication, interview, phrase | The job description mentions experience with mobile apps.                   |
| N03 | noun                 | communication, interview, noun   | There is a clear alignment between my experience and the needs of the team. |
| N04 | noun                 | general, noun                    | We ran a campaign to encourage players to sign up early.                    |
| N05 | verb                 | tech, verb                       | We launched the campaign before the game went live.                         |
| N06 | noun                 | general, noun                    | Players could form an alliance before the game launched.                    |
| N07 | noun                 | general, noun                    | We reduced the scope to meet the deadline.                                  |
| N08 | noun                 | general, noun                    | Sharing components reduced the team's workload.                             |
| N09 | adjective            | general, adjective               | We built a multilingual community site.                                     |
| N10 | adjective            | tech, frontend, adjective        | We chose a cross-platform framework for the project.                        |
| N11 | adjective            | tech, adjective                  | We turned the login flow into a reusable module.                            |
| N12 | noun                 | tech, programming, noun          | The SDK gives each game a common way to handle payments.                    |
| N13 | noun phrase          | tech, frontend, phrase           | The app uses a custom URL scheme to open the settings screen.               |
| N14 | noun                 | tech, frontend, noun             | The app opens the help page in a WebView.                                   |
| N15 | noun                 | tech, noun                       | The team maintains shared testing infrastructure.                           |
| N16 | noun                 | tech, frontend, noun             | We tested the form for keyboard accessibility.                              |
| N17 | noun                 | tech, programming, noun          | The generator handles most of the boilerplate.                              |
| N18 | noun                 | general, noun                    | Which metric tells us whether the campaign worked?                          |
| N19 | noun phrase          | general, phrase                  | We measured the conversion rate among first-time visitors.                  |
| N20 | noun                 | general, noun                    | We tracked player retention for a month after launch.                       |
| N21 | noun                 | general, noun                    | We tested the hypothesis that faster pages would increase sign-ups.         |
| N22 | noun                 | communication, interview, noun   | Could you share the salary range for this role?                             |
| N23 | noun                 | communication, interview, noun   | What are your salary expectations?                                          |
| N24 | noun                 | communication, interview, noun   | Does the total compensation include a performance bonus?                    |
| N25 | adjective            | general, adjective               | I'm flexible about the start date.                                          |
| N26 | noun                 | general, noun                    | I started my career in web development.                                     |
| N27 | noun                 | communication, interview, noun   | This role is a good fit for my skills.                                      |
| N28 | noun phrase          | communication, interview, phrase | The interviewer asked about job hopping early in my career.                 |
| N29 | adverbial phrase     | general, phrase                  | We delivered the first version on time.                                     |
| N30 | adverbial phrase     | general, phrase                  | We agreed on the interface in advance.                                      |
| N31 | adverbial phrase     | general, phrase                  | We built the first version from scratch.                                    |
| N32 | phrasal verb         | communication, interview, phrase | I'd like to build on my experience in game publishing.                      |
| N33 | prepositional phrase | communication, interview, phrase | How do you set priorities under pressure?                                   |
| N34 | noun                 | tech, programming, noun          | The SDK hides differences between platforms.                                |
| N35 | noun                 | tech, programming, noun          | We agreed on the interface before either team started coding.               |
| N36 | noun                 | tech, noun                       | Our team uses AI to draft test cases.                                       |
| N37 | noun                 | communication, interview, noun   | My main responsibility was to design the login flow.                        |

## Notes and written readings

The proposed 37 new cards include 28 complete readings. Each block is the proposed text of Notes, without YAML indentation. The heading gives the complete pronunciation field when verified. US readings use no prefix. The eight partial hints and one pending reading leave the field absent. Follow [partial pronunciation hints](PARTIAL_PRONUNCIATION_NOTES_PLAN.md#collection-scan) and [Notes references](ENTRY_SCHEMA.md#notes-references).

Lookups started with lowercase headwords and whole phrases in the collection, Oxford and Cambridge, with original spelling checked for ambiguous names. N02 has a complete dictionary reading. For N13, N19 and N28–N33 the checked entries lacked a verified transcription for the entire phrase in context. A head verb alone or a hyphenated adjective does not establish the phrase. N13 leaves scheme unresolved in its URL sense. N28 leaves hopping unresolved in the job-change sense. N14 has no verified reading for the component name. No audio or reconstructed IPA substitutes for these gaps.

### N01 · introduction · `/ˌɪntrəˈdʌkʃn/`

```text
口头发言时也可以说 Let me briefly introduce myself.

Source: interview/interview-20260606.md. Source form: Self Introduction.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · introduction noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/introduction | US, accessed 2026-12-27
```

### N02 · job description · `/ˈdʒɑːb dɪskrɪpʃn/`

```text
结合岗位契合度这一段，把 JD 理解为 job description。

Source: interview/interview-20260606.md. Source form: JD Alignment.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · job description noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/job-description | US, accessed 2026-12-27
```

### N03 · alignment · `/əˈlaɪnmənt/`

```text
面试里也可以说 My experience aligns with the role.

Source: interview/interview-20260606.md. Source form: Alignment.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · alignment noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/alignment | US, accessed 2026-12-27
```

### N04 · campaign · `/kæmˈpeɪn/`

```text
说活动的目标可以用 run a campaign to do something。

Source: interview/interview-20260606.md. 原文：预约裂变活动。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · campaign noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/campaign_1 | US, accessed 2026-12-27
```

### N05 · launch · `/lɔːntʃ/`

```text
launch a campaign 强调启动活动。go live 强调开始对外提供服务。

Source: interview/interview-20260606.md. 原文：上线。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · launch verb | https://www.oxfordlearnersdictionaries.com/us/definition/english/launch_1 | US, accessed 2026-12-27
```

### N06 · alliance · `/əˈlaɪəns/`

```text
Source: interview/interview-20260606.md. 原文：联盟。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · alliance noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/alliance | US, accessed 2026-12-27
```

### N07 · deadline · `/ˈdedlaɪn/`

```text
meet a deadline 表示按期完成。miss a deadline 表示未能按期完成。

Source: interview/interview-20260606.md. 原文：按时交付。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · deadline noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/deadline | US, accessed 2026-12-27
```

### N08 · workload · `/ˈwɝːk.loʊd/`

```text
估算所需人力时，工作量和日历上的工期要分开说明。

Source: interview/interview-20260606.md. 原文：工作量。

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary · workload noun | https://dictionary.cambridge.org/dictionary/english/workload | US, accessed 2026-12-27
```

### N09 · multilingual · `/ˌmʌltiˈlɪŋɡwəl/`

```text
Source: interview/interview-20260606.md. 原文：多语言社区。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · multilingual adjective | https://www.oxfordlearnersdictionaries.com/us/definition/english/multilingual | US, accessed 2026-12-27
```

### N10 · cross-platform · `/ˌkrɔːs ˈplætfɔːrm/`

```text
可以共享一部分实现，各端仍可能需要适配。

Source: interview/interview-20260606.md. 原文：跨端。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · cross-platform adjective | https://www.oxfordlearnersdictionaries.com/us/definition/english/cross-platform | US, accessed 2026-12-27
```

### N11 · reusable · `/ˌriːˈjuːzəbl/`

```text
说明如何复用时，可以用 turn a repeated task into a reusable module。

Source: interview/interview-20260606.md. 原文：可复用。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · reusable adjective | https://www.oxfordlearnersdictionaries.com/us/definition/english/reusable | US, accessed 2026-12-27
```

### N12 · SDK · `/ˌes.diːˈkeɪ/`

```text
全称是 software development kit。文中用支付和分享说明工具包如何封装平台差异。

Source: interview/interview-20260606.md.

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary · SDK noun | https://dictionary.cambridge.org/dictionary/english/sdk | US, accessed 2026-12-27
```

### N13 · URL scheme · Notes hint

```text
发音提示：URL /ˌjuː ɑːr ˈel/ [1]；scheme —

例如 https 是一种 scheme。只有 scheme 还不能确定要打开哪个页面。

Source: interview/interview-20260606.md. Source form: URL Scheme.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · URL noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/url | US, accessed 2026-12-27
```

### N14 · WebView · Reading pending

```text
这里指承载网页的视图。网页与原生代码怎样通信取决于具体接入方式。

Source: interview/interview-20260606.md.
```

### N15 · infrastructure · `/ˈɪnfrəstrʌktʃər/`

```text
Source: interview/interview-20260606.md. 原文：基础设施。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · infrastructure noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/infrastructure | US, accessed 2026-12-27
```

### N16 · accessibility · `/əkˌsesəˈbɪləti/`

```text
例如，只用键盘能否到达并操作提交按钮。

Source: interview/interview-20260606.md. 原文：可访问性。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · accessibility noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/accessibility | US, accessed 2026-12-27
```

### N17 · boilerplate · `/ˈbɔɪ.lɚ.pleɪt/`

```text
这里强调重复书写的固定部分。可复用模块则让调用方共享同一份实现。

Source: interview/interview-20260606.md. 原文：样板代码。

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary · boilerplate noun | https://dictionary.cambridge.org/dictionary/english/boilerplate | US, accessed 2026-12-27
```

### N18 · metric · `/ˈmetrɪk/`

```text
说明指标时交代衡量的行为和时间范围。

Source: interview/interview-20260606.md. 原文：指标。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · metric noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/metric_2 | US, accessed 2026-12-27
```

### N19 · conversion rate · Notes hint

```text
发音提示：conversion /kənˈvɝː.ʒən/ [1]；rate /reɪt/ [2]

例如，100 名访客中有 12 人预约，按访客人数计算的预约转化率就是 12%。这是演示数据。

Source: interview/interview-20260606.md. 原文：转化率。

Pronunciation source: [1] [2]

--- References ---
[1] Cambridge Dictionary · conversion noun | https://dictionary.cambridge.org/dictionary/english/conversion | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · rate noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/rate_1 | US, accessed 2026-12-27
```

### N20 · retention · `/rɪˈten.ʃən/`

```text
介绍留存时说明起始人群、观察时间和怎样才算回访。

Source: interview/interview-20260606.md. 原文：留存。

Pronunciation source: [1]

--- References ---
[1] Cambridge Dictionary · retention noun | https://dictionary.cambridge.org/dictionary/english/retention | US, accessed 2026-12-27
```

### N21 · hypothesis · `/haɪˈpɑːθəsɪs/`

```text
test a hypothesis 表示检验假设，结果也可能不支持它。

Source: interview/interview-20260606.md. 原文：假设。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · hypothesis noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/hypothesis | US, accessed 2026-12-27
```

### N22 · salary · `/ˈsæləri/`

```text
Source: interview/interview-20260606.md. Source form: Salary.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · salary noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/salary | US, accessed 2026-12-27
```

### N23 · expectation · `/ˌekspekˈteɪʃn/`

```text
标题使用单数。面试中询问薪资预期时常用复数 salary expectations。

Source: interview/interview-20260606.md. Source form: Expectation.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · expectation noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/expectation | US, accessed 2026-12-27
```

### N24 · compensation · `/ˌkɑːmpenˈseɪʃn/`

```text
比较待遇时先确认对方说的是基本工资还是总薪酬。

Source: interview/interview-20260606.md. 原文：薪酬。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · compensation noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/compensation | US, accessed 2026-12-27
```

### N25 · flexible · `/ˈfleksəbl/`

```text
谈条件时可以说 I'm flexible about the salary if the role is a good fit.

Source: interview/interview-20260606.md. 原文：有一定弹性。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · flexible adjective | https://www.oxfordlearnersdictionaries.com/us/definition/english/flexible | US, accessed 2026-12-27
```

### N26 · career · `/kəˈrɪr/`

```text
career path 指职业发展路径。单个岗位可以说 a job 或 a role。

Source: interview/interview-20260606.md. 原文：职业方向。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · career noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/career_1 | US, accessed 2026-12-27
```

### N27 · fit · `/fɪt/`

```text
a good fit for 后面可接团队、岗位或个人目标。

Source: interview/interview-20260606.md. 原文：匹配度。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · fit noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/fit_3 | US, accessed 2026-12-27
```

### N28 · job hopping · Notes hint

```text
发音提示：job /dʒɑːb/ [1]；hopping —

这个说法可能带有负面评价。中性表述可以用 I changed jobs several times.

Source: interview/interview-20260606.md. 原文：频繁换工作。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · job noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/job_1 | US, accessed 2026-12-27
```

### N29 · on time · Notes hint

```text
发音提示：on /ɑːn/ [1]；time /taɪm/ [2]

on time 强调符合计划。in time 强调赶得上做某事。

Source: interview/interview-20260606.md. 原文：按时交付。

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · on preposition | https://www.oxfordlearnersdictionaries.com/us/definition/english/on_1 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · time noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/time_1 | US, accessed 2026-12-27
```

### N30 · in advance · Notes hint

```text
发音提示：in /ɪn/ [1]；advance /ədˈvæns/ [2]

Source: interview/interview-20260606.md. 原文：提前定义接口。

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · in preposition | https://www.oxfordlearnersdictionaries.com/us/definition/english/in_1 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · advance noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/advance_1 | US, accessed 2026-12-27
```

### N31 · from scratch · Notes hint

```text
发音提示：from /frəm/ [1]；scratch /skrætʃ/ [2]

这句练习强调从头搭建。原材料没有说明每一部分都自行开发。

Source: interview/interview-20260606.md. 原文：从 0 到 1。

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · from preposition | https://www.oxfordlearnersdictionaries.com/us/definition/english/from | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · scratch noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/scratch_2 | US, accessed 2026-12-27
```

### N32 · build on · Notes hint

```text
发音提示：build /bɪld/ [1]；on /ɑːn/ [2]

build on experience 表示在经验基础上继续发展。

Source: interview/interview-20260606.md. 原文：持续发展。

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · build verb | https://www.oxfordlearnersdictionaries.com/us/definition/english/build_1 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · on preposition | https://www.oxfordlearnersdictionaries.com/us/definition/english/on_1 | US, accessed 2026-12-27
```

### N33 · under pressure · Notes hint

```text
发音提示：under /ˈʌndər/ [1]；pressure /ˈpreʃər/ [2]

Source: interview/interview-20260606.md. 原文：高压周期。

Pronunciation source: [1] [2]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · under preposition | https://www.oxfordlearnersdictionaries.com/us/definition/english/under_1 | US, accessed 2026-12-27
[2] Oxford Advanced Learner’s Dictionary · pressure noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/pressure_1 | US, accessed 2026-12-27
```

### N34 · platform · `/ˈplætfɔːrm/`

```text
谈跨端开发时，可以说明哪些功能由平台提供，哪些由应用实现。

Source: interview/interview-20260606.md. 原文：平台。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · platform noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/platform | US, accessed 2026-12-27
```

### N35 · interface · `/ˈɪntərfeɪs/`

```text
说明接口时可以举出输入、返回值和出错时的行为。这里不限于某种语言的声明语法。

Source: interview/interview-20260606.md. 原文：接口。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · interface noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/interface_1 | US, accessed 2026-12-27
```

### N36 · AI · `/ˌeɪ ˈaɪ/`

```text
AI 是 artificial intelligence 的缩写。介绍工作流程时，可以说明哪些结果需要人工复核。

Source: interview/interview-20260606.md.

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · AI noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/ai | US, accessed 2026-12-27
```

### N37 · responsibility · `/rɪˌspɑːnsəˈbɪləti/`

```text
介绍分工时也可以说 I was responsible for designing the login flow.

Source: interview/interview-20260606.md. 原文：职责。

Pronunciation source: [1]

--- References ---
[1] Oxford Advanced Learner’s Dictionary · responsibility noun | https://www.oxfordlearnersdictionaries.com/us/definition/english/responsibility | US, accessed 2026-12-27
```

## Existing cards

Preserve every existing meaning, example, learning field, recording and pronunciation. R01, R10 and R12 are English occurrences. R08 maps a compound to its existing component. All other R rows are translations or contextual applications. No new standalone action or sentence card.

| ID   | Stable ID                                 | Word                           | Current meaning                                 | Evidence   | Cue              | Action       |
| :--- | :---------------------------------------- | :----------------------------- | :---------------------------------------------- | :--------- | :--------------- | :----------- |
| R01  | `plan-general`                            | plan                           | 计划；方案                                      | L237       | Plan             | Reuse        |
| R02  | `challenge-general`                       | challenge                      | 挑战；有难度的任务。                            | L45        | 挑战             | Reuse        |
| R03  | `constraint-general`                      | constraint                     | 约束条件。                                      | L98, L175  | 约束             | Reuse        |
| R04  | `trade-off-general`                       | trade-off                      | 权衡；取舍。                                    | L98        | 妥协             | Reuse        |
| R05  | `reuse-general`                           | reuse                          | 重复使用；再次利用                              | L66, L155  | 复用             | Reuse        |
| R06  | `test-tech`                               | test                           | 测试；用规定的检查评估软件行为或属性。          | L162       | 组件测试         | Reuse        |
| R07  | `cross-functional-collaboration-workflow` | cross-functional collaboration | 跨职能协作；围绕共同目标协调不同角色的工作。    | L125, L128 | 和客户端怎么协作 | Reuse        |
| R08  | `bridge-tech`                             | bridge                         | 桥接层                                          | L136       | JSBridge         | Update Notes |
| R09  | `event-tech`                              | event                          | 事件；程序可观察并响应的发生或通知。            | L141       | 事件             | Reuse        |
| R10  | `promise-javascript`                      | Promise                        | Promise；表示异步操作最终成功或失败结果的对象。 | L142       | Promise          | Reuse        |
| R11  | `callback-tech`                           | callback                       | 回调函数                                        | L142       | 回调             | Reuse        |
| R12  | `prompt-ai`                               | prompt                         | 提示词；向模型提供的任务要求和相关输入。        | L179       | Prompt           | Reuse        |
| R13  | `goal-general`                            | goal                           | 目标；希望通过行动达成的结果。                  | L180, L203 | 目标             | Reuse        |
| R14  | `code-generation-tech`                    | code generation                | 代码生成                                        | L174       | 代码生成         | Reuse        |
| R15  | `repetitive-survival`                     | repetitive                     | 重复的                                          | L191, L298 | 重复性           | Reuse        |
| R16  | `compatibility-tech`                      | compatibility                  | 兼容性，不同系统或版本能按要求配合使用的性质。  | L198       | 兼容性           | Reuse        |
| R17  | `validate-general`                        | validate                       | 确认是否有效，或检验是否符合规定的条件。        | L203       | 验证             | Reuse        |
| R18  | `focus-on-doing-something-communication`  | focus on doing something       | 专注于做某事。                                  | L30, L31   | 集中在           | Reuse        |
| R19  | `requirement-general`                     | requirement                    | 必须满足的条件；必要的要求。                    | L37, L181  | 需求             | Reuse        |

### R08 · bridge-tech

Replace the scalar Notes with this literal block. Retain the original source group. The reported options describe possible designs, and the archive does not establish which ones shipped.

```text
这里的 JSBridge 指网页脚本和原生代码之间的桥接层。介绍方案时可以分两个方向说清楚谁发起调用、谁接收结果。例如，网页可以通过应用注入的对象调用原生功能。

Source: reports/react-b-plan.md.

Source: interview/interview-20260606.md. Source form: JSBridge.
```

## Editorial decisions

- The 37 additions include eight English forms from the archive, one inferred expansion and 28 proposed translations. The 19 existing targets include three English occurrences, one component and 15 contextual applications. Together these give 12 source forms or components, one expansion and 43 translations. Historical headings are evidence of wording only.
- N02 interprets JD as job description because L70 discusses duties and role fit. The document never spells it out. Keep this inference visible. N12 preserves SDK and explains its standard expansion in Notes. N13 normalizes URL Scheme to URL scheme. N14 preserves WebView. Do not assume a specific operating system, bridge library or production configuration. The [Android WebView guide](https://developer.android.com/develop/ui/views/layout/webapps/webview) illustrates the embedded view and bridge distinction. It does not identify the historical implementation.
- R08 covers the bridge component of JSBridge. R09–R11 keep event dispatch, Promise objects and callback functions distinct. Put the interaction example in Notes. Do not teach Promise as another name for a callback. Avoid splitting SDK into three separate tool words or creating a new card for each possible combination of platform and feature.
- N22 and N23 teach the words in Salary Expectation. Practice the plural in the question on N23. N24 covers total pay. Keep the suggested flexibility language hypothetical. Group the repeated career questions under N26–N28 and N32. Treat “from scratch” as an English extension of the project narrative. Leave the actual degree of reuse unspecified.
- N18–N21 support a reusable interview explanation. A faster page and more completed registrations measure different outcomes. L200 is a historical observation with an unspecified performance measure. Exclude the percentage and the figures in L62 from card claims. The numerical illustration on N19 is invented and labelled. Do not infer user counts, causation, campaign success or current job preferences.
- R07 describes coordination across roles. Its existing Notes already cover responsibility and interfaces. Keep R12 for prompts and use project context as a supporting detail on that topic. The source gives no React provider example. Do not map Context to context-react. R18 is a suggested pattern for expressing the focus in L30–31.
- Omit the FQA typo, personal and company names, product identifiers, years, platform shorthand such as H5 and PC, and ambiguous labels. Do not turn motivational statements into universal claims about AI or hiring. Skip CRUD here because the source gives no operation-level discussion. No code snippets, historical etymologies, separate word-formation fields or invented mnemonics are proposed. The contrasts in N07, N08, N17 and N29 provide the memory cues.
- Expect repeated-word warnings for alignment, launch, deadline, workload, conversion rate, platform and interface. Compare the CSS, physical launch, Go operation, computing workload, exchange, physical platform and language-specific declaration senses. Preserve their IDs and audio. In particular, the existing Go deadline card demonstrates an operation timeout. N07 practices meeting a project deadline. N35 is a contract between systems, distinct from a declaration in Go or TypeScript.
- The source is an interview archive. All 56 targets are gameplay-inapplicable. There are zero new gameplay paragraphs, zero existing gameplay claims used as evidence and zero deferred gameplay decisions. Preserve all unrelated gameplay, including that on the exchange-rate comparison card.

## Introduction order

Only the dependents in this table gain `prerequisites`. Each cell names a stable ID. The build orders introductions and propagates the needed batch to earlier foundations. No card depends on mastery.

| Dependent | Direct foundation | Reason |
| :--- | :--- | :--- |
| `cross-platform-tech` | `platform-tech` | Identify what varies across systems. |
| `reusable-tech` | `reuse-general` | Connect the adjective with the action. |
| `sdk-tech` | `interface-integration` | Explain how the kit exposes common operations. |
| `conversion-rate-product` | `metric-product` | Introduce measurement before a specific ratio. |
| `retention-product` | `metric-product` | Discuss return behavior as a measurable outcome. |

The foundations are already counted as independently supported targets. No artificial split of job description, job hopping or the prepositional phrases is required. The interview tag is descriptive, with no separate deck or standalone topic export.

## Approved relationships

Each pair has a new endpoint, so neither direction is currently declared. Each pair is declared once on the left card. The exporter supplies the reverse display. These semantic comparisons have no pronunciation-error claim. Screening the collection did not establish an additional same-accent near-homophone pair worth adding. Mnemonic edits remain separate.

1. `salary-career` **salary** (固定薪资) ↔ `compensation-career` **compensation** (工作报酬，可含奖金). Clarify what a proposed amount includes. Comparing base pay with total pay can give the wrong impression.
2. `conversion-rate-product` **conversion rate** (完成目标行为的用户占比) ↔ `retention-product` **retention** (用户在一段时间后继续使用). Signing up and returning later answer different questions. The populations and observation windows may differ.
3. `conversion-rate-product` **conversion rate** (完成目标行为的用户占比) ↔ `conversion-rate-general` **conversion rate** (转换比例、兑换率). Separate user behavior from an exchange ratio. Identical spelling can obscure the denominator.
4. `workload-career` **workload** (团队或个人的工作量) ↔ `workload-tech` **workload** (程序处理的工作负载). Distinguish staff capacity from machine load. A load test alone does not measure engineering effort.
5. `alignment-career` **alignment** (经验和岗位的契合程度) ↔ `alignment-css` **alignment** (沿参考位置或轴对齐盒子). Compare alignment with a role and alignment along an axis. The layout sense cannot explain job fit.
6. `from-scratch-general` **from scratch** (从头开始) ↔ `build-on-general` **build on** (在已有基础上继续发展). Explain different starting points. A newly launched service can still reuse older components.

## Unresolved evidence

- The historical wording does not confirm the expansion of JD or the implementation of the native bridge. The candidate text preserves those limits. N14 remains without IPA. The 37 new cards have 28 complete US readings, eight sourced component hints and one gap.
- Only the interview file was supplied. Older local references are outside this directory and unverified here. Preserve `reports/react-b-plan.md` on R08. Other affected historical paths include `Interviews/AprilSkill.md` on R07 and R10, `go101/go101-321.md` on R11, `react/react-37995.md` on R14, `archives/typescript-20261114.md` on R16, `game-zelda-sources/20261214-lexforge-collect.md` on R02 and earlier Prompt collections on R03, R04, R15 and R18. R05 cites a supplied list. No missing or ambiguous path among the new source lines.
- Approval covered N01–N37, the R08 edit and all six relationship numbers. No recording is proposed. The unfilled audio flag means no even after import approval.

## Implementation and verification procedure

The original procedure is retained for reference.

1. Read [AGENTS](../AGENTS.md), [README](../README.md), [schema](ENTRY_SCHEMA.md), [learning order](LEARNING_ORDER.md) and [maintenance workflow](MAINTENANCE.prompt.md). Recheck the directory and all IDs against the current working tree. Record Git status, original entry bytes and media hashes. Include the existing tech batch in the baseline. Preserve unrelated modifications.
2. Run the documented build before editing and copy the TSV to a scratch directory. Apply the approved subset only. Preserve stable IDs, source wording, older dates, recordings and unrelated relationships. Check all new and reused IDs by meaning. Run the following from the repository root after editing.

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
scratch=$(mktemp -d)
cp dist/vocabulary.tsv "$scratch/first.tsv"
go run scripts/build/main.go
cmp "$scratch/first.tsv" dist/vocabulary.tsv
git diff --check
```

3. Check untracked files separately for trailing whitespace, conflicts, YAML syntax and filename collisions. Review repeated-word and TTS warnings. Compare the two exports byte for byte and compare the final 19-column rows against the pre-edit baseline by ID. Verify every approved definition, English Example and citation. Hints must appear first in Notes with empty Pronunciation. Check Example TTS isolation, link targets, escaping, prerequisite ranks and reciprocal RelatedWords for approved pairs only.
4. Allow derived StudyOrder changes throughout. Existing source edits are confined to R08 Notes if approved. Confirm all other original YAML bytes and all media hashes match. Do not edit dist manually, install tools, stage, commit, push or touch Anki. Report any gaps separately from live device tests.
