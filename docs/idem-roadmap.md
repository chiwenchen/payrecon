# internal/idem 開發清單

PR-3（冪等鍵與可恢復執行）拆成小步驟，一次只加一個概念。

**每一步的流程**
1. Claude 寫好 placeholder（新的型別與函式簽名）和 Go 測試。
2. 你實作，目標是跑通這一步的所有測試（`go test -race ./internal/idem/`）。
3. Claude review、總結，必要時調整後面的步驟。

**原則**
- 每一步只改這一步需要的 API；舊的測試在 API 改變時由 Claude 一起更新。
- Store 的測試放在 `store_suite_test.go` 的共用測試組，PR-4 的 Postgres 版本重跑同一組。
- 不用 release / rollback 刪紀錄：失敗時保留進度，重試從斷點繼續，每一步都必須冪等。

| 步驟 | 主題 | 狀態 |
|---|---|---|
| 0 | MVP：同一個 key 只處理一次 | 完成 |
| 1 | 請求指紋與 key 誤用 | 完成 |
| 2 | 失敗後解鎖，保留紀錄 | 完成 |
| 3 | Runner 與 recovery point | 下一步 |
| 4 | 鎖的 owner token | 待辦 |
| 5 | 鎖的期限（lease）與當機接手 | 待辦 |
| 6 | History：每次嘗試的詳細紀錄 | 待辦 |
| 7 | 不用重試的失敗（PermanentError） | 待辦 |
| 8 | 紀錄過期（TTL） | 待辦 |
| 9 | 防禦性複製 | 待辦 |
| 10 | HTTP middleware | 待辦 |
| 11 | 請求被取消時仍要解鎖 | 待辦 |
| 12–14 | PR-3b：worker | 待辦 |

---

## 0. MVP：同一個 key 只處理一次

**目標**：第一次收到某個 key 才處理；處理中再收到回 `ErrInProgress`；處理完再收到就回傳存下的回應。

**API**
- `Key{UserID, TxnID}`、`Response{StatusCode, Body}`、`Record{Key, Completed, Response}`
- `Store`：`Acquire(ctx, key) (Record, error)`、`Complete(ctx, key, resp) error`
- `MemoryStore`、`NewMemoryStore()`
- 錯誤：`ErrInvalidKey`、`ErrInProgress`、`ErrNotFound`、`ErrAlreadyCompleted`

**實作細節**
- `map[Key]Record` + `sync.Mutex`；`Key` 是只有字串欄位的 struct，可以直接當 map 的 key。
- `Acquire` 的「查有沒有紀錄」和「建立紀錄」必須在同一次加鎖裡完成。
- `Complete` 不能覆蓋已完成的回應。

**設計考量**
- 呼叫者用 `rec.Completed` 判斷「該執行」還是「該重播」，不需要第三個回傳值。
- MVP 不處理失敗：處理中途出錯，這個 key 會一直是 in progress（步驟 2 解決）。

**Review 結果**：9 個測試全部通過（`-race`，覆蓋率 100%）。留待之後處理：回傳的 `Response.Body` 與 store 共用記憶體（步驟 9）；失敗後紀錄卡在處理中（步驟 2）。

**Test cases**（`store_suite_test.go`，已寫好）
- 第一次 Acquire → `Record{Key: key}`、Completed 是 false
- 處理中再 Acquire → `ErrInProgress`
- Complete 後 Acquire（兩次）→ 回傳存下的回應
- Complete 不存在的 key → `ErrNotFound`
- Complete 兩次 → `ErrAlreadyCompleted`，回應維持第一次的
- 同 TxnID、不同 UserID → 互不影響
- UserID 或 TxnID 是空的 → Acquire、Complete 都回 `ErrInvalidKey`
- 100 個 goroutine 同時 Acquire 同一個 key → 剛好 1 個成功、99 個 `ErrInProgress`（`-race`）
- 模擬 handler：同一個請求送兩次，handler 只執行一次，兩次回應相同

---

## 1. 請求指紋與 key 誤用

