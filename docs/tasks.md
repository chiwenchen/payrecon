# 任務清單（快照）

> 狀態以「对帐作品进度」App 為準：https://claude.ai/artifact/VrytSkGAWrbuVPt7bSF6La
> 這份檔案只用來讓 Claude Code 讀到 ticket 細節。

## M0

### PR-0 Repo scaffolding（Claude 已建立）
- 大小：S（1–2 小时）· 方式：AI 辅助 · 依賴：無
- 背景：建立 repo 与最基本的目录、CI、Makefile，让之后每个 task 都有地方放、push 就会跑测试。
- 實作範圍：
  - go.mod（module github.com/chiwenchen/payrecon，Go 1.24）
  - 目录：cmd/payrecon、internal/{money,ledger,ingest,gen,recon,mcp,approve}、testdata/
  - Makefile：test / vet / lint / demo
  - GitHub Actions：go vet + go test -race
  - README 骨架、LICENSE（MIT）、.gitignore
- 不包含：
  - 任何业务逻辑（全部留给你手写）
- 驗證項：
  - [ ] clone 下来后 make test 通过
  - [ ] GitHub Actions 第一次执行为绿灯

## M1

### PR-1 Money 型别：int64 最小单位 + 币别
- 大小：S（1–2 小时）· 方式：手写 · 依賴：PR-0
- 背景：所有金额都必须用整数最小单位表示，杜绝浮点误差。这是面试必问的基本功，也是整个 ledger 的地基。
- 實作範圍：
  - internal/money：type Money struct{ Amount int64; Currency string }
  - 币别小数位表：USD 2、TWD 2、JPY 0、HKD 2（写成常数 map）
  - Parse("12.34", "USD") → 1234；拒绝超过该币别小数位的输入
  - Add / Sub / Neg / IsZero；币别不同时回传 error（不要 panic）
  - String() 依小数位格式化，例如 USD 1234 → "12.34 USD"
- 不包含：
  - 汇率换算（之后的 task 才做）
  - 四舍五入策略（这里一律拒绝多余小数位）
- 驗證項：
  - [ ] table-driven test：Parse("0.1")+Parse("0.2") 等于 Parse("0.30")
  - [ ] Parse("1.234","USD") 回传 error；Parse("100","JPY") → 100
  - [ ] USD + TWD 回传 error
  - [ ] Add 溢位（接近 math.MaxInt64）回传 error
  - [ ] go test -race ./internal/money 通过，覆盖率 ≥ 90%
- 提示：
  - 不要用 strconv.ParseFloat；用 strings.Cut 拆整数与小数部分
  - 溢位检查：a > 0 && b > MaxInt64-a

### PR-2 科目表：帐户型别与正常余额方向
- 大小：S（1–2 小时）· 方式：手写 · 依賴：PR-1
- 背景：复式记帐需要先定义有哪些科目、每个科目的正常余额在借方还是贷方。用发卡方案的真实科目来设计，面试时能讲出每个科目的用途。
- 實作範圍：
  - internal/ledger：AccountType（Asset / Liability / Revenue / Expense）与 NormalSide（Debit / Credit）
  - 预设科目：cardholder_funds（负债）、auth_hold（负债，预留额度）、network_receivable / network_payable（应收应付卡组织）、bank_cash（资产）、interchange_revenue（收入）、network_fee_expense（费用）、suspense（暂记，对不上的先挂这里）
  - Chart 结构：以 code 查科目，重复 code 回传 error
  - 每个科目一行注释说明用途
- 不包含：
  - 多币别子帐（之后需要时再加）
- 驗證項：
  - [ ] 测试：每个预设科目的 NormalSide 正确
  - [ ] 测试：重复 code 注册回传 error
  - [ ] 你能不看程式码讲出 suspense 与 auth_hold 的用途
- 提示：
  - Asset/Expense 正常余额在借方；Liability/Revenue 在贷方

### PR-3 分录与过帐：借贷平衡 + idempotency
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-2
- 背景：过帐是 ledger 正确性的核心：每张分录必须借贷平衡，重复送同一张分录不能重复记帐。这两点是支付面试的必考题。
- 實作範圍：
  - JournalEntry{ ID, IdempotencyKey, Description, PostedAt, Lines []Line }；Line{ Account, Side, Amount money.Money }
  - Validate：至少两行、金额 > 0、每个币别借贷总额相等、科目存在
  - 内存版 Store：Post(ctx, entry)；以 sync.Mutex 保护
  - IdempotencyKey 相同且内容相同 → 回传原分录、不重复记帐；相同 key 但内容不同 → ErrIdempotencyConflict
  - 分录一旦写入不可修改（只能用反向分录冲销）
