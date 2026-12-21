# payrecon — Claude Code 工作說明

## 這個專案是什麼
面試用作品，也是金流設計概念的 Go 手寫練習：一個迷你的「錢包 + 支付」服務。
使用者透過外部金流商（PSP）儲值（on-ramp）、用錢包付款、提領回銀行（off-ramp）。
搭配一個可以注入故障（逾時、500、webhook 重複 / 亂序）的假 PSP，
逐一練習履歷上寫的概念：狀態機、冪等、結果不明處理、webhook、transactional outbox、
TCC 資金預留、saga 補償、支付路由、對帳與結算報表。
- 任務與進度（狀態以這裡為準）：https://claude.ai/artifact/VrytSkGAWrbuVPt7bSF6La
- Ticket 細節快照：docs/tasks.md

## 最重要的規則：分工（v2.1，12/19 定版）
以下分工取代舊版「Ivan 寫 spec 和測試」。

**Agent 負責**
- 列 ticket、整理 ticket 草稿（驗收條件用 EARS 格式）。
- 寫開發 spec，放在 PR description 上半部；依風險分 A/B/C 三級，只畫影響決策的圖。
- 依 Ivan 的情境表草擬 Go 單元測試和整合情境，先放空的型別和函式，對空實作跑出紅燈。
- 寫實作到全綠。
- PR 說明下半部補「實際做法與 spec 的差異」和證據（`go test -race`、`make integration` 先紅後綠、mutation、INV checker）。

**Ivan 負責**
- 讀票提問，定情境表和不變量定義。
- 四個關卡核准：
  1. ticket 草稿
  2. spec
  3. 失敗測試（確認紅的原因是斷言失敗，不是編譯或測試資料錯誤，然後鎖定）
  4. merge
- 招牌情境的測試由 Ivan 自己逐行改。

**規則**
- 實作 PR 不能改 `test/scenarios`、`test/integration`、`internal/invariants`；測試寫錯就開獨立的修測試 PR 給 Ivan 核准。
- PR 一律由 Agent 開；Ivan 負責 review、approve 和 merge。
- Agent 不 merge。

## 開始一個 ticket 時
1. 讀 docs/tasks.md 裡該 ticket 的背景、實作範圍、不包含、驗證項。
2. 用白話、三五句話確認範圍，列出要寫的函式簽名；需要我做的設計決定，附上優缺點與建議。
3. 照上面的四個關卡推進，每一關等 Ivan 核准才進下一關。
4. 完成後逐條對驗證項檢查，跑 `make check`。
5. 每個概念都要讓我能講出「實務上會遇到什麼問題、怎麼解、有什麼取捨」。

## 慣例
- 金額一律 int64 最小單位 + 幣別（internal/money），禁止 float。
- 錯誤用 error 回傳，不 panic；sentinel error 用 errors.Is 比對，訊息開頭小寫。
- 測試用 table-driven，並跑 `go test -race`。
- 時間一律存 UTC；需要測時間的地方注入 clock，不直接呼叫 time.Now。
- Commit 訊息以 ticket 開頭，例如 `PR-2: payment state machine`。
- 每個 ticket 一個分支、一個 PR，CI 綠燈且 Ivan 核准後由 Ivan merge。
- 完成後提醒我到進度 App 把狀態改成「完成」並勾驗證項。
- 你提出的設計被我修正、而且修正後確實更好時，把案例補進 `docs/ai-collaboration.md`（情境、你原本的提議、我的修正、最後的設計、為什麼更好、面試怎麼講）。
