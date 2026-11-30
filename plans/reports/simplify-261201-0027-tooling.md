# Đơn giản hoá — script và CI (merge upstream v3.15.0-beta.250)

Phạm vi nhóm: `scripts/sync-upstream.sh`, `plans/261130-2212-upstream-315-merge/assets/verify-completeness.py`, `.github/workflows/ci.yaml`, `.github/workflows/release-fork.yaml` (dòng `CommitSHA`), `scripts/ci/semantic-fork-version.mjs` (dòng alias đã bỏ). Kết luận: cắt được 6 chỗ, đáng giá nhất là `sync-upstream.sh:91–98` (8 dòng → 3 dòng, bỏ biến `info` và một literal tab vô hình trong source) và hai chỗ trong `verify-completeness.py` (quét `ALLOWED_LOSSES` hai lần cho mỗi dòng, hai câu comment lặp nguyên văn tài liệu). `ci.yaml` và phần còn lại của `semantic-fork-version.mjs` không có gì để cắt. Ngoài phần đơn giản hoá, có một sự kiện cần biết: chạy `verify-completeness.py` trên HEAD hiện tại (`9ba7e9d8`) trả **exit 1** — chi tiết ở mục "Ghi chú khi chạy cổng".

## Bảng đề xuất

| # | File:line | Đơn giản hoá | Lý do hành vi không đổi | Mức |
|---|---|---|---|---|
| 1 | `scripts/sync-upstream.sh:91–98` | Bỏ khối `if [ "${#OVERRIDES[@]}" -gt 0 ]` + biến `info` + biến `sha`, đưa thẳng vòng lặp vào `git update-index --index-info` (3 dòng) | Cùng chuỗi byte đổ vào `update-index` (cùng thứ tự path, cùng mode `100644`, cùng tab, cùng `\n`); `printf '' \| git update-index --index-info` là no-op exit 0 nên guard `if` không còn cần; vòng `for` 0 vòng trong pipeline dưới `pipefail` cũng exit 0. Đã dựng lại 5 kịch bản (0/1/2 override, path không tồn tại, path lạ): stdout, stderr, exit code và tree base trùng tuyệt đối. | nên làm |
| 2 | `scripts/sync-upstream.sh:40` và `:120` | Mỗi chỗ gộp hai lớp `sed` thành một: `sed -n '3,30{s/^# \{0,1\}//;p}'` và `sed '1d;/^$/d'` | Đã so trực tiếp: chuỗi usage in ra giống hệt từng ký tự; danh sách conflict giống hệt cả ở mẫu có conflict và mẫu chỉ có tree id. Chỉ bớt một tiến trình mỗi chỗ, không đổi dữ liệu. | cân nhắc (nhỏ) |
| 3 | `plans/…/assets/verify-completeness.py:222–227` | Thay `any(...)` + `next(...)` (quét `ALLOWED_LOSSES` hai lần cho mỗi dòng thiếu) bằng một vòng `for/else` | Điều kiện thoát giống hệt: dòng khớp mục allowlist đầu tiên thì đánh dấu `used` và bỏ qua, không khớp mục nào thì vào `lost_lines`. Chạy nguyên script bản gốc và bản sửa trên HEAD: 28 dòng stdout trùng byte, cùng exit 1. | nên làm |
| 4 | `plans/…/assets/verify-completeness.py:248` | `unused = [entry for i, entry in enumerate(ALLOWED_LOSSES) if i not in used]` thay cho `[ALLOWED_LOSSES[i] for i in range(len(ALLOWED_LOSSES)) …]` | Cùng danh sách, cùng thứ tự; chỉ bỏ một lớp chỉ số trung gian. Nằm trong lần chạy đối chứng của dòng 3 (output trùng byte). | nên làm |
| 5 | `plans/…/assets/verify-completeness.py:37` | Xoá câu `POST_MERGE lists files this project edited after the merge commit on purpose.` trong docstring | Câu này lặp nguyên ý comment ngay trên dữ liệu (`:56`, "Files edited after the merge commit on purpose"). Chỉ sửa văn bản, không dòng code nào đọc docstring. | nên làm |
| 6 | `plans/…/assets/verify-completeness.py:179–181` | Xoá 3 dòng comment "Class D: … / Class E: …" trước vòng lặp | Docstring `:29–33` đã mô tả D và E dài hơn, kèm cùng lý do; comment chỉ nhắc lại. Không đổi code. | nên làm |
| 7 | `plans/…/assets/verify-completeness.py:57–70` | `POST_MERGE` chỉ có 2/13 mục là có tác dụng (nhánh B chỉ chạm tới 2 path); hoặc cắt còn 2 mục, hoặc bổ sung 6 path còn thiếu rồi ghi rõ 2 mục có tác dụng | Với 3 ref đã ghim, 10 mục trỏ path không có mặt đồng thời ở `pre/base/target`, 1 mục (`internal/http/providers.go`) thuộc lớp C — cả 11 mục không bao giờ được đọc, nên cắt chúng không đổi output (đã chạy đối chứng: trùng byte). Nhưng xem mục "Ghi chú khi chạy cổng": hướng đúng có lẽ là bổ sung chứ không phải cắt. | cân nhắc |
| 8 | `.github/workflows/release-fork.yaml:156` | Bỏ biến step `COMMIT_SHA: ${{ github.sha }}`, viết `-X …cmd.CommitSHA=${{ github.sha }}` thẳng trong `ldflags` | Cùng một giá trị (`github.sha` là commit kích hoạt workflow, không phải ref checkout), cùng chuỗi ldflags; đây đúng kiểu mà workflow anh em đang dùng (`dev-beta-release.yaml:150,198`). Bớt một tên chỉ xuất hiện một lần. | cân nhắc |
| 9 | `.github/workflows/release-fork.yaml:87–90` (ngoài hunk đã sửa, cùng file) | Xoá khối `env:` của step "Compute fork version + notes" (3 dòng `FORK_BASE`/`VERSION_OVERRIDE`/`PRERELEASE_ID` = `${{ env.<cùng tên> }}`) | `env` cấp workflow (`:47–50`) đã export đúng ba biến đó cho mọi step; khối này gán lại chính nó nên script nhận y nguyên môi trường. | cân nhắc |

