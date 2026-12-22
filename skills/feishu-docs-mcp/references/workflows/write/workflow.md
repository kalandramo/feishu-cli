# 通过 MCP 创建或编辑 Docx

本工作流只处理飞书 Docx 正文。Markdown 转 Docx 走 `../import/workflow.md`；读取和导出走对应工作流；评论、权限和动态组件不在此范围。

## 写入前

1. 从用户请求确定文档目标、变更范围和结果形式。若给出 URL，解析并核对 Docx token；不确定目标时先用读取工具确认，仍有歧义再询问。
2. 编辑已有文档时读取当前文档或目标章节，确认现状和准确插入位置。用户未授权覆盖或删除时，不扩大为整篇覆盖。
3. 按工具 schema 选择最高层且范围最小的写入能力。若 schema 提供 dry-run 或 revision/version 参数，可先预览并使用版本保护；没有就不要声称已预览。

## 操作选择

| 意图 | 选择方式 |
|---|---|
| 新建文档 | 优先使用 Docx 创建工具（如 `feishu-cli_doc_create`）；若未暴露，则使用 Wiki 节点创建工具（如 `feishu-cli_wiki_create`）在既有知识空间创建 `docx` 节点。标题取用户给定值；成功后从工具结果取文档 token/链接。不得先创建应用或 Wiki 空间 |
| 末尾新增 | 使用明确的追加能力 |
| 替换或插入章节 | 使用按标题/块范围的局部更新能力，并核对选中范围 |
| 完全重写 | 只在用户明确要求覆盖整篇时使用 overwrite 类能力 |
| 低层块 JSON 操作 | 仅在用户明确要求精确块操作且 schema 支持时使用；普通内容优先 Markdown 更新能力 |

`doc import` 把 Markdown 内容导入为新文档或追加块，不等于原位替换已有文档。编辑已有文档时不要用导入操作冒充更新。

## 内联 Markdown 写入

当前工具名示例为 `feishu-cli_doc_create` 和 `feishu-cli_doc_content-update`。Docx 创建工具可用时，先传 `{"title":"文档标题","output":"json"}`，从成功结果提取真实 `document_id`，再通过内容更新工具写入。

若服务端未暴露 `doc_create` 但暴露 `wiki_create`，它可在已有知识空间中创建文档节点，不会创建空间。传 `title`、`obj-type: "docx"` 和 `output: "json"`；`space-id` 只有在工具 schema 要求时才传。若需要选择目标空间，使用已配置的固定空间，或查看现有空间；存在多个且用户未指定时再询问。成功后从结果取文档对象 token，再用内容更新工具写入正文。不要把“创建空文档成功”当作“正文已写入”。

“创建文档”只指创建 Docx 并写入正文。不要因用户没有指定知识库或空间，就改为创建应用或 Wiki 空间；不要调用 `apps create`、`wiki space-create` 或权限管理工具。用户明确要求这些独立操作时，才切换到对应能力。

章节替换的参数示例（`doxcn_fixture` 仅为示例，不可直接执行）：

```json
{
  "document_id": "doxcn_fixture",
  "mode": "replace_range",
  "selection-by-title": "## 风险",
  "markdown": "## 风险\n\n更新后的正文",
  "output": "json"
}
```

`mode` 可为 `append`、`overwrite`、`replace_range`、`replace_all`、`insert_before`、`insert_after`、`delete_range`。局部操作必须给选择器，优先用准确标题，避免模糊标题同时命中父子章节。`revision-id` 可用时填回读到的版本以保护并发修改。

虽然当前 schema 列出了 `upload-images` 和 `table-column-width`，`content-update` 的实现拒绝启用本地图片上传和自定义列宽。不要给该工具传 `upload-images: true`、非 `auto` 列宽或列宽注释；使用网络图片 URL，并检查正文中无本地图片路径。

## 图片、表格和权限

- 本地图片和附件只有在 MCP 服务能访问文件、且所选工具 schema 支持上传时才能使用。否则使用可访问的网络图片，或说明限制。
- Markdown 表格行数较多时服务端可能分批追加到同一个表格；列数超过 9 时会拆成多组。需自定义列宽时读取 `../import/references/doc-guide.md`。
- 文档授权、评论和所有权转移使用宿主已连接且用户已授权的对应 MCP 工具。MCP 不暴露本机 config 命令，不要假设能读取 `owner_email` 或 `transfer_ownership`；不要拿示例邮箱当收件人。没有接收人信息时返回创建结果并说明访问权限尚未验证。

## 完成核对

写入后以 MCP 工具返回结果为准。若有读取工具且变更可能影响结构或内容完整性，回读目标范围核验。创建成功后返回实际链接；工具未返回链接时只提供实际 token，不拼造租户 URL。
