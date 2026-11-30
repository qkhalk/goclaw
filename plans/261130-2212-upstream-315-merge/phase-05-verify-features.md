# Phase 5 — Kiểm chứng tính năng đã nhập

## Context

Merge sạch không có nghĩa là đúng. Hai loại lỗi còn lại sau phase 3–4: (a) upstream revert ngầm thay đổi của fork, (b) tính năng upstream có file nhưng không được wiring nên không chạy. Phase này chứng minh cả hai bằng kiểm tra cơ học trước, smoke test sau.

## Requirements

- Có một phép kiểm **cơ học** chứng minh không file nào bị bỏ sót.
- Có smoke test cho 12 tính năng fork và 12 tính năng upstream.
- Integration test chạy trên Postgres thật (docker pgvector pg18, cổng 5433).

## Kiểm tra cơ học (bắt buộc)

Với mỗi file `p` trong giao của ba cây `pre-merge`, `base`, `target`:

- nếu `pre(p) == base(p)` thì sau merge phải có `HEAD(p) == target(p)`;
- nếu `pre(p) != base(p)` thì `p` phải nằm trong danh sách 44 file đã resolve (asset `assets/conflicts.txt`) (hoặc chứng minh được là giữ nguyên có chủ đích).

Viết thành script one-off trong `plans/261130-2212-upstream-315-merge/assets/verify-completeness.py`; kỳ vọng 0 vi phạm. Đây là lưới an toàn cho đúng rủi ro "base chọn muộn làm mất tính năng im lặng".

Phép kiểm này đã chạy thử trên bản merge tạm ngày 30/11/2026: 3.857 file fork không đụng đều khớp target, **0 silent gap**. Khi thực thi phải chạy lại trên cây merge thật.

## Gate bổ sung: 78 file auto-merge

Với mỗi file trong `assets/auto-merged-both-sides.txt`, ghi vào report: file, commit upstream đã chạm nó, và kết luận "giữ nguyên được" hoặc "đã sửa tay". Không được đánh pass phase này khi danh sách còn file chưa có kết luận.

## Smoke matrix — tính năng fork (12)

| # | Tính năng | Cách kiểm |
|---|---|---|
| 1 | Cloud Accounts Google OAuth | Kết nối thử, đọc `cloud_accounts` |
| 2 | 9 storage provider | Tạo binding azureblob/ftp, list/upload |
| 3 | Studio PPTX | Tạo deck từ prompt ngắn |
| 4 | Studio video (vworker) | Render job 5 giây |
| 5 | Workstations | Mở trang, tạo workstation |
| 6 | Missions + approvals | Tạo mission, duyệt approval |
| 7 | Reliability layer | Bật circuit breaker, xem metrics |
| 8 | Skill market | Install/uninstall một skill |
| 9 | Subagents UI + archive | Spawn subagent, archive rồi restore |
| 10 | Session archive | Archive session, mở lại |
| 11 | Telegram ask_options | Hỏi 2 lựa chọn, bấm chọn |
| 12 | Model routing + topology | Mở Overview, thấy card routing |

## Smoke matrix — tính năng upstream (12)

| # | Tính năng | Cách kiểm |
|---|---|---|
| 1 | Mattermost channel | Tạo instance, gửi/nhận 1 tin |
| 2 | AnySearch skill | Chạy skill, có kết quả |
| 3 | Serply web_search | `web_search` với provider=serply |
| 4 | Requesty provider | List models, 1 completion |
| 5 | API Route provider | 1 completion |
| 6 | Permanent pairing | Pair thiết bị, chọn vĩnh viễn |
| 7 | Teams cancel/retry | Huỷ task đang chạy, retry |
| 8 | Vault body search | Search từ nằm trong body, không có trong title |
| 9 | Packages update | `/v1/packages/updates` trả danh sách |
| 10 | Adaptive thinking Claude | Gọi Claude 5, thấy thinking replay |
| 11 | Tool-call ordering | Stream với Ollama, thứ tự index đúng |
| 12 | GPT Image 2.5 | Tạo ảnh, model gpt-image-2.5 |

## Steps

1. Chạy script completeness; dừng nếu có vi phạm.
2. `TEST_DATABASE_URL=... go test -race -tags integration ./tests/integration/` với Postgres pgvector ở cổng 5433.
3. Chạy `make test-invariants` (P0 tenant isolation).
4. Điền bảng smoke, ghi pass/fail + bằng chứng (log, ảnh chụp) vào report.
5. Với mọi fail: xác định do merge hay do môi trường, sửa và chạy lại.

## Validation

- Script completeness: 0 vi phạm.
- Integration + invariants: pass.
- 24/24 smoke pass, hoặc có quyết định rõ ràng cho từng mục fail.

## Risks

- Smoke phụ thuộc dịch vụ ngoài (Google, Mattermost, Telegram): chuẩn bị credential test trước, nếu thiếu thì ghi "không kiểm được" thay vì đánh pass.
- Test flake do mạng: chạy lại 2 lần trước khi kết luận.

## Rollback

Không rollback ở phase này; fail chuyển về phase 3/4 sửa.
