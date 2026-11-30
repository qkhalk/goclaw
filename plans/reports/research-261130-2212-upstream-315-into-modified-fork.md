# Research: đưa GoClaw 3.15 (beta.250) vào fork qkhalk

- **Ngày thực hiện:** 30/11/2026, 22:12 (Asia/Saigon)
- **Câu hỏi:** kéo toàn bộ upstream 3.15 beta (beta.1 → beta.250) về fork cá nhân đang mod nhiều, bằng cách nào, tốn bao nhiêu, rủi ro ở đâu?
- **Trạng thái:** research xong phần đo lường; các quyết định phạm vi/chiến lược cần người dùng chốt.

## Mục lục

1. Kết luận ngắn
2. Nguồn và cách xác minh
3. Upstream đã làm gì trong 3.15
4. Thực trạng fork local
5. Đo mức lệch và xung đột thật
6. Migration ledger: blocker cứng
7. Danh mục tính năng upstream còn thiếu
8. Danh mục tính năng fork phải bảo toàn
9. Ba chiến lược và trade-off
10. Khuyến nghị
11. Rủi ro và câu hỏi chưa giải quyết

## 1. Kết luận ngắn

Fork và upstream **không chia sẻ một commit nào**. Đây không phải GitHub fork (API trả `fork: false`) và history đã bị viết lại khi un-nest khỏi `goclaw-mod/`, nên `git merge upstream/dev` không thể chạy: không có merge base, `--allow-unrelated-histories` sẽ biến 4.411 file chung thành add/add.

Nhưng tin tốt là mức lệch thật nhỏ hơn tên gọi "mod khá nhiều" gợi ra. Có 3.664 file trùng khít với beta.250 (83% file chung). Merge 3 chiều thật (base per-file) cho ra **44 file xung đột với 61 hunk**, cộng **78 file git tự merge trong khi cả hai bên đều sửa**, và **0 silent gap** trên 3.857 file fork không đụng. Churn trên file xung đột là **4.990 dòng**. Đây là công việc của một đợt migration có kế hoạch, không phải một cuộc viết lại.

Chặn cứng duy nhất là **migration ledger**: fork đã chiếm dải số 100–128 mà upstream sẽ dùng tiếp, và ba số 97/98/99 đang chứa nội dung khác upstream. Phải xử lý việc này trước khi merge code.

## 2. Nguồn và cách xác minh

| Nguồn | Dùng để | Ghi chú |
|---|---|---|
| GitHub Releases API, 5 trang | 250 bản beta, ngày, tag, commit nguồn | 542 dòng commit, 523 không trùng; đối chiếu tag → đúng SHA |
| `git ls-remote` + clone treeless các tag 200/205/210/215/220/228/230/240/250 | so tree từng bản, không tải blob | tag beta.250 trỏ đúng `5849a98`, khớp release note |
| Repo local `D:/goclaw` | 2.758 commit, 5.528 file, migration | HEAD `739aca67`, 06/10/2026 |
| `git merge-tree --write-tree --merge-base` | đo xung đột thật | đo trong `/tmp/merge-sim`, không đụng repo người dùng |
| CHANGELOG upstream tại beta.250 | xác nhận nội dung tính năng | có mục Breaking Changes |
| git-merge-tree(1) man page | xác nhận `--merge-base` nhận tree trực tiếp | hỗ trợ chính thức |
| Issue t3factory #132 | tiền lệ migration ID của fork đụng upstream | cùng dạng va chạm |

## 3. Upstream đã làm gì trong 3.15

250 bản beta từ 19/06 đến 19/11/2026, chưa có bản stable (stable mới nhất vẫn là v3.14.0, 15/06/2026). Nhịp phát hành: 72 bản tháng 6, 114 tháng 7, 17 tháng 8, 22 tháng 9, 6 tháng 10, 19 tháng 11. Trong 429 commit theo convention: 274 fix, 126 feat. Đặc điểm: release note tự sinh từ commit, 188/250 bản chỉ có một commit.

Bốn cụm việc lớn, theo thứ tự khối lượng: provider correctness (`providers` 46 commit), kênh chat (`channels` 32, `bitrix24` 22), nền tảng skill/MCP, và agent teams. Phần lớn tháng 9–11 là sửa lỗi streaming, thứ tự tool-call, thinking block và hạch toán token trên nhiều provider thật.

## 4. Thực trạng fork local

