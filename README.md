# 政府公告爬虫 + 小红书发布（占位）

- 爬取：支持 RSS 和 HTML 列表（可配置 CSS 选择器）
- 去重：BoltDB 基于内容哈希
- 调度：robfig/cron 定时任务
- 发布：控制台 / Webhook / 小红书占位（需要官方 API 才能真正发）

## 运行

```bash
cd /workspace
go mod tidy
go run ./cmd/app
```

配置文件：`config/config.json`，可通过环境变量 `CONFIG_PATH` 指定其它路径。

## 配置说明

- `targets[]` 支持两类：
  - `rss`: `url` 指向 RSS 地址
  - `html`: 通过 `html.item_selector`、`link_selector`、`title_selector`、`time_selector`、`time_layout`、`content_selector`、`absolute_link_base`、`fetch_item_content` 控制解析
- `publishers`：
  - `console.enabled`: 是否打印到控制台
  - `webhook`: 设置 `enabled=true` 和 `url` 即可推送到自定义 HTTP 接口
  - `xhs`: 仅占位。需要申请官方小红书开放平台 API，填入 `app_key`、`access_token` 后在 `internal/publisher/interface.go` 中实现真实发布逻辑

## 小红书发布实现提示

- 官方开放平台文档：申请企业主体并获取发布权限
- 常见实现：
  - 服务端直连开放平台 API（推荐）
  - 或使用云端浏览器自动化（不推荐，脆弱且可能违反平台条款）
- 本项目已提供 `NoteTemplate` 模板能力用于生成发布内容
