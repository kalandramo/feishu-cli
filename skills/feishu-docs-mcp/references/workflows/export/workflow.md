# 通过 MCP 导出飞书内容

读取内容后导出为 Markdown 或其他文件格式。按来源调用 `feishu-cli_doc_export`、`feishu-cli_wiki_export`、`feishu-cli_sheet_export` 或 `feishu-cli_doc_export-file`。

## 路由

| 来源 | 操作 |
|---|---|
| 普通 Docx | 文档 Markdown 导出；读取和分析可改走 `../read/workflow.md` |
| Wiki 节点 | 先核对节点元信息和对象类型，再导出该节点内容 |
| Sheet | 按用户指定格式和工作表范围导出 |
| PDF、Word、Excel 文件 | 使用服务端实际提供的文件导出工具；按结果确认文件取回方式 |

## 当前输出方式

`feishu-cli_doc_export` 的 `document_id_url` 接收文档 ID 或 URL。不传 `output` 时 Markdown 输出到标准输出，MCP 将其作为工具结果返回，适合阅读和在客户端保存。这里的 `output` 是服务端文件路径，不是输出格式。

`feishu-cli_wiki_export` 默认写服务端临时文件，`feishu-cli_sheet_export` 默认写服务端文件；没有客户端取回能力时，优先解析 Wiki 节点后用 Docx 读取，或用 Sheet 的单元格读取工具。文件导出 `feishu-cli_doc_export-file` 接收 `doc_token` 和 `type`，生成的 PDF/Word/Excel 仍保存在服务端，不会自动传回客户端。

本项目不会因工具返回了服务端路径就自动提供下载链接、MCP resource 或 base64 内容。宿主若额外提供文件传输功能，核对后再用；否则只报告服务端文件生成结果和取回限制。

## 执行

1. 用户给 URL 时区分 `/docx/`、`/wiki/` 和 `/sheets/`；确认 token 类型，不互换。
2. 明确导出格式、范围及图片/附件需求。用户没有要求落盘时，在会话返回内容即可。
3. 导出到本地路径时，MCP 返回内容或资源后使用宿主可用的文件能力写入并检查文件存在和大小。若 MCP 工具只支持 MCP 服务端本地输出路径，先确认该路径对用户可取回；不能确认时不要声称已保存到 Agent 工作区。
4. 导出图片或附件时检查每个资源的返回状态和文件名；部分失败应列出，不把缺失资源静默略过。

## 格式保真

- Docx/wiki 导出 Markdown 可能将复杂块、嵌入表格或媒体转成简化结构；需要原始块数据时使用支持块列表/JSON 的读取工具。
- Sheet Markdown 导出可能丢失单元格内容或格式。需要高保真时优先导出 XLSX，并核对工具结果是否提供可下载文件。
- `download-images` 等可选字段只用于文档导出；不要把文档导出的字段套到 Sheet 工具。