- 不包含：
  - 余额查询（PR-4）
  - 资料库（PR-30）
- 驗證項：
  - [ ] 测试：借贷不平衡被拒绝
  - [ ] 测试：同 key 同内容送两次，只记一次帐
  - [ ] 测试：同 key 不同金额 → ErrIdempotencyConflict
  - [ ] 测试：100 个 goroutine 同时 Post 同一个 key，只成功写入一次（go test -race 通过）
- 提示：
  - 比较「内容相同」可以对 Lines 做排序后比较，或存一份 payload hash

### PR-4 余额查询与不变式测试
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-3
- 背景：能查余额才能对帐；而「所有科目借贷相抵后总和为零」是 ledger 最重要的不变式，用随机测试守住它。
- 實作範圍：
  - Balance(account, currency) 依正常余额方向回传带号余额
  - TrialBalance(currency)：回传每个科目余额，且借方总额 = 贷方总额
  - 随机测试：固定 seed 产生 1,000 张随机但平衡的分录，过帐后检查试算平衡
  - Balance 支援 asOf 时间点（只算 PostedAt ≤ asOf 的分录）
- 不包含：
  - 报表格式化输出
- 驗證項：
  - [ ] 测试：几张手算的分录，余额与手算一致
  - [ ] 随机测试：1,000 张分录后借贷总额仍相等
  - [ ] 随机测试换 3 个不同 seed 都通过
  - [ ] asOf 测试：日界前后的分录被正确排除
- 提示：
  - math/rand/v2 的 rand.New(rand.NewPCG(seed, seed)) 让测试可重现

### PR-5 卡交易生命周期 → 分录
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-4
- 背景：把发卡业务事件转成分录：授权预留额度、请款、撤销、退款。部分请款与超额请款是面试最常追问的细节。
- 實作範圍：
  - internal/ledger/card.go：Authorize、Capture、Reverse、Refund 四个函式，各自产生一张分录
  - Authorize：cardholder_funds → auth_hold
  - Capture：释放对应额度并记 network_payable；支援部分请款（释放剩余额度）与超额请款（例如小费，差额直接从 cardholder_funds 扣）
  - Reverse：未请款的授权全额释放
  - Refund：反向记帐，需关联原始请款 ID
  - 以 authID 为 idempotency key 的一部分
- 不包含：
  - 授权过期自动释放（PR-14 处理时间问题）
  - 外币交易
- 驗證項：
  - [ ] 情境测试：授权 100、请款 60 → auth_hold 归零、payable 60
  - [ ] 情境测试：授权 100、请款 115（小费）→ 余额正确
  - [ ] 情境测试：撤销后再请款回传 error
  - [ ] 每个情境结束都跑一次试算平衡检查
- 提示：
  - 先在纸上画每个事件的 T 字帐，再写程式

## M2

### PR-6 清算档与结算单格式定义
- 大小：S（1–2 小时）· 方式：一起写 · 依賴：PR-5
- 背景：先定义三方资料的格式与范例档，后面的解析器、产生器、对帐引擎都依这份规格。格式简化自 Visa / Mastercard 清算记录与银行结算单。
- 實作範圍：
  - docs/formats.md：清算档栏位（network_ref、auth_code、card_token、txn_type、amount、currency、interchange_fee、clearing_date）
  - 结算单栏位（settlement_date、gross_amount、fees、net_amount、currency、reference）
  - testdata/ 放各 5–10 列的手写范例 CSV，含 1 列故意错误的资料
  - internal/ingest：对应的 Go struct（ClearingRecord、SettlementLine）
- 不包含：
  - 解析逻辑（PR-7、PR-8）
- 驗證項：
  - [ ] formats.md 每个栏位都有型别与范例值
  - [ ] 范例 CSV 可以被 encoding/csv 读进来
  - [ ] 你能讲出 interchange fee 由谁付给谁

### PR-7 清算档解析器（CoderPad 风格）
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-6
- 背景：这是最像现场 coding 的题目：读 CSV、验证、转成型别化记录、清楚回报错误。计时 2 小时内完成，模拟 pair coding。
- 實作範圍：
  - ParseClearing(r io.Reader) ([]ClearingRecord, []RowError)
  - 逐列读取（csv.Reader），不要一次读进全部内容
  - 验证：必填栏位、金额用 money.Parse、日期格式、txn_type 列举值
  - 错误不中断：收集每列的 RowError{Line, Field, Err}，继续处理下一列
  - 表头栏位顺序可以不同（以表头名称对应）
