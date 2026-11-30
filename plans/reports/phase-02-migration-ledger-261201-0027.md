# Phase 2 — Tách migration ledger của fork

Trạng thái: hoàn thành. Nhánh `feat/upstream-315-merge`, commit nền `63905b88` (tag `pre-315-merge`).

## Kết quả

Hai ledger chạy tuần tự thay vì một dải số chung:

| Ledger | Thư mục | Bảng | Version | Nội dung |
|---|---|---|---|---|
| upstream | `migrations/*.sql` | `schema_migrations` | 99 | bản sao byte-identical của `v3.15.0-beta.250` 1..99 |
| fork | `migrations/fork/*.sql` | `fork_schema_migrations` | 31 | 097 agent_runs → 1, 099 artifacts → 2, 100..128 → 3..31 |

`migrations/000098_channel_message_archive.*` bị xoá: nội dung trùng byte với migration 097 của upstream (đã kiểm bằng git hash trên cả file `.up` và `.down`). Hai migration vault của upstream (`000098_vault_document_chunks`, `000099_vault_orphan_provenance`) được thêm nguyên văn.

SQLite dùng cùng mô hình: `schema_version` giữ chuỗi upstream 1..59 (`SchemaVersion` 90 → 60), `fork_schema_version` giữ chuỗi fork 1..30 (`ForkSchemaVersion` = 30) trong `internal/store/sqlitestore/fork_schema.go`.

## Ánh xạ đã kiểm chứng bằng máy

So sánh từng số bằng blob hash, không đọc bằng mắt:

- PG: 1..96 giống hệt upstream; 97/98/99 khác tên; 100–128 chỉ fork có. Đúng 3 số lệch, đúng như plan dự đoán.
- SQLite: trích map bằng `go/ast` rồi so sánh 89 patch. Chỉ **patch 59** khác nội dung (fork: `agent_runs`, upstream: `channel_message_archive`). Patch 60 của fork trùng upstream 59 (khác mỗi khoảng trắng). Patch 61 là `artifacts`, 62..89 là fork riêng. Vậy 30 patch fork, không phải 31 — vì patch `channel_message_archive` bị bỏ sau khi upstream nhận số 59.

Hàm thuần `PlanConversion` (PG) và `planForkConversion` (SQLite) mã hoá ánh xạ, có test phủ toàn dải legacy:

```
legacy <= 96   -> (legacy, 0)          chỉ upstream chạy
legacy == 97   -> (96, 1)              agent_runs
legacy == 98   -> (97, 1)              + channel_message_archive
legacy >= 99   -> (99, legacy-97)      + vault 098/099, artifacts, phần còn lại
```

Với SQLite: `< 59 → (legacy, 0)`, `59 → (58, 1)`, `60 → (59, 1)`, `61..90 → (60, legacy-59)` (clamp 30).

## Conversion

`forkmigrations.Convert` chạy trong **một transaction**:

1. Tiền kiểm ledger (dirty, layout legacy, `agent_runs` có mặt).
2. Đọc trước toàn bộ body migration cần áp — thiếu file thì dừng khi DB còn nguyên.
3. Precheck bảng theo mốc: `agent_runs` (fork 1), `artifacts` (fork 2), `cloud_accounts` (fork 21).
4. Backup bắt buộc (`pg_dump` qua `backup.DumpDatabase`, inject để tránh import cycle với `internal/backup`).
5. Áp các body upstream còn thiếu, tạo/ghi `fork_schema_migrations`, set `schema_migrations`.
6. Commit. Chạy lại là no-op.

Database do binary upstream tạo ra (cùng số version nhưng không có patch fork nào) được nhận diện bằng `agent_runs` và bỏ qua, không bị đóng dấu sai.

## Bằng chứng chạy thật

Postgres 18 + pgvector trong container riêng `goclaw-pgtest-315` (cổng 55432 — cổng 5433 đang thuộc project khác):