## Đoạn thay thế

Dòng 1 — `scripts/sync-upstream.sh:91–98` thành:

```bash
for path in ${OVERRIDES+"${OVERRIDES[@]}"}; do
    printf '100644 %s\t%s\n' "$(git rev-parse "${TARGET_COMMIT}:${path}")" "$path"
done | git update-index --index-info
```

Dạng `${OVERRIDES+…}` giữ nguyên như dòng 76 vì script chạy được trên bash 3.2 của macOS (`"${OVERRIDES[@]}"` rỗng làm `set -u` báo lỗi ở bản đó). Ngoài việc bớt 5 dòng, cách này còn bỏ được một literal tab nằm giữa source ở dòng 95 — hiện chỉ thấy khi `cat -A`, sửa tay rất dễ biến thành `\t` hai ký tự và `git update-index` sẽ báo "malformed index info".

Dòng 3 — `verify-completeness.py:222–227` thành:

```python
            for i, (allowed_path, fragment, _) in enumerate(ALLOWED_LOSSES):
                if allowed_path == path and fragment in line:
                    used.add(i)
                    break
            else:
                lost_lines.append((path, line))
```

Dòng 2 — `sync-upstream.sh:40` và `:120`:

```bash
usage() {
    sed -n '3,30{s/^# \{0,1\}//;p}' "$0"
}
…
CONFLICT_LIST=$(printf '%s\n' "$RESULT" | sed '1d;/^$/d')
```

## Đã cân nhắc và giữ nguyên

