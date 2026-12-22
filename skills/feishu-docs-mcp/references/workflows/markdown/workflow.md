# 通过 MCP 管理云盘原生 Markdown

此处的 Markdown 是 Drive 上的普通 `.md` 文件，按原始文本读取和写入，不转换成 Docx 块。若用户希望标题、表格或 Mermaid 在飞书文档里渲染，改用 `../import/workflow.md`。

## 操作选择

| 意图 | 对应 MCP 能力 |
|---|---|
| 新建 `.md` 文件 | markdown create 类工具 |
| 读取源码或历史版本 | markdown fetch 类工具 |
| 保留 file token 并整体更新 | markdown overwrite 类工具 |
| 局部修改 | markdown patch 类工具 |
| 比较两个版本或内容 | markdown diff 类工具 |

上表是操作类型，不是可调用的真实工具名。调用前必须以连接服务的工具目录和 schema 为准。

本项目当前工具名示例为 `feishu-cli_markdown_create`、`feishu-cli_markdown_fetch`、`feishu-cli_markdown_overwrite`、`feishu-cli_markdown_patch` 和 `feishu-cli_markdown_diff`。优先用内联 `content` 创建/覆盖，避免跨机器文件路径：

```json
{"name":"plan.md","content":"# 计划\n\n待办内容","output":"json"}
```

使用 fetch 时可传 `{"file-token":"boxcn_fixture","output":"json"}`；不传 `output-path`，正文留在工具结果中。overwrite 和 patch 的目标字段同为 `file-token`，不要改成 `file_token`。参数中含 `dry-run` 时，预览不代表已经上传。

diff 当前用 `file` 指向服务端本地文件来和云端比较，不支持任意内联新文本；没有共享文件能力时，可先 fetch 后在会话中比较文本，明确未调用服务端 diff。不要发明 `content` 参数。

## 约束

- 创建前确认文件名以 `.md` 结尾；目标文件夹 token、wiki token 和 file token 不可混用。
- overwrite 会整体替换文件；patch 需要按 schema 提供匹配的上下文/变更信息。目标或覆盖范围不明确时先 fetch 或询问。
- 若输入通过本地文件路径传递，文件必须对 MCP 服务端可见。文本参数只有在 schema 明确支持时才使用。
- fetch 输出到本地时使用宿主的文件能力；若远端 MCP 只写服务端磁盘，说明取回限制。
- 对敏感文件内容只在回答必要范围内展示，不回显凭证或无关个人信息。
