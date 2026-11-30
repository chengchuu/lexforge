# 全库 Example 复用审阅计划

状态为已批准并实施。规划时扫描了全库 1,968 条词条。本轮按场景改写了 47 条 Example，分为 6 组，编号 EX01–EX47。

## 扫描范围与筛选

| 词条语言 | 总数 | 有 Example | 暂无 Example | 本轮拟改 |
| --- | ---: | ---: | ---: | ---: |
| 英语 | 1,720 | 1,312 | 408 | 37 |
| 日语 | 248 | 248 | 0 | 10 |
| 合计 | 1,968 | 1,560 | 408 | 47 |

以 YAML 的稳定 ID、Word、Meaning、Context、Example、词性和标签为基线。筛查对每个非空 Example 查找同语言的其他词条。英文使用词边界匹配，日文将两个及以上字符的词面作为检索线索。另按语言、规范化空白和大小写筛查原句重复。现有 408 条空 Example 另计，填补空缺不在本批范围内。

| 词条语言 | 匹配到其他词条的例句 | 本轮词面规则未匹配 |
| --- | ---: | ---: |
| 英语 | 1,035 | 277 |
| 日语 | 124 | 124 |

共发现 11 组重复例句，涉及 22 条词条。词面命中可能是同形异义，未命中也可能已有词形变化或活用。筛查覆盖全库，本轮逐项核对的是表中的 47 条改写及其复用词。保留适合多个学习角度的共同例句。

现有英文例句按标签归入互斥的初筛范围。优先归入《王国之泪》、金融和技术，再按日常、食物及其他标签归档。拟改句按实际场景分组，例如被标为技术的工作用语可进入 AI 会话组。

| 英文初筛范围 | 有 Example |
| --- | ---: |
| 《王国之泪》 | 329 |
| 金融 | 76 |
| 技术 | 742 |
| 日常 | 69 |
| 食物 | 31 |
| 其他 | 65 |

优先保留能清楚展示当前义项的句子。只有新句能补足语境、给出常见搭配或提高复习价值时才提议改写。复用同语言、同义项的词，可用自然的复数和活用。读起来要适合例句朗读。稳定 ID 只用于审阅定位。

## 保留示例

- *I can afford the tunic now.* 已自然展示 afford 和 tunic 的搭配场景。[afford](../entries/afford-general.yml) · [tunic](../entries/tunic-clothing.yml)
- *The portfolio includes stocks and ETFs.* 已自然复用 portfolio、stock 和 ETF 的金融场景。[stock](../entries/stock-finance.yml) · [portfolio](../entries/portfolio-finance.yml) · [ETF](../entries/exchange-traded-fund-finance.yml)
- 「あの方はどなたですか。」用礼貌语体把「方」和「どなた」放进同一句，适合保留。[あの方](../entries/ano-kata.yml) · [どなた](../entries/donata.yml)

## 待批准的改写

各组可以分别批准，也可只批准指定编号。拟改句都是学习用例。示例中的虚构情境、运行结果和财务数据表达不代表实际项目状态或真实市场事件。

### 代码审阅与测试

EX01–EX10，共 10 条。