- 不包含：
  - 结算单（PR-8）
- 驗證項：
  - [ ] table-driven test 至少 8 个案例：正常、缺栏位、金额小数位过多、未知 txn_type、空档、只有表头、栏位顺序打乱、BOM
  - [ ] 错误讯息含行号与栏位名称
  - [ ] 全程手写，过程中边写边用口语讲思路（录音或对自己讲）
- 提示：
  - csv.Reader.FieldsPerRecord = -1 再自己检查栏位数
  - BOM 用 bytes.TrimPrefix 处理

### PR-8 结算单解析器
- 大小：S（1–2 小时）· 方式：手写 · 依賴：PR-7
- 背景：用 PR-7 的模式再做一次，练熟度；同时加上结算单自身的勾稽检查。
- 實作範圍：
  - ParseSettlement(r io.Reader) ([]SettlementLine, []RowError)
  - 检查每列 gross − fees = net
  - 共用 PR-7 的 RowError 与表头对应工具（抽成小函式）
- 不包含：
  - 与清算档的跨档比对（PR-15）
- 驗證項：
  - [ ] 测试：gross − fees ≠ net 的列被标成 RowError
  - [ ] 测试覆盖正常与至少 4 种错误
  - [ ] 与 PR-7 共用的程式码没有复制贴上

### PR-9 假数据产生器：正常的一天
- 大小：M（2–3 小时）· 方式：AI 辅助 · 依賴：PR-8
- 背景：需要大量可重现的资料来跑对帐与评测。产生器不是面试重点，可以用 AI 写，但你要逐行 review。
- 實作範圍：
  - internal/gen：给 seed 与日期，产生 N 个持卡人、授权、请款、撤销、退款
  - 同时输出三份资料：内部 ledger 事件（JSON Lines）、清算档 CSV、结算单 CSV
  - 三份资料彼此一致（这一步还不注入错误）
  - 规模可调：默认 1,000 笔交易
- 不包含：
  - 错误注入（PR-10）
- 驗證項：
  - [ ] 同一个 seed 产生的档案 byte-for-byte 相同
  - [ ] 产生的清算档与结算单都能被 PR-7、PR-8 解析，零错误
  - [ ] 把 ledger 事件全部过帐后，试算平衡成立
- 提示：
  - 请 AI 写完后，你用 10 分钟读一遍并在 PR 描述写下你改了什么

### PR-10 错误注入与标准答案
- 大小：M（2–3 小时）· 方式：一起写 · 依賴：PR-9
- 背景：故意注入六类差异，并输出标准答案档，之后才能客观评估对帐引擎与 agent 的正确率。
- 實作範圍：
  - 六类注入：清算有 ledger 没有（强制请款）、金额不符（部分 / 超额 / 汇率）、重复清算、跨截帐时间、退款对不上原交易、结算净额不符（费用异常）
  - 注入比例可调（默认每类 3–5 笔）
  - 输出 testdata/labels.json：每笔注入的 break_id、类型、涉及的交易 ID、正确原因说明
- 不包含：
  - 侦测逻辑（M3）
- 驗證項：
  - [ ] labels.json 中六类都至少出现 3 笔
  - [ ] 同 seed 产生的 labels 相同
  - [ ] 你手动抽查 3 笔，确认资料里真的有对应的错误

### PR-11 CLI：payrecon gen
- 大小：S（1–2 小时）· 方式：AI 辅助 · 依賴：PR-10
- 背景：把产生器包成指令，demo 与评测都从这里开始。
- 實作範圍：
  - cmd/payrecon：子指令 gen --seed --date --n --out
  - 输出目录结构：out/<date>/{ledger.jsonl, clearing.csv, settlement.csv, labels.json}
  - --help 说明清楚
- 不包含：
  - 其他子指令
- 驗證項：
  - [ ] make gen 一行就能产出一天的资料
  - [ ] 重复执行同参数，输出相同

## M3

### PR-12 配对键与一对一比对
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-11
- 背景：对帐引擎的第一步：用配对键把 ledger 请款与清算记录一一配对，找出两边各自多出来的记录。
- 實作範圍：
  - internal/recon：Match(ledger []Capture, clearing []ClearingRecord) Result
  - 配对键：network_ref 优先；缺少时用 auth_code + card_token + amount
  - Result：Matched、OnlyInLedger、OnlyInClearing
  - 用 map 做 O(n) 比对，不要巢状回圈
