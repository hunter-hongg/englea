# Tasks

## 1. 抽出事务内单词写入

- [x] 1.1 在 `server/internal/store/words.go` 抽出 `upsertWordTx(ctx, tx, deckID, fields, normalized, values) (wordID int64, merged bool, err error)`，把 `CreateOrMergeWord` 现有事务体原样移入，`CreateOrMergeWord` 只保留开事务、调用、提交、hydrate；验证 `cd server && go test ./...` 全绿（现有 merge_test.go / words_test.go 不变仍通过）

## 2. 导出

- [x] 2.1 在 `server/internal/store/export.go` 实现 `ExportDeck(ctx, deckID) (DeckExport, error)`：词库不存在返回 404；字段含 `name/type/required/options(标签)/position`，单词含 `spelling/senses/notes/customFieldValues(按字段名+标签)`；验证新增 `server/internal/store` 或 `api` 测试覆盖含字段/空词库/不存在词库三种情况

- [x] 2.2 在 `server/internal/api` 新增 `GET /api/decks/:deckId/export`：`format` 缺省为 `json`，支持 `json|csv`，其它值 400「导出格式无效」；响应带 `Content-Disposition: attachment; filename*=UTF-8''<词库名>-<yyyyMMdd>.<ext>`；验证 `export_test.go` 断言 Content-Type、文件名与格式错误

- [x] 2.3 实现 CSV 导出：列顺序 `拼写,词性,释义,备注,<字段名...>`，一个单词展开为 `max(1,释义数) × max(1,备注数)` 行，多选标签以 `、` 连接，使用 `encoding/csv` 保证转义；验证测试覆盖多释义×多备注展开行数与逗号/引号往返解析

## 3. 导入

- [x] 3.1 定义 `DeckImport{Fields []DeckImportField, Words []DeckImportWord}` 与 `ImportResult{Created, Merged int}`，`DeckImportWord` 带 `SourceLine int`；验证类型可被 JSON 编解码并有 `json` tag 的编译期检查测试

- [x] 3.2 在 `server/internal/store/import.go` 实现事务内字段对齐：按字段名小写 + 类型匹配目标词库字段，缺失则在同一事务内创建（含选项，按标签小写判重），类型冲突返回 400「字段“X”类型不一致」；验证测试覆盖补齐字段与选项、复用已有字段、类型冲突三种情况

- [x] 3.3 实现 `ImportDeck(ctx, deckID, input) (ImportResult, error)`：单事务内循环调用 `upsertWordTx`，把标签形式的字段值翻译成 ID 后走 `validateCustomFieldValues`；任一条失败即回滚并返回 `ImportError{Line, Message}`；验证测试覆盖成功统计（新建/合并数）、第 N 条失败后词库单词数与字段定义均未变化

- [x] 3.4 在 `server/internal/api` 新增 `POST /api/decks/:deckId/import`：请求体 `{format, content}`，`format` 为 `json|csv` 否则 400「导入格式无效」，空内容 400「文件为空」；JSON 直接解码，CSV 解析表头与续行规则后组装 `DeckImport`；验证 `import_test.go` 覆盖两种格式的端到端导入、缺少必需列 400、未知列自动建文本字段

## 4. 前端

- [x] 4.1 `web/src/api.ts` 增加 `exportDeckUrl(deckId, format)` 与 `importDeck(deckId, format, content)`，`web/src/types.ts` 增加 `DeckExport`/`ImportResult` 类型；验证 `web/src/api.test.ts` 覆盖导入请求体与导出 URL

- [x] 4.2 `web/src/store.ts` 增加 `importDeck(format, content)`：成功后刷新 `loadDecks/loadFields/loadWords` 并 toast「导入完成：新建 X，合并 Y」；验证 `web/src/store.test.ts` 覆盖成功刷新与失败不改状态

- [x] 4.3 新增 `web/src/components/ImportExportDialog.tsx`（复用 `CenteredDialog`），在 `DeckDetail` 工具栏加「导入导出」按钮；导出按钮跳转导出 URL，导入支持选文件与粘贴文本，展示统计结果与错误；验证 `pnpm --dir web typecheck`（或 `pnpm --dir web build`）与 `pnpm --dir web test` 通过

## 5. 集成验证

- [x] 5.1 `make test` 全绿，并手工用 `make dev` 导出 JSON → 导入到另一个词库，确认单词数、字段与选项与导出前一致