| 编号 | 词条 | 当前义项 | 现有 Example | 拟改 Example | 复用词与稳定 ID | 修改理由 |
| --- | --- | --- | --- | --- | --- | --- |
| EX01 | [investigate](../entries/investigate-tech.yml) | 调查；研究问题 | Investigate the issue before proposing a patch. | Use the fixture to investigate the regression. | fixture [`fixture-tech`](../entries/fixture-tech.yml)、regression [`regression-tech`](../entries/regression-tech.yml) | 把泛指的问题改成可用测试样例调查的回归。 |
| EX02 | [test](../entries/test-tech.yml) | 测试；用规定的检查评估软件行为或属性。 | Run the test before changing the implementation. | Run the regression tests before you commit the patch. | regression test [`regression-test-tech`](../entries/regression-test-tech.yml)、commit [`commit-git`](../entries/commit-git.yml)、patch [`patch-tech`](../entries/patch-tech.yml) | 将测试放进提交补丁的常用流程，test 用词形 tests。 |
| EX03 | [assertion](../entries/assertion-testing.yml) | 测试断言 | Keep the existing assertions when adding the new case. | Keep the assertion that checks the empty case in the fixture. | fixture [`fixture-tech`](../entries/fixture-tech.yml) | 指出断言检查的对象。 |
| EX04 | [ready for review](../entries/ready-for-review-workflow.yml) | 已准备好供审查 | The fix is ready for review after validation passes. | The patch is ready for review once the regression tests pass. | patch [`patch-tech`](../entries/patch-tech.yml)、regression test [`regression-test-tech`](../entries/regression-test-tech.yml) | 用清晰的审阅条件替换笼统的 validation。 |
| EX05 | [branch](../entries/branch-git.yml) | 分支；用于独立推进一条开发历史的引用。 | Create a branch for the fix. | Create a branch for the regression fix. | regression [`regression-tech`](../entries/regression-tech.yml) | 说明为什么开分支，保留 create a branch 的搭配。 |
| EX06 | [merge](../entries/merge-git.yml) | 合并；把不同开发历史的改动整合到一起。 | Merge the branch after review. | Merge the branch after the regression tests pass. | branch [`branch-git`](../entries/branch-git.yml)、regression test [`regression-test-tech`](../entries/regression-test-tech.yml) | 保留 branch 并补出合并的具体条件。 |
| EX07 | [observed result](../entries/observed-result-workflow.yml) | 实际观察结果 | Record each observed result with the command that produced it. | Compare the observed result with the expected behavior before you report a regression. | expected behavior [`expected-behavior-workflow`](../entries/expected-behavior-workflow.yml)、regression [`regression-tech`](../entries/regression-tech.yml) | 用实测和预期的对照体现 observed。 |
| EX08 | [fixture](../entries/fixture-tech.yml) | 测试或演示样例 | The fixture reproduces the failure with a nested catch handler. | Use this fixture to reproduce the crash in a regression test. | regression test [`regression-test-tech`](../entries/regression-test-tech.yml)、reproduce [`reproduce-tech`](../entries/reproduce-tech.yml) | 交代样例如何被用来复现并建立回归测试。 |
| EX09 | [subtest](../entries/subtest-go.yml) | 子测试，在一个测试内用 Run 组织的具名测试 | Run a subtest for each input. | Run a subtest for each row in the table-driven test. | table-driven test [`table-driven-test-go`](../entries/table-driven-test-go.yml) | 明确子测试对应同一个表驱动测试里的每行。 |
| EX10 | [recap](../entries/recap-workflow.yml) | 回顾；对前文要点的简要概述，或概述这些要点。 | Recap the decisions before starting the next task. | Recap the review feedback before you revise the patch. | patch [`patch-tech`](../entries/patch-tech.yml) | 给 recap 一个实际要概括的对象。 |

### AI 会话与工具调用

EX11–EX15，共 5 条。

