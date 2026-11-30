# Phase 6 — Phát hành v5.1.0

## Context

Sau phase 5, nhánh merge đã chứng minh tương đương hoặc tốt hơn v5.0.8. Version line giữ v5.x theo quyết định, nên bản này là `v5.1.0` (minor: thêm tính năng upstream, không phá API của fork).

## Requirements

- Release note nêu rõ: upstream tag nhập, 12 tính năng mới, thay đổi schema và yêu cầu convert DB.
- Binary cũ không được chạy trên DB mới — phải ghi thành cảnh báo đầu release note.
- Build đủ hai biến thể: PG (mặc định) và SQLite (`sqliteonly`).

## Steps

1. Bump version trong `cmd/root.go` (biến `Version`) và mọi chỗ đọc version của fork.
2. Cập nhật `CHANGELOG.md` mục mới (không sửa mục Unreleased cũ của upstream nếu đã merge).
3. Cập nhật `README.md` mục tính năng: thêm Mattermost, AnySearch, provider mới.
4. `git tag v5.1.0` sau khi merge vào `dev`, push tag.
5. Chạy workflow **Fork Release (manual)** (`.github/workflows/release-fork.yaml`) để build binary + GHCR `ghcr.io/qkhalk/goclaw:v5.1.0`.
6. Viết release note trên GitHub: nêu upstream `v3.15.0-beta.250`, danh sách tính năng, và cảnh báo convert DB.

## Files

- `cmd/root.go`, `CHANGELOG.md`, `README.md`, `.github/workflows/release-fork.yaml` (chỉ nếu cần đổi input).

## Validation

- Tag `v5.1.0` trỏ đúng commit trên `dev`.
- Image `ghcr.io/qkhalk/goclaw:v5.1.0` pull được, chạy `goclaw doctor` OK.
- Release note có cảnh báo DB và link tới runbook phase 7.

## Risks

- Quên bump chỗ đọc version khiến `/status` hiển thị sai.
- Release note thiếu cảnh báo convert DB → người dùng chạy binary cũ lên DB mới.

## Rollback

Xoá tag + release, giữ image cũ; người dùng quay về `v5.0.8` sau khi restore backup.
