# Phase 7 — Runbook sync và tooling

Status: Done
Date: 2026-12-01

## Files

| File | Loại | Nội dung |
|---|---|---|
| `scripts/sync-upstream.sh` | mới | dựng base tổng hợp và chạy `git merge-tree`, in danh sách xung đột + file cả hai bên cùng sửa; không commit, không sửa working tree |
| `docs/upstream-sync-runbook.md` | mới | quy trình sync đầy đủ: chọn base, resolve theo nhóm file, kiểm completeness, migration, release |
| `README-fork.md` | sửa | bỏ hướng dẫn `git fetch upstream && git merge upstream/dev`, trỏ sang runbook và script |

## Script

Tham số: `--base`, `--target` (bắt buộc), `--fork` (mặc định `HEAD`), `--override` (lặp được), `--upstream` (mặc định repo gốc). Yêu cầu git ≥ 2.38 cho `merge-tree --write-tree`, dùng chung một temp index nên không đụng index thật.

Cách hoạt động: fetch hai tag vào `refs/sync/{base,target}`; dựng base tree = tag base + các `--override` lấy blob từ target; tạo ba commit rời (`base → fork`, `base → target`); chạy `git merge-tree --write-tree --name-only` để lấy danh sách xung đột mà không ghi ref nào; tính giao của hai tập `git diff base fork` và `git diff base target` để ra danh sách auto-merge.

`--override` tồn tại vì một path có thể được thêm độc lập ở cả hai phía: không có entry trong base, git không merge được và báo add/add. Đưa blob của target vào base biến nó thành "ours đổi, theirs không", nên bản của fork sống sót. Trường hợp lặp lại là migration, vì fork đánh số trong cùng dải `000NNN`.

## Kiểm chứng hồi quy

Chạy lại đúng lần sync 3.15:

```
scripts/sync-upstream.sh --base v3.15.0-beta.200 --target v3.15.0-beta.250 --fork 077a9080 \
  --override migrations/000098_vault_document_chunks.up.sql \
  --override migrations/000098_vault_document_chunks.down.sql \
  --override migrations/000099_vault_orphan_provenance.up.sql \
  --override migrations/000099_vault_orphan_provenance.down.sql

base:   v3.15.0-beta.200 (b75753b7) + 4 override(s)
fork:   077a9080
target: v3.15.0-beta.250 (5849a984)
45 conflicted files
157 files changed on both sides (auto-merged, no marker: audit these by hand)
exit=0
```

Hai con số khác kỳ vọng trong plan, cả hai đều đúng hơn kỳ vọng đó:

- **45 xung đột, không phải 44.** Plan ghi 44 theo research ngày 30/11; sau đó phase 2 sửa `cmd/upgrade.go` nên file này thành xung đột thứ 45. Lần merge thật cũng có đúng 45.
- **157 file hai bên cùng sửa, không phải 78.** Con số 78 của research là tập mà `git merge` tự ghép không để lại marker, tức chỉ những file mà cả hai phía có thay đổi chạm nhau. Tập đầy đủ "cả hai phía đều khác base" là 157, khớp với 153 file lớp C của `verify-completeness.py` cộng 4 file migration được override. Bài học từ phase 3 xác nhận 157 mới là tập rủi ro: `internal/http/providers.go` không nằm trong 78 nhưng lại mất một dòng logic. Runbook ghi rõ phải audit toàn bộ danh sách script in ra.

## Runbook

Có đủ sáu mục mà plan yêu cầu:

1. Chọn base — luôn là tag fork đã hấp thụ, kèm lý do: base muộn hơn làm thay đổi giữa hai tag biến mất khỏi diff.
2. In tập xung đột bằng script, kèm quy tắc `--override`.
3. Merge và resolve, có bảng quy tắc theo nhóm file và ba cạm bẫy đã gặp thật.
4. Validate: hai lệnh build, vet, test so với baseline, integration + invariants, web build, rồi `verify-completeness.py` làm cổng.
5. Bảng ánh xạ migration: `migrations/` = upstream 1..99 (`UpstreamVersion` 99), `migrations/fork/` = 1..31 (`Version` 31), SQLite 1..60 / 1..30, kèm bảng đánh số lại 097→1, 099→2, 100..128→3..31 và lưu ý không đánh số lại migration đã chạy.
6. Release, kèm nhắc rà lại chính runbook mỗi lần release.

## Còn lại

`README-fork.md` mô tả tag dạng `v3.16.0-fork.N`, trong khi plan phase 6 đặt bản phát hành là `v5.1.0`. Việc chốt tên tag thuộc phase 6 và cần xác nhận của người dùng trước khi tag.
