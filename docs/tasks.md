# 任務清單（快照）

> 狀態以「金流练习进度」App 為準：https://claude.ai/artifact/VrytSkGAWrbuVPt7bSF6La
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

### PR-2 支付状态机
- 大小：S（1–2 小时）· 方式：手写 · 依賴：PR-1
- 背景：支付的每一步都是状态转换。把「哪些转换合法」写成一张表，所有程式都经过同一个检查，就不会出现「已退款又被请款」这种错误。之后的幂等、webhook、结果不明处理都依赖它。
- 實作範圍：
  - internal/payment：type State string，状态：created、authorizing、authorized、capturing、captured、failed、refunding、refunded、unknown
  - 合法转换表 map[State][]State（写成资料，不要散落成 if）
  - CanTransition(from, to State) bool；Transition(p Payment, to State) (Payment, error)，不合法回传 ErrInvalidTransition（错误讯息含 from 与 to）
  - 终止状态（failed、refunded）不能再转换
  - Payment struct：ID、Amount money.Money、State、Version、CreatedAt、UpdatedAt
  - Transition 回传新的 Payment（不修改传入的值），Version + 1
- 不包含：
  - 持久化（PR-4）
  - unknown 状态的查证流程（PR-7）
- 驗證項：
  - [ ] table-driven test：每个合法转换都成功，每个不合法转换都回传 ErrInvalidTransition
  - [ ] 测试：终止状态转到任何状态都失败
  - [ ] 测试：Transition 不修改传入的 Payment，回传值的 Version + 1
  - [ ] 你能画出状态图，并说明为什么 unknown 不能直接转成 failed
- 提示：
  - 先在纸上画状态图，再写转换表
  - 同一个状态转到自己（例如重复的 webhook）算合法的 no-op 还是错误？先决定，PR-8 会用到

### PR-3 幂等键与可恢复执行（Recovery Point）
- 大小：L（3–4 小时）· 方式：手写 · 依賴：PR-2
- 背景：网络不稳时客户端会重送请求，没有幂等，同一笔付款就会被扣两次。多步骤操作中途失败时，不删除纪录、不回滚，而是记录每一步的进度（recovery point）与详细历史；用同一个幂等键重试时，从失败的那一步继续。每一步本身都必须幂等，同步请求与 worker（PR-3b）共用同一套执行逻辑。
- 實作範圍：
  - internal/idem（对外的型别与函式都要 public，由业务层调用；idem 不 import 业务套件）
  - Key{UserID, TxnID}；Record：RequestHash、Request（原始请求，worker 接手用）、RecoveryPoint、Completed、Response、LockedUntil、LockOwner、History（JSON：每一步每次尝试的纪录，不存敏感资料）
  - Store 介面 + 内存实作（sync.Mutex，注入 clock）：Acquire、SaveRecoveryPoint（同时追加 History、延长 lease）、Complete、Unlock
  - Acquire：第一次 → 建立并上锁；已完成 → 回传之前的回应；他人持有锁 → ErrInProgress；同 key 不同指纹 → ErrKeyReused
  - 指纹：SHA-256(method + path + 正规化后的 body)，栏位顺序不同要得到相同 hash
  - Step{Name, Run}：每一步必须幂等；Runner.Run 从 RecoveryPoint 的下一步开始执行，每完成一步就存 recovery point 与 history
  - 失败分类：可重试 → 保留进度、立刻解锁；不可重试（例如卡片被拒）→ 存下 4xx 回应并结束
  - 锁：lease（例如 30 秒，每完成一步延长）；用 defer Unlock 立刻解锁，只解自己持有的锁（LockOwner），Complete 之后的 Unlock 是 no-op
  - HTTP middleware：没有 Idempotency-Key → 400；ErrInProgress → 409；ErrKeyReused → 422；同步呼叫 Runner
  - 纪录保留 24 小时，过期后同 key 视为新请求
- 不包含：
  - Postgres 实作与「业务资料 + 进度同一个 transaction」（PR-4）
  - worker（PR-3b）
  - 真正的业务步骤（PR-4〜PR-7；这里用假的步骤测试）
