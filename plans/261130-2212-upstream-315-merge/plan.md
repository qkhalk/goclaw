---
title: "Nhập GoClaw 3.15 (beta.250) vào fork qkhalk"
description: "Merge-forward toàn bộ upstream 3.15 beta vào fork đã mod, bắt đầu bằng việc tách migration ledger của fork."
status: pending
priority: P1
effort: 44h
issue: null
branch: feat/upstream-315-merge
tags: [infra, database, backend, critical]
blockedBy: []
blocks: []
created: 2026-11-30
---

# Nhập GoClaw 3.15 (beta.250) vào fork qkhalk

## Overview

Đưa toàn bộ upstream 3.15 (`v3.15.0-beta.250`) vào fork cá nhân đang mod nhiều, bằng merge-forward trên một base tổng hợp, giữ nguyên 1.117 file riêng của fork và history hiện có. Điều kiện tiên quyết là tách 31 migration riêng của fork khỏi ledger của upstream: hai bên đang dùng trùng số 97–99 và fork đã chiếm 100–128.

## Kết quả đo được (research)

- Fork và upstream không chung commit; `git merge upstream/dev` bất khả thi.
- 3.664/4.411 file chung giống hệt beta.250.
- Merge 3 chiều thật với base per-file: **44 file xung đột / 61 hunk**, 78 file tự merge mà cả hai bên đều sửa, **0 silent gap**, churn 4.990 dòng trên file xung đột.
- Chặn cứng: migration 97/98/99 khác nội dung; fork chiếm 100–128; upstream đang ở 99; hai migration vault của upstream vắng mặt.

## Phases

| Phase | Name | Status |
|-------|------|--------|
| 1 | [Baseline và nhánh làm việc](./phase-01-baseline.md) | Pending |
| 2 | [Tách migration ledger của fork](./phase-02-migration-ledger.md) | Pending |
| 3 | [Merge Go core và wiring](./phase-03-merge-go-core.md) | Pending |
| 4 | [Merge web UI, i18n, docs](./phase-04-merge-ui-i18n-docs.md) | Pending |
| 5 | [Kiểm chứng tính năng đã nhập](./phase-05-verify-features.md) | Pending |
| 6 | [Phát hành v5.1.0](./phase-06-release.md) | Pending |
| 7 | [Runbook sync và tooling](./phase-07-sync-runbook.md) | Pending |

## Acceptance criteria

1. `go build ./...` và `go build -tags sqliteonly ./...` pass trên nhánh merge.
2. `go vet ./...` pass; `go test ./internal/...` không hồi quy so với baseline phase 1.
3. DB mới tinh: migrate sạch tới version cuối, `EnsureSchema` idempotent.
4. DB cũ (bản v5.0.8, PG 128 / SQLite 90): convert một lần, dữ liệu còn nguyên, binary cũ từ chối chạy thay vì làm hỏng.
5. 12 tính năng fork vẫn chạy (danh sách trong phase 5).
6. 10 tính năng upstream mới có mặt và smoke pass (danh sách trong phase 5).
7. Tag `v5.1.0` phát hành kèm GHCR, release note liệt kê thay đổi kể từ v5.0.8.

## Dependencies

- Tag upstream `v3.15.0-beta.250` (commit `5849a98`).
- Git ≥ 2.38 cho `merge-tree --write-tree --merge-base`; máy hiện có 2.47.0.
- Go 1.27.1 (baseline build đã pass).
- Bản sao DB thật của một người dùng để test conversion.

## Quyết định đã chốt

| Vấn đề | Chọn | Lý do |
|---|---|---|
| Phạm vi | Toàn bộ beta.250 | Tránh drift tiếp tục tích luỹ |
| Chiến lược | Merge-forward base tổng hợp | Giữ 1.117 file riêng; rẻ hơn re-baseline nhiều lần |
| Migration | Ledger riêng cho fork (31 mục) | Renumber 10001+ sẽ chặn migration 100+ của upstream (`migrate.go:265`); thêm file upstream vào số 098 sẽ trùng version |
| Version | Giữ line v5.x | Không phá tag và GHCR hiện có |

## Red-team findings

| Rủi ro | Xử lý trong plan |
|---|---|
| Base chọn muộn làm mất tính năng im lặng | Base ≤ beta.210 + audit danh sách tính năng ở phase 5 |
| Xung đột ngữ nghĩa ở 78 file auto-merge, không có marker | Phase 3 bắt buộc đọc upstream commit cho cả 44 + 78 file (asset trong `assets/`) |
| Convert DB làm hỏng dữ liệu người dùng | Backup trước, một transaction, name-checked, test trên bản sao DB thật |
| i18n thiếu key gây crash runtime | Test so sánh key-set 5 catalog ở phase 4 |
| Binary cũ chạy trên DB đã convert | Test "old binary từ chối", ghi vào release note |

## Handoff

Thực thi bằng `/ak-cook` theo thứ tự phase. Phase 2 là gate: không merge code trước khi phase 2 xanh.