| Kịch bản | Kết quả |
|---|---|
| DB mới, `forkmigrations.Up` | upstream 99 / fork 31, `vault_document_chunks` + `vault_documents.orphaned_from_id` có mặt, chạy lại no-op |
| Legacy 128 → `Convert` | 99/31, row `missions` còn nguyên, chạy lại no-op |
| Thiếu backup | Convert từ chối, ledger không đổi |
| Thiếu `cloud_accounts` | precheck từ chối, ledger không đổi |
| DB upstream-only tại 99 | Convert no-op, không tạo fork ledger |

Năm ca trên là `tests/integration/migration_ledger_test.go` (tag `integration`), chạy pass.

CLI thật, dựng binary từ tag cũ (`pre-315-merge`) làm binary "cũ":

| Bước | Kết quả |
|---|---|
| Binary cũ migrate DB mới | `version: 128` |
| Binary mới `upgrade` trên DB 128 | in `128 (fork 0)` → `99 (fork 31)`, áp 2 migration vault, dữ liệu còn nguyên |
| Binary mới `upgrade` lần 2 | "SQL schema is up to date", không đổi gì |
| Binary cũ khởi động trên DB đã convert | **từ chối chạy**: `schema compatibility check failed ... current v99, required v128` |

## Sai lệch so với plan (có lý do)

1. **`schema.sql` của SQLite giữ nguyên bản union của fork, không thay bằng bản upstream.** Fresh DB seed cả hai ledger ở mức đích (60/30) và không chạy patch nào, nên không cần chứng minh "upstream schema + 30 patch == fork schema". Ít rủi ro hơn và giữ nguyên hành vi fresh-install.
2. **Backup có đường thoát hiểm `GOCLAW_SKIP_MIGRATION_BACKUP=1`.** Image Docker không có `pg_dump`; nếu bắt buộc tuyệt đối thì `GOCLAW_AUTO_UPGRADE=true` trong container sẽ không thể convert. Mặc định vẫn bắt buộc và ghi cảnh báo `security.migration_backup_skipped` khi bỏ qua.
3. **Ánh xạ tổng quát thay vì chỉ chấp nhận 128.** DB legacy ở 97..127 cũng convert đúng thay vì bị từ chối.

## Rủi ro còn lại

- **Binary cũ chạy `goclaw upgrade` trên DB đã convert sẽ làm hỏng ledger**: đã đo được — nó áp migration 100, `schema_migrations` thành `100, dirty=true`. Không mất dữ liệu, sửa được bằng `./goclaw migrate force 99` rồi `migrate up`. Cần cảnh báo rõ trong release note và runbook: đừng chạy `upgrade` bằng binary cũ.
- Không thể chặn đường `upgrade` đó bằng cấu trúc: mọi số 1..99 của binary mới đều tồn tại trong binary cũ, nên không có version nào "hợp lệ với mới, không tồn tại với cũ". Chỉ chặn được ở đường khởi động mặc định (đã chặn).
- `pg_dump` phải cùng major version với server (máy này có 17.2 gặp server 18.7 → conversion dừng đúng như thiết kế). Ghi vào runbook.

## Kiểm chứng hồi quy

| Lệnh | Kết quả |
|---|---|
| `go build ./...` | pass |
| `go build -tags sqliteonly ./...` | pass |
| `go vet ./...` | pass (1 cảnh báo có sẵn trong `git_adapter_ssh_test.go`, giống baseline) |
| `go test ./internal/store/... ./internal/config/... ./internal/agent/...` | đúng 14 test fail như baseline, không thêm |
| `go test -tags sqliteonly ./internal/store/sqlitestore/` | **3 fail, baseline 9** — sửa được 6 test nhờ helper `openTestDBAtVersion` rewind đúng cả hai ledger |
| `go test ./internal/upgrade/...` | pass |

Danh sách fail baseline đầy đủ (32 mục) lưu ở `assets/baseline-failures.txt`.
