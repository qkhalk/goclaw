# Xử lý kết quả review và đơn giản hoá — merge upstream v3.15.0-beta.250

Ba báo cáo review (`review-261201-0027-{merge-core,tooling,web-i18n}.md`) và ba báo cáo đơn giản hoá (`simplify-261201-0027-{go,tooling,web}.md`) đã được xử lý xong. Tài liệu này ghi lại cái gì đã vào cây, cái gì cố ý bỏ, và cái gì còn mở.

## Đã áp dụng

`9ba7e9d8` — sửa lỗi thật mà review tìm ra:

- Mission cron nhánh fork giờ kiểm `outcome.Failure()` như nhánh cron chung, nên một run bị guard ngân sách dừng không còn bị báo là kết quả của mission và không còn lật mission về `active`.
- `scripts/sync-upstream.sh`: override được kiểm là có thật trong fork trước khi sync base (trước đây một override lạ có thể xoá file của upstream), lỗi `merge-tree` tách khỏi trạng thái có conflict, và script in ra commit có thể merge được.
- `verify-completeness.py` kiểm cả lớp D — file upstream thêm sau base — nên một file mới bị rơi không còn lọt; 115 file được kiểm, 2 file fork phải adapt được báo riêng.
- CI chạy `pnpm test`; ratchet i18n không còn coi file JSON hỏng là "namespace thiếu".
- README và `docs/14-skills-runtime.md` thôi quảng cáo các biến thể image mà fork không publish.
- `effortRank("max")` là code chết: đã revert cùng test của nó, và CHANGELOG cùng `phase-03` report đã sửa lại cho đúng.

`a36a82ba` — màn Provider render `reasoning.<level>` và `reasoning.<level>Desc` cho mọi mức trong `ADVANCED_REASONING_LEVELS`, mà mức `max` mới thêm chưa có nhãn ở cả 5 locale, nên dropdown in ra chuỗi khoá thô. Đã thêm `max`/`maxDesc` cho cả 5 locale; `xhigh` của tiếng Hàn đổi thành `매우 높음` vì `최대` giờ là tên của mức trên cùng.

`907cf45d` — các cắt giảm đã kiểm là không đổi hành vi:

- Ratchet i18n đọc bộ khoá tham chiếu của `en` một lần thay vì một lần cho mỗi locale (bớt 132 lần đọc file), và hai test dùng chung một helper format danh sách khoá hỏng.
- `sync-upstream.sh` bỏ khối `if`/biến `info` quanh `git update-index --index-info`; pipeline rỗng là no-op exit 0 nên guard không còn cần.
- `verify-completeness.py`: một vòng `for/else` thay cho `any()` + `next()` khi tra allowlist (mỗi dòng thiếu trước đây quét danh sách hai lần), bỏ lớp chỉ số trung gian ở danh sách `unused`, bỏ ba comment và một câu docstring lặp lại tài liệu ngay trên chúng.
- Hai comment restate code trong `cmd/` được rút gọn.

Thêm `ui/web/src/i18n/locales/*/providers.json` vào `POST_MERGE` của script cổng — đó là danh sách file cố ý sửa sau merge commit; thiếu nó cổng báo fork drift đúng như thiết kế.

## Cố ý giữ nguyên

- **Gộp hai test của ratchet i18n thành một**: hai chiều đang mang hai thông điệp hành động khác nhau; gộp lại thì lúc hỏng vitest in diff của 1204 mục thay vì 8 khoá đầu kèm tổng số.
- **Bỏ `en` khỏi `LOCALES`** (đề xuất 1 của `simplify-web`): loại trừ với hướng suy ra danh sách locale từ `readdirSync`, và hướng đó chưa chốt. Bỏ đề xuất 4 (`expect(true).toBe(true)`) cùng lý do — sửa cùng file đó một lần là đủ.
- **Ba đề xuất "cân nhắc" của `simplify-tooling`** (gộp `sed`, biến `COMMIT_SHA`, khối `env:` của step): đều đúng về hành vi nhưng là churn trên workflow release vừa chạy thành công; không đáng mạo hiểm trong đợt này.
- **Hai mục tuỳ chọn của `simplify-go`** (rút comment trong `commands_prefs_test.go`, dùng `slices.Contains`): không phải chỗ merge chạm tới.

## Còn mở