| 编号 | 词条 | 当前义项 | 现有 Example | 拟改 Example | 复用词与稳定 ID | 修改理由 |
| --- | --- | --- | --- | --- | --- | --- |
| EX11 | [handoff](../entries/handoff-workflow.yml) | 交接 | Reserve time for validation and handoff. | Include the test results in the handoff so the next person can reproduce the failure. | test [`test-tech`](../entries/test-tech.yml)、reproduce [`reproduce-tech`](../entries/reproduce-tech.yml) | 把交接的内容和用途说清楚。 |
| EX12 | [session](../entries/session-tech.yml) | 会话；可继续交互并保存相关对话历史的一次交流过程。 | Resume the previous session. | Resume the session to see whether the patch is ready for review. | resume [`resume-workflow`](../entries/resume-workflow.yml)、patch [`patch-tech`](../entries/patch-tech.yml)、ready for review [`ready-for-review-workflow`](../entries/ready-for-review-workflow.yml) | 保留恢复会话的情境，说明为什么回来查看。 |
| EX13 | [approval](../entries/approval-workflow.yml) | 批准；对某项提议或操作给予同意。 | The command is waiting for your approval. | The tool call needs your approval before it can run. | tool call [`tool-call-ai`](../entries/tool-call-ai.yml) | 把批准明确关联到准备运行的工具调用。 |
| EX14 | [tool result](../entries/tool-result-ai.yml) | 工具结果；工具执行后返回给调用方的内容或错误信息。 | The tool result contains an error message. | The tool result shows that the regression test failed. | regression test [`regression-test-tech`](../entries/regression-test-tech.yml) | 把泛指的错误消息换成可理解的测试结果。 |
| EX15 | [subagent](../entries/subagent-ai.yml) | 子智能体；受委派处理部分任务并返回结果的智能体。 | Ask the subagent to review one module. | Ask a subagent to inspect the fixture while you review the patch. | inspect [`inspect-tech`](../entries/inspect-tech.yml)、fixture [`fixture-tech`](../entries/fixture-tech.yml)、patch [`patch-tech`](../entries/patch-tech.yml) | 体现可分派给子代理的实际子任务。 |

### 前端与服务配置

EX16–EX21，共 6 条。

| 编号 | 词条 | 当前义项 | 现有 Example | 拟改 Example | 复用词与稳定 ID | 修改理由 |
| --- | --- | --- | --- | --- | --- | --- |
| EX16 | [event handler](../entries/event-handler-react.yml) | 事件处理函数，在相应事件发生时运行的函数 | The event handler runs when the user clicks the button. | The event handler updates the component when the user clicks the button. | component [`component-react`](../entries/component-react.yml) | 保留按钮点击场景，补出事件处理函数触发的界面更新。 |
| EX17 | [fallback UI](../entries/fallback-ui-react.yml) | 后备界面，内容暂不可用时显示的替代内容 | The fallback UI shows a loading indicator while the content is pending. | Show a fallback UI while the search results component is still loading. | component [`component-react`](../entries/component-react.yml) | 明确出现后备界面的等待情境。 |
| EX18 | [props](../entries/props-react.yml) | 组件属性，父组件传给子组件的输入 | Pass the label through props. | Pass the selected item to the child component through props. | component [`component-react`](../entries/component-react.yml) | 说明组件属性传给谁，也明确了输入内容。 |
| EX19 | [error log](../entries/error-log-nginx.yml) | 错误日志；按日志级别记录处理请求或运行服务时发生的事件。 | The error log shows the file path NGINX tried to open. | Check the error log if the reverse proxy cannot reach the backend server. | reverse proxy [`reverse-proxy-nginx`](../entries/reverse-proxy-nginx.yml)、backend server [`backend-server-nginx`](../entries/backend-server-nginx.yml) | 把检查错误日志放进一个具体的排障场景。 |
| EX20 | [build cache](../entries/build-cache-docker.yml) | 构建缓存；复用未失效的镜像构建结果以减少重复工作。 | The second build reused the cached result of the run step. | If you change the base image, check which steps still benefit from the build cache. | base image [`base-image-docker`](../entries/base-image-docker.yml) | 说明检查构建缓存的触发情境，避免假定某步一定命中。 |
| EX21 | [bind mount](../entries/bind-mount-docker.yml) | 绑定挂载；把宿主机中的具体文件或目录接入容器。 | A bind mount lets the container read files from the host. | Use a bind mount to share a directory from the host with the container. | host [`host-docker`](../entries/host-docker.yml)、container [`container-docker`](../entries/container-docker.yml) | 用一个目录说明绑定挂载的两端。 |

### 金融与账户

EX22–EX29，共 8 条。