| Thuộc tính | Giá trị |
|---|---|
| Remote | `origin = github.com/qkhalk/goclaw` (không phải GitHub fork) |
| Commits | 2.758, root commit 22/02/2026 của Viet Tran (history upstream đã viết lại) |
| Commit của maintainer | 718 (593 `qkhalk` + 125 `Tran Quoc Khanh`), 236 merge commit nội bộ |
| File | 5.528 (upstream beta.250: 4.692) |
| File riêng của fork | 1.117 |
| Version line | tag `v5.0.8`, `git describe` = `v5.0.8-5-g739aca67` |
| Worktree | 18 file docs đang sửa, chưa commit |

Tính năng riêng phải bảo toàn: `internal/cloud` (38 file) + 9 storage provider, `internal/pptx` + `internal/video` + `internal/vworker` (Studio), `internal/workstation`, `internal/missions` + approval requests, `internal/reliability` (16 file), skill market, subagents UI, session archive, docs site VitePress, model routing kiểu 9router, Telegram interactive UX, browser panel.

## 5. Đo mức lệch và xung đột thật

So với beta.250: **3.664 file giống hệt**, 747 file khác, 281 file chỉ có ở upstream, 1.117 file chỉ có ở fork.

Đo xung đột bằng merge 3 chiều (`merge-tree --write-tree`), thay đổi base để thấy độ nhạy:

| Base tổng hợp | File xung đột | File tự merge sạch |
|---|---|---|
| beta.200 | 44 | 152 |
| beta.205 | 43 | 150 |
| beta.210 | 38 | 141 |
| beta.215 | 25 | 155 |
| beta.220 | 24 | 146 |
| beta.228 | 10 | 54 |
| beta.240 | 6 | 47 |
| base theo từng file (khuyến nghị) | 44 | 152 |
| v3.14.0 (mốc stable cũ) | 263 | 439 |

Base càng muộn thì xung đột càng ít nhưng **càng dễ bỏ sót tính năng**: phần upstream thêm trước base sẽ không xuất hiện như một thay đổi cần áp. Vì fork thiếu cả tính năng của beta.210 (GPT Image 2.5) và beta.214–218 (Requesty, Serply, AnySearch, permanent pairing), base đúng phải ≤ 210. Con số dùng để lập kế hoạch: **44 file xung đột (61 hunk) cộng 78 file auto-merge hai bên cùng sửa**.

Lưu ý phương pháp: lần đếm đầu của tôi bị phồng vì cộng cả dòng thông báo `Auto-merging` của git vào danh sách xung đột. Số trong bảng trên đếm đúng phần "Conflicted file info".

Kiểm lại bằng **merge thật** (không dùng cách đếm dòng): 44 file unmerged, **61 hunk**, tất cả đều là content conflict — không có add/add, modify/delete hay rename. Thành phần: 32 file Go, 12 file web/docs. Tổng churn hai chiều trên các file xung đột: **4.990 dòng**. File nặng nhất: `internal/config/config.go` (463 dòng), `internal/agent/loop_run.go` (314), `internal/http/agents.go` (307), `nodes-page.tsx` (287), `think_stage.go` (276).

Hai phát hiện chỉ có được khi chạy merge thật:

1. **0 silent gap**: trong 3.857 file fork không đụng, tất cả đều lấy đúng bản của beta.250. Base per-file không làm rơi thay đổi nào.
2. **78 file git tự merge trong khi cả hai bên đều sửa** (50 file Go), không có marker nào. Đây mới là bề mặt rủi ro thật: `cmd/gateway.go`, `cmd/gateway_providers.go`, `internal/providers/openai_chat.go`, `internal/agent/loop_tools.go`, `internal/store/pg/subagent_tasks.go`… Xung đột ngữ nghĩa nằm ở đây, không nằm trong 61 hunk kia. Danh sách đầy đủ: `plans/261130-2212-upstream-315-merge/assets/auto-merged-both-sides.txt`.

Ví dụ một hunk thật trong `internal/config/config.go`: upstream đổi mặc định `contextPruning.mode` thành `cache-ttl` và xoá field `FreshResultCapTokens` do fork thêm. Chọn "theirs" là mất tính năng fork; chọn "ours" là giữ hành vi cũ. Phải merge cả hai — đúng loại việc mà đếm file không cho biết.

Khoảng trống schema theo tên: đúng **2** migration của upstream vắng mặt (`vault_document_chunks`, `vault_orphan_provenance`); 199 migration còn lại đều có mặt dưới số khác.