- 驗證項：
  - [ ] 测试：同 key 同内容送两次，步骤只执行一次，两次回应相同
  - [ ] 测试：同 key 不同内容 → ErrKeyReused（HTTP 422）
  - [ ] 测试：100 个 goroutine 同时送同一个 key，步骤只执行一次（go test -race）
  - [ ] 测试：第一个请求还在处理时，第二个请求得到 ErrInProgress（HTTP 409）
  - [ ] 测试：第 2 步第一次失败（可重试）→ 重试从第 2 步开始，第 1 步不重做；History 有两次尝试
  - [ ] 测试：不可重试的失败存下 4xx，重试拿到同样的回应
  - [ ] 测试：失败后马上重试不会 409；lease 过期被别人接手后，原持有者的 defer Unlock 不会解掉别人的锁
  - [ ] 测试：没带 key → 400；24 小时后同 key 视为新请求
- 提示：
  - 请求被取消后 defer Unlock 仍要执行：用 context.WithoutCancel
  - 你能讲出：为什么不用 release / rollback，而是 recovery point

### PR-3b 幂等 worker（接手卡住的请求）
- 大小：S（1–2 小时）· 方式：手写 · 依賴：PR-3
- 背景：用户不一定会重送。程式当掉或失败后，要由 background worker 定期找出没完成的纪录，用与同步请求同一个 Runner 从断点继续：caller 不同，逻辑相同。
- 實作範圍：
  - Store.ListStale(ctx, limit)：找出未完成且 lease 已过期的纪录
  - Worker.RunOnce(ctx)：ListStale → Acquire → Runner.Run（与 middleware 共用）
  - Worker.Run(ctx, interval)：定期执行，ctx 取消时停止
  - 重试次数上限与退避（依 History 中的尝试次数），超过上限标记 needs_review，不再被撈
- 不包含：
  - 多台机器的分散锁（PR-4 用 Postgres 的 FOR UPDATE SKIP LOCKED）
- 驗證項：
  - [ ] 测试：同步请求失败后用户不重送，worker 从断点完成
  - [ ] 测试：同步请求与 worker 同时接手同一笔，步骤不会重复执行（go test -race）
  - [ ] 测试：超过重试上限 → needs_review，之后不再被撈
  - [ ] 测试：ctx 取消后 worker 停止，没有 goroutine 泄漏
- 提示：
  - 如果 Runner 里需要判断「是谁呼叫的」，设计可能有问题

### PR-4 Postgres 储存与乐观锁
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-3
- 背景：多个 worker 同时更新同一笔付款时，后写的会盖掉先写的。乐观锁用 version 栏位让冲突变成可以侦测的错误，而不是默默遗失更新。
- 實作範圍：
  - docker compose 起 Postgres；migrations/ 放纯 SQL（AI 辅助部分：compose、make db-up、CI 加 postgres service）
  - payments 表：id、amount、currency、state、version、created_at、updated_at
  - internal/store：PaymentRepo 的 Create / Get / UpdateState(ctx, id, expectedVersion, to)
  - UpdateState 用 UPDATE ... WHERE id = $1 AND version = $2，影响 0 列 → ErrVersionConflict
  - idempotency_keys 表 + idem.Store 的 Postgres 实作（key 为 PRIMARY KEY，用 INSERT ... ON CONFLICT 处理并发）
- 不包含：
  - ORM
  - 复杂的 migration 工具
- 驗證項：
  - [ ] 与内存版共用同一组 idem.Store 测试并全部通过
  - [ ] 测试：两个 goroutine 用同一个 version 更新，只有一个成功，另一个得到 ErrVersionConflict
  - [ ] 测试：状态转换仍经过 PR-2 的状态机检查
  - [ ] make check 在 CI（含 Postgres）通过
- 提示：
  - 用 pgx 的 CommandTag.RowsAffected() 判断有没有更新到
  - 乐观锁 vs SELECT ... FOR UPDATE：各适合什么情况？在 PR 描述写下你的取舍

## M2

### PR-5 假 PSP（可注入故障）
- 大小：M（2–3 小时）· 方式：AI 辅助 · 依賴：PR-4
- 背景：支付系统的难题几乎都发生在与外部 PSP 互动时：逾时、重复、乱序。需要一个可以重现这些情况的假 PSP，后面每个练习都靠它制造问题。
- 實作範圍：
  - cmd/fakepsp：HTTP 服务，可以用不同名称启动多个实例（供 PR-12 路由使用）
  - POST /charges、POST /payouts（支援 Idempotency-Key）、GET /charges/{id}、POST /refunds
  - 用 HMAC-SHA256 签章送出 webhook（charge.succeeded、charge.failed 等）
  - 故障注入参数：逾时比例、处理前回 500、处理后回 500（钱已扣但回错误）、webhook 重复 / 延迟 / 乱序
  - GET /settlements?date=：输出当日结算 CSV（供 PR-13、PR-14），可以注入差异
  - GET /stats：实际扣款次数（测试「没有重复扣款」用）