1. `scripts/semantic-fork-version.mjs` vẫn có thể tự bump thành `v4.6.3` nếu thiếu `VERSION_OVERRIDE`; hiện chỉ có tài liệu, chưa có guard trong code.
2. Release notes của `v5.1.0` chưa nói rằng `GOCLAW_SKIP_MIGRATION_BACKUP=1` bỏ qua bước backup bắt buộc (code ghi `security.migration_backup_skipped`, và `phase-02-migration-ledger` có ghi lại).
3. Quy trình rollback trong runbook bước 3 chỉ chạy được vì script giờ in ra commit tổng hợp; nếu ai sửa script bỏ dòng đó thì runbook hỏng trước khi test phát hiện.
4. `-race` chưa từng chạy được trên máy Windows này (cgo + MSYS2 gcc), toàn bộ test ở trên chạy không có `-race`.

## Kiểm chứng sau khi áp dụng

- `python plans/261130-2212-upstream-315-merge/assets/verify-completeness.py .` → exit 0; A 3834 (+17), B 401→396 (+16 do 5 file locale vào diện cố ý sửa), C 153, D 115 (2 adapted), E 161, 0 file bị xoá, allowlist 27/27 dùng.
- `pnpm` (vitest) toàn bộ `ui/web`: 61 file, 389 test pass, 1 skip; `tsc -b` sạch.
- `go build ./...`, `go build -tags sqliteonly ./...`, `go vet ./cmd/ ./internal/agent/` sạch; `go test ./internal/channels/telegram/ -run 'TestThinkingLevelList|TestNormalizeThinkingLevel'` và `go test ./cmd/ -run TestSubagentCancelScope` pass.

## Câu hỏi chưa chốt

Tag `v5.1.0` đã publish trước các sửa lỗi review, nên binary đang phát hành vẫn còn lỗi mission cron. Cần chốt: cắt lại `v5.1.0` (workflow force-push tag, thay image đã publish), phát hành `v5.1.1`, hay để nguyên.

## Sau khi publish: CI đỏ trên `dev` và image còn thiếu

Hai việc phát sinh sau khi đẩy `dev`, cả hai đã xong.

**CI đỏ từ sau merge.** Cả ba lần chạy CI trên `dev` (cbea2e73, c281f9f3, 906caaf5) fail ở job `go` → "Unit tests", 43 test `TestPG*` trong `internal/store/pg` báo `relation "agent_runs" does not exist` hoặc `column "warn_at_percent" ... does not exist`. Nguyên nhân: 5 helper test của các store tự gọi golang-migrate trên `migrations/` — sau khi tách ledger, thư mục đó chỉ còn chuỗi của upstream, còn bảng của fork nằm ở `migrations/fork/`, nên helper chạy trên schema dựng dở. Không có `TEST_DATABASE_URL` thì các test này skip, vì vậy lần quét local trước đó không thấy.

Sửa ở `eb220dda`: gom 5 bản trùng thành một `openTestDB` gọi `forkmigrations.Up` — đúng entry point mà CLI, helper integration và `testutil.TestDB` đã dùng. Kiểm chứng trên database mới trong container test: 43 test fail trước, pass sau; toàn bộ `go test ./...` không còn fail nào ngoài baseline môi trường (thêm 2 test `TestUsage*LiveCurrentHour*` vào baseline — chúng so mốc "giờ hiện tại" nên lệch khi chạy vắt qua đầu giờ hoặc khi ép `TZ=UTC`, và pass trên runner Linux). CI xanh ở `eb220dda`.

**Image `:v5.1.0` chưa từng được publish.** GHCR chỉ có `v5.1.0-full`; job docker của variant `latest` bị treo ở bước `Build and push`. Log của run bị huỷ cho thấy nó kẹt ở `[linux/arm64 web-builder] RUN pnpm install` dưới QEMU hơn 2 tiếng — không phải lỗi Dockerfile, chỉ là build arm64 chậm/treo. Thêm `timeout-minutes: 60` cho job này (`170b9516`) để một lần treo fail sau một giờ thay vì sáu. Dispatch lại: run `46546519662` xanh toàn bộ; GHCR giờ có `v5.1.0,fork` và `v5.1.0-full,fork-full`; tag `v5.1.0` trỏ `170b9516` với 5 binary + checksums.

Lưu ý: workflow release ghi đè release notes bằng bản sinh từ commit subject, nên phần notes viết tay đã được khôi phục hai lần (`gh release edit --notes-file`). Bản đang dùng có thêm câu về `GOCLAW_SKIP_MIGRATION_BACKUP=1` và ghi chú bản cắt lại.
