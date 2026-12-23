# Tasks

代码已实现，任务是把规格与实际行为对齐：能通过测试确认的，跑测试确认；没有测试覆盖的，写最小测试或人工核对后补上缺口。任何一条与规格不符，都以规格为准修正实现或按规格修正代码，两者不可兼得时停下来讨论。

## 1. 词库管理

- [x] 1.1 核对名称判重（大小写、首尾空白、重命名为自身原名）与 409 文案，验证：`cd server && go test ./internal/api -run 'TestDeckNameValidationAndRename'` 通过
- [x] 1.2 核对列表按创建时间倒序且带单词数，验证：`go test ./internal/api -run 'TestDeckListCreateAndOrdering'` 通过
- [x] 1.3 核对删除词库级联清掉单词、字段、选项与字段值，验证：`go test ./internal/api -run 'TestDeckDeleteCascadesAndIsolates'` 通过

## 2. 自定义字段

- [x] 2.1 核对六种字段类型、保留名拒绝与同词库字段名判重，验证：`go test ./internal/api -run 'TestBasicCustomFieldDefinitionsAndValidation'` 通过
- [x] 2.2 核对字段类型不可变（返回 409）以及仅改名称/必填时成功，验证：同上测试通过
- [x] 2.3 核对选项维护：缺选项 400、标签重复 409、标签互换不冲突、删除选项后单词字段值被清除，验证：`go test ./internal/api -run 'TestSelectFieldsOptionsAndCascade'` 通过
- [x] 2.4 核对排序必须完整列出每个字段恰好一次且失败时不部分更新，验证：`go test ./internal/api -run 'TestBasicCustomFieldDefinitionsAndValidation'` 通过，缺项与重复项两种 400 均已覆盖

## 3. 单词、释义与合并

- [x] 3.1 核对单词结构校验（空拼写、无释义、非法词性、同请求内重复释义、空白备注丢弃），验证：`go test ./internal/api -run 'TestCreateWordValidation|TestCreateWordWithMultipleSensesAndNotes'` 通过
- [x] 3.2 核对合并语义：释义按 `(词性, 释义)` 去重追加、备注追加且不去重、已有释义不被删除，验证：`go test ./internal/api -run 'TestDuplicateSpellingMergesOnAdd'` 通过，第二轮合已把 note3 追加到 note1,note2 之后
- [x] 3.3 核对合并时自定义字段只填空不覆盖，验证：同一测试中「已有值保持」「空字段填充」两个断言均通过
- [x] 3.4 核对必填字段校验时机：新建与编辑校验、合并跳过，验证：`go test ./internal/api -run 'TestMergeToleratesMissingRequiredFieldOnExistingWord'` 通过
- [x] 3.5 核对编辑为整体替换、改成重复拼写返回 409、编辑不存在单词返回 404，验证：`go test ./internal/api -run 'TestEditWordAndConflictRules'` 通过

## 4. 检索、分页与错误响应

- [x] 4.1 核对检索覆盖拼写、释义、备注、文本字段值、选项标签且大小写不敏感，验证：`go test ./internal/api -run 'TestWordSearchAcrossContentAndDeckIsolation'` 通过
- [x] 4.2 核对通配符转义（`_` 与 `%` 按字面匹配），验证：同一测试已含 `100%`、`%`、`_` 三个字面匹配用例并通过
- [x] 4.3 核对三种排序、默认排序、页码 < 1 与未知排序键的错误文案，验证：`go test ./internal/api -run 'TestWordSorting|TestWordPagination'` 通过
- [x] 4.4 核对非法 JSON 返回 400「请求格式无效」、非法路径 ID 返回 400「无效的 ID」，验证：新增 `server/internal/api/errors_test.go` 的 `TestMalformedRequestBodiesAreRejected` 与 `TestInvalidPathIDsAreRejected` 通过；内部错误不泄露细节由 `writeError` 统一处理，仅记录日志
- [x] 4.5 核对固定页大小 50 在前后端一致，验证：`server/internal/store/store.go` 的 `pageSize` 与 `web/src/constants.ts` 的 `PAGE_SIZE` 均为 50

## 5. 静态页面服务与整体验证

- [x] 5.1 核对 SPA 回退、未知 `/api/*` 返回 JSON 404、前端未构建时返回 503，验证：新增 `server/internal/api/static_test.go` 的 `TestSPAFallbackServesIndex` 与 `TestMissingFrontendBuildReports503` 通过
- [x] 5.2 端到端跑一次主流程（建词库 → 加字段 → 加单词 → 重复录入触发合并 → 检索），验证：`cd server && go test ./...` 与 `cd web && pnpm test` 均通过（后者 23 个用例）

## Workflow follow-up

- 所有任务完成后归档本变更，规格进入 `openspec/specs/vocabulary-management/`。
- 归档后确认「备注去重」「合并时校验必填」若需要调整，应各自作为独立变更提出，不混入基线。