| 编号 | 词条 | 当前义项 | 现有 Example | 拟改 Example | 复用词与稳定 ID | 修改理由 |
| --- | --- | --- | --- | --- | --- | --- |
| EX22 | [loss](../entries/loss-finance.yml) | 亏损；成本超过所得或资产价值减少造成的损失。 | The position shows a loss. | The trade ended in a loss even though the position had been profitable earlier. | trade [`trade-finance`](../entries/trade-finance.yml)、position [`position-finance`](../entries/position-finance.yml) | 用结束交易时的亏损和此前浮盈区分两个时点。 |
| EX23 | [profit](../entries/profit-finance.yml) | 利润；收入或交易所得超过相关成本的部分。 | The trade produced a profit. | The trade still made a profit after fees. | trade [`trade-finance`](../entries/trade-finance.yml) | 用 after fees 体现成本扣除后仍有利润。 |
| EX24 | [order](../entries/order-finance.yml) | 委托单；提交给交易系统的买卖指令。 | An order may remain unfilled. | The order to sell the position was still unfilled at the end of the day. | position [`position-finance`](../entries/position-finance.yml)、sell [`sell-general`](../entries/sell-general.yml) | 把委托用途和状态放入同一句。 |
| EX25 | [revenue](../entries/revenue-finance.yml) | 营业收入；公司销售商品或提供服务取得的收入。 | Revenue increased from the previous year. | Revenue increased this fiscal year, but net income fell. | fiscal year [`fiscal-year-finance`](../entries/fiscal-year-finance.yml)、net income [`net-income-finance`](../entries/net-income-finance.yml) | 说明营业收入和净利润可以朝不同方向变化。 |
| EX26 | [dividend](../entries/dividend-finance.yml) | 股息；公司向股东分配的收益。 | The company announced a dividend. | Shareholders received a dividend after the company reported its earnings. | shareholder [`shareholder-finance`](../entries/shareholder-finance.yml)、earnings [`earnings-finance`](../entries/earnings-finance.yml) | 把股息和领取它的人关联起来。 |
| EX27 | [earnings per share](../entries/earnings-per-share-finance.yml) | 每股收益；将相应利润按每股口径表示的财务指标。 | The report includes earnings per share. | The company reported higher earnings per share than in the previous quarter. | quarter [`quarter-finance`](../entries/quarter-finance.yml) | 说明每股收益可以按季度比较。 |
| EX28 | [estimate](../entries/estimate-general.yml) | 估计值；在结果确定前依据可用信息作出的预测或近似数。 | The actual result differs from the estimate. | The estimate for net income was higher than the actual result. | net income [`net-income-finance`](../entries/net-income-finance.yml)、actual [`actual-general`](../entries/actual-general.yml) | 用财报数据明确估计值的对象。 |
| EX29 | [option](../entries/option-finance.yml) | 期权；给予买方按合约条件买入或卖出标的权利的合约。 | The option has a specified strike price. | The option chain lists options with different strike prices. | option chain [`option-chain-finance`](../entries/option-chain-finance.yml)、strike price [`strike-price-finance`](../entries/strike-price-finance.yml) | 用期权链说明多个合约可以有不同的行权价。 |

### 游戏、装备与生活

EX30–EX37，共 8 条。