**目標**：同一個 key 被用在不同的請求時回 `ErrKeyReused`（HTTP 422），而不是回傳別的請求的結果。

**建議做法**
- `HashRequest(method, path string, body []byte) (string, error)`：SHA-256(method + path + 正規化的 JSON body)，回傳 hex。
- `canonicalJSON(body)`：解析後重新編碼，物件的 key 排序、去掉多餘空白。
- `Acquire(ctx, key, requestHash)`：紀錄多存 `RequestHash`；同 key 不同 hash → `ErrKeyReused`。

**實作細節**
- 用 `json.Decoder` + `UseNumber()` 解析，數字保留原字串，大數字不會變成 float64 而失去精度。
- `json.Marshal` 輸出 `map` 時會自動排序 key。
- method、path、body 之間要有分隔，避免 `"POST" + "/a"` 和 `"POS" + "T/a"` 拼出相同字串。

**設計考量**
- 指紋要包含 API 路徑，否則同一個 body 打到不同 API 會被當成重送。
- 檢查順序：先比對指紋，再看是否完成或處理中。key 用錯時，即使紀錄已完成也要回 422，不能重播別人的回應。
- `1` 和 `1.0` 算不算相同？`UseNumber` 會把它們當成不同，這是比較保守的選擇。

**Review 結果**：測試全部通過（`-race`，覆蓋率 98%；沒測到的是 `json.Marshal` 失敗的防禦性分支）。`canonicalJSON`、`HashRequest` 依使用者要求由 Claude 實作，`Acquire` 與 `validateKey` 為手寫。待改：`Complete` 的 key 檢查移到加鎖之前（步驟 2 一起改）。

**API 變更**
- `Record.RequestHash`；`Acquire(ctx, key, requestHash)`
- 新錯誤：`ErrKeyReused`（422）、`ErrInvalidRequestBody`（400）
- `fingerprint.go`：`HashRequest`、`canonicalJSON`

**Test cases**（`fingerprint_test.go`、`store_suite_test.go`，已寫好）
- 格式：64 個小寫 hex 字元；同樣的輸入得到同樣的 hash
- 相同：欄位順序、空白換行、巢狀欄位順序、陣列裡的物件欄位順序、空 body 與只有空白的 body
- 不同：金額、陣列順序、path、method、method/path 切分不同、path/body 切分不同、差 1 的大整數、`1` vs `1.0`、數字 vs 字串、空 body vs `{}`、`null` 欄位 vs 沒有欄位
- 不合法的 body → `ErrInvalidRequestBody`，hash 是空字串：截斷、不是 JSON、後面多出資料、兩個值、多餘的逗號
- `canonicalJSON`：排序 key、去掉空白、巢狀排序、數字保留原樣、純量值、空輸入
- Store：第一次 Acquire 存下 RequestHash；同 key 不同 hash → 處理中或已完成都是 `ErrKeyReused`，原本的請求仍可完成或重播；100 個 goroutine 一半送 A、一半送 B → 1 個成功、同一種請求 `ErrInProgress`、另一種 `ErrKeyReused`

**提示**
- 檢查後面有沒有多出資料：`Decode` 之後再呼叫一次 `dec.Token()`，應該要拿到 `io.EOF`
- 分隔方式可以用長度前綴（`len:value|`）或不會出現在 method、path 裡的字元
- `ErrKeyReused` 的檢查要放在「是否完成」之前

---

## 2. 失敗後解鎖，保留紀錄

**目標**：處理失敗時不刪除紀錄，只解鎖；用同一個 key 重試時可以再次取得這筆紀錄。

**建議做法**
- `Record` 加 `Locked bool`；`Unlock(ctx, key) error`。
- `Acquire`：紀錄存在但沒上鎖 → 上鎖並回傳這筆既有的紀錄（不是新建）。
- 呼叫者在 Acquire 成功後 `defer store.Unlock(...)`。

**實作細節**
- Unlock 已完成的紀錄 → no-op，回 nil（成功路徑也會執行 defer）。
- Unlock 不存在的 key → `ErrNotFound`。

