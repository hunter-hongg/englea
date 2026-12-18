# 01: 工程骨架与词库首页 CRUD

**What to build:** 从零搭起 Go + Gin + SQLite 后端与 Vite + React + TS + Zustand + Tailwind 前端，并跑通完整链路：可以开发模式一键启动（Vite 代理 `/api`）与生产单二进制（前端通过 embed 嵌入、同时提供页面与 API）；首页可以按创建时间倒序查看词库、新建、重命名、删除词库（删除带确认并显示单词数），名称非空且全局唯一（忽略大小写）；中文界面与空状态提示；建立 Go `httptest` 与前端 Vitest 测试基线。

**Blocked by:** None (can start immediately)

**Status:** ready-for-agent

- [ ] 后端 Go + Gin + `modernc.org/sqlite`，启动自动建表/迁移，开启外键与 WAL；默认监听 `127.0.0.1:20808`、默认数据库 `./data/englea.db`，支持参数/环境变量配置
- [ ] 前端 Vite + React + TS + Zustand + Tailwind v4，生产构建产物可被 Go 二进制 embed 并通过单进程访问页面与 `/api`
- [ ] 一条命令同时启动前后端开发服务，Vite 将 `/api` 代理到后端
- [ ] `GET/POST/PATCH/DELETE /api/decks` 完成词库列表、创建、重命名、删除，返回 `id/name/wordCount/createdAt`，错误为统一中文 JSON
- [ ] 名称 trim 后非空，忽略大小写全局唯一；冲突返回 409；不存在返回 404
- [ ] 首页空状态、词库卡片（名称/单词数/创建时间/重命名/删除）、新建与重命名表单、删除确认弹窗
- [ ] 删除词库级联清理其数据且不影响其他词库
- [ ] 后端 HTTP 集成测试与前端 Vitest 测试建立并通过
