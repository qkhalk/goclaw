# Baseline trước khi merge upstream 3.15

Ngày chạy: 2026-12-01 (Asia/Saigon). Máy: Windows, Go 1.27.1 windows/amd64, git 2.47.0.windows.1.

## Điểm quay lại

| Mục | Giá trị |
|---|---|
| Commit baseline | `63905b88` (`docs(i18n): sync ko/ru locale coverage across guides and pr template`) |
| Tag | `pre-315-merge` → `63905b88`, đã push lên `origin` |
| Nhánh làm việc | `feat/upstream-315-merge` (tạo từ `pre-315-merge`) |
| Worktree | sạch (`git status --porcelain` rỗng) |

18 file docs đang sửa dở đã được commit vào `dev` trước khi tag: chúng là phần hoàn thiện của đợt rewrite docs site (bổ sung phủ sóng locale ko/ru trong AGENTS.md, CLAUDE.md, docs guides và PR template), không lẫn thay đổi mã nguồn. Plan và report research cũng được commit cùng lượt.

## Kết quả build/vet

| Lệnh | Exit code |
|---|---|
| `go build ./...` | 0 |
| `go build -tags sqliteonly ./...` | 0 |
| `go vet ./...` | 0 |
| `go test ./internal/store/... ./internal/config/... ./internal/agent/...` | **1** |

## Test fail sẵn có (14 test, 3 package)

Đây là baseline của máy này, **không phải hồi quy do merge**. Toàn bộ đều do môi trường Windows: dấu phân cách đường dẫn `\` thay vì `/`, và thiếu quyền tạo symlink (`A required privilege is not held by the client`).

| Package | Test | Nguyên nhân |
|---|---|---|
| `internal/store` | `TestSkillSlugDir` | `SkillSlugDir()` trả `\var\lib\goclaw\...` thay vì `/var/lib/goclaw/...` |
| `internal/store` | `TestSkillMarkdownPath`, `TestSkillBaseDirAcceptsDirectoryPath`, `TestSkillBaseDirAcceptsSkillMarkdownPath` | cùng gốc path separator |
| `internal/store/pg` | `TestBuildSkillInfo`, `TestBuildSkillInfo_FilePathOverridesBaseDir`, `TestBuildSkillInfo_FilePathMayPointToSkillMarkdown` | `Path = "\skills\test-skill\3\SKILL.md"` |
| `internal/agent` | `TestMediaEgressRoots` | so sánh `[\\workspace\\parent ...]` với `[/workspace/parent ...]` |
| `internal/agent` | `TestEnrichImagePaths_UpgradesLegacyAbsolutePath`, `TestEnrichImagePathsStripsOutsideWorkspacePath`, `TestEnrichImagePaths_AttributeOrderIndependence`, `TestEnrichImagePaths_MultipleRefsKeepTagAlignment` | path separator |
| `internal/agent` | `TestInjectContext_DelegationSetupFailsClosed` | symlink: `A required privilege is not held by the client` |
| `internal/agent` | `TestDelegationArtifactRedactionCoversEventsSessionsAndResults` | alias sinh ra `outputs\report.txt` thay vì `outputs/report.txt` |

Package `internal/config` và `internal/store/base` pass sạch.

Quy ước so sánh về sau: phase 3–5 chỉ được coi là hồi quy khi xuất hiện test fail **nằm ngoài** danh sách 14 test trên.

## Schema baseline

| Backend | Hằng số | Giá trị | Nguồn |
|---|---|---|---|
| PostgreSQL | `RequiredSchemaVersion` | 128 | `internal/upgrade/version.go:5` |
| SQLite | `SchemaVersion` | 90 | `internal/store/sqlitestore/schema.go:19` |

Số file migration PG: `ls migrations/*.up.sql \| wc -l` = 128. Fork chiếm dải 97–128; upstream 3.15 đang ở 99.
