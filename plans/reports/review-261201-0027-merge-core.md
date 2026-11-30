# Review Go core — merge upstream 3.15.0-beta.250

Người review: reviewer độc lập (nhóm Go core). Nhánh `merge-upstream-315`, mốc so sánh `077a9080` (fork) / `44072f20` (upstream) / `9836c2c0` (merge) / `718aea25` (fix sau merge).
Không sửa file nào. Không chạy `go test`; hai test mới chỉ được kiểm bằng cách đọc và bằng `go vet` (vet biên dịch cả file `_test.go`).

Lệnh đã chạy (Go 1.27.1 windows/amd64):

```
go build ./...                      ok, 56s
go build -tags sqliteonly ./...     ok
go vet ./internal/...                sạch
go vet ./cmd/                        sạch   (bắt buộc, để biên dịch gateway_subagent_cancel_scope_test.go)
```

## Phạm vi đã đọc

| File | Dòng / phần đã đọc |
|---|---|
| `cmd/gateway_methods.go` | 204–270 (`wireSubagentMethods`, `subagentCancelScope`, `SetCancelFn`) |
| `cmd/gateway_subagent_cancel_scope_test.go` | toàn bộ (51 dòng) |
| `internal/tools/subagent_control.go` | 150–265 (`GetTask`/`ListTasks`/`CancelTask`), 418–432 (`taskMatchesScope`) |
| `internal/tools/subagent_persist.go` | 34–110 (`persistCreate`, cột `session_key`) |
| `internal/tools/subagent_spawn.go` | 290–320 (`OriginSessionKey: ToolSessionKeyFromCtx`) |
| `internal/gateway/methods/subagents.go` | 28–60, 350–415 (`handleCancel`: live path vs orphan path) |
| `cmd/gateway.go` | 622–631, 943–949 (điểm wiring `wireSubagentMethods`) |
| `internal/http/providers.go` | 876–1000 (`handleUpdateProvider`), 932–939 (`settings`), đối chiếu `git show 44072f20:internal/http/providers.go` 803–860 |
| `internal/http/providers_test.go` | 730–764 (`TestProvidersHandlerUpdateMarshalsSettingsForStore`) |
| `internal/http/oauth_test.go` | 62–84 (`mockProviderStore.UpdateProvider`) |
| `internal/agent/adaptive_thinking.go` | toàn bộ (134 dòng) |
| `internal/agent/adaptive_thinking_test.go` | 1–146 |
| `internal/agent/loop_pipeline_callbacks.go` | 566–592 (đường `adaptive`) |
| `internal/channels/telegram/session_prefs.go` | 118–200 (`thinkingLevelList`, `normalizeThinkingLevel`) |
| `internal/channels/telegram/commands_prefs_test.go` | 110–150, 335–345 |
| `internal/tools/subagent_config.go` | 111–160 (`subagentLLMOptions`) |
| `internal/tools/subagent_params_test.go` | 104–200 |
| `internal/providers/reasoning_resolution.go` | toàn bộ |
| `internal/i18n/catalog_parity_test.go` | toàn bộ (172 dòng) |
| `internal/i18n/testdata/catalog_parity_baseline.json` | khoá `ko` (171) và `ru` (20) |
| `internal/i18n/{keys.go,catalog_en,vi,zh,ko,ru}.go` | 22–25 của 4 catalog, `MsgContextBudgetExceeded` |
| `internal/i18n/{git_keys_parity_test.go,telegram_keys_parity_test.go,context_budget_key_test.go}` | toàn bộ |
| `internal/pipeline/think_stage.go` | 73–175, 286–300 (`stopForContextBudget`), 555–561 |
| `internal/pipeline/prune_stage.go` | 15–60, 180–266 |
| `internal/pipeline/context_stage.go` | 25–45, 150–200 |
| `internal/pipeline/pipeline.go` | 40–140 |
| `internal/providers/ollama.go` | 285–325 (tool-call accumulation) |
| `internal/providers/anthropic.go` | 170–250, 290–340 |
| `internal/providers/anthropic_request.go` | 340–356 |
| `internal/providers/openai_request.go` | 60–100, 260–320 |
| `internal/config/config.go` | 682–700 (ContextPruningConfig), `type Config struct` (so khớp field với cả hai parent) |
| `internal/config/config_channels.go` | 60–75, 185–205, 275–285, 370–380, 448–456 |
| `internal/store/provider_store.go` | 34–130 (`ValidProviderTypes`, default model) |
| `internal/tools/security_policy_inherit.go` | toàn bộ |
| `cmd/gateway_agents.go` | 232–320 (`buildSubagentToolsRegistry`, `inheritParentPathPolicy`) |
| `internal/agent/loop_run.go` | 240–380, `internal/agent/loop_tracing.go` 440–472 |
| `cmd/gateway_cron.go` | 177–215, 335–380 |
| `internal/scheduler/queue.go` | 60–215 |
| `internal/heartbeat/ticker.go` | 290–310 |
| `internal/agent/skill_slash_command_matching.go` | 1–120 |
| `cmd/auth.go` | 40–55 |
| `plans/261130-2212-upstream-315-merge/{plan.md,assets/conflicts.txt,assets/auto-merged-both-sides.txt}` | đọc để đối chiếu phạm vi |
| `plans/reports/phase-03-merge-go-core-261201-0027.md`, `phase-04-merge-ui-i18n-docs-261201-0027.md` | đọc phần liên quan (`max`, ratchet) |