- **`count_of` (`:126`)** trông như helper thừa cho hai chỗ gọi, nhưng nó tồn tại đúng vì `printf '%s\n' "" | wc -l` trả 1, không phải 0. Thay bằng `grep -c` thì phải thêm `|| true` ngay trong `$( )` dưới `set -e`, dài hơn và dễ hiểu sai hơn. Giữ.
- **`usage()` đọc chính header (`sed -n '3,30p'`)** thay vì heredoc: giữ, vì đó là cách duy nhất để mô tả script không bị chép làm hai bản. Finding #17 của `review-261201-0027-tooling.md` đề xuất heredoc sẽ đánh đổi đúng tính chất này; nếu chọn heredoc thì phải chấp nhận trùng lặp.
- **`exit 0` cuối file (`:147`) và `unset GIT_INDEX_FILE` (`:100`)**: giữ. Cái đầu là hợp đồng exit code mà header cam kết; cái sau để các lệnh git phía dưới không nhìn thấy index tạm.
- **`set +e` / `set -e` quanh `merge-tree` (`:112–115`)**: giữ. Viết `if ! RESULT=$(…)` sẽ mất mã trạng thái thật (trong `if`, `$?` là 0), mà script cần phân biệt 1 (có conflict) với >1 (merge-tree hỏng).
- **Hai guard `if [ "$…_COUNT" -gt 0 ]` (`:138`, `:142`)**: giữ, vì `printf '%s\n' ""` in ra một dòng trắng rồi bị `sed` thụt lề — bỏ guard là đổi output.
- **`FORK_CHANGED` / `TARGET_CHANGED` (`:122–123`)**: inline được vào `comm`, nhưng hai biến đang ghi rõ chiều diff và giúp đọc `comm -12` dễ hơn. Giữ.
- **Nhánh lỗi `exit 3` (`:116–119`) gần giống `die`**: gộp phải thêm tham số exit code cho 6 chỗ gọi `die` — đắt hơn 2 dòng lặp. Giữ.
- **Lớp A/A-format và B/B-format trong script verify**: gộp được về kỹ thuật (cùng một counter), nhưng chính cặp số này là bằng chứng "khác biệt chỉ do gofmt" mà `phase-05-verify-features-261201-0027.md` trích; gộp là mất thông tin. C/D/E là ba nhánh khác nhau, và D với E đã dùng chung một vòng lặp từ trước — không gộp thêm được.
- **`squash()` bỏ toàn bộ whitespace, kể cả trong string literal**: đây là điểm mù đã biết (review ghi ở mục Optional), không phải chỗ đơn giản hoá; siết nó là thêm code chứ không bớt.
- **`_blobs` cache (`:122–128`)**: 4 dòng, nhưng tránh gọi `git cat-file` lặp cho cùng blob (script chạy ~4–5 phút trên cây này). Giữ.
- **`read_asset("conflicts.txt")` và `("auto-merged-both-sides.txt")` chỉ để in hai con số** (`:167–168`, in ở `:233–234`): giữ, vì dòng "(recorded: 44 conflicts, 78 auto-merged)" là cách duy nhất biết script đã đọc đúng asset — và nó đã lệch thật (44 so với 45 của `merge-tree`).
- **`from __future__ import annotations` (`:43`)**: chỉ cần cho Python < 3.10 với annotation `list[tuple[...]]` ở cấp module. Một dòng, giữ.
- **`assets/baseline-failures.txt` (5 dòng thêm trong đợt này)**: không phải dữ liệu chết — `docs/upstream-sync-runbook.md:102` trỏ tới nó như baseline để so.
- **`.github/workflows/ci.yaml:106` (`pnpm test`)**: không có gì để cắt. `test` = `vitest run` (không watch), không trùng `pnpm build` (`tsc -b && vite build`), và không trùng job `go` nào.
- **`scripts/ci/semantic-fork-version.mjs`**: sau khi bỏ dòng `:fork (alias)` không còn biến, nhánh hay tham chiếu mồ côi (`grep -n alias` = 0). Hai comment header `:12` và `:15` vẫn ghi default "3.17.0" và `TAG_MODE` "plain" trong khi code là `4.6.0` và `"fork"` (`:20`, `:23`) — nằm ngoài hunk đã sửa nên để review/Optional xử lý, không tính là đơn giản hoá.
- **Không có test nào trong nhóm này khẳng định một tính chất mà code không phụ thuộc**: cả 5 file đều không phải file test (test tương ứng nằm ở nhóm khác).