- 不包含：
  - 容差与一对多（PR-13）
  - 时间差（PR-14）
- 驗證項：
  - [ ] 测试：完全一致的资料 → 全部 Matched
  - [ ] 测试：各少一笔 → 正确出现在 OnlyIn*
  - [ ] 10 万笔资料比对 < 1 秒（写 benchmark）
- 提示：
  - 配对键做成小 struct 当 map key

### PR-13 容差与一对多（部分 / 分批请款）
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-12
- 背景：真实世界的请款常常跟授权金额不同，也可能分好几次请款。这一步让引擎分辨「正常的差异」与「真正的错误」。
- 實作範圍：
  - 金额不符时依规则分类：部分请款（< 授权）、超额请款（在容许比例内，例如 +20%）、超出容许 → break
  - 一笔授权对多笔清算（分批请款），加总比对
  - 汇率差：清算币别与 ledger 不同时，依当日汇率换算后在容差内视为相符
- 不包含：
  - 结算净额（PR-15）
- 驗證項：
  - [ ] 测试：部分请款 → 不列为 break
  - [ ] 测试：超额 25% → 列为 break，类型「金额不符」
  - [ ] 测试：分三次请款加总等于授权 → 相符
- 提示：
  - 容差规则做成可设定的 struct，不要写死

### PR-14 截帐时间与时间差
- 大小：S（1–2 小时）· 方式：手写 · 依賴：PR-13
- 背景：跨越截帐时间的交易今天对不上、明天就会进来。这类要挂帐等待，而不是马上调帐。
- 實作範圍：
  - 设定 cutoff（例如 UTC 23:00）
  - 截帐前后 N 小时内的单边记录标为 Pending，不算 break
  - Pending 超过 T+2 仍未配对 → 升级为 break
- 不包含：
  - 跨日资料的持久化（目前以档案为准）
- 驗證項：
  - [ ] 测试：23:30 的交易今天标 Pending
  - [ ] 测试：T+3 仍未出现 → break
  - [ ] 你能讲出为什么不该马上调帐

### PR-15 结算净额核对
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-14
- 背景：第三方对帐：银行实际入帐的净额，要等于当日清算总额减掉费用。对不上时要能拆出是哪一类费用造成。
- 實作範圍：
  - 依 settlement_date 汇总清算 gross 与 interchange / network fee
  - 与结算单 net 比对，产出差额
  - 差额拆解：毛额差 vs 费用差，列出贡献最大的前 5 笔
- 不包含：
  - 自动调帐
- 驗證項：
  - [ ] 测试：注入费用异常时，差额与拆解正确
  - [ ] 测试：无注入时差额为 0

### PR-16 差异分类与对帐报告
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-15
- 背景：把前面的结果整理成六类差异，输出人看得懂的报告与机器读得懂的 JSON，并对照标准答案算出准确率。
- 實作範圍：
  - Break{ID, Type, Amount, TxnIDs, Detail}，六类 Type 与 labels.json 一致
  - 报告：总笔数、相符率、各类差异笔数与金额（终端表格 + breaks.json）
  - Evaluate(breaks, labels)：每类 precision / recall
- 不包含：
  - agent 调查（M4）
- 驗證項：
  - [ ] 在默认 seed 的资料上，六类 recall = 100%
  - [ ] 无注入资料上，break 数 = 0
  - [ ] 报告在 80 栏终端内排版不乱

### PR-17 worker pool 并行比对
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-16
- 背景：资料量大时依 card_token 分区并行比对。这是 Go 并发的标准题：goroutine、channel、context 取消、错误收集。
- 實作範圍：
  - 依 card_token hash 分成 N 个分区，N 个 worker 并行跑 Match
  - context.Context 取消时所有 worker 尽快结束
  - 任一 worker 出错时整体回传第一个错误（可用 errgroup）
  - 结果合并后与单执行绪版本完全相同
- 不包含：
  - 跨机器分散处理
- 驗證項：
  - [ ] 测试：并行与单执行绪结果相同（同一份 10 万笔资料）
  - [ ] go test -race 通过
  - [ ] 测试：ctx 取消后 100ms 内回传
  - [ ] benchmark：4 个 worker 比 1 个快
- 提示：
  - 先写不用 errgroup 的版本，再改用 errgroup，比较两者