| 编号 | 词条 | 当前义项 | 现有 Example | 拟改 Example | 复用词与稳定 ID | 修改理由 |
| --- | --- | --- | --- | --- | --- | --- |
| EX30 | [repair](../entries/repair-general.yml) | 修理；使损坏的物件恢复可用 | Can you repair this shield? | Can you repair this damaged shield? | damaged [`damaged-general`](../entries/damaged-general.yml)、shield [`shield-weapon`](../entries/shield-weapon.yml) | 增加 damaged shield 这一自然搭配，保留原有求助语气。 |
| EX31 | [stamina](../entries/stamina-general.yml) | 耐力；持续活动的体力；游戏中对应精力。 | Climbing uses stamina. | I ran out of stamina before I reached the summit. | summit [`summit-terrain`](../entries/summit-terrain.yml) | 用一次没爬到顶的经历说明体力耗尽。 |
| EX32 | [severe](../entries/severe-general.yml) | 严重的；程度很高的 | Prepare for severe cold before you leave. | Wear cold-resistant clothing if you expect severe cold in the mountains. | cold-resistant [`cold-resistant-general`](../entries/cold-resistant-general.yml) | 保留 severe cold 搭配，给出合适的应对语境。 |
| EX33 | [reaction](../entries/reaction-general.yml) | 反应；对动作或事件作出的回应 | Her first reaction was to raise her shield. | Her first reaction was to dodge the swing. | dodge [`dodge-general`](../entries/dodge-general.yml)、swing [`swing-combat`](../entries/swing-combat.yml) | 保留即时反应义，用另一种自然的战斗应对练习。 |
| EX34 | [trail](../entries/trail-path.yml) | 步道，常指山林或野外可步行的小路。 | Follow the trail to the lake. | Follow the trail along the ridge until you reach the lodge. | ridge [`ridge-terrain`](../entries/ridge-terrain.yml)、lodge [`lodge-building`](../entries/lodge-building.yml) | 用地形和目的地说明 trail 的路线义。 |
| EX35 | [headshot](../entries/headshot-combat.yml) | 头部命中；射击游戏中的爆头 | Aim carefully if you want a headshot. | Aim at the target's head to score a headshot. | aim [`aim-general`](../entries/aim-general.yml)、target [`target-combat`](../entries/target-combat.yml) | 用瞄准和命中连贯展示 headshot 的含义。 |
| EX36 | [surplus](../entries/surplus-general.yml) | 多余的；超出当前所需的 | Sell your surplus ingredients. | Sell the surplus ingredients and keep enough for one meal. | sell [`sell-general`](../entries/sell-general.yml)、ingredient [`ingredient-cooking`](../entries/ingredient-cooking.yml)、meal [`meal-cooking`](../entries/meal-cooking.yml) | 用保留所需、卖出剩余的动作体现 surplus。 |
| EX37 | [cable](../entries/cable-hardware.yml) | 线缆；用于传输信号或电力的线 | Check both ends of the cable. | Check both ends of the cable if the monitor shows no picture. | monitor [`monitor-hardware`](../entries/monitor-hardware.yml) | 给检查线缆两端增加明确的使用场景。 |

### 日语日常、电话与句型

EX38–EX47，共 10 条。