## Cách kiểm chứng

- `bash -n` cả bản hiện tại và bản đề xuất của `sync-upstream.sh`: OK. `python -c "ast.parse(...)"` cho script verify: OK.
- Dựng repo sandbox ở `/tmp/sx3` (bare "upstream" có tag `v0`/`v1` + clone fork), chạy bản gốc và bản đề xuất với `--upstream` trỏ vào đường dẫn local (không cần mạng), đặt `GIT_COMMITTER_DATE`/`GIT_AUTHOR_DATE` cố định để hash commit tổng hợp tất định. Năm kịch bản — không override, 1 override, 2 override, `--override` path không tồn tại, `--override` path lạ — cho stdout, stderr và exit code (0/0/0/2/0) trùng byte, kể cả dòng `merge:  git merge --no-ff <hash>`.
- So riêng tree base của hai cách dựng `--index-info` (biến `info` so với pipe trực tiếp) trên repo thí nghiệm nhỏ: cùng tree id với 1 override và với 2 override.
- `printf '' | git update-index --index-info` → exit 0; `for … done | git update-index` với 0 vòng dưới `pipefail` → exit 0 (cơ sở để bỏ guard `if`).
- `verify-completeness.py`: copy bản gốc và bản đã sửa (dòng 3, 4, 5, 6 + `POST_MERGE` cắt còn 2 mục) vào `/tmp/vc`, chạy song song cả hai trên `D:\goclaw` với tham số `.`: 28 dòng stdout trùng byte, `EXIT=1` như nhau.
- So `sed` gộp: `sed -n '3,30{s/^# \{0,1\}//;p}'` cho ra đúng chuỗi `--help` hiện tại; `sed '1d;/^$/d'` bằng `tail -n +2 | sed '/^$/d'` trên cả hai mẫu (chỉ tree id; tree id + 2 path + dòng trống).
- Không chạy `sync-upstream.sh` trên `D:\goclaw` (nó ghi `refs/sync/*` vào repo) — mọi lần chạy đều trong `/tmp`.

## Ghi chú khi chạy cổng (không phải đề xuất đơn giản hoá)

`python plans/261130-2212-upstream-315-merge/assets/verify-completeness.py .` trên HEAD `9ba7e9d8` trả **exit 1**: 6 `FORK DRIFT` (`.github/workflows/ci.yaml`, `ui/web/src/i18n/locales/{en,ko,ru,vi,zh}/chat.json`) và 7 dòng `LOST` (3 dòng bảng trong `docs/14-skills-runtime.md`, 4 dòng `maxDesc` trong `locales/{ko,ru,vi,zh}/agents.json`). Sáu path drift đều là file chúng ta sửa **sau** commit merge mà `POST_MERGE` không liệt kê — nên nếu chốt dòng 7 theo hướng "cắt cho gọn" thì cổng vẫn đỏ, còn nếu chốt theo hướng "bổ sung" thì phải thêm đúng 6 path đó. Báo cáo `phase-05-verify-features-261201-0027.md` (chạy ở `45740751`) ghi sạch, nên con số này là mới phát sinh sau commit `9ba7e9d8`.

## Câu hỏi chưa chốt

1. `POST_MERGE`: giữ 13 mục như hồ sơ (11 mục không bao giờ chạm tới, nhưng vẫn ghi lại ý định), hay cắt còn 2 mục có tác dụng rồi bổ sung 6 path đang làm cổng đỏ? Hai hướng cho tín hiệu khác nhau khi lần sync sau chạy lại script.
2. `release-fork.yaml:156`: giữ env step `COMMIT_SHA` để đồng bộ với cách `Dockerfile` nhận build-arg, hay inline `${{ github.sha }}` cho giống `dev-beta-release.yaml`? Tôi nghiêng về inline; nếu finding #14 của review được sửa bằng `build-args: COMMIT_SHA=…` thì env ở step cũng không được dùng thêm lần nào (build-args đọc thẳng `${{ github.sha }}`).