- 不包含：
  - 真实 PSP 的完整 API
- 驗證項：
  - [ ] 用 curl 手动走一次：建立 charge → 收到有签章的 webhook
  - [ ] 开启「处理后回 500」时，/stats 显示钱确实已经扣了
  - [ ] 同一个 Idempotency-Key 送两次，只扣一次
  - [ ] 你逐段 review 过程式码，并在 PR 描述写下你改了什么
- 提示：
  - 故障注入用固定 seed，测试才能重现

### PR-6 PSP client 与错误分类
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-5
- 背景：呼叫 PSP 失败时，最重要的问题是「钱到底扣了没有」。把错误分成「确定失败」「可以安全重试」「结果不明」三类，后面的重试、路由、补偿才不会做错决定。
- 實作範圍：
  - internal/psp：type Client interface { Charge(ctx, ChargeRequest) (ChargeResult, error); GetCharge(ctx, id) (ChargeResult, error) }
  - 送出前先向 PSP 查询这笔交易是否已存在（以我们的 txn_id）：已存在就采用查到的结果，查不到才送出；不能只靠 PSP 的幂等，PSP 也可能有 bug
  - HTTP 实作：送出时仍带 Idempotency-Key 作为第二层保护（补上查询与送出之间的时间差），用 context 设定 timeout
  - 错误分类（sentinel）：ErrDeclined（PSP 明确拒绝）、ErrNotSent（请求没送出，可以安全重试）、ErrUnknownOutcome（请求送出后逾时、5xx、回应无法解析）
  - 只对 ErrNotSent 自动重试：指数退避 + jitter，有次数上限
- 不包含：
  - 结果不明的后续处理（PR-7）
- 驗證項：
  - [ ] 测试（httptest）：拒绝、连线失败、读取逾时、500、坏掉的 JSON 都分类正确
  - [ ] 测试：ErrUnknownOutcome 不会被自动重试
  - [ ] 测试：重试时使用同一个 Idempotency-Key
  - [ ] 测试：PSP 查得到这笔交易时，不会再送出扣款
  - [ ] 你能讲出「连线逾时」和「读取逾时」为什么分类不同
- 提示：
  - 只看 context.DeadlineExceeded 无法知道请求是否已经送出；可以用 httptrace.ClientTrace 的 WroteRequest 判断

### PR-7 结果不明（Unknown Outcome）处理
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-6
- 背景：逾时不代表失败，钱可能已经扣了，只是没收到回应。直接当失败，客户会被扣钱却看到失败；直接重送，可能重复扣款。正确做法是标记为 unknown，再向 PSP 查证。
- 實作範圍：
  - Charge 得到 ErrUnknownOutcome → 付款转成 unknown
  - inquiry worker：定期找出 unknown 的付款，呼叫 GetCharge 查询，依结果转成 captured 或 failed
  - 退避排程：1s、5s、30s、2m…，超过上限转成 needs_review（人工处理；在 PR-2 的状态机加上这个状态与转换）
  - PSP 查不到这笔 charge（404）时，用同一个 Idempotency-Key 重送 Charge，而不是建立新的
  - 多个 worker 同时执行时，同一笔付款不会被重复处理（用 PR-4 的乐观锁或 SKIP LOCKED）
- 不包含：
  - webhook 带来的状态更新（PR-8）
- 驗證項：
  - [ ] 整合测试：假 PSP 开启 30% 逾时，跑 200 笔付款，最后没有 unknown 残留，/stats 没有重复扣款
  - [ ] 测试：PSP 回 404 时会用同一个 key 重送
  - [ ] 测试：超过重试上限转成 needs_review
  - [ ] 你能讲出为什么「逾时就换一家 PSP 重试」是危险的
- 提示：
  - 先确认 PSP 的查询 API 能用你的 idempotency key 或 reference 查到交易