### PR-18 CLI：payrecon run + make demo
- 大小：S（1–2 小时）· 方式：AI 辅助 · 依賴：PR-17
- 背景：把对帐串成一个指令，形成 12/23 可 demo 的最小版本。
- 實作範圍：
  - payrecon run --in out/<date> 输出报告与 breaks.json
  - make demo：gen → run → 显示报告
  - README 加上 30 秒跑起来的步骤
- 不包含：
  - agent
- 驗證項：
  - [ ] 全新 clone 后 make demo 一次成功
  - [ ] 录一段 1 分钟终端画面（asciinema 或萤幕录影）

## M4

### PR-19 MCP server 骨架
- 大小：S（1–2 小时）· 方式：AI 辅助 · 依賴：PR-18
- 背景：用官方 Go MCP SDK 建立 server，让 Claude 可以连上来。
- 實作範圍：
  - internal/mcp：stdio transport 的 MCP server
  - payrecon mcp 子指令启动 server
  - 一个 ping 工具，Claude Desktop / Claude Code 能连上并呼叫
- 不包含：
  - 业务工具（PR-20 起）
- 驗證項：
  - [ ] 在 Claude Code 里设定这个 MCP server，成功呼叫 ping
  - [ ] README 记录设定方式
- 提示：
  - SDK：github.com/modelcontextprotocol/go-sdk（开始前先查最新版本与范例）

### PR-20 只读工具：list_breaks / get_break
- 大小：S（1–2 小时）· 方式：一起写 · 依賴：PR-19
- 背景：agent 调查的入口：列出差异、看单笔细节。工具回传要精简，避免塞爆 context。
- 實作範圍：
  - list_breaks(date, type?)：回传 ID、类型、金额摘要
  - get_break(id)：回传该差异的完整细节与相关交易 ID
  - 输入验证与清楚的错误讯息
- 不包含：
  - 写入类工具
- 驗證項：
  - [ ] Claude 能用这两个工具回答「今天有几笔金额不符？」
  - [ ] 单次回传 < 4KB

### PR-21 只读工具：交易轨迹与 ledger 查询
- 大小：M（2–3 小时）· 方式：一起写 · 依賴：PR-20
- 背景：让 agent 能追一笔交易从授权到清算到结算的完整轨迹，这是找出差异原因的关键。
- 實作範圍：
  - get_txn_trail(txn_id)：依时间列出 ledger 事件、清算记录、结算归属
  - query_ledger(account, from, to)：科目余额与分录摘要
  - 所有工具都只读，程式码层面不持有写入介面
- 不包含：
  - 写入类工具
- 驗證項：
  - [ ] Claude 能用工具查出一笔强制请款「原始授权何时过期」
  - [ ] 单元测试：每个工具的输入错误处理

### PR-22 写提议工具：propose_adjustment（不能写帐）
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-21
- 背景：agent 只能提议、不能写帐。这条边界要在程式结构上保证，而不是靠 prompt。面试时这是重点讲的设计取舍。
- 實作範圍：
  - propose_adjustment(break_id, reason, lines[])：只写入 proposals 储存区，状态 pending
  - 验证提议的分录本身借贷平衡、科目合法
  - MCP 层只注入 ProposalWriter 介面，拿不到 ledger.Store
  - 同一 break 的重复提议依 idempotency 处理
- 不包含：
  - 核准与过帐（PR-25）
- 驗證項：
  - [ ] 测试：不平衡的提议被拒绝
  - [ ] 测试（或编译期检查）：mcp 套件无法 import ledger 的写入方法
  - [ ] 你能讲出为什么用结构保证而不是 prompt

### PR-23 Agent 调查流程：单笔
- 大小：M（2–3 小时）· 方式：一起写 · 依賴：PR-22
- 背景：设计 agent 的调查步骤与系统提示，先让它把一笔差异从头查到尾、写出原因与调帐提议。
- 實作範圍：
  - prompts/investigate.md：调查步骤（看差异 → 查轨迹 → 判断类型 → 写原因 → 必要时提议调帐）
  - 原因输出固定格式（类型、证据、建议动作）
  - 用 Claude Code 或 Agent SDK 跑一笔强制请款与一笔时间差
- 不包含：
  - 批次（PR-24）
- 驗證項：
  - [ ] 两笔都给出正确原因
  - [ ] 时间差那笔建议「挂帐等待」而不是调帐
  - [ ] 过程纪录存档在 runs/

