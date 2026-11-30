# Phase 3 — Merge Go core và wiring

Status: Done
Date: 2026-12-01
Merge commit: `9836c2c0` (`feat(upstream): merge v3.15.0-beta.250`)
Follow-up fixes: `718aea25` (`fix(merge): restore upstream wiring the merge dropped`)

## Kết quả

| Chỉ số | Giá trị |
|---|---|
| Xung đột có marker đã resolve | 45 (32 file Go, 13 file docs/web) |
| File auto-merge đã audit từng file | 78/78, có verdict |
| File fork bị xoá bởi merge | 0 (`git diff --diff-filter=D 077a9080 HEAD` rỗng) |
| Gap thật do merge | 2 (provider settings, `subagents.cancel`) — đã sửa |
| Seam thiếu wiring ở phía fork | 3 (`max` reasoning) + 1 (`cmd.CommitSHA`) — đã sửa |
| `go build ./...` | pass |
| `go build -tags sqliteonly ./...` | pass |
| `go vet ./...` | pass |
| Hồi quy test so với baseline | 0 |

## Xung đột Go

Toàn bộ 32 file Go được resolve theo hướng "giữ ý của cả hai bên", không chọn phe nào. Các điểm đáng ghi lại:

- `internal/config/config.go` giữ `FreshResultCapTokens` của fork và comment mới của upstream; `config_channels.go` thêm `APIRoute` và `Requesty` trước 13 provider riêng của fork.
- `internal/store/provider_store.go` hợp nhất hằng số, default và enabled-map của hai bên.
- `internal/providers/anthropic.go` nhận OAuth beta của upstream cùng `anthropicManualThinking` của fork; `ollama.go` giữ watchdog và `RetryDoFor` của fork, đồng thời nhận cơ chế gom tool-call theo từng chunk của upstream.
- `internal/pipeline/think_stage.go` phát `emitBudgetExceeded` rồi mới `stopForContextBudget` trên cả hai nhánh ngân sách; `context_stage.go` bỏ khối overhead sớm của upstream và giữ một lần gọi `budgetOverheadTokens` ở vị trí cuối của fork (test của cả hai bên cùng pass).
- `internal/i18n/*` union rồi dedupe (4 key trùng mỗi catalog, Go coi key trùng trong map literal là lỗi biên dịch nên bắt buộc phải dedupe), và bổ sung `MsgVerifierIncomplete` cho `catalog_ko.go` và `catalog_ru.go` — đây là gap thật duy nhất ở tầng i18n.
- `internal/scheduler/queue.go` bỏ khối `parentCtx` của fork vì upstream đã xoá field đó.
- Các call-site test được sửa theo chữ ký mới: `ListByParent` 3→4 tham số (3 file), stub `ListDelegationsByChat` (2 file), `GetBudgetUsage` trong `fakeToolUsageCapStore`, arity `makeCronJobHandler`.

## Audit 78 file auto-merge

Chia 4 nhóm, mỗi nhóm một report riêng, phương pháp: đọc `git diff upstream-315-base 44072f20 -- <file>`, so với `git diff 077a9080 HEAD -- <file>`, rồi lần theo từng symbol mới sang nơi sản xuất và nơi tiêu thụ.

| Nhóm | File | Report | Kết luận |
|---|---|---|---|
| A | 16 (workflow, Makefile, `cmd/*`, docs) | `phase-03-audit-a.md` | 16 OK |
| B | 27 (`internal/agent`, `config`, `gateway`, `hooks`, `pipeline`, `providers`, i18n catalog) | `phase-03-audit-b.md` | 27 OK |
| C | 14 (`internal/store`, `internal/tools`, usage caps, vault, protocol) | `phase-03-audit-c.md` | 13 OK, 1 GAP |
| D | 21 (web protocol, providers, 15 file locale, 4 component) | `phase-03-audit-d.md` | 21 OK |

Gap nhóm C là gap thật: upstream thêm `TaskScope.SessionKey`/`Administrative` và luật so khớp theo session, còn RPC `subagents.cancel` của fork vẫn dựng scope ba trường. Task spawn từ chat luôn có origin session khác rỗng, nên phép so khớp không bao giờ đúng, handler rơi vào nhánh orphan, đánh dấu row `cancelled` và trả về thành công trong khi run vẫn tiếp tục chạy. Đã sửa bằng cách truyền session đọc từ chính row đã được handler authorize (`cmd/gateway_methods.go`), kèm test khoá lại hợp đồng đó (`cmd/gateway_subagent_cancel_scope_test.go`).

