# Phase 4 — Merge web UI, i18n, docs

Status: Done
Date: 2026-12-01
Liên quan: merge `9836c2c0`, fix `718aea25`

## Kết quả

| Chỉ số | Giá trị |
|---|---|
| Xung đột không phải Go đã resolve | 13 file |
| Locale JSON merge tay | 5 file `nodes.json` (en, vi, zh, ko, ru) |
| Build web | `tsc -b && vite build` pass |
| Lint web (file đã đụng) | `eslint` sạch |
| Test i18n mới | 1 Go package + 1 vitest, đều pass |
| Khoá i18n bị mất do merge | 0 (đã đối chiếu với cả hai parent) |

## 13 xung đột

| File | Cách resolve |
|---|---|
| `ui/web/src/types/provider.ts` | union mức reasoning: `adaptive` của fork + `max` của upstream, cả hai đều hợp lệ ở `NormalizeReasoningEffort` phía Go |
| `ui/web/src/pages/nodes/nodes-page.tsx` | union import (lucide, `Switch`, `Label`, `Input`, `Dialog`) và union hook (`setPairingPermanent` + cụm `useComputeNodes`), spinner dùng `loading \|\| nodesLoading` |
| `ui/web/src/i18n/locales/{en,vi,zh,ko,ru}/nodes.json` | giữ block `compute` của fork (đã dịch), thêm `confirmPermanent`, `confirmExpiring`, `toast` của upstream; 5 file đều parse được, 65 key mỗi file |
| `Dockerfile` | `rclone` của fork trên dòng apk gốc + block `ENABLE_MEDIA_PROBES` (ffmpeg, poppler-utils) của upstream |
| `README.md` | giữ bảng tính năng đầy đủ của fork; thêm `Requesty` vào danh sách provider và `Mattermost` vào danh sách channel, sửa 10 → 11 channel; bảng image tag giữ nguyên registry của fork |
| `CHANGELOG.md` | giữ cả hai phía trong mục "Added" |
| `docs/14-skills-runtime.md` | dùng bảng runtime của upstream (có `ENABLE_MEDIA_PROBES`) và khôi phục chi tiết "testing tools" của fork trong dòng Full |
| `docs/project-changelog.md` | entry `2026-11-04` của upstream đứng trước `2026-08-16` của fork (thứ tự mới nhất trước) |

## Ratchet i18n

Hai bài test mới, cùng cơ chế: ghi nhận khoảng trống đang có vào một baseline sinh tự động, fail khi có khoảng trống mới hoặc khi baseline đã lỗi thời.

- `internal/i18n/catalog_parity_test.go` + `internal/i18n/testdata/catalog_parity_baseline.json`: so key-set của `vi`, `zh`, `ko`, `ru` với `en`; baseline hiện là `ko` 171, `ru` 20 (`vi`, `zh` đầy đủ). Sinh lại bằng `-update-i18n-baseline`.
- `ui/web/src/__tests__/i18n-locale-key-parity.test.ts` + `ui/web/src/i18n/parity-baseline.json`: so leaf key của từng namespace với `en`; baseline hiện là `vi` 33, `zh` 34, `ko` 1020, `ru` 117, trong đó 3 namespace `ko` vắng hẳn (`hooks`, `webhooks`, `workstations`) được ghi bằng sentinel `"*"`. Sinh lại bằng `UPDATE_I18N_BASELINE=1`.

Cả hai đã được kiểm chứng ngược: xoá một key khỏi baseline thì test fail đúng key đó, chạy `-update` thì về xanh.

Giới hạn của ratchet: baseline sinh từ cây sau merge nên tự nó không chứng minh được merge không làm mất key. Vì vậy đã chạy thêm một phép kiểm ba chiều với cả hai parent (fork `077a9080`, upstream `44072f20`): key của parent nào cũng phải còn trong cây merge. Kết quả: catalog Go mất 0 key; locale web không mất key nào còn sống, chỉ mất các key đã chết — 4 key `builtin.mediaChain.imageModelDefaultOption` (không còn tham chiếu nào ở cả hai phía) và 5 × 46 key `v3Info.*` / `detail.engine.*` thuộc `v3-info-modal` và `engine-version-section`, hai component mà fork đã xoá.

## Wiring UI

`phase-03-wiring-ui.md`: 9/10 mục WIRED, trace đủ từ click tới handler.

Riêng mục i18n phủ 5 locale là PARTIAL: ngoài baseline, 125 string tiếng Hàn của các bề mặt mà bản này làm hiện ra (`agents.delivery.*`, `channels` `chat_behavior`, `tools.builtin.searchChain.*`, `packages.updates.*`) chưa được dịch. Toàn bộ 125 key đó là nợ có trước merge, không phải key bị mất: phép kiểm ba chiều ở trên xác nhận không key nào của parent bị bỏ. Riêng namespace `builtin.searchChain` chưa từng tồn tại trong `ko/tools.json`, nên không thể thêm lẻ một key `serply` mà không dịch cả block; việc dịch 125 string là quyết định sản phẩm, không phải việc của merge.

## Bằng chứng

```
cd ui/web && pnpm install --frozen-lockfile   ok
pnpm build (tsc -b && vite build)             ok (chỉ cảnh báo chunk > 500 kB có sẵn)
npx eslint <file đã sửa>                      sạch
npx vitest run i18n-locale-key-parity         2/2 pass
go test ./internal/i18n/                      pass
```
