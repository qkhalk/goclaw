# goclaw (qkhalk)

Repo cá nhân của **qkhalk** — theo dõi và đánh giá **GoClaw** agent runtime, kèm các cải tiến reliability cá nhân.

Upstream: [`nextlevelbuilder/goclaw`](https://github.com/nextlevelbuilder/goclaw)

## Cấu trúc

Source GoClaw nằm ở **repo root** (đã un-nest khỏi `goclaw-mod/`), giữ nguyên module path `github.com/nextlevelbuilder/goclaw` để merge upstream ngược không vỡ imports.

Các GitHub Actions workflow của upstream nằm trong `.github.disabled/` — **không tự chạy** trên repo này (an toàn, không deploy hay release tự động). Riêng `ci.yaml` được enable tại `.github/workflows/ci.yaml` (trigger `main` + `dev` + PR) để theo dõi build/test. `dev-beta-release.yaml` chuyển **manual-only** (`workflow_dispatch`) — không auto-deploy production khi push `dev`.

## Fork Features

Xem mục **Fork Features** trong [`README.md`](README.md): reliability layer (`internal/reliability/`) + cấu hình repo/CI.

## Release fork

Release fork được tạo **manual** qua GitHub Actions → **Fork Release (manual)** (`release-fork.yaml`):

- Tag `v3.16.0-fork.N` (tự tăng), kèm danh sách **thay đổi kể từ bản trước** trong release notes.
- Build binaries (linux/amd64 + arm64, web embedded) + Docker image `ghcr.io/qkhalk/goclaw:{tag}` (+ `-full`, alias `:fork`).
- Publish lên **GHCR `ghcr.io/qkhalk/goclaw`** — registry riêng của fork (upstream giữ `ghcr.io/nextlevelbuilder/goclaw` + Docker Hub).

Không tự kích hoạt trên push — tránh đè beta flow (`dev-beta-release.yaml`).

Xem [`README.md`](README.md) → **Quick Start**: one-liner install (`curl | bash` cho macOS/Linux/WSL, `irm | iex` cho Windows) hoặc build từ source.

## Quy trình merge từ upstream (thủ công)

Fork và upstream không chung git history, nên `git merge upstream/dev` không
dùng được: không có merge base. Mỗi lần sync phải dựng base tổng hợp theo từng
file rồi merge qua base đó.

```bash
scripts/sync-upstream.sh --base <tag đã hấp thụ> --target <tag mới>
# script in ra danh sách xung đột + file cả hai bên cùng sửa, không commit gì
git checkout -B merge-upstream-<version> <fork-ref>
git merge --no-ff <upstream-synth-commit>
```

Quy trình đầy đủ, gồm chọn base, cách resolve theo từng nhóm file, cách kiểm
completeness và bảng ánh xạ migration: [`docs/upstream-sync-runbook.md`](docs/upstream-sync-runbook.md).

Remote:
- `origin`   → `github.com/qkhalk/goclaw` (repo này)
- `upstream` → `github.com/nextlevelbuilder/goclaw` (gốc)

## Cải tiến kế hoạch

Xem [`GoClaw_Upgrade_Improvement_Plan.md`](GoClaw_Upgrade_Improvement_Plan.md) (workspace) và `plans/` cho roadmap cải tiến reliability.