Spot-check xung đột (đối chiếu cả hai parent cho từng hunk): `think_stage.go`, `context_stage.go`, `prune_stage.go`, `ollama.go`, `anthropic.go`, `openai_request.go`, `config.go`, `config_channels.go`, `gateway_agents.go`, `loop_run.go`, `provider_store.go`, `scheduler/queue.go`, `skill_slash_command_matching.go`, `tools_invoke.go`, `web_search.go`, `pipeline.go`.

## Findings

| # | Severity | File:line | Vấn đề | Đề xuất |
|---|---|---|---|---|
| 1 | major | `cmd/gateway_cron.go:362-364` | **Mission cron chưa nhận ngữ nghĩa `RunOutcome.Failure()` của upstream.** Upstream thêm `Failure()` (`internal/scheduler/queue.go:93-101`) với hợp đồng "Automated consumers treat both as failed", và merge đã áp nó cho cron thường (`gateway_cron.go:202`) nhưng nhánh mission — code riêng của fork trong đúng file auto-merge `auto-merged-both-sides.txt:7` — vẫn chỉ kiểm `outcome.Err`. Một mission continuation bị guard ngân sách dừng (`internal/pipeline/think_stage.go:109/129/141` → `stopForContextBudget` trả `nil` + `StopReason`, xem `think_stage.go:291-297`) sẽ được coi là **thành công**: mission bị đặt lại `active` (`:367`) và nội dung gửi đi là câu thông báo `chat.context_budget_exceeded` (`:372`), job cron ghi nhận kết quả thành công. Đây đúng lớp "xung đột ngữ nghĩa ở file auto-merge" mà red-team của plan đã nêu. | `if err := outcome.Failure(); err != nil { return nil, err }` tại `:362`, giống `:202`. Nên thêm test cho nhánh mission với `RunOutcome{Result: &agent.RunResult{StopReason: "..."}}`. |
| 2 | minor | `internal/agent/adaptive_thinking.go:124-131`, `adaptive_thinking_test.go:141-146` | **Fix `effortRank("max")` là code chết; chẩn đoán trong `718aea25` và phase-03 không đúng.** `effortRank` chỉ được gọi ở `adaptive_thinking.go:103`, và đối số là `effort` do chính estimator sinh ra — chỉ có thể là `off/low/medium/high` (`:87-93`). Một agent cấu hình `max` không đi qua estimator (`loop_pipeline_callbacks.go:572-578`: chỉ khi `effort == "adaptive"`), nên "một agent `max` có thể bị hạ xuống" (phase-03 mục "Seam phía fork thiếu `max`") không xảy ra được. Nhánh `case "max"` không làm sai gì, nhưng test `TestEffortRankOrdersMaxAboveXHigh` khẳng định một tính chất mà không hành vi nào phụ thuộc, tạo cảm giác đã được bảo vệ. | Hoặc bỏ `case "max"` + test, hoặc giữ và sửa comment/commit message: hai chỗ sửa thật của seam này là menu `/thinking` (`session_prefs.go:127`) và forward cho subagent (`subagent_config.go:143`). |
| 3 | minor | `internal/i18n/catalog_parity_test.go:30-36` (doc), `catalog_ko.go:22-23`, `catalog_vi.go:22-23`, `catalog_zh.go:22`, `catalog_ru.go:22` | **Ratchet chỉ so key, không so bản dịch → false-pass bằng cách copy tiếng Anh.** Doc của test nói "adding a key to English without the other locales fails here until the key is translated", nhưng một entry `MsgFoo: "<nguyên văn tiếng Anh>"` thoả điều kiện key-tồn-tại và test xanh. Bằng chứng ngay trong cây: cả 4 locale đều có `MsgAgentDeleteVaultConflict` là chuỗi tiếng Anh dưới `// TODO(i18n): translate to xx`, và baseline không ghi gì cho nó. Hệ quả: người thêm key mới có thể "dịch" bằng copy và giữ build xanh, đúng thứ lỗi mà test tuyên bố chặn. | Thêm một test con: với mỗi locale khác `en`, báo lỗi nếu giá trị bằng `en` (trừ allowlist các chuỗi trùng hợp lệ: tên sản phẩm, `JSON`, `OAuth`…). Khi đó 4 entry `MsgAgentDeleteVaultConflict` phải vào allowlist/todo tường minh thay vì lọt. |
| 4 | minor | `internal/i18n/catalog_parity_test.go:69-72`, `:97-101`, `:142-162` | **Ratchet tự chỉ cho cách vượt rào.** `-update-i18n-baseline` ghi lại đúng trạng thái hiện tại (kể cả hồi quy), và chính thông báo lỗi khi phát hiện hồi quy lại khuyên chạy lệnh đó (`:99`). Không có kiểm tra "baseline chỉ được nhỏ đi", cũng không in delta, nên một lần chạy lại là xoá dấu vết của việc nợ tăng từ 171 lên N; diff trông như regenerate định kỳ. | Trong chế độ update, so số lượng với file cũ và `t.Errorf` khi tổng số khoá tăng (kèm danh sách khoá mới). Như vậy update vẫn dùng được khi dịch xong, còn thêm nợ thì phải cố ý. |
| 5 | nit | `cmd/gateway_methods.go:204-220` | Doc-comment của hai hàm bị dính làm một: block mô tả `wireSubagentMethods` chạy thẳng vào block mô tả `subagentCancelScope` (dòng 214) không có dòng trống, nên `subagentCancelScope` mang 16 dòng doc mở đầu bằng việc mô tả một hàm khác, còn `wireSubagentMethods` (`:232`) mất hẳn doc. | Chèn dòng trống trước `// subagentCancelScope builds…`. |
| 6 | nit | `internal/agent/adaptive_thinking_test.go:122-123` | Test tự mâu thuẫn: điều kiện so với `"  latest user  "` (giữ nguyên khoảng trắng, đúng hành vi hiện tại) nhưng message lỗi ghi `want "latest user"`. Ai đọc log fail sẽ đi sửa sai hướng. (Có trước merge, không phải do merge.) | Cho message khớp giá trị kỳ vọng, hoặc trim trong `lastUserMessage` rồi sửa cả hai. |
| 7 | nit | `internal/pipeline/pipeline.go:78` | Comment còn ví dụ đã hết đúng sau merge: "AbortRun: exit inner loop immediately (unrecoverable, e.g. over budget after compaction)". Merge đã lấy đúng bản upstream của `prune_stage.go` — không còn `AbortRun` khi quá budget (`prune_stage.go:214-232` chỉ log `still over budget after compaction`). | Bỏ ví dụ "over budget after compaction", hoặc thay bằng "truncation retries exhausted" như bản upstream. |