Trong 99 commit upstream từ beta.205 đến beta.250, **57 commit chạm ít nhất một file fork đã sửa**; 279 trong 619 lượt chạm file rơi vào file fork đã sửa. Nghĩa là cherry-pick thủ công ngày càng đắt, đúng như thực tế đang diễn ra.

## 5b. Thí nghiệm build (30/11/2026)

Đã resolve 44 file xung đột theo hướng "giữ fork" (`git merge -X ours`) trong bản clone tạm rồi build thật. Kết quả: **không compile**, và phải 4 vòng vá 15 symbol vẫn chưa xong.

| Vòng | Lỗi còn lại | Thiếu |
|---|---|---|
| 0 | 16 dòng / 2 package | `ProvidersConfig.APIRoute`, `Requesty`, `i18n.MsgContextBudgetExceeded` |
| 1 | 1 | `SubagentTaskStore.ListDelegationsByChat` |
| 2 | 3 | import `i18n`, `store` trong `think_stage.go` |
| 3 | 9 | `RunResult.StopReason`, `firstWord` |

Ba kết luận có giá trị cho kế hoạch:

1. Toàn bộ lỗi nằm ở 44 file xung đột hoặc ở nơi tham chiếu symbol khai báo trong đó. Không lỗi nào đến từ 141 file auto-merge thuần hay từ `go.mod`.
2. **Chọn một bên không cứu được code của fork.** `-X ours` vẫn áp thay đổi upstream ở vùng không xung đột trong cùng file, tạo file lai: `skill_slash_command_matching.go` lấy thân mới của upstream (`cutFirstField`) nhưng còn một call site của fork gọi `firstWord` → undefined.
3. Vì vậy yêu cầu của phase 3 (merge từng hunk, đọc commit upstream cho cả 44 + 78 file) không phải là quy trình cho đẹp; nó là điều kiện để cây compile được.

Chi tiết: `plans/261130-2212-upstream-315-merge/assets/build-experiment-ours.md`.

## 6. Migration ledger: blocker cứng

| | Fork | Upstream beta.250 |
|---|---|---|
| PG `RequiredSchemaVersion` | 128 | 99 |
| SQLite `SchemaVersion` | 90 | 60 |
| File migration | 257 | 199 |

Ba va chạm đã xảy ra:

- `097`: fork = `agent_runs`, upstream = `channel_message_archive`.
- `098`: fork = `channel_message_archive` (nội dung **giống hệt** upstream 097 — fork đã tự đánh số lại), upstream = `vault_document_chunks`.
- `099`: fork = `artifacts`, upstream = `vault_orphan_provenance`.

Hệ quả: `vault_document_chunks` và `vault_orphan_provenance` **không tồn tại** trong repo local (grep cả SQL lẫn Go: 0 kết quả). Khi import tính năng vault body-search của beta.221, code sẽ truy vấn bảng không có. Ngoài ra fork đã dùng 100–128 cho tính năng riêng, nên 29 migration tới của upstream sẽ đụng tiếp. Tiền lệ t3factory #132 dời migration của fork lên 10001+; tôi đã kiểm tra và loại phương án đó: `migrate.go:265` chỉ áp migration lớn hơn version hiện tại, nên version 10029 sẽ chặn mọi migration 100+ của upstream. Hướng đúng là ledger riêng cho fork (31 migration, `migrations/fork/`) với bảng version tách biệt.

## 7. Danh mục tính năng upstream còn thiếu

Trong 281 file chỉ có ở upstream, 127 là `plans/` (tài liệu kế hoạch, không cần import). Phần thật: Mattermost 22 file, skill AnySearch 16, UI web 12, tools 11, providers 8, store 7, migrations 6.

Tính năng người dùng thấy được, chưa có ở fork: Mattermost channel, skill AnySearch bundle, web_search Serply, provider Requesty, API Route provider, device pairing vĩnh viễn, huỷ/retry team task trên dashboard, vault body search, Packages Update Flow (GitHub + pip/npm), skill manage grants, GPT Image 2.5.

