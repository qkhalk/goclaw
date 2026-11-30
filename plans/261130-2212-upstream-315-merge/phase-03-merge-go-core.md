# Phase 3 — Merge Go core và wiring

## Context

Merge 3 chiều (base per-file, target `v3.15.0-beta.250`) đã được chạy thật trong bản clone tạm ngày 30/11/2026. Kết quả đo được, không phải suy đoán:

| Chỉ số | Giá trị |
|---|---|
| File có marker xung đột | **44** (32 Go, 12 web/docs) |
| Tổng hunk xung đột | **61** |
| Loại xung đột | 100% content conflict (0 add/add, 0 modify/delete, 0 rename) |
| File git tự merge nhưng **cả hai bên đều sửa** | **78** (50 file Go) |
| File fork không đụng, phải lấy đúng bản upstream | 3.857 — kiểm được **0 silent gap** |
| Migration upstream thiếu theo tên | đúng 2 (`vault_document_chunks`, `vault_orphan_provenance`) |

Hai danh sách là asset của plan, không chép tay:

- `assets/conflicts.txt` — 44 file kèm số hunk mỗi file.
- `assets/auto-merged-both-sides.txt` — 78 file tự merge có rủi ro ngữ nghĩa.

Base phải ≤ beta.200: fork thiếu tính năng của beta.210 (GPT Image 2.5) và 214–218 (Requesty, Serply, AnySearch, permanent pairing); base muộn hơn khiến chúng không xuất hiện như thay đổi cần áp.

## Requirements

- Giữ nguyên hành vi 1.117 file riêng của fork.
- Với **cả 44 + 78 file**, phải đọc commit upstream đã chạm file đó; không tin git.
- `go build ./...` và `go build -tags sqliteonly ./...` pass sau mỗi nhóm.

## Base synthesis (git ≥ 2.38)

```bash
git fetch https://github.com/nextlevelbuilder/goclaw \
  refs/tags/v3.15.0-beta.200:refs/tags/upstream-315-base
git fetch https://github.com/nextlevelbuilder/goclaw \
  refs/tags/v3.15.0-beta.250:refs/tags/upstream-315-target

# 1. dựng tree base theo từng file
GIT_INDEX_FILE=/tmp/base.idx git read-tree upstream-315-base^{tree}
GIT_INDEX_FILE=/tmp/base.idx git update-index --index-info < base-info.txt
BASE_TREE=$(GIT_INDEX_FILE=/tmp/base.idx git write-tree)

# 2. ba commit nối bằng base để git có merge base
B=$(git commit-tree $BASE_TREE -m base)
O=$(git commit-tree 'HEAD^{tree}' -p $B -m fork)
T=$(git commit-tree 'upstream-315-target^{tree}' -p $B -m upstream)

# 3. merge thật
git checkout -B feat/upstream-315-merge $O
git merge --no-ff --no-edit $T
```

Đây đúng là cách đã tạo ra 44 xung đột nói trên; phase 7 script hoá bước 1–3.

## Nhóm file và nguyên tắc resolve

| Nhóm | Nguyên tắc |
|---|---|
| `internal/config/*` | Giữ key của fork, nhận thay đổi default của upstream. Ví dụ đã thấy: upstream đổi `contextPruning.mode` mặc định thành `cache-ttl` và bỏ field `FreshResultCapTokens` của fork — phải giữ cả hai, không chọn bên nào |
| `internal/providers/*` | Ưu tiên upstream (streaming, thinking, tool-call order); giữ nhánh provider riêng của fork |
| `internal/agent/*`, `internal/pipeline/*` | Upstream cho logic loop/compaction; giữ hook riêng |
| `internal/http/*`, `internal/gateway/*`, `cmd/*` | Hợp nhất endpoint + đăng ký RPC mới |
| `internal/store/*`, `internal/scheduler/*`, `internal/tools/*` | Upstream |
| `internal/i18n/*` | Union key, không ghi đè bản dịch fork |
| `ui/web/*`, `docs/*`, `README.md`, `Dockerfile`, `CHANGELOG.md` | Sang phase 4 |

## Steps

1. Chạy base synthesis trên nhánh `feat/upstream-315-merge`; xác nhận `git diff --name-only --diff-filter=U | wc -l` = 44.
2. Resolve 32 file Go theo `assets/conflicts.txt`, thứ tự: config → providers → agent → pipeline → http/gateway/cmd → store/scheduler/tools → i18n.
3. Rà 78 file trong `assets/auto-merged-both-sides.txt`: với mỗi file, `git log --oneline upstream-315-base..upstream-315-target -- <file>`, đọc phần upstream thêm, xác nhận nó còn nguyên trong kết quả merge. Ghi lại file nào phải sửa tay.
4. Wiring tính năng mới trong chính các file vừa resolve: provider Requesty/API Route, Serply, channel Mattermost, key config mới, RPC mới.
5. `go mod tidy` nếu cần; build hai biến thể sau mỗi nhóm.
6. `grep -rn '^<<<<<<<' --include='*.go' .` phải rỗng trước khi commit.

## Validation

- 0 marker còn lại; hai lệnh build pass; `go vet` pass.
- Danh sách 78 file có ghi chú "đã đọc upstream change" cho từng file.
- `go test ./internal/providers/... ./internal/pipeline/... ./internal/config/...` pass.

## Bằng chứng từ thí nghiệm (30/11/2026)

Đã thử resolve 44 file theo một hướng cơ học (`-X ours`) rồi build thật: **fail**, và sau 4 vòng vá 15 symbol vẫn chưa compile. Nguyên nhân gốc: `-X ours` vẫn áp thay đổi upstream ở vùng không xung đột trong cùng file, tạo file lai — ví dụ `skill_slash_command_matching.go` mang thân mới của upstream (`cutFirstField`) nhưng còn call site của fork gọi `firstWord` → undefined.

Kết luận: không được resolve bằng cách chọn bên. Chi tiết log: `assets/build-experiment-ours.md`.

## Risks

- Xung đột ngữ nghĩa nằm ở 78 file auto-merge, không có marker: đây là rủi ro chính, không phải 44 file kia.
- Config default đổi ngầm (context pruning) làm thay đổi hành vi production mà không ai để ý: phải ghi vào release note.

## Rollback

`git reset --hard pre-315-merge`; tag gốc còn ở phase 1.