## Đã kiểm và thấy đúng

- **Bốn lỗi sửa sau merge**: (a) `internal/http/providers.go:939` `updates["settings"] = rawSettings` trùng đúng dòng upstream (`git show 44072f20:internal/http/providers.go`, dòng 852) và là mảnh duy nhất bị mất; test pin `providers_test.go:730-764` thật sự bắt được hồi quy vì mock assert `v.(json.RawMessage)` (`oauth_test.go:74-76`) — với `map[string]any` test panic chứ không pass im lặng. (b) `subagentCancelScope` map đúng ngữ nghĩa `taskMatchesScope` (`subagent_control.go:418-431`): `TenantID`↔`OriginTenantID`, `RootAgentKey`↔`ParentAgentKey`, `SessionKey`↔`OriginSessionKey`, và cột `session_key` đúng là `OriginSessionKey` (`subagent_persist.go:75`); hàm được wiring thật (`gateway.go:949`), `runtime_task_id` khớp hằng `asyncCompletionRuntimeKey` (`subagent_persist.go:17`). (c) `max` cho menu `/thinking` nhất quán với `NormalizeReasoningEffort` (`reasoning_resolution.go:131-136`) và cho subagent (`subagent_config.go:143`). (d) workflow release không thuộc nhóm này.
- **Ratchet i18n không lỗi thời**: tự parse `keys.go` (381 hằng) rồi so từng catalog — `en/vi/zh` đủ 381, `ko` 210 (thiếu 171), `ru` 361 (thiếu 20); baseline khớp chính xác: 0 hồi quy, 0 mục stale, 0 key lạ. `MsgContextBudgetExceeded` có đủ 5 bản dịch nên `think_stage.go:293` không rơi về tiếng Anh ở locale nào. `-update-i18n-baseline` ghi được file (package-relative `testdata/…`, `os.MkdirAll` + `os.WriteFile`, `:156-162`), output sắp xếp ổn định nên chạy lại không tạo diff.
- **Spot-check xung đột, giữ đúng cả hai phía**: `context_stage.go` giữ `SenderID/UserID` cho hook của upstream và vẫn đặt phép tính `OverheadTokens` ở cuối (sau `AutoInject`) theo lý của fork; `prune_stage.go` nhận `ErrNotCompacted`/`Compact.Unavailable`, bỏ `AbortRun`, vẫn giữ cap `MaxCompactionsPerSession` của fork; `ollama.go:301` giữ fix thu tool-call ở mọi chunk của upstream (`!resp.Done || len(acc.ToolCalls)==0`) cùng `ollamaToolProperty`/`toStringSlice`; `anthropic.go:243` gộp beta header interleaved-thinking của upstream với `betas` OAuth của fork, giữ `preserveAnthropicToolContent` + `model_context_window_exceeded`; `config.go` `type Config struct` bằng đúng tập field của fork và là superset của upstream (không mất field nào); `config_channels.go` có `Mattermost` (kèm `APIBaseForType`/`HasAnyProvider` cho `api_route`, `requesty`); `gateway_agents.go:257` gọi `inheritParentPathPolicy` trước khi register nên hardening chống "subagent reach rộng hơn parent" của upstream có hiệu lực; `loop_run.go:294` dùng `runTraceStatus` nên run bị pipeline dừng vẫn ghi trace `error`.
- **Quét ba chiều trên 44 file xung đột**: mọi dòng upstream thêm đều có mặt trong cây merge, trừ các trường hợp đã kiểm bằng tay và là false positive (reflow khoảng trắng ở `nodes.json`/`catalog_*`, code bị di chuyển trong `prune_stage`/`ollama`/`anthropic`, `openai_request.go` gate `minimax-m3.1-flash` thực tế có ở `:284`, `web_search.go` vẫn còn `serply`).
- **`store/provider_store.go`**: 48 `Provider*` type trong merge ⊇ 46 của fork và 33 của upstream, default model upstream (`MiniMax-M3.1-Flash`) được giữ.

