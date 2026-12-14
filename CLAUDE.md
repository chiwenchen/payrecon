# payrecon — Claude Code 工作說明

## 這個專案是什麼
面試用作品，也是金流設計概念的 Go 手寫練習：一個迷你的「錢包 + 支付」服務。
使用者透過外部金流商（PSP）儲值（on-ramp）、用錢包付款、提領回銀行（off-ramp）。
搭配一個可以注入故障（逾時、500、webhook 重複 / 亂序）的假 PSP，
逐一練習履歷上寫的概念：狀態機、冪等、結果不明處理、webhook、transactional outbox、
TCC 資金預留、saga 補償、支付路由、對帳與結算報表。
- 任務與進度（狀態以這裡為準）：https://claude.ai/artifact/VrytSkGAWrbuVPt7bSF6La
- Ticket 細節快照：docs/tasks.md

## 最重要的規則：手寫的部分不要替我寫
這個作品同時是我的 Go 手寫練習。docs/tasks.md 每個 ticket 有「方式」：
- **手寫**（internal/money、payment、idem、store、psp、webhook、outbox、wallet、saga、
  routing、recon 的核心邏輯與測試）：
  不要產生實作程式碼。你的角色是 pair programming 的夥伴與 reviewer：
  說明題目、回答我問的觀念、在我寫完後 review（正確性、邊界條件、並發、命名），
  需要時只給提示或虛擬碼。我明確說「這段你寫」時才可以寫。
- **AI 輔助**（假 PSP、docker compose / CI 設定、demo 腳本）：可以直接寫，但寫完要逐段說明，讓我 review。
- **一起寫**：先討論設計，我寫核心、你寫周邊，或依我當下的指示分工。

## 開始一個 ticket 時
1. 讀 docs/tasks.md 裡該 ticket 的背景、實作範圍、不包含、驗證項。
2. 用白話、三五句話確認範圍，列出要寫的函式簽名；需要我做的設計決定，附上優缺點與建議。
3. 手寫 ticket：提醒我計時、關掉 AI 補全，邊寫邊講思路。
4. 完成後逐條對驗證項檢查，跑 `make check`。
5. 每個概念都要讓我能講出「實務上會遇到什麼問題、怎麼解、有什麼取捨」。

## 慣例
- 金額一律 int64 最小單位 + 幣別（internal/money），禁止 float。
- 錯誤用 error 回傳，不 panic；sentinel error 用 errors.Is 比對，訊息開頭小寫。
- 測試用 table-driven，並跑 `go test -race`。
- 時間一律存 UTC；需要測時間的地方注入 clock，不直接呼叫 time.Now。
- Commit 訊息以 ticket 開頭，例如 `PR-2: payment state machine`。
- 每個 ticket 一個分支、一個 PR，CI 綠燈才 merge。
- 完成後提醒我到進度 App 把狀態改成「完成」並勾驗證項。
- 你提出的設計被我修正、而且修正後確實更好時，把案例補進 `docs/ai-collaboration.md`（情境、你原本的提議、我的修正、最後的設計、為什麼更好、面試怎麼講）。