**設計考量**
- 為什麼不刪紀錄：刪掉就失去進度，下一步的 recovery point 才有意義。
- 已完成的紀錄 `Locked` 一律是 false。

**API 變更**
- `Record.Locked`；`Store.Unlock(ctx, key) error`；`Complete` 同時解鎖
- `Acquire` 的判斷順序：key 不合法 → 沒有紀錄（建立並上鎖）→ 指紋不同 → 已完成（重播）→ 已上鎖（`ErrInProgress`）→ 未上鎖且未完成（重新上鎖並回傳，呼叫者重新處理）

**Test cases**（`store_suite_test.go`，已寫好）
- 第一次 Acquire 回傳的紀錄 `Locked: true`
- Acquire → Unlock → Acquire → 成功、回傳同一筆紀錄並重新上鎖；再 Acquire → `ErrInProgress`
- Unlock 已完成的紀錄 → nil，之後仍然重播
- Unlock 兩次 → 都是 nil
- Unlock 不存在的 key → `ErrNotFound`；key 不合法 → `ErrInvalidKey`
- Complete 之後紀錄不再上鎖
- Unlock 後用不同的指紋 Acquire → `ErrKeyReused`
- Unlock 後 100 個 goroutine 同時 Acquire → 剛好 1 個成功
- 模擬 handler：第一次失敗（defer Unlock）→ 重試成功 → 第三次重播；handler 共執行 2 次

---

## 3. Runner 與 recovery point

**目標**：一個操作分成多個步驟，每完成一步就存恢復點；重試時從失敗的那一步繼續，前面的步驟不重做。

**建議做法**
- `Step{Name string; Run func(ctx, rec Record) error}`，每一步都必須冪等。
- `Record` 加 `RecoveryPoint string`（最後完成的步驟，初始為 `"started"`）和 `Request []byte`（原始請求，給 worker 用）。
- `Store.SaveRecoveryPoint(ctx, key, point) error`
- `NewRunner(store, respond, steps...) (*Runner, error)`；`Runner.Run(ctx, rec) (Response, error)`：從恢復點的下一步開始執行，全部完成後呼叫 `respond` 產生回應並 `Complete`。

**實作細節**
- `NewRunner` 檢查：至少一個步驟、步驟名稱不可重複、不可使用保留字 `"started"`。
- 紀錄裡的恢復點不屬於任何步驟 → 回傳錯誤，不要猜。
- 步驟失敗 → 直接回傳錯誤，恢復點停在上一步。

**設計考量**
- Runner 不知道是誰呼叫它的（middleware 或 worker），兩者共用同一套邏輯。
- `Record.Response` 只有一個：它是回給客戶端的最終回應，不是每一步的結果。每一步的結果寫進業務資料表（唯一的事實來源，後面的步驟從這裡讀）並記在 History（步驟 6）；冪等層只記「做到哪一步」，不存業務資料。測試時假步驟用一個 map 模擬業務表。
- 業務資料和恢復點要在同一個 DB transaction 寫入，PR-4 才做；記憶體版本先分開呼叫。
- 外部呼叫（PSP）無法放進 transaction，所以那一步要先查詢再送出（PR-6）。

**Test cases**
- 3 個步驟全部成功 → 依序各執行一次，紀錄完成，恢復點是最後一步
- 第 2 步第一次失敗 → 恢復點停在第 1 步；重試時第 1 步不執行，第 2、3 步各執行一次
- 每一步都失敗一次再成功 → 每一步剛好成功一次
- 已完成的紀錄交給 Run → 不執行任何步驟，回傳存下的回應
- 恢復點不存在於步驟清單 → 錯誤
- `NewRunner`：沒有步驟、名稱重複、使用 `"started"` → 錯誤
- `respond` 失敗 → 紀錄不完成，重試時只重跑 `respond`

---

## 4. 鎖的 owner token

**目標**：只有持有鎖的人可以寫入或解鎖，避免「鎖已經被別人接手，原本的請求還繼續寫」。

