# Đơn giản hoá — web UI + i18n (merge upstream v3.15.0-beta.250)

Phạm vi nhóm: `ui/web/src/__tests__/i18n-locale-key-parity.test.ts`, `ui/web/src/i18n/parity-baseline.json`, và phần đã sửa của 15 file `locales/{en,vi,zh,ko,ru}/{nodes,chat,agents}.json`. Kết luận: ratchet web còn 4 chỗ cắt được (đều nằm trong file test), baseline **không có mục thừa** (đã tính lại độc lập, khớp 100% với 1204 mục đã commit), các khoá dịch mới đều đang được code dùng. Ngoài phần đơn giản hoá, tôi tìm thấy một lỗ hổng i18n thật (`providers.json` thiếu nhãn `max`) — ghi ở mục câu hỏi chưa chốt, không phải đề xuất đơn giản hoá.

## Bảng đề xuất

| # | File:line | Đơn giản hoá | Lý do hành vi không đổi | Mức |
|---|---|---|---|---|
| 1 | `ui/web/src/__tests__/i18n-locale-key-parity.test.ts:26,74` | Bỏ `"en"` khỏi `LOCALES` và xoá dòng `if (locale === REFERENCE_LOCALE) continue;` (nhánh này không còn chạm tới được) | Vòng lặp dành cho `en` chỉ so `en` với chính nó nên `missing` luôn rỗng và `gaps.en` không bao giờ được tạo; guard chỉ tồn tại để bỏ qua đúng vòng đó. Đã dựng lại bằng script: JSON của bản đề xuất trùng byte với baseline đang commit. | nên làm |
| 2 | `...i18n-locale-key-parity.test.ts:71-79` | Dựng bộ khoá tham chiếu của `en` một lần trước vòng lặp locale (mảng `[namespace, Set]`), thay vì đọc và parse lại từng file `en` cho mỗi locale | Cùng danh sách namespace (đã `.sort()`), cùng thứ tự, cùng nội dung Set ⇒ `gaps` giống hệt. Hiện mỗi file `en/*.json` bị đọc 4 lần (132 lần đọc thừa). Số dòng xấp xỉ như cũ, đây là bỏ việc lặp chứ không phải cắt dòng. | nên làm |
| 3 | `...i18n-locale-key-parity.test.ts:112,129` | Tách biểu thức format `"<locale>/<ns>: k1, …, (N total)"` thành một helper dùng cho cả hai test | Chuỗi sinh ra giống hệt từng ký tự (đã so trên mảng 10 khoá); hai test vẫn giữ thông điệp lỗi riêng của mình. | nên làm |
| 4 | `...i18n-locale-key-parity.test.ts:98` | Bỏ `expect(true).toBe(true)` trong nhánh `UPDATE_I18N_BASELINE=1` | `it()` không cần assertion để pass; `writeFileSync` vẫn là tác dụng duy nhất của test này. Eslint của `ui/web` (`eslint.config.js`) chỉ bật `js.configs.recommended` + `typescript-eslint`, không có rule nào buộc test phải có `expect`. | nên làm |

Lưu ý cho dòng 1: nếu chốt làm finding #4 của `plans/reports/review-261201-0027-web-i18n.md` (suy ra danh sách locale từ `readdirSync`), `en` sẽ nằm lại trong danh sách và dòng 74 lại cần — khi đó bỏ dòng 1 khỏi báo cáo này. Hai hướng loại trừ nhau, nên chọn một.

## Đoạn thay thế

Dòng 1 — `LOCALES` (dòng 26) và guard (dòng 74):

```ts
const LOCALES = ["vi", "zh", "ko", "ru"];
```

Dòng 2 — thay dòng 71-79 (`namespaceList` + khối `const reference` bên trong vòng lặp):

```ts
  const references = namespaces(REFERENCE_LOCALE).map(
    (namespace): [string, Set<string>] => [
      namespace,
      new Set(collectLeafPaths(readJson(resolve(LOCALES_DIR, REFERENCE_LOCALE, namespace)))),
    ],
  );

  for (const locale of LOCALES) {
    const perNamespace: Record<string, string[]> = {};
    for (const [namespace, reference] of references) {
```

