# Phase 2 — Tách migration ledger của fork

## Context

Đây là gate của toàn bộ kế hoạch: không merge code trước khi phase này xanh.

Hai bên dùng chung một dải số nhưng nội dung khác nhau:

| Số | Fork | Upstream beta.250 |
|---|---|---|
| 097 | `agent_runs` (riêng của fork) | `channel_message_archive` |
| 098 | `channel_message_archive` (nội dung giống hệt upstream 097) | `vault_document_chunks` |
| 099 | `artifacts` (riêng của fork) | `vault_orphan_provenance` |
| 100–128 | 29 migration riêng (missions, cloud, workspaces, routing_rules…) | chưa tồn tại |

Hai migration của upstream (`vault_document_chunks`, `vault_orphan_provenance`) **không có mặt** trong repo local, nên tính năng vault body-search (beta.221) sẽ truy vấn bảng không tồn tại nếu import mà không xử lý.

Hệ quả nếu chỉ thêm file upstream vào số 098: `migrations/` sẽ có hai file cùng version 98. `golang-migrate` báo `ErrDuplicateMigration` (`source/errors.go:7`) và toàn bộ lệnh migrate dừng. Vì vậy phải **di chuyển** migration riêng của fork ra khỏi dải của upstream, không chỉ dời phần 100–128.

Phương án "dời fork lên 10001+" bị loại: `migrate.go:265` `Up()` chỉ áp migration lớn hơn version hiện tại, và `readUp` báo lỗi nếu version hiện tại không còn file tương ứng. Với version 10029, các migration 100+ của upstream sẽ không bao giờ được áp.

## Requirements

- DB mới: chạy đúng thứ tự upstream 1..99 rồi fork 1..31.
- DB cũ (PG 128 / SQLite 90): convert một lần, dữ liệu nguyên vẹn, idempotent khi chạy lại.
- Binary cũ (v5.0.8) khi gặp DB đã convert phải **từ chối chạy**, không được ghi đè.
- `migrations/` sau phase này phải là bản sao trung thực của upstream (1..99), không còn file riêng của fork.

## Design

Hai ledger độc lập:

1. **Upstream**: `migrations/*.sql` giữ nguyên đánh số của upstream, ledger mặc định `schema_migrations`.
2. **Fork**: `migrations/fork/` đánh số 1..31, ledger riêng `fork_schema_migrations`. Runner dùng `postgres.WithInstance(db, &postgres.Config{MigrationsTable: "fork_schema_migrations"})` — trường này có ở `database/postgres/postgres.go:45` — rồi `migrate.NewWithInstance` với source `iofs` trỏ `migrations/fork`.

Ánh xạ khi chuyển:

| File fork hiện tại | Đích |
|---|---|
| `000097_agent_runs` | `migrations/fork/000001_agent_runs` |
| `000098_channel_message_archive` | xoá; thay bằng upstream `000097_channel_message_archive` |
| `000099_artifacts` | `migrations/fork/000002_artifacts` |
| `000100..000128` (29 file) | `migrations/fork/000003..000031` |

Conversion cho DB cũ, một transaction sau khi backup:

1. Tiền kiểm: `schema_migrations.version = 128`, chưa có `fork_schema_migrations`, và tồn tại `agent_runs`, `artifacts`, `cloud_accounts`. Sai điều kiện → dừng, không sửa gì.
2. Áp SQL còn thiếu của upstream (`000098_vault_document_chunks`, `000099_vault_orphan_provenance`) theo kiểu idempotent. `channel_message_archive` đã tồn tại (áp dưới số 098 của fork) nên không cần chạy lại.
3. Ghi 31 dòng vào `fork_schema_migrations` theo bảng ánh xạ tường minh ở trên.
4. Set `schema_migrations.version = 99`.
5. Commit. Chạy lại phải là no-op.

SQLite: `EnsureSchema` (`internal/store/sqlitestore/schema.go:2292`) đọc `schema_version` tại `:2309`. Áp cùng mô hình: bảng `fork_schema_version`, map patch 61..90 → 1..30, conversion set `schema_version = 60`. Trước khi map, đối chiếu từng patch 61..90 với upstream để phát hiện patch upstream nào đã bị fork đổi số.

## Files

- Đổi tên: `migrations/000097_agent_runs.*` → `migrations/fork/000001_agent_runs.*`.
- Đổi tên: `migrations/000099_artifacts.*` → `migrations/fork/000002_artifacts.*`.
- Xoá: `migrations/000098_channel_message_archive.*` (thay bằng bản upstream ở số 097).
- Đổi tên: `migrations/000100..000128_*` → `migrations/fork/000003..000031_*`.
- Thêm: `migrations/000098_vault_document_chunks.{up,down}.sql`, `migrations/000099_vault_orphan_provenance.{up,down}.sql` (nguyên văn từ upstream).
- Sửa: `internal/upgrade/version.go:5` (giá trị = max upstream, 99 lúc này), `internal/store/sqlitestore/schema.go:19` và bảng patch.
- Sửa: `cmd/migrate.go` (runner thứ hai), `cmd/upgrade.go:171`, `cmd/onboard.go:96`, và chỗ gateway startup gọi migrate.
- Tạo: `internal/upgrade/forkmigrations/` (conversion + mapping + test).
- Tạo test: `internal/upgrade/forkmigrations/convert_test.go`, `internal/store/sqlitestore/schema_fork_ledger_test.go`.

## Steps

1. Lập bảng ánh xạ 31 mục (PG) và 30 mục (SQLite), đối chiếu nội dung từng file để chắc chắn không có patch upstream nào bị fork đổi số.
2. Di chuyển file theo bảng ánh xạ; thêm 2 migration upstream; bump version.
3. Viết runner thứ hai cho PG và cho SQLite.
4. Viết conversion + tiền kiểm + backup.
5. Test: DB mới; DB cũ 128; DB cũ đã convert chạy lại; binary cũ trên DB đã convert.
6. Chạy `go test ./internal/upgrade/version_test.go` — test hiện có so `RequiredSchemaVersion` với file migration lớn nhất; sau khi đổi cấu trúc phải cập nhật test cho đúng nguồn.

## Validation

- `go test ./internal/upgrade/... ./internal/store/sqlitestore/...` pass.
- `ls migrations/*.up.sql | wc -l` = 99; `ls migrations/fork/*.up.sql | wc -l` = 31.
- Trên bản sao DB thật: convert xong `count(*)` các bảng chính không đổi.
- Chạy binary v5.0.8 trên DB đã convert → lỗi rõ ràng, không ghi gì.

## Risks

- Mapping sai một file → migration không chạy lại, bảng thiếu cột. Đối chiếu bằng tên file, không chỉ bằng số.
- Backup thất bại mà vẫn convert: bắt buộc dừng nếu backup lỗi.
- Người dùng chạy binary cũ sau khi convert: ghi rõ trong release note.

## Rollback

Restore từ backup (bắt buộc trước conversion). Không có rollback tại chỗ bằng SQL.