**建議做法**
- Acquire 時產生隨機 token，存在 `Record.LockOwner` 並回傳。
- `SaveRecoveryPoint`、`Complete`、`Unlock` 都多一個 `owner` 參數；不符 → `ErrLockLost`（Unlock 則是 no-op）。

**實作細節**
- token 用 `crypto/rand` 產生 16 bytes 再轉 hex，不要用遞增數字或時間。
- Unlock 時 owner 不符 → 回 nil、不做事：defer 的呼叫不應該因為鎖已被接手而報錯。

**設計考量**
- 這是「fencing token」的概念：寫入時要證明自己還持有鎖。
- PR-4 延伸：業務資料的寫入也要帶 owner 條件（`UPDATE ... WHERE lock_owner = $1` 或樂觀鎖 version），跟恢復點在同一個 transaction，舊的持有者寫不進任何東西。
- 步驟 5 加入期限之後，這一步才真正有用；先做這一步，是為了讓步驟 5 的測試容易寫。

**Test cases**
- 錯的 owner 呼叫 SaveRecoveryPoint、Complete → `ErrLockLost`，紀錄不變
- 錯的 owner 呼叫 Unlock → nil，鎖仍然被原本的人持有
- 每次 Acquire 拿到的 token 都不同
- 正確的 owner → 行為跟步驟 3 一樣

---

## 5. 鎖的期限（lease）與當機接手

**目標**：持有鎖的程式當掉時，鎖過期後別人可以接手，不會永遠卡在處理中。

**建議做法**
- `NewMemoryStore(now Clock, lease time.Duration)`，`Clock` 是 `func() time.Time`。
- `Record.LockedUntil`；Acquire：上鎖中且還沒過期 → `ErrInProgress`；已過期 → 換新的 owner 接手。
- `SaveRecoveryPoint` 成功時延長期限。

**實作細節**
- 所有時間都從注入的 `now()` 取得，不直接呼叫 `time.Now`，並一律用 UTC。
- 過期判斷用 `!now.Before(LockedUntil)`，剛好等於期限時視為已過期，邊界要寫測試。

**設計考量**
- 期限要比最慢的一步還長，否則還在處理的請求會被別人接手，兩邊同時執行。
- **有期限的鎖無法 100% 保證互斥**（處理太慢、GC 暫停、網路延遲、時鐘不準），所以採多層防護：
  1. 每一步的 `ctx` 都有逾時，而且比鎖的期限短：處理者會先停下來，不會做到鎖過期。
  2. 續約（heartbeat）：處理期間定期延長鎖；續約拿到 `ErrLockLost` 就取消自己的 `ctx`、停止處理。
  3. fencing token（步驟 4）：舊的持有者寫入會被拒絕。
  4. 每一步冪等：外部副作用（PSP）靠「先查詢 + 同一個冪等鍵」，即使兩邊同時執行也只扣一次。
- 面試重點：鎖是效能優化，正確性靠 fencing token 和冪等。
- 舊的持有者恢復後，寫入時會拿到 `ErrLockLost`（靠步驟 4 的 owner）。

**Test cases**（用假時鐘）
- 上鎖 29 秒後 Acquire → `ErrInProgress`；30 秒 → 接手成功，owner 不同
- 接手後，舊 owner 寫入 → `ErrLockLost`；舊 owner Unlock → no-op
- SaveRecoveryPoint 後期限延長：第 1 步在 20 秒完成，40 秒時別人 Acquire → `ErrInProgress`
- 接手者從恢復點繼續，不重做已完成的步驟
- `Runner` 給每一步的 `ctx` 有逾時：步驟超過逾時會被取消，回傳可重試的錯誤
- 續約：長時間的步驟執行中，鎖會被延長，別人 Acquire 得到 `ErrInProgress`
- 續約失敗（鎖已被接手）→ 正在執行的步驟的 `ctx` 被取消，之後的步驟不會執行
- `NewRunner` 檢查：步驟逾時必須小於鎖的期限，否則回傳錯誤

---

## 6. History：每次嘗試的詳細紀錄