### PR-24 批次调查与结果存档
- 大小：S（1–2 小时）· 方式：AI 辅助 · 依賴：PR-23
- 背景：对一天所有差异跑一次调查，结果存成 JSON，供评测使用。
- 實作範圍：
  - 脚本对 breaks.json 逐笔调查（可设定并行数）
  - 结果存 runs/<date>/<break_id>.json
  - 失败的单笔可以单独重跑
- 不包含：
  - 评分（PR-27）
- 驗證項：
  - [ ] 默认 seed 的一天全部差异都有结果档
  - [ ] 重跑同一笔不会产生重复提议

## M5

### PR-25 CLI 核准：approve / reject 后才过帐
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-24
- 背景：人工核准是写帐的唯一入口。核准后经 suspense 科目过帐，且重送不会重复记帐。
- 實作範圍：
  - payrecon proposals list / show / approve <id> / reject <id> --reason
  - approve：在同一个 idempotency key 下过帐提议的分录
  - 记录核准人、时间、原因（稽核轨迹）
- 不包含：
  - 多人核准、权限系统
- 驗證項：
  - [ ] 测试：approve 两次只过帐一次
  - [ ] 测试：reject 后不能 approve
  - [ ] 稽核轨迹可以列出

### PR-26 闭环测试：调帐后重跑对帐
- 大小：S（1–2 小时）· 方式：手写 · 依賴：PR-25
- 背景：证明整个回圈有效：核准调帐后重跑对帐，那笔差异消失，试算平衡仍成立。
- 實作範圍：
  - 整合测试：gen → run → 提议 → approve → run
  - 检查被处理的 break 消失、其他 break 不受影响
- 不包含：
  - agent 本身（测试用固定的提议）
- 驗證項：
  - [ ] 整合测试在 CI 上通过
  - [ ] 试算平衡在每一步都成立

### PR-27 Agent 评测：原因正确率
- 大小：M（2–3 小时）· 方式：一起写 · 依賴：PR-26
- 背景：用标准答案评估 agent，实际数字是多少就写多少。这是 AI agent 职缺面试会看的「你怎么知道它有用」。
- 實作範圍：
  - eval 脚本：比对 runs/ 的原因类型与 labels.json
  - 输出各类正确率、错误案例清单
  - 换 3 个 seed 跑，报告平均与最差
- 不包含：
  - 调 prompt 刷分（先记录基线）
- 驗證項：
  - [ ] 产出 docs/eval.md，含表格与 3 个错误案例分析
  - [ ] 数字可重现（记录模型版本与 seed）

### PR-28 README、架构图与 demo 剧本
- 大小：M（2–3 小时）· 方式：AI 辅助 · 依賴：PR-27
- 背景：面试官多半只看 README。要在 2 分钟内看懂这个作品在做什么、为什么值得问。
- 實作範圍：
  - 一句话说明、架构图、30 秒跑起来、差异类型表、评测结果
  - 「哪些手写、哪些 AI 辅助」说明
  - docs/demo.md：10 分钟 demo 剧本与可主动讲的取舍
- 不包含：
  - 行销文案
- 驗證項：
  - [ ] 请一个没看过的人（或独立 agent）只看 README，能说出作品用途
  - [ ] demo 剧本照着走一次，10 分钟内完成

### PR-29 独立 code review 与修正
- 大小：M（2–3 小时）· 方式：一起写 · 依賴：PR-28
- 背景：请一个没参与开发的 agent 用对抗式角度 review，重点看金额与并发的正确性，再由你判断哪些要改。
- 實作範圍：
  - review 范围：money、ledger、recon、approve
  - 整理 findings 清单，逐条决定修或不修（写理由）
  - 修正高风险项目
- 不包含：
  - 大规模重构
- 驗證項：
  - [ ] 所有高风险 findings 已处理或有书面理由
  - [ ] go test -race ./... 全绿

### PR-30 （加分）Postgres 储存层
- 大小：M（2–3 小时）· 方式：一起写 · 依賴：PR-29
- 背景：把内存 Store 换成 Postgres，用唯一约束保证 idempotency。面试时能讲交易隔离与唯一键的取舍。
- 實作範圍：
  - Store 介面的 Postgres 实作（pgx）
  - idempotency_key 唯一约束 + ON CONFLICT 处理
  - 过帐在单一 transaction 内完成
  - docker compose 起 Postgres；测试用 testcontainers 或本机 DB
- 不包含：
  - ORM
  - migration 工具以外的复杂设施
- 驗證項：
  - [ ] 与内存版共用同一组 Store 测试并全部通过
  - [ ] 并发 Post 同 key 只写入一次
