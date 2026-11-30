# Phase 4 — Merge web UI, i18n, docs

## Context

Trong 44 file xung đột thật, **12 file không phải Go**: 7 file web (5 `nodes.json`, `nodes-page.tsx`, `types/provider.ts`), `README.md`, `Dockerfile`, 2 tài liệu trong `docs/`, và `CHANGELOG.md`.

Ngoài ra phải để ý hai file i18n Go (`internal/i18n/catalog_ko.go`, `catalog_ru.go`) nằm trong danh sách **78 file tự merge** — chúng không có marker nhưng cả hai bên đều sửa, nên phải rà theo phase 3.

## Requirements

- 5 locale (en, vi, zh, ko, ru) có cùng tập key — cả JSON của web lẫn catalog Go.
- UI build được (`pnpm build`), không vỡ type.
- Dockerfile giữ stage riêng của fork (GoTools, docs site) đồng thời nhận thay đổi upstream.

## Files

Xung đột có marker (12):

- `ui/web/src/i18n/locales/{en,ko,ru,vi,zh}/nodes.json`
- `ui/web/src/pages/nodes/nodes-page.tsx`
- `ui/web/src/types/provider.ts`
- `README.md`, `Dockerfile`
- `docs/14-skills-runtime.md`, `docs/project-changelog.md`
- `CHANGELOG.md`

Tự merge nhưng hai bên cùng sửa (phải rà): `internal/i18n/catalog_ko.go`, `internal/i18n/catalog_ru.go`, 21 file trong `ui/web/` (xem `assets/auto-merged-both-sides.txt`).

## Steps

1. Resolve 5 `nodes.json`: union key, giữ bản dịch fork, thêm key upstream (pairing vĩnh viễn).
2. Rà 21 file `ui/web` auto-merge: xác nhận route/namespace mới của upstream đã đăng ký (`routes.tsx`, i18n index), component fork còn nguyên.
3. `types/provider.ts`: bổ sung type provider mới, giữ type riêng của fork.
4. `catalog_ko.go`, `catalog_ru.go`: đối chiếu key-set với `catalog_en.go`; thêm key upstream còn thiếu.
5. README: giữ cấu trúc fork (Fork Features, Release fork), thêm mục provider/channel mới.
6. Dockerfile: hợp nhất; kiểm `docker build` nếu máy có Docker.
7. Viết test so sánh key-set: web JSON 5 locale và catalog Go 5 locale.

## Validation

- `cd ui/web && pnpm install && pnpm build` pass.
- Test key-set: 0 key lệch giữa 5 locale (cả web và Go catalog).
- `grep -c '^<<<<<<<'` trên 12 file = 0.

## Risks

- Key mới thêm vào en mà quên 4 locale còn lại → hiện raw key trên UI.
- `Dockerfile` merge sai làm mất stage build của fork.
- Hai catalog Go auto-merge thiếu key → lỗi runtime khi tra message.

## Rollback

`git checkout -- ui/web README.md Dockerfile docs CHANGELOG.md` rồi resolve lại; phase 3 không phụ thuộc phase này.