Kiểu tuple có khai báo tường minh là bắt buộc: nếu để TypeScript tự suy, `.map()` trả `(string | Set<string>)[][]` và không destructure ra `Set` được. Đã kiểm bằng `tsc --noEmit --strict` (xem mục kiểm chứng).

Dòng 3 — helper, đặt cạnh `loadBaseline()`, và hai chỗ gọi:

```ts
function summarize(locale: string, namespace: string, keys: string[]): string {
  const listed = keys.slice(0, 8).join(", ");
  return `${locale}/${namespace}: ${listed}${keys.length > 8 ? `, ... (${keys.length} total)` : ""}`;
}
```

```ts
          regressions.push(summarize(locale, namespace, fresh));
          ...
          stale.push(summarize(locale, namespace, fixed));
```

Dòng 4 — chỉ xoá một dòng, hàm còn lại:

```ts
    it("regenerates the baseline", () => {
      writeFileSync(BASELINE_PATH, `${JSON.stringify(gaps, null, 2)}\n`, "utf-8");
    });
```

## Đã cân nhắc và giữ nguyên

- **Gộp hai test thành một** (`:105` và `:122`): gộp được về mặt kỹ thuật, vì hai chiều cộng lại đúng bằng phép so `gaps` với `baseline`, nhưng mỗi chiều đang mang một thông điệp hành động khác nhau ("dịch khoá này" so với "chạy lại baseline để bỏ mục cũ"). Nếu thay bằng `expect(gaps).toEqual(baseline)` thì lúc hỏng, vitest in diff của object 1204 mục thay vì 8 khoá đầu kèm tổng số. Giữ hai test, chỉ chia sẻ phần format (dòng 3 ở trên).
- **Test chiều thứ hai không phải kiểm tra thừa**: nếu bỏ nó, một mục baseline đã dịch xong vẫn nằm lại và lần sau khoá đó biến mất khỏi locale thì ratchet im lặng cho qua. Thiếu chiều này thì chiều thứ nhất vẫn chạy, nhưng lưới sẽ lỏng dần sau mỗi lần dịch.
- **`WHOLE_NAMESPACE` / `"*"` còn sống**: 3 mục `["*"]` cho `ko/{hooks,webhooks,workstations}.json` (ko chỉ có 41/44 file namespace). Không phải code chết.
- **`getByPath`**: không tồn tại trong file mới. Nó chỉ có ở `ui/web/src/__tests__/i18n-tts-key-parity.test.ts:49-56` (file có từ trước merge) và đang được `assertKeyParity` dùng thật, nên không có gì để dọn ở đây.
- **Baseline không có mục thừa**: tính lại độc lập từ 5 thư mục locale rồi so với file đã commit — bằng nhau tuyệt đối (vi 33, zh 34, ko 1020, ru 117; tổng 1204). Không có mục trùng, không mục rỗng, danh sách đã sort, mỗi namespace chỉ có `["*"]` hoặc danh sách khoá (không lẫn), và file trùng byte với output của chế độ `UPDATE_I18N_BASELINE=1`.
- **Không thay baseline bằng "số khoá thiếu mỗi namespace"** (sẽ còn ~40 dòng thay vì 1314): mất khả năng nêu tên khoá khi hỏng, và bỏ lọt đúng kiểu lỗi merge tay — dịch 1 khoá, làm rơi 1 khoá khác, số đếm không đổi nên test vẫn xanh.
- **`collectLeafPaths` trùng với bản trong `i18n-tts-key-parity.test.ts:33-46`** (12 dòng, logic y hệt): đây đúng là "hai bản parse cùng một thứ", nhưng file kia có từ trước merge (không do chúng ta viết), tách helper dùng chung sẽ phải sửa nó. Giữ bản sao; nếu sau này chạm file TTS thì mới gom vào `src/__tests__/helpers/`.
- **`loadBaseline()` và `namespaces()` chỉ dùng một chỗ**: giữ. `loadBaseline` đang giữ chỗ duy nhất có cast kiểu `Record<string, Record<string, string[]>>`, `namespaces()` giữ tên khái niệm; inline cả hai làm `computeGaps` dày hơn mà không bớt gì đáng kể.
- **8 giá trị `"max": "Max"` ở vi/zh/ko/ru** (`chat.json:170`, `agents.json` vùng `thinking`): trùng en từng byte. Bỏ đi thì i18n vẫn fallback về en và người dùng thấy đúng "Max" (không đổi một pixel), nhưng ratchet sẽ phải thêm 8 mục "đã biết thiếu" vào baseline — đổi một dòng dữ liệu lành lấy 8 dòng nợ. Giữ.
- **10 khoá `confirmPermanent.confirmLabel` / `confirmExpiring.confirmLabel`** (`*/nodes.json:80,85`) trùng `makePermanent` / `makeExpiring` cùng file: đúng quy ước sẵn có của `nodes.json` (`confirmDeny.confirmLabel` = `deny`, `confirmRevoke.*.confirmLabel` = `revoke`), và muốn bỏ thì phải sửa `ui/web/src/pages/nodes/nodes-page.tsx:384` — file ngoài nhóm này. Giữ.
- **Con số "30 ngày" lặp 10 chỗ** (`confirmApprove.permanent` và `confirmExpiring.description` × 5 locale) trong khi TTL nằm ở `internal/store/pg/pairing.go:20` và `internal/store/sqlitestore/pairing.go:24`: đây là điểm trôi thật, nhưng thay bằng placeholder đòi gateway truyền TTL xuống UI — thêm máy móc chứ không bớt. Ghi lại để người sau biết là cố ý.
- **Comment trong test**: dòng 28 (ý nghĩa `"*"`), dòng 60, dòng 63-64 ("let it throw so the run fails loudly") đều giải thích chỗ *không* có code (không try/catch, không fallback), không lặp lại code. Giữ cả ba.
- **Finding #3 của review** trích `catch { return [WHOLE_NAMESPACE] }`; bản ở HEAD (dòng 59-62) đã dùng `existsSync` nên lỗi parse vẫn ném ra và nhánh `catch` mà review mô tả không còn tồn tại. Không có gì để dọn thêm ở chỗ này.