### PR-8 Webhook 处理
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-7
- 背景：PSP 用 webhook 通知最终结果，但 webhook 可能被伪造、重送、乱序，甚至比 API 回应还早到。处理不好会让付款状态错乱。
- 實作範圍：
  - internal/webhook：HTTP handler POST /webhooks/{psp}
  - 签章验证：HMAC-SHA256(timestamp + "." + body)，用 hmac.Equal 比较
  - 防重放：timestamp 与现在相差超过 5 分钟就拒绝
  - 去重：event_id 存进 webhook_events 表（唯一键），重复的直接回 200
  - 先存原始事件、立刻回 200，再由 worker 非同步处理
  - 乱序：经过状态机，已经 captured 的付款收到「处理中」事件 → 忽略（no-op），不是错误
  - webhook 比 API 回应早到：付款还在 authorizing / unknown 时也能正确推进
- 不包含：
  - 送给商家的 webhook（这里只处理收到的）
- 驗證項：
  - [ ] 测试：签章错误 → 401；timestamp 过期 → 401
  - [ ] 测试：同一事件送 3 次，只处理一次
  - [ ] 测试：先送 succeeded 再送 processing，最终状态是 captured
  - [ ] 整合测试：假 PSP 开启 webhook 重复 + 乱序，所有付款最终状态正确
- 提示：
  - 验签要对「原始 body bytes」做，不要先 json.Unmarshal 再 Marshal
  - 为什么要先回 200 再处理？想想 PSP 的重试与逾时设定

## M3

### PR-9 Transactional Outbox
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-8
- 背景：「更新资料库」和「发送事件」无法放在同一个 transaction。先写 DB 再发事件，中间当机事件就遗失；先发事件再写 DB，可能发出一个其实没发生的事件。Outbox 把事件写进同一个 DB transaction，再由另一个程式可靠地送出。
- 實作範圍：
  - outbox 表：id、aggregate_id、event_type、payload、created_at、sent_at
  - 付款状态更新与写入 outbox 在同一个 transaction（PaymentRepo 提供 WithTx）
  - relay：SELECT ... WHERE sent_at IS NULL ORDER BY id LIMIT n FOR UPDATE SKIP LOCKED → 发送 → 标记 sent_at
  - 发送目标：Publisher 介面（先用内存 channel 或 HTTP sink）
  - 至少送达一次（at-least-once）：消费端用事件 id 去重
- 不包含：
  - Kafka 等真实 message broker
- 驗證項：
  - [ ] 测试：transaction rollback 时，outbox 没有残留事件
  - [ ] 测试：relay 在「已发送、未标记」时当掉，重启后事件会再送一次，消费端只处理一次
  - [ ] 测试：3 个 relay 同时跑，每个事件只被其中一个取走
  - [ ] 你能讲出 outbox 与 CDC（例如 Debezium）的取舍
- 提示：
  - 同一笔付款的事件需要依序送出吗？如果需要，SKIP LOCKED 会造成什么问题

### PR-10 TCC 资金预留（钱包）
- 大小：L（3–4 小时）· 方式：手写 · 依賴：PR-9
- 背景：付款前要先确认并「冻结」钱包余额，避免同一笔钱被花两次。TCC（Try / Confirm / Cancel）把扣款拆成三步，每一步都要能处理重送与乱序。
- 實作範圍：
  - wallets 表：id、currency、balance、held；holds 表：tx_id、wallet_id、amount、status（try / confirmed / cancelled）、expires_at
  - Try(ctx, txID, walletID, amount)：可用余额 = balance − held，不足回传 ErrInsufficientFunds，足够则 held += amount
  - Confirm(ctx, txID)：balance −= amount、held −= amount
  - Cancel(ctx, txID)：held −= amount
  - 三个操作都要幂等（以 txID 为键）
  - 空回滚：Cancel 时找不到 Try 记录 → 写入 cancelled 标记并回传成功
  - 悬挂：Try 时发现已经有 cancelled 标记 → 拒绝
  - 过期清扫：超过 expires_at 仍是 try 的 hold 自动 Cancel
- 不包含：
  - 多币别钱包换汇
- 驗證項：
  - [ ] 测试：100 个 goroutine 同时对余额 100 的钱包 Try 10，刚好 10 个成功
  - [ ] 测试：Confirm、Cancel 重复呼叫，结果不变
  - [ ] 测试：先 Cancel 再 Try → Try 被拒绝（悬挂）
  - [ ] 测试：Confirm 之后再 Cancel → 回传错误，余额不变
  - [ ] 你能讲出空回滚与悬挂各自是怎么发生的
