# Phase 7 — Runbook sync và tooling

## Context

Giá trị dài hạn của phase 2–3 nằm ở chỗ lần sync sau rẻ. Nếu không có runbook và script, lần tới sẽ lại là một cuộc điều tra từ đầu.

## Requirements

- Một script tái tạo base tổng hợp và chạy merge-tree, in ra danh sách xung đột.
- Một trang runbook mô tả quy trình, tần suất, và cách xử lý khi migration của upstream vượt qua fork.
- Không phụ thuộc vào trạng thái của một lần merge cụ thể.

## Files

- Tạo: `scripts/sync-upstream.sh`.
- Tạo: `docs/upstream-sync-runbook.md`.
- Sửa: `README-fork.md` mục "Quy trình merge từ upstream" trỏ tới runbook mới thay vì `git merge upstream/dev` (hiện tại hướng dẫn này không còn đúng vì history đã viết lại).

## Steps

1. Viết script: nhận tag upstream + tag base, fetch, dựng base per-file, chạy `merge-tree`, in `N conflicted files` + danh sách; không tự commit.
2. Thử script bằng cách chạy lại với `v3.15.0-beta.250`: phải cho ra đúng 44 file xung đột + 78 file auto-merge như phase 3 (đây là test hồi quy cho script).
3. Viết runbook: nhịp sync (đề xuất mỗi 2 tuần hoặc mỗi khi upstream có fix provider), thứ tự phase, cách chọn base (luôn ≤ tag upstream mới nhất mà fork đã có), cách kiểm completeness.
4. Cập nhật `README-fork.md`: bỏ hướng dẫn merge trực tiếp, trỏ runbook.
5. Ghi lại bảng ánh xạ migration fork vào runbook để lần sau thêm migration mới đúng dãy.

## Validation

- Chạy script trên repo sạch: in 44 file xung đột và 78 file auto-merge, exit 0.
- Runbook có đủ: chọn base, merge, resolve, completeness check, migration, release.
- `README-fork.md` không còn câu "git merge upstream/dev" như hướng dẫn chính.

## Risks

- Script phụ thuộc git ≥ 2.38 (đã ghi trong plan.md).
- Runbook lỗi thời: gắn việc rà runbook vào mỗi lần release.

## Rollback

Không cần; đây là tài liệu và script độc lập.
