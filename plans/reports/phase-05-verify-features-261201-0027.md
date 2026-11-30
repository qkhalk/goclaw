# Phase 5 — Kiểm chứng tính năng đã nhập

Status: Done
Date: 2026-12-01
Cây kiểm: merge `9836c2c0` + fix `718aea25`

## 1. Kiểm tra cơ học: `assets/verify-completeness.py`

Script chia mọi đường dẫn có mặt trong cả bốn cây (`pre` = `077a9080`, `base` = `b13bf8cc`, `target` = `44072f20`, `head`) thành ba lớp, mỗi lớp một phép kiểm không cần đoán ý định:

| Lớp | Điều kiện | Phép kiểm | Kết quả |
|---|---|---|---|
| A | `pre == base` | fork không đụng file, nên `head` phải bằng `target` | 3.834 khớp tuyệt đối + 17 chỉ khác khoảng trắng, **0 silent gap** |
| B | `pre != base`, `base == target` | upstream không đụng file, nên `head` phải bằng `pre` | 407 khớp + 5 chỉ khác khoảng trắng, **0 fork drift** |
| C | `pre != base != target` | hai bên cùng đổi: mọi dòng upstream thêm phải có trong `head` | 153 file, **0 dòng thiếu** |

153 file lớp C gồm 44 file xung đột và 78 file auto-merge (đã audit ở phase 3), cộng 31 file còn lại. Phép kiểm dòng của lớp C tìm ra 20 dòng upstream không có mặt nguyên văn trong `head`; cả 20 đã được phân loại và ghi lý do trong `ALLOWED_LOSSES` của script, gồm: comment bị viết lại khi chuyển code sang chỗ khác, chuỗi mô tả mà fork mở rộng thành superset, chữ ký hàm fork khác upstream, và `const RequiredSchemaVersion` mà fork đã alias sang ledger upstream từ phase 2. Không có dòng logic nào bị mất.

```
$ python plans/261130-2212-upstream-315-merge/assets/verify-completeness.py .
A fork untouched, equals target: 3834 (+17 whitespace-only)
B fork changed, equals pre:      407 (+5 whitespace-only)
C both diverged:                 153 (recorded: 44 conflicts, 78 auto-merged)
deleted in head: 0
silent gaps (A): 0
fork drift (B): 0
upstream lines missing from head (C): 0
allowlist entries used: 20/20 (unused means the code moved on)
exit=0
```

Không file nào của fork bị merge xoá: `git diff --diff-filter=D 077a9080 HEAD` rỗng.

## 2. Integration test trên Postgres thật

Container `goclaw-pgtest-315`, `pgvector/pgvector:pg18`, cổng 55432 (5433 thuộc project khác).

```
TEST_DATABASE_URL=postgres://postgres:test@localhost:55432/goclaw_test?sslmode=disable
go test -tags integration -v ./tests/integration/    369 pass, 0 fail
go test -tags integration -v ./tests/invariants/...   27 pass, 0 fail
```

`make test-invariants` gọi đúng nhóm `./tests/invariants/...` với `-race`. **`-race` không dùng được trong môi trường này**: Go cần cgo và `cgo.exe` thoát với status 2 khi gặp MSYS2 gcc trên Windows, nên cả hai lệnh đều fail ở khâu build chứ không phải ở test. Đã chạy lại không có `-race`; đây là khác biệt so với plan và được ghi nhận thay vì đánh pass.

## 3. Smoke matrix

Chạy nhóm test hẹp nhất phía sau từng mục. Cột "Kiểm được" phân biệt rõ ba mức: **tự động** (test chạy trong phiên này), **một phần** (đường code đã test, phần lớn dịch vụ ngoài thì không), **không** (cần UI hoặc credential không có).

### Tính năng fork

| # | Tính năng | Kiểm được | Bằng chứng |
|---|---|---|---|
| 1 | Cloud Accounts Google OAuth | một phần | `TestCloudAccountsUserScopeIsolation`, `TestCloudAccountsUpsertGetList`, `TestCloudAccountsToolShape` pass; connect thật cần Google credential |
| 2 | 9 storage provider | một phần | `TestStorage*` (list/move/delete/tenant scope) pass; upload thật lên azureblob/ftp cần credential |
| 3 | Studio PPTX | không | không có test tự động; cần UI + model để tạo deck |
| 4 | Studio video (vworker) | một phần | `internal/http/video_test.go` pass; render thật cần ffmpeg + worker chạy |
| 5 | Workstations | không | không có test tự động cho handler workstations |
| 6 | Missions + approvals | tự động | `TestApprovalGate*` pass trong sweep phase 4; luồng UI cần gateway chạy |
| 7 | Reliability layer | tự động | `TestReliabilityConfigCircuitJSONRoundTrip`, `TestDispatcher_CircuitBreaker_AutoDisable`, `TestHooksChaos_CircuitBreaker_AutoDisables` pass |
| 8 | Skill market | tự động | `TestMarket_InstallVisibleUninstallCycle`, `TestMarket_InstallWithGrants`, `TestMarket_UninstallRefusesCustomSkill` pass |
| 9 | Subagents UI + archive | tự động | `TestPGSubagentArchiveByIDAndVisibility`, `TestPGSubagentArchiveCompletedForParent`, `TestPGSubagentTaskStoreArchiveIsScopedAndBounded` pass |
| 10 | Session archive | tự động | `TestPGSessionArchiveRestoreCycle`, `TestSessionArchiveRestoreCycle`, `TestSessionArchive_TenantScope` pass |
| 11 | Telegram ask_options | tự động | `TestAskOptionsTool_PublishesOutboundWithKeyboardMetadata`, `TestAskOptionsTool_RejectsInternalContext`, `TestAskOptionsTool_NoBus` pass; bấm nút thật cần bot + chat |
| 12 | Model routing + topology | một phần | `TestResolveCodexPoolRouting*` pass; card topology trên Overview cần gateway + UI |