- 提示：
  - 余额检查与更新要原子：UPDATE wallets SET held = held + $1 WHERE id = $2 AND balance - held >= $1

### PR-10b 入帐策略：pre-credit 与请款入帐
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-10
- 背景：用户储值后想马上用钱。pre-credit 在授权成功时就入帐，体验好但有风险；请款才入帐比较安全，但用户要多等。依 PSP 与风险设定入帐时机，并处理入帐后请款失败时的扣回。
- 實作範圍：
  - 入帐政策 CreditPolicy：on_authorize（pre-credit）/ on_capture，依 PSP 设定（写成设定，不写死）
  - ShouldCredit(policy, from, to State) bool：依政策判断这次状态变化要不要入帐
  - 入帐是「状态变化之后的动作」，不写进 PR-2 的 Transition
  - 入帐幂等：以付款 ID 记录已入帐，authorized 与 captured 都来通知时只入帐一次
  - 请款失败或授权过期时扣回（clawback）：从钱包扣回已入帐金额；余额不足时允许负余额并标记待追讨
  - 风险限制：pre-credit 设金额上限，超过上限改用请款才入帐
  - auto-capture 的 PSP（authorizing 直接到 captured）也只入帐一次；需要时在 PR-2 的转换表加上这个转换
  - 入帐与扣回写入 outbox（PR-9）
- 不包含：
  - 拒付（chargeback）流程
  - 风险评分模型
- 驗證項：
  - [ ] table-driven test：两种政策在每个状态变化下，ShouldCredit 结果都正确
  - [ ] 测试：pre-credit 后 captured 通知再来，不会重复入帐
  - [ ] 测试：pre-credit 后请款失败，钱包被扣回；余额不足时变成负余额并标记待追讨
  - [ ] 测试：超过金额上限的 pre-credit 改成请款才入帐
  - [ ] 你能讲出 pre-credit 的风险，以及平台怎么控制
- 提示：
  - 先想清楚：负余额的用户还能不能继续付款或提领？
  - 授权通常几天后会过期，过期前没请款会发生什么

### PR-11 Saga 补偿
- 大小：L（3–4 小时）· 方式：手写 · 依賴：PR-10
- 背景：提领（off-ramp）要跨多个系统：冻结钱包、请 PSP 出款、确认扣款。没有分散式 transaction，只能在某一步失败时，把前面做过的步骤反向补偿回来。
- 實作範圍：
  - internal/saga：编排式（orchestration）saga，步骤：1 钱包 Try → 2 PSP payout → 3 钱包 Confirm
  - 补偿：步骤 2 确定失败 → 钱包 Cancel
  - 步骤 2 结果不明 → 不补偿，等 PR-7 的查证结果再决定（这一步做了就无法撤回）
  - saga 状态存进 DB（saga 表：id、step、status、updated_at），程式重启后可以从中断的步骤继续
  - 补偿失败要重试，补偿本身必须幂等
  - 状态变化写入 outbox（PR-9）
- 不包含：
  - 编舞式（choreography）saga
- 驗證項：
  - [ ] 测试：在每一步注入失败，最终状态都一致（钱包余额正确、没有残留的 hold）
  - [ ] 测试：在步骤之间杀掉程式再重启，saga 会继续完成或正确补偿
  - [ ] 测试：payout 结果不明时，不会 Cancel 钱包
  - [ ] 你能讲出编排式与编舞式 saga 的取舍
- 提示：
  - 先列出「每一步失败时要做什么」的表格，再写程式

## M4

### PR-12 支付路由
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-11
- 背景：有多家 PSP 时，要依币别、金额、成功率选择走哪一家，某家故障时切换到备援。但切换时机判断错误，就会重复扣款。
- 實作範圍：
  - internal/routing：Router.Choose(ctx, payment) (PSPName, error)
  - 规则：PSP 支援的币别、金额上下限、优先顺序（写成设定，不写死）
  - 健康度：用滑动视窗统计最近的错误率，超过门槛就暂停使用一段时间（简单的 circuit breaker）
  - 失败切换：只有 ErrNotSent 或 PSP 明确回「未处理」时才换下一家
  - ErrUnknownOutcome 绝对不切换，交给 PR-7 处理
- 不包含：
  - 依成本最佳化的智慧路由