**目標**：每一步的每一次嘗試都留下紀錄，方便除錯、對帳，以及之後 worker 判斷重試次數。

**建議做法**
- `HistoryEntry{Step, Attempt, Status, Error, Detail json.RawMessage, At}`；`Record.History []HistoryEntry`。
- `Step.Run` 改成回傳 `(json.RawMessage, error)`，成功時的 detail 寫進 history。
- `Store.AppendHistory(ctx, key, owner, entry)`：記錄失敗，不移動恢復點；`SaveRecoveryPoint` 同時追加成功的 entry。

**實作細節**
- `Attempt` = 這一步在 history 裡出現的次數 + 1。
- 只追加、不修改；`At` 用注入的時鐘。

**設計考量**
- 不存卡號、CVV 等敏感資料，`Error` 只存訊息。
- Postgres 存成 JSONB；如果之後要查詢，或重試次數很多導致太大，再考慮改成獨立的表。

**Test cases**
- 第 2 步失敗一次再成功 → history：step1 成功(1)、step2 失敗(1)、step2 成功(2)、step3 成功(1)
- 失敗的 entry 有 Error；成功的 entry 有 Detail
- 失敗不移動恢復點
- `At` 等於假時鐘的時間

---

## 7. 不用重試的失敗（PermanentError）

**目標**：區分「可以重試」和「重試也沒用」（例如卡片被拒）。後者要存下 4xx 回應並結束，重試時直接回傳同樣的結果。

**建議做法**
- `type PermanentError struct { Response Response; Err error }`，實作 `Error()`、`Unwrap()`。
- Runner：步驟回傳的錯誤用 `errors.As` 判斷是不是 `PermanentError` → 用它的 Response 呼叫 Complete；其他錯誤 → 保留進度。

**設計考量**
- 預設是「可以重試」：不確定時保留進度，比錯誤地結束安全。
- PermanentError 也要記進 history。

**Test cases**
- 第 2 步回傳 PermanentError(402) → 紀錄完成，回應是 402，第 3 步沒執行
- 之後重送 → 直接回傳 402，不執行任何步驟
- 包了好幾層的 PermanentError（`fmt.Errorf("...: %w", perr)`）也能被辨認
- 一般錯誤 → 紀錄未完成，可以重試

---

## 8. 紀錄過期（TTL）

**目標**：紀錄保留一段時間（例如 24 小時），過期後同一個 key 視為新的請求。

**建議做法**
- `NewMemoryStore(now, lease, ttl)`；`Record.CreatedAt`、`ExpiresAt`。
- Acquire 遇到已過期的紀錄 → 當成不存在，建立新的。

**設計考量**
- 過期的紀錄如果還沒完成怎麼辦？當成新的請求可能會重複處理。建議：只有已完成的紀錄才會過期；未完成的交給 worker 處理或標記人工處理。
- 清掉過期紀錄是另外的清理工作（PR-4 用排程刪除），不在請求路徑上做。

**Test cases**
- 完成後 23 小時 59 分重送 → 回傳存下的回應；24 小時 → 新的紀錄
- 過期後指紋不同也可以使用（視為新請求）
- 未完成的紀錄超過 24 小時 → 不會被當成新的（依上面的建議）

---

## 9. 防禦性複製

**目標**：store 回傳的資料，呼叫者修改後不會影響 store 裡存的內容，反之亦然。

**建議做法**
- 存進和取出時都複製 `[]byte`（Body、Request）和 slice（History）。
- `bytes.Clone`、`slices.Clone`（Go 1.21+）。

**設計考量**
- struct 是值複製，但裡面的 slice 仍然指向同一塊記憶體，這是 Go 常見的陷阱。

**Test cases**
- 修改 Acquire 回傳的 `Response.Body` → 再次 Acquire，內容不變
- Complete 之後修改傳進去的 Body → 存下的內容不變
- 修改回傳的 History → store 不變
- 用 `-race` 跑：多個 goroutine 同時讀取已完成的紀錄並修改回傳值

---