| 编号 | 词条 | 当前义项 | 现有 Example | 拟改 Example | 复用词与稳定 ID | 修改理由 |
| --- | --- | --- | --- | --- | --- | --- |
| EX38 | [誰](../entries/dare.yml) | 谁 | あの人は誰ですか。 | あの人は誰ですか。大学の先生ですか。 | あの人 [`ano-hito`](../entries/ano-hito.yml)、大学 [`daigaku`](../entries/daigaku.yml)、先生 [`sensei`](../entries/sensei.yml) | 保留询问身份，补一句自然的猜测。 |
| EX39 | [～たい](../entries/tai-grammar.yml) | 想做…… | 日本語を話したいです。 | 先生と英語で話したいです。 | 先生 [`sensei`](../entries/sensei.yml)、英語 [`eigo`](../entries/eigo.yml)、話す [`hanasu`](../entries/hanasu.yml) | 用想和老师用英语交谈的愿望练习 話す 接 たい。 |
| EX40 | [話せません](../entries/hanasemasen.yml) | 不会说；不能说 | まだ日本語はうまく話せません。 | 英語は話せますが、日本語はまだ話せません。 | 英語 [`eigo`](../entries/eigo.yml)、日本語 [`nihongo`](../entries/nihongo.yml) | 用会说与还不会说的对照体现可能形的否定。 |
| EX41 | [探す](../entries/sagasu.yml) | 寻找 | 鍵を探しています。 | 先生の電話番号を探しています。 | 先生 [`sensei`](../entries/sensei.yml)、電話番号 [`denwa-bangou`](../entries/denwa-bangou.yml) | 用正在找联系方式来体现 探す 的主动寻找义。 |
| EX42 | [呼ぶ](../entries/yobu.yml) | 呼唤；叫喊；叫某人的名字。 | 先生が私の名前を呼びました。 | 看護師が待合室で私の名前を呼びました。 | 看護師 [`kangoshi`](../entries/kangoshi.yml)、名前 [`namae`](../entries/namae.yml) | 让呼叫名字落在常见的就诊场景。 |
| EX43 | [電話](../entries/denwa.yml) | 电话 | あとで電話します。 | 病院からの電話に出られませんでした。 | 病院 [`byouin`](../entries/byouin.yml) | 用未接到医院电话的场景练习 電話に出る。 |
| EX44 | [～にかわって](../entries/ni-kawatte-grammar.yml) | 代替……；代表…… | 母にかわって、私が電話します。 | 先生にかわって、私が学生の質問に答えます。 | 先生 [`sensei`](../entries/sensei.yml)、私 [`watashi`](../entries/watashi.yml)、学生 [`gakusei`](../entries/gakusei.yml) | 用代替老师回答学生问题体现代理义。 |
| EX45 | [アニメ](../entries/anime.yml) | 动画 | 週末にアニメを見ます。 | 食堂で友達と好きなアニメについて話しました。 | 食堂 [`shokudou`](../entries/shokudou.yml)、話す [`hanasu`](../entries/hanasu.yml) | 用日常谈话代替单独观看，也练习 話す 的过去形。 |
| EX46 | [～だけ](../entries/dake-grammar.yml) | 只是……；仅仅…… | 一つだけください。 | フィッシュバーガーを一つだけください。 | フィッシュバーガー [`fisshu-baagaa`](../entries/fisshu-baagaa.yml)、一つ [`hitotsu`](../entries/hitotsu.yml) | 用自然点餐场景体现限定数量。 |
| EX47 | [間違える](../entries/machigaeru.yml) | 弄错；搞错 | 電話番号を間違えました。 | すみません、電話番号を間違えました。 | すみません [`sumimasen`](../entries/sumimasen.yml)、電話番号 [`denwa-bangou`](../entries/denwa-bangou.yml) | 复用礼貌开头和电话号码，体现说话人承认拨错号码。 |

## 后续审阅与实施

本轮有 1,513 条非空例句未提议改动，其中也包括尚未逐句人工复核的条目。后续可从各场景继续提取更能体现词义的候选，优先看过于笼统的句子和会引起义项混淆的重复例句。每轮规模由实际可改进的内容决定。

获批后重新核对 Git 状态、稳定 ID 与原句，记录原始 YAML、导出和媒体哈希。逐条应用批准的 Example。保留 Meaning、Context、Notes、CodeExample、标签、先修关系、关联和媒体。若原句已变化，先重新核对。详见[词条规范](ENTRY_SCHEMA.md)与[维护提示](MAINTENANCE_PROMPTS.read.md)。

实施后运行以下检查。

```sh
go test ./...
go vet ./...
go run scripts/validate/main.go
go run scripts/build/main.go
git diff --check
```

在源文件不变时再构建一次，比较两次导出的字节。与变更前按 ID 对照，核对获批句子的文本以及只有 Example 列变化，确认 StudyOrder、TTSLanguage、音频和图片引用、媒体字节均已保留。更新计划的实际结果。朗读与 Anki 导入须另行实测。

计划阶段仅新增本文。已核对条目链接、稳定 ID、统计、现有例句和编号。计划阶段未运行构建。

## 实施结果

- 已按批准原文更新 37 条英语例句和 10 条日语例句。408 条空 Example 保留原状。
- `go test ./...`、`go vet ./...`、`go run scripts/validate/main.go` 和 `git diff --check` 均通过。校验和构建仍报告原有的 46 条同词提示。
- 两次 `go run scripts/build/main.go` 生成的 TSV 字节一致。与实施前的 1,968 条、19 列导出相比，仅获批的 47 个 Example 值发生变化。已核对原句、新句、其他 YAML 字段、StudyOrder、TTSLanguage、音频及图片引用、媒体哈希和计划链接。
- 本次验证覆盖源文件和导出内容。未实测例句朗读或 Anki 导入、显示与播放。