## Wiring tính năng mới

`phase-03-wiring-backend.md` (17 mục) và `phase-03-wiring-ui.md` (10 mục) trace từng tính năng từ entry point tới code mới.

- 16/17 mục backend WIRED: Bitrix24 imbot v2 + media hai chiều, behavior sidecar delivery overrides, skill `workspace-organizing`, skill manage grants, packages update (GitHub binaries + pip/npm), ChatGPT OAuth catalog, các fix #1662 / #1649 / #1627, security remediation, SecureCLI npm binaries, Pancake routing, skill grant tenant isolation, provider switching, Serply, Requesty/API Route, vault link dedupe.
- 9/10 mục UI WIRED: task UUID copy, Retry/Cancel task, behavior UX simplification, skill grants dashboard, packages update UI, permanent pairing, Requesty/APIRoute, GPT Image 2.5.

Ba điểm còn lại, đều là lệch giữa changelog và code của chính upstream, không phải mất mát do merge:

1. **Context pruning "opt-in".** Cleanup (bỏ Pass 0) và migration backfill (PG `000051`, SQLite v18→19) đều có, nhưng `internal/agent/pruning.go` vẫn mặc định `cache-ttl` khi config rỗng — giống hệt upstream tip. Đổi default là quyết định sản phẩm, không phải việc của merge.
2. **Skill manage grants "HTTP/WS support".** Có HTTP và tool `skill_manage`, không có RPC grant nào — ở cả hai cây.
3. **ChatGPT default model.** Changelog ghi `gpt-5.5`, cả hai cây đã là `gpt-6.1-sol` (`internal/providers/codex.go:21`).

## Seam phía fork thiếu `max`

Upstream thêm mức reasoning `max` và `providers.NormalizeReasoningEffort` chấp nhận nó, nhưng ba nơi phía fork chưa biết:

- `internal/channels/telegram/session_prefs.go` — menu `/thinking` không liệt kê `max`.
- `internal/tools/subagent_config.go` — thinking level của subagent definition bị bỏ thay vì forward.

Cả hai đã sửa, mỗi chỗ một dòng, kèm test.

Ghi chú sửa lại sau review: một chỗ thứ ba từng được sửa là `effortRank` trong `internal/agent/adaptive_thinking.go`, nhưng review chỉ ra nó là code chết — call site duy nhất so sánh chính output của estimator (`off/low/medium/high`) với `low`, nên `max` không bao giờ tới đó. Nhánh đó và test đi kèm đã được revert; phần CHANGELOG tương ứng cũng đã chỉnh lại. Ba enum `effort` trong `internal/http/openapi_spec.json` cũng thiếu `max` nhưng giống byte-for-byte upstream tip nên giữ nguyên, ghi lại làm open question.

## Bằng chứng build và test

Chạy trong worktree sạch tại `9836c2c0` (không phải worktree đang làm việc) để chắc chắn commit merge tự nó build được:

```
go build ./...                        pass
go build -tags sqliteonly ./...       pass
go test ./internal/i18n ./internal/pipeline ./internal/config ./internal/providers
                                      pass (4/4)
```

Quét toàn bộ `go test ./...` trên cây merge (trước khi sửa): 23 test fail, trong đó 21 nằm trong `assets/baseline-failures.txt`, 1 là gap thật (provider settings), 1 là test mới của upstream fail trên Windows. Sau khi sửa, 5 package bị ảnh hưởng pass lại; riêng `TestSubagentExecInheritsParentPathExemptions` chạy trên worktree thuần upstream `44072f20` cũng fail y hệt, nên là lỗi môi trường Windows (dấu `\` trong pattern deny), không phải hồi quy.

Đáng chú ý: `TestProvidersHandlerUpdateMarshalsSettingsForStore` bắt được gap `updates["settings"]` — file `internal/http/providers.go` không nằm trong danh sách 45 xung đột lẫn 78 auto-merge, nên chỉ có test bắt được. Bài học: danh sách file rủi ro không thay thế được việc chạy test.

## Việc chuyển sang phase 4

Toàn bộ file docs, `README.md`, `Dockerfile`, `CHANGELOG.md`, locale web và `ui/web/src/pages/nodes/nodes-page.tsx` thuộc phase 4 theo phân chia của plan; kết quả ở `phase-04-merge-ui-i18n-docs.md`.
