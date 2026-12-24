# Design

## Context

见 proposal.md — Why。约束来自现有代码：

- `CreateOrMergeWord` 已实现「新增即合并 + 字段只填空 + 合并时跳过必填校验」，但其事务与参数校验耦合在一起，且字段值以 **ID** 表达；导入文件来自别的词库，只有标签可用。
- 字段创建逻辑（`CreateField`）自带名称/选项去重与位置分配，但每次都在自己的事务里提交。
- CSV 中一个单词有多条释义与多条备注，二者是笛卡尔积关系，行内无法无损表达「备注属于整个单词」。
- 测试基建是 `api_test` 包的黑盒 HTTP 测试 + `helpers_test.go` 的 `doRaw`，可直接喂 CSV 文本。

## Goals / Non-Goals

**Goals:**
- 导出文件不含任何数据库 ID，可导入到任意词库。
- 导入复用现有校验与合并语义，不新增第二套规则。
- 整批原子，错误能定位到行。

**Non-Goals:**
- 不导入到「新建词库」：导入目标始终是 URL 中的现有词库，词库创建仍走原接口。
- 不支持 `.xlsx`、Excel 原生格式；CSV 由用户自行另存。
- 不导出/导入 `createdAt`、`updatedAt` 与单词 ID，导入时间即创建时间。
- 不做增量/断点续传、不做后台异步导入（单次请求同步完成）。

## Decisions

**1. 导出/导入契约放在 `store` 包，格式解析放在 `api` 包。**
`store` 提供 `ExportDeck(ctx, deckID) (DeckExport, error)` 与 `ImportDeck(ctx, deckID, DeckImport) (ImportResult, error)`，两者只处理领域对象（字段标签 + 单词 + 标签形式的字段值）。JSON 与 CSV 的编解码、表头映射、行号计算全部在 `api` 包。理由：CSV/JSON 是传输格式，与领域规则无关；这样 `store` 的两条路径可被同一批 `api` 测试覆盖，也便于以后加第三种格式。

**2. 字段值统一用标签表达，在 store 内部解析成 ID。**
`DeckImport.Fields[].Options` 是标签列表，单词的字段值是 `{name, text?, optionLabels?}`。导入时先按「字段名小写 + 类型」对齐目标词库字段：缺失则创建（复用 `CreateField` 的校验与去重规则，但走同一事务），类型冲突直接 400。对齐后建立 字段名 → ID、选项标签 → ID 的映射，再把标签翻译成 ID 交给现有的 `validateCustomFieldValues`。理由：避免 ID 语义泄漏到文件，同时不复制一套字段校验。

**3. 把单词写入抽成事务内函数，`CreateOrMergeWord` 与导入共用。**
新增 `upsertWordTx(ctx, tx, deckID, fields, input) (wordID int64, merged bool, err error)`，把 `CreateOrMergeWord` 现有的事务体（存在性判断 → 新建 / 合并）原样移进去；`CreateOrMergeWord` 变成「开事务 + 调用 + 提交 + hydrate」。导入则在同一事务里循环调用 `upsertWordTx`。理由：合并语义是这次最容易写歪的部分，复制一份必然漂移。

**4. 导入用单个事务，错误用 `ImportError{Line, Message}` 包装。**
`store.ImportDeck` 内 `BeginTx` → 逐条 `upsertWordTx` → 失败即 `return`（`defer tx.Rollback()`）。行号由 `api` 在解析阶段塞进每条 `DeckImportWord.SourceLine`，store 在包装错误时带上它。字段补齐也在同一事务内，因此天然回滚。理由：SQLite + `MaxOpenConns(1)` 下嵌套事务不可行，只能在 store 内部自己开事务；这点与 `CreateField` 冲突——所以字段对齐需要事务内的轻量版本，而不是直接调用 `CreateField`（它会开自己的事务并死锁）。

**5. CSV 的笛卡尔积展开与续行。**
导出：一个单词的输出行数 = `max(1, len(senses)) * max(1, len(notes))`，拼写/自定义字段在每行重复。导入：拼写列为空表示「沿用上一个单词」，同一单词的多次出现被聚合为多条释义/备注，备注按出现顺序追加、重复内容按现有备注语义（不去重）。理由：这是 CSV 唯一能表达一对多的办法，且让 Excel 里手工补一行释义成为可能。

**6. CSV 表头即字段名，未知列自动建单行文本字段。**
必需列固定为 `拼写`、`词性`、`释义`，`备注` 可选（缺失视为无备注）。其余列按表头匹配目标词库字段名；匹配不上就新建 `text` 字段。理由：让用户能把任意一张词表直接导入，不必先手工建字段。

**7. 前端只加一个对话框 + 两个按钮。**
`DeckDetail` 顶部工具栏加「导入 / 导出」按钮，打开 `ImportExportDialog`（复用现有 `CenteredDialog`）。导出直接 `window.location.assign` 到导出 URL（浏览器原生下载，不占内存、不用 Blob）。导入用一个 `<input type="file">` 读成文本后 POST，或用文本框粘贴。理由：最小改动，不引入新状态到 zustand store 之外——导入成功后复用现有 `loadDecks/loadWords/loadFields` 刷新。

**8. 导出文件名。**
`<词库名>-<yyyyMMdd>.json|csv`，词库名中的路径分隔符与控制字符替换为 `_`，并用 RFC 5987 `filename*=UTF-8''...` 编码中文。理由：中文词库名很常见，直接塞进 `filename=` 会在部分浏览器乱码。

## Risks / Trade-offs

- **大词库导出内存**：JSON/CSV 都在内存里拼字符串，10 万单词量级会占几十 MB → 当前词库规模远小于此；若将来需要，改为流式写 `c.Writer`。
- **CSV 往返不无损**：多选选项标签里若本身含 `、`，往返会被拆开；空释义的单词（不可能，至少一条释义）与空备注在导出中表示为空单元格，导入时被忽略 → 文档中说明 CSV 面向编辑，备份用 JSON。
- **合并语义在导入时会让「覆盖」失效**：用户期望导入覆盖已有值时不会生效（字段只填空）。这是有意的，与现有 `CreateOrMergeWord` 一致；错误提示与前端文案需说明。
- **CSV 中拼写列为空的续行**依赖顺序，乱序排序后会错乱 → 导入前不排序，按原顺序聚合；表头校验失败与行号错误都带明确中文信息。
- **单事务 + `MaxOpenConns(1)`**：导入期间其它请求排队。属于可接受的服务端串行化，不做优化。

## Migration Plan

- 无数据库迁移；纯新增路由与前端入口，回滚即删除路由。
- 导出接口可独立上线；导入接口在导出验证通过后再启用。

## Open Questions

无。