Bản sửa lỗi quan trọng chưa có: adaptive thinking cho Claude Opus 4.7+/Claude 5, thứ tự tool-call stream cho OpenAI/Codex/Ollama, đọc usage + cache từ `message_delta` của Anthropic, phân trang model list Anthropic/Gemini, scheduler chạy request bằng context riêng (#1662), spawn cô lập theo session gốc (#1666), cron run-mode `due`.

## 8. Danh mục tính năng fork phải bảo toàn

1117 file fork-only không xung đột và sẽ đi qua nguyên vẹn trong mọi phương án. Rủi ro nằm ở 747 file hai bên cùng sửa, trong đó các vùng nhạy cảm là: `internal/config` (fork thêm cloud/studio/routing keys), `internal/agent/loop_*`, `internal/http` (endpoint mới), `internal/store` (store riêng cho missions/workstations/routing), i18n catalogs 5 ngôn ngữ, và toàn bộ `ui/web` (fork thêm nhiều trang).

## 9. Ba chiến lược và trade-off

**A. Merge-forward với base tổng hợp.** Dựng một commit base giả từ tree upstream (hoặc base theo từng file: lấy bản upstream mới nhất mà fork đang có), rồi merge 3 chiều phần còn lại. Giữ nguyên history fork và toàn bộ tính năng riêng. Phụ thuộc vào giả định: chọn base đủ sớm để không bỏ sót tính năng. Hỏng trước tiên khi base chọn muộn — tính năng upstream biến mất im lặng, không có xung đột nào báo.

**B. Re-baseline từ beta.250.** Dựng nhánh mới từ upstream rồi port lại tính năng fork. Lợi ích dài hạn tốt nhất: các lần sync sau gần như tự động. Phụ thuộc vào giả định: 1117 file và 718 commit của fork có thể port lại theo cụm. Hỏng trước tiên ở các vùng đan xen sâu (`config`, `store`, `ui/web`) nơi tính năng fork và upstream cùng sửa một hàm.

**C. Tiếp tục cherry-pick từng fix (hiện trạng).** Không rủi ro big-bang, nhưng 57/99 commit gần đây chạm file fork đã sửa, nên chi phí mỗi lần ngày càng tăng và drift tích luỹ.

Trade-off của A: chấp nhận history fork là "snapshot + merge base giả", hơi lạ về mặt git nhưng hợp lệ và được `merge-tree --merge-base` hỗ trợ chính thức. Của B: chấp nhận mất nhiều tuần port lại, đổi lấy sync sạch về sau. C của C: không bao giờ đóng được khoảng cách.

## 10. Khuyến nghị

Chọn **A**, làm theo pha, với điều kiện tiên quyết là xử lý migration ledger trước khi merge code:

1. Phase 0 — chốt baseline: commit 18 file docs đang dở, chạy `go build ./...` + test hiện trạng, ghi lại kết quả.
2. Phase 1 — migration ledger: dời 31 migration riêng của fork sang `migrations/fork/` với bảng version riêng (kèm bảng dịch id cho DB đã tồn tại), đưa `migrations/` về đúng bản sao upstream 1..99 (gồm `vault_document_chunks` và `vault_orphan_provenance`). Làm xong phải chứng minh bằng test trên DB cũ và DB mới.
3. Phase 2 — merge cơ học: dựng base tổng hợp, merge, xử lý 38–44 xung đột theo thứ tự Go core → store → http/gateway → ui/web → i18n → docs.
4. Phase 3 — import phần additive: Mattermost, AnySearch, provider mới.
5. Phase 4 — verify: build hai tag, test integration, smoke test các tính năng fork.
6. Phase 5 — viết runbook sync để lần sau rẻ.

Lý do không chọn B ngay: 83% file đã trùng khít, nên trả giá port lại toàn bộ 1117 file là quá đắt so với 4.990 dòng churn thật. B chỉ hợp lý nếu sau này fork muốn bỏ hẳn các tính năng đang có.

## 11. Rủi ro và câu hỏi chưa giải quyết

- **Ai đang chạy fork ngoài bạn?** Nếu chỉ có bạn, phase migration có thể rebuild DB thay vì viết bảng dịch id; nếu có người khác, cần đường migrate an toàn.
- **Version line sau merge:** tiếp tục `v5.x` của fork hay chuyển sang `v3.15.x-fork.N`? Ảnh hưởng tag, GHCR, và cách người dùng hiểu độ mới.
- **Có cần Mattermost/AnySearch không?** Chúng là 38 file additive, không xung đột, nhưng vẫn là bề mặt bảo trì.
- **Chưa kiểm chứng:** kết quả `go build ./...` trên máy này (đang tải module ở lần chạy đầu). Nếu baseline không build được thì phase 0 phải sửa trước.
- **Chưa kiểm chứng:** hành vi thực tế khi merge từng file — con số 38–44 là đo ở mức file, chưa phải số hunk xung đột. Khi resolve có thể phát sinh thêm xung đột ngữ nghĩa (hai bên cùng sửa một hàm theo hai hướng khác nhau) mà git merge sạch nhưng code sai.