- 驗證項：
  - [ ] 测试：不支援该币别的 PSP 不会被选到
  - [ ] 测试：错误率超过门槛的 PSP 会被暂停，冷却后恢复
  - [ ] 测试：结果不明时不会切换到第二家（假 PSP /stats 证明只扣一次）
  - [ ] 整合测试：一家 PSP 完全故障时，付款成功率仍然维持
- 提示：
  - 熔断器的三种状态：closed、open、half-open

### PR-13 对帐
- 大小：M（2–3 小时）· 方式：手写 · 依賴：PR-12
- 背景：就算每一步都做对了，内部纪录与 PSP 的纪录还是可能对不上。每天自动对帐，才能在客户发现之前找出问题。
- 實作範圍：
  - internal/recon：读取 PSP 结算 CSV（逐列验证，错误带行号，不中断）
  - 以 PSP reference 配对内部付款，用 map 做 O(n) 比对
  - 差异分类：PSP 有、内部没有；内部有、PSP 没有；金额不符；状态不符（例如内部 unknown、PSP 成功）；重复
  - 输出报告：终端表格 + breaks.json
  - 可以自动处理的差异（内部 unknown、PSP 成功）产生建议动作，不自动修改
- 不包含：
  - 自动调帐
- 驗證項：
  - [ ] 测试：没有注入差异时，差异数为 0
  - [ ] 测试：假 PSP 注入的每一类差异都被正确分类
  - [ ] 测试：结算档的错误列不会中断整个对帐
  - [ ] 10 万笔比对 < 1 秒（benchmark）
- 提示：
  - 跨日交易：今天对不上，明天可能就会出现，要不要先挂起

### PR-14 结算报表
- 大小：S（1–2 小时）· 方式：手写 · 依賴：PR-13
- 背景：财务需要知道每家 PSP 每天实际会入帐多少钱。总额、手续费、退款、净额都要算得出来，也要跟银行实际入帐对得上。
- 實作範圍：
  - 依 PSP、结算日汇总：交易笔数、总额、手续费、退款、净额（全部用 money.Money）
  - 截帐时间与时区：交易日（Asia/Taipei）与结算日（UTC）的换算，T+1 / T+2
  - 预期净额与银行实际入帐（模拟数据）比对，列出差额
  - 输出 CSV
- 不包含：
  - 会计分录
- 驗證項：
  - [ ] 测试：手算的小数据集，汇总结果一致
  - [ ] 测试：跨越截帐时间的交易归到正确的结算日
  - [ ] 测试：不同币别不会被加在一起（回传 money.ErrCurrencyMismatch）
- 提示：
  - 时间一律存 UTC，只在显示与分组时转换时区

## M5

### PR-15 端对端故障演练 demo
- 大小：M（2–3 小时）· 方式：AI 辅助 · 依賴：PR-14
- 背景：用一个指令证明整个系统在故障下仍然正确：没有重复扣款、钱包余额正确、对帐对得起来。这是面试 demo 的主轴。
- 實作範圍：
  - make demo：启动 Postgres、两个假 PSP（开启所有故障注入）、服务本身
  - 产生负载：N 笔储值、付款、提领
  - 跑完后检查：没有重复扣款、钱包余额 = 已确认交易的总和、outbox 全部送出、对帐差异只有预期的那些
  - 输出摘要报告
- 不包含：
  - 压力测试
- 驗證項：
  - [ ] 全新 clone 后 make demo 一次成功
  - [ ] 换 3 个 seed 都通过所有检查
  - [ ] 录一段 1 分钟的终端画面
- 提示：
  - 先用小的 N 跑通，再加大

### PR-16 README 与面试故事
- 大小：S（1–2 小时）· 方式：一起写 · 依賴：PR-15
- 背景：面试官多半只看 README。每个概念都要能用「遇到什么问题、为什么这样解、有什么取舍」讲清楚，这也是这份练习的最终产出。
- 實作範圍：
  - 架构图：服务、假 PSP、Postgres、outbox relay、inquiry worker、对帐
  - 每个概念一段：问题、解法、取舍、对应的程式与测试位置
  - 「哪些手写、哪些 AI 辅助」说明
  - docs/demo.md：10 分钟 demo 剧本
- 不包含：
  - 行销文案
- 驗證項：
  - [ ] 每个概念都能不看稿讲 2 分钟
  - [ ] 请一个没看过的人（或独立 agent）只看 README，能说出系统怎么防止重复扣款