## Cách kiểm chứng

- `./node_modules/.bin/vitest run src/__tests__/i18n-locale-key-parity.test.ts` → 2 passed (trạng thái hiện tại).
- Script Node dựng lại nguyên văn `computeGaps` theo bản đề xuất (bỏ `en` khỏi danh sách, dựng `references` một lần) và so với bản hiện tại: `identical gaps: true`, `baseline matches proposed: true` (trùng byte với `src/i18n/parity-baseline.json`).
- Script Python đọc 5 thư mục locale, tính gap độc lập: `equal: True` với baseline; kiểm thêm sort/trùng/rỗng/`"*"` — 0 vấn đề.
- `tsc --noEmit --strict --ignoreConfig` trên đoạn `references` có khai báo tuple → exit 0.
- Không chạy `pnpm lint` / `tsc -b` toàn cục: ràng buộc chỉ đọc nên tôi không sửa file để kiểm, và hai lệnh đó không phát hiện được gì thêm cho 4 đề xuất này.

## Câu hỏi chưa chốt

1. `ui/web/src/i18n/locales/*/providers.json` không có `reasoning.max` / `reasoning.maxDesc` ở cả 5 locale (object `reasoning` chỉ tới `xhigh` + `xhighDesc`, `en/providers.json:327`), trong khi `ADVANCED_REASONING_LEVELS` đã thêm `"max"` (`ui/web/src/pages/providers/provider-detail/provider-overview-helpers.ts:19`) và `provider-reasoning-section.tsx:137,168` render khoá `reasoning.<effort>` / `reasoning.<effort>Desc`. Ở màn Provider, dòng "max" trong dropdown sẽ hiện nguyên chuỗi `reasoning.max` và `reasoning.maxDesc`. Ratchet web không bắt được vì `en` cũng thiếu khoá. Việc này có nằm trong phạm vi đợt này không (10 khoá, hoặc 2 khoá cho `en` kèm 8 mục baseline)?
2. Đề xuất 1 và finding #4 của review loại trừ nhau (xem ghi chú dưới bảng) — cần chốt giữ danh sách locale cố định hay suy ra từ thư mục trước khi sửa.