### Tính năng upstream

| # | Tính năng | Kiểm được | Bằng chứng |
|---|---|---|---|
| 1 | Mattermost channel | một phần | `TestLoad_ChannelAutoEnable_Mattermost`, `TestMattermostBotTokenIsSecret`, `TestSystemPromptFormattingHint_MattermostAttachments` pass; gửi/nhận thật cần server Mattermost |
| 2 | AnySearch skill | một phần | bundle `skills/anysearch` có `SKILL.md` v3.1.1, chỉ tồn tại ở upstream (0 ở fork parent, 1 ở target) nên đã nhập đúng; chạy skill cần `ANYSEARCH_API_KEY` |
| 3 | Serply web_search | một phần | `TestSerplySearchRequestAndResponse`, `TestSerplySearchAppliesLimitAndSkipsMissingLink`, `TestSerplySearchResponseErrors`, `TestSerplySearchPropagatesCancellation`, `TestSerplySearchFreshnessMapping`, `TestSerplyProviderIsInDefaultOrder` pass; gọi thật cần API key |
| 4 | Requesty provider | một phần | `TestLoad_RequestyProviderFromFileAndEnv`, `TestOpenAIModelsAPIBaseDefaultsRequesty`, `TestProvidersHandlerListProviderModelsRequestyMergesManagedAndCatalog` pass |
| 5 | API Route provider | một phần | `TestLoad_APIRouteProviderFromFileAndEnv` pass |
| 6 | Permanent pairing | tự động | `TestPGPairing_SetPermanentRoundTrip`, `TestPGPairing_SetPermanentDoesNotReviveExpired`, `TestSQLitePairing_SetPermanentRoundTrip` pass |
| 7 | Teams cancel/retry | tự động | `TestTaskCancel_BlockedTaskCancelledWithReasonComment`, `TestTaskCancel_TerminalStatusRejected`, `TestTaskRetry*`, `TestSubagentsCancelOrphanMarksTaskCancelled` pass |
| 8 | Vault body search | tự động | `TestStoreVault_Search_FindsBodyOnlyTerms`, `TestStoreVault_Search_BodyChunksKeepFilters` pass (integration, PG thật) |
| 9 | Packages update | một phần | `TestHandleUpdatePackage_HappyPath`, `TestHandleUpdatePackage_CacheStaleNoVersion`, `TestResolveUpdateSpec`, `TestValidPkgNameRegex` pass; apply thật cần network |
| 10 | Adaptive thinking Claude | tự động | `TestAnthropicAdapterToRequest_AdaptiveThinkingForSonnet55`, `TestAnthropicAdapterToRequest_AdaptiveThinkingOmitsDisplayWhenStripped` pass |
| 11 | Tool-call ordering Ollama | tự động | `TestOllamaChatStream_ToolCallsBeforeDoneChunk`, `TestOllamaChatStream_ToolCallRepeatedInDoneChunkIsNotDuplicated`, `TestOllamaBuildRequest_ToolSchemaPreserved` pass |
| 12 | GPT Image 2.5 | một phần | `TestCodexGenerateImage_ImageModelDefault`, `TestCodexGenerateImage_ImageModelLegacy`, `TestCodexGenerateImage_ImageModelRejected` pass; tạo ảnh thật cần provider key |

Tổng: 12 mục tự động, 10 mục một phần, 2 mục không kiểm được (Studio PPTX, Workstations). Không mục nào fail.

## 4. Binary

```
go build -o /tmp/goclaw-smoke .    ok
/tmp/goclaw-smoke version          goclaw dev (protocol 3)
```

## 5. Sai lệch so với plan

- Không chạy được `-race` (cgo hỏng trên Windows). Đã chạy không race, giữ nguyên phạm vi test.
- Smoke matrix không có bước thao tác UI thật: không có credential Google/Mattermost/Telegram/Serply/Requesty và không có phiên trình duyệt trong phiên này. Mười mục được đánh "một phần" thay vì pass, đúng như plan yêu cầu.
- Cổng Postgres dùng 55432 thay vì 5433 ghi trong plan, vì 5433 đang thuộc project khác trên máy này.
