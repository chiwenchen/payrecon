# payrecon — Claude Code 工作說明

## 這個專案是什麼
面試用作品：發卡方案的三方對帳引擎（內部 ledger × 卡組織清算檔 × 銀行結算單），
加上一層 MCP + AI agent 來調查對不上的帳，最後由人工核准才寫帳。
- 規格：https://claude.ai/artifact/A9n1wqcBA8LM1rx74mtaqh
- 任務與進度（狀態以這裡為準）：https://claude.ai/artifact/VrytSkGAWrbuVPt7bSF6La
- Ticket 細節快照：docs/tasks.md

## 最重要的規則：手寫的部分不要替我寫
這個作品同時是我的 Go 手寫練習。docs/tasks.md 每個 ticket 有「方式」：
- **手寫**（internal/money、ledger、ingest、recon、approve 的核心邏輯與測試）：
  不要產生實作程式碼。你的角色是 pair programming 的夥伴與 reviewer：
  說明題目、回答我問的觀念、在我寫完後 review（正確性、邊界條件、並發、命名），
  需要時只給提示或虛擬碼。我明確說「這段你寫」時才可以寫。
- **AI 輔助**：可以直接寫，但寫完要逐段說明，讓我 review。
- **一起寫**：先討論設計，我寫核心、你寫周邊，或依我當下的指示分工。

## 開始一個 ticket 時
1. 讀 docs/tasks.md 裡該 ticket 的背景、實作範圍、不包含、驗證項。
2. 用三五句話確認範圍，有不清楚的先問。
3. 手寫 ticket：提醒我計時、關掉 AI 補全，邊寫邊講思路。
4. 完成後逐條對驗證項檢查，跑 `make check`。

## 慣例
- 金額一律 int64 最小單位 + 幣別，禁止 float。
- 錯誤用 error 回傳，不 panic；sentinel error 用 errors.Is 比對。
- 測試用 table-driven，並跑 `go test -race`。
- Commit 訊息以 ticket 開頭，例如 `PR-1: Money type with minor units`。
- 每個 ticket 一個分支、一個 PR，CI 綠燈才 merge。
- 完成後提醒我到進度 App 把狀態改成「完成」並勾驗證項。