## 10. HTTP middleware

**目標**：把上面的邏輯接到 HTTP：讀 header、算指紋、Acquire、defer Unlock、重播或執行 Runner、把錯誤轉成狀態碼。

**建議做法**
- `Middleware(store Store, runner *Runner) http.Handler`
- header：`Idempotency-Key`（TxnID）、`X-User-ID`（還沒有登入機制，先用 header）

**實作細節**
- 狀態碼對應：缺 header → 400；body 不是 JSON → 400；`ErrInProgress` → 409；`ErrKeyReused` → 422；可以重試的失敗 → 503 並附上 `Retry-After`。
- 用 `io.LimitReader` 限制 body 大小。
- 重播時回傳存下的狀態碼和 body，加上 header `Idempotent-Replayed: true`。

**設計考量**
- middleware 只掛在會改變資料的 API；GET 不需要。
- 錯誤回應不能洩漏內部錯誤訊息。
- 重播要留下清楚的紀錄：沒有指紋時，同一個 key 被用在不同請求，會把第一筆的成功回應重播給第二筆；我們的資料庫沒有第二筆，但呼叫方和 API log 都顯示成功，排查時容易誤判成「資料沒寫進去」。所以：
  - 重播的回應加 `Idempotent-Replayed: true`
  - API log 記 `replayed=true` 和原始請求的時間或 request id
  - 被指紋擋下的 422 記 log：key、存下的 hash 與這次的 hash，方便找出有 bug 的客戶端
- API 設計可考慮「先建立 pending 交易、由伺服器發 txn_id，再確認」（Stripe PaymentIntent 的做法）：確認時金額由伺服器保存，客戶端無法沿用舊 ID；建立那一步和其他由客戶端帶 key 的 API 仍用指紋多一層防護。

**Test cases**（`httptest`）
- 沒有 `Idempotency-Key` 或 `X-User-ID` → 400
- 同一個請求送兩次 → 步驟只執行一次，第二次有 replayed header，兩次 body 相同
- 同 key 不同 body → 422；同 key 不同 path → 422
- 處理中再送 → 409
- 步驟失敗 → 503；重送 → 從斷點完成，回 201
- PermanentError → 402；重送 → 402
- body 超過上限 → 413

---

## 11. 請求被取消時仍要解鎖

**目標**：客戶端斷線時，請求的 ctx 會被取消，但 defer 的 Unlock 仍然要成功，否則要等鎖過期才能重試。

**建議做法**
- defer 裡用 `context.WithoutCancel(ctx)`（Go 1.21+），必要時再加一個短的逾時。

**設計考量**
- 記憶體版本不看 ctx，這一步要等 Postgres 版本才真正有影響；先寫好測試，PR-4 會用到。

**Test cases**
- 用一個會檢查 `ctx.Err()` 的 store 包裝：請求 ctx 已取消，Unlock 仍然成功
- 步驟執行中 ctx 被取消 → 步驟回傳錯誤、進度保留、鎖被釋放，馬上重試不會 409

---

## 12–14. PR-3b：worker

**12. 找出卡住的紀錄**：`ListStale(ctx, limit)` 回傳未完成且鎖已過期（或沒上鎖）的紀錄，依建立時間排序。
- Test cases：完成的不回傳；上鎖中的不回傳；鎖過期的會回傳；limit 生效

**13. Worker.RunOnce**：ListStale → Acquire → 用同一個 Runner 從斷點繼續 → Unlock。
- Test cases：同步請求失敗後用戶沒有重送，worker 會完成；worker 和用戶重送同時接手同一筆，步驟不會重複執行（`-race`）；Acquire 拿到 `ErrInProgress` 就跳過

**14. 重試上限與 Worker.Run**：依 history 的嘗試次數加上指數退避，超過上限標記 `needs_review`，之後不再被撈；`Run(ctx, interval)` 定期執行，ctx 取消時停止。
- Test cases：超過上限 → needs_review，不再被撈；退避時間還沒到不會重試；ctx 取消後 goroutine 結束（沒有洩漏）
