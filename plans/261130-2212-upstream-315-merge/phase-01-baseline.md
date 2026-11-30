# Phase 1 — Baseline và nhánh làm việc

## Context

Fork đang ở `dev` (HEAD `739aca67`, 06/10/2026) với 18 file docs sửa dở, chưa commit. Baseline build đã pass trên máy này: `go build ./...` → exit 0 (Go 1.27.1). Chưa có baseline test.

Mục tiêu phase này là tạo một điểm quay lại sạch trước khi merge, và ghi lại trạng thái test hiện tại để phát hiện hồi quy về sau.

## Requirements

- Worktree sạch trước khi tạo nhánh merge.
- Có tag quay lại được (`pre-315-merge`).
- Có log baseline của build/vet/test, lưu trong `plans/reports/`.

## Steps

1. Commit 18 file docs đang sửa vào `dev` (hoặc `git stash` nếu chưa muốn commit) — ghi lại lựa chọn vào báo cáo baseline.
2. `git tag pre-315-merge` tại HEAD đã sạch, `git push origin pre-315-merge`.
3. `git switch -c feat/upstream-315-merge`.
4. Chạy và ghi log:
   - `go build ./...`
   - `go build -tags sqliteonly ./...`
   - `go vet ./...`
   - `go test ./internal/store/... ./internal/config/... ./internal/agent/...` (nhanh, không cần integration)
5. Ghi kết quả vào `plans/reports/baseline-261130-315-merge.md`: lệnh, exit code, danh sách test fail sẵn có (nếu có).
6. Ghi lại schema hiện tại: PG `RequiredSchemaVersion = 128` (`internal/upgrade/version.go:5`), SQLite `SchemaVersion = 90` (`internal/store/sqlitestore/schema.go:19`).

## Files

- Không sửa mã nguồn.
- Tạo: `plans/reports/baseline-261130-315-merge.md`.

## Validation

- `git status --porcelain` rỗng trên nhánh mới.
- Tag `pre-315-merge` tồn tại local và trên origin.
- Báo cáo baseline có đủ 5 lệnh kèm exit code.

## Risks

- Commit docs dở có thể lẫn thay đổi không mong muốn: review `git diff` trước khi commit.
- Test baseline fail sẵn: phải ghi lại, không được quy cho merge sau này.

## Rollback

`git switch dev && git reset --hard pre-315-merge` (chỉ khi chưa push gì mới).
