# Proposal

## Why

目前词库数据只能靠逐条手工录入，既无法备份，也无法在词库之间或实例之间迁移。用户在 Excel / 其它背单词工具里已有的词表没有任何入口进入 Englea。

## What Changes

- 新增词库导出：`GET /api/decks/:deckId/export?format=json|csv`，以附件形式下载。
  - JSON：无损备份，含词库名、字段定义（类型、必填、选项）与全部单词。
  - CSV：面向表格编辑，每行一条释义，自定义字段按字段名成列。
- 新增词库导入：`POST /api/decks/:deckId/import`，提交 `{format, content}`，导入到路径指定词库。
  - 复用现有「新增即合并」语义：拼写已存在则追加释义/备注、自定义字段只填空。
  - JSON 导入会按文件中的字段定义补齐目标词库缺失的字段与选项。
  - 整批单事务：任一行/任一条不合法则全部回滚，并返回出错行号。
- 前端词库详情页新增「导入导出」入口，支持导出 JSON/CSV 下载与粘贴/选择文件导入，完成后提示新建与合并数量。
- 修改 `vocabulary-management` 的分页与排序能力边界之外不涉及：现有 CRUD、合并、必填校验语义保持不变。

## Capabilities

### New Capabilities
- `data-portability`: 词库数据的导出与批量导入，包含两种格式的数据契约、导入的合并语义、整批原子性与错误定位。

### Modified Capabilities
<!-- 无：现有词库 CRUD、合并、必填校验、分页检索的行为不变 -->

## Impact

- 后端：`server/internal/store` 新增导出/导入逻辑并抽出可复用的事务内单词写入函数；`server/internal/api` 新增两个路由。
- 前端：`web/src/api.ts`、`web/src/store.ts`、`web/src/components/DeckDetail.tsx` 及新增导入导出对话框组件。
- 无新增依赖（CSV 使用标准库 `encoding/csv`）；无数据库结构变更。
