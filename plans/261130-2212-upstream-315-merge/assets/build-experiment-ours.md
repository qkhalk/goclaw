# Thí nghiệm build: resolve theo hướng "giữ fork" (-X ours)

Chạy ngày 30/11/2026 trong bản clone tạm `C:/Users/ankha/AppData/Local/Temp/merge-real`
(không đụng repo của người dùng). Mục đích: xem sau khi resolve 44 file xung đột theo
một hướng cơ học, toàn bộ cây có compile được không.

Cách làm: `git merge -X ours sim-theirs2` (xung đột lấy phía fork), rồi
`go build -gcflags=all=-e ./...` để không bị cắt ở 10 lỗi/package.

## Kết quả từng vòng

| Vòng | Thay đổi thêm vào | Lỗi còn lại | Package lỗi | Symbol thiếu |
|---|---|---|---|---|
| 0 | không | 16 dòng | 2 | `ProvidersConfig.APIRoute`, `ProvidersConfig.Requesty`, `i18n.MsgContextBudgetExceeded` |
| 1 | 2 field + 1 hằng i18n | 1 | 1 | `SubagentTaskStore.ListDelegationsByChat` |
| 2 | 1 method vào interface | 3 | 1 | `i18n`, `store` chưa import trong `think_stage.go` |
| 3 | 2 import | 9 | 1 (`internal/agent`) | `RunResult.StopReason` (8 lỗi), `firstWord` (1 lỗi), `traceErr` unused |

## Kết luận

1. **Bề mặt lỗi hẹp**: mọi lỗi nằm ở 44 file xung đột hoặc ở chỗ code tham chiếu symbol
   được khai báo trong chính 44 file đó. Không có lỗi nào phát sinh từ 141 file auto-merge
   thuần hoặc từ `go.mod` (không đổi giữa beta.200 và beta.250).

2. **Chọn một bên là sai về nguyên tắc, không chỉ thiếu sót**: `-X ours` vẫn áp thay đổi
   của upstream ở các vùng không xung đột trong cùng file, nên sinh ra file lai. Ví dụ
   `internal/agent/skill_slash_command_matching.go`: upstream đã đổi `firstWord` thành
   `cutFirstField`, phần thân file lấy từ upstream, nhưng một call site của fork còn lại
   gọi `firstWord(raw)` → undefined. Đây là bằng chứng compile được của việc "giữ fork"
   vẫn làm mất code fork.

3. **Không hội tụ sau 4 vòng, 15 symbol**: mỗi vòng chỉ lộ ra lớp tiếp theo. Đúng như
   phase 3 quy định: phải merge từng hunk và đọc commit upstream của từng file, không
   được chọn bên.

4. **Chưa kiểm**: hành vi runtime và test. Cây chưa compile xong nên chưa chạy được test.
