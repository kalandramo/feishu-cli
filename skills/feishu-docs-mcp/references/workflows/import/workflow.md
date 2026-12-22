# 通过 MCP 将 Markdown 导入飞书 Docx

用户要把 Markdown 转成飞书可协作、可排版的 Docx 时使用本工作流。若要把 `.md` 源码原样存进云盘，改用 `../markdown/workflow.md`。

导入前先读同目录的 `references/doc-guide.md`；内容含 Mermaid 时再读 `references/mermaid-spec.md`。

## 当前 MCP 导入限制

本项目导出的 `feishu-cli_doc_import` schema 当前缺少 Markdown 源文件位置参数，也没有内联源文本字段，且 `additionalProperties` 为 `false`。即使服务端已经有文件，也不能自行添加 `file`、`markdown_file`、`args` 或其他未声明键；不能把创建/上传普通文件的工具当成 Docx 图表导入工具。

先核对连接服务的实际 schema 是否已经补齐输入。若仍缺少所需参数：

- 普通 Markdown 正文可用 `feishu-cli_doc_create` 创建文档，再用 `feishu-cli_doc_content-update` 的内联 `markdown` 写入，详见 `../write/workflow.md`。仅在不改变用户要求的排版与图表能力时选择此方案。
- 用户明确要求完整导入管线（如本地图片、自定义列宽、图表转画板）时，说明缺少的输入能力并停止该操作，不能承诺内联更新与完整导入等价。
- 若服务端更新后确实提供源文件参数，再按下述流程执行；本 Skill 不通过安装本机 CLI 绕过限制。

## 准备内容

- 确认新文档标题或目标文档 token。向已有文档导入通常是追加，不是替换；要改正文则走 `../write/workflow.md`。
- 检查 Markdown 是 UTF-8，且没有意外的 U+FFFD 替换字符；检查表格、图表、Callout 和图片链接。
- 本地相对图片路径相对于源 Markdown 文件解析，且源文件与图片必须能被 MCP 服务进程访问。网络图片也要确认工具支持和服务端可访问性。
- 先查看 MCP 工具 schema。若工具只接受服务端文件路径，不要把 Agent 本地路径当成可见路径；使用 schema 明确支持的 inline 内容或资源方式。没有可用输入方式时，告知用户需要把文件放到 MCP 服务可访问的位置。

## 导入与交付

1. 使用匹配的 Markdown 导入工具，按 schema 传入标题、目标文档和图片选项。
2. 检查工具结果中的文档 token、链接、导入统计和失败项。若 Mermaid 处理失败并降级成代码块，明确说明。
3. 返回实际创建/追加的文档链接和需要关注的部分。不把导入已有文档描述为内容替换。

## 兼容性摘要

- 源文件入口可用时，Mermaid/PlantUML/SVG 代码块可经服务端导入流程转成画板。不要把该能力等同于所有正文更新工具都支持；Mermaid 限制见 `references/mermaid-spec.md`。
- Callout 只使用 `NOTE`、`WARNING`、`TIP`、`CAUTION`、`IMPORTANT`、`SUCCESS`。
- 大表格行数超过 9 时由服务端追加到同一表格块；列数超过 9 时会拆分并保留首列用于识别。
- 块级 `$$...$$` 公式可能降级为行内公式。