## Optional

- `internal/tools/subagent_config.go:143`: phần thứ ba của seam `max` (forward cho subagent) không có test — `subagent_params_test.go` chỉ phủ `"high"` và `"banana"`, trong khi hai phần kia đều được pin. Rất dễ quay lại như cũ mà không ai biết.
- `cmd/auth.go:47`: câu trợ giúp vẫn ví dụ `gpt-5.5`, upstream đã đổi thành `gpt-6.1-sol`. Thuần chữ, không ảnh hưởng hành vi.
- `internal/tools/delegate_completion_ledger.go:63-67`: row của delegation không có `runtime_task_id`, nên `subagents.cancel` trên một delegation luôn rơi vào orphan path (`gateway_methods.go:255-257` → `methods/subagents.go:398-402`) và báo "cancelled" trong khi delegation vẫn chạy. Hành vi này là của upstream, không do merge, nhưng nó là cùng một hố mà fix `subagentCancelScope` vừa bịt cho task do chat spawn.
- `internal/tools/security_policy_inherit.go:51-73`: `InheritPathPolicy` đọc `allowedPrefixes/deniedPrefixes` của parent trong khi `AllowPaths/DenyPaths` (`filesystem.go:63-70`) append không có mutex. Nếu một lần reload cấu hình đụng vào tool của parent đúng lúc spawn subagent thì có race đọc/ghi slice. Có sẵn từ upstream; chỉ đáng xử lý nếu fork có đường reload mutation runtime.
