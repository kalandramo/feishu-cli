# feishu-cli 项目指南

本文件只放跨任务、必须持续遵守的项目约束。完整命令清单和易变功能说明以 `README.md`、源码及 `skills/` 下对应工作流为准；不要在这里复制整份产品文档。

## 项目与技术栈

`feishu-cli` 是飞书开放平台 CLI，核心能力是 Markdown 与飞书文档双向转换。项目使用 Go、Cobra、飞书官方 Go SDK、Viper 和 Goldmark。主要目录：`cmd/` 命令、`internal/auth` 认证、`internal/client` API 封装、`internal/converter` 转换器、`skills/` Agent 工作流。

## 开发与验证

- 常用检查：`gofmt -l cmd internal`、`go test ./...`、`go vet ./...`。发布清单还需 `make check-skills`。
- **实物验证**：改动后先 `go build -o feishu-cli .`，再用新二进制实跑受影响命令。读操作按条件真实调用；写操作优先 `--dry-run`，必要时在测试资源验证。单测、静态检查不能替代命令实跑。文档或 Skill 描述 CLI 行为时也要以新二进制实跑为准。
- README、Skill 中新增或修改的可执行示例须逐条验证。修改可视化色板时，从仓库根运行 `node skills/feishu-cli-visual/references/workflows/dataviz/scripts/validate_palette.js` 和 `node skills/feishu-cli-visual/references/workflows/dataviz/scripts/check_docs.js`。
- 修改 `skills/`、CLI 命令或源码中的 Skill 路径后运行 `make check-skills`。
- 报告完成时附验证命令及结果；不要宣称未验证的行为已完成。
- 提交信息遵循 Conventional Commits。代码错误和命令帮助使用简体中文；关键逻辑注释使用中文。

## 实现约束

- 使用 `internal/client/helpers.go` 的 `StringVal`、`BoolVal`、`IntVal` 等指针辅助函数。API 错误码分支使用 `client.HasAPICode(err, code)`，禁止对错误字符串做数字子串匹配。
- 命令组未知子命令由 `cmd/command_guard.go` 统一处理；新增命令组无需另写守卫，不要给纯分组命令手写 `RunE`。
- 读消息请求统一启用 `with_sender_name=true`；发送者解析遵循 `internal/client/sender_names.go` 的注册表和 `ResolveSenderNames` 流程。
- 未封装的飞书 API 优先查 `feishu-cli schema` 并用 `feishu-cli api` 透传，不要另写 curl。
- SDK/API 细节容易变化，先查当前源码和官方接口调用，不要依赖本文件中的旧版本数字或复制的命令清单。

## 隐私

- 开源代码、文档、Skill 中不得出现真实个人邮箱、密码、Token 或密钥。示例邮箱用 `user@example.com`，凭证用 `cli_xxx`、`u-xxx` 等占位符。
- 禁止内部邮箱域名（如 `@bytedance.com`、`@lark.com`）和带企业前缀的飞书域名；通用示例使用 `feishu.cn`。不得提交含凭证的 `.env`、`config.yaml` 等文件。修改前后检查隐私内容。

## 配置与身份速记

- Profile/用户 Token 选择：`--profile` > `FEISHU_PROFILE` > active-profile 指针 > 旧布局。App 凭证：命令行 flag > 环境变量 > 选中 profile 的 `config.yaml`。配置详见 README。
- Token 分为 User 优先并可回退 Bot、默认 Bot、必须 User、显式 `--as bot|user|auto` 四类。身份敏感或破坏性操作须遵循对应命令实现；`auto` 对已配置但不可用的 User Token 应 fail-closed，避免静默换身份。`--as bot` 强制 App Token，`--as user` 缺 Token 报错。具体命令归类以 `cmd/` 当前实现为准。
- 登录使用 OAuth Device Flow；执行需 User scope 的任务前先用 `auth check --scope` 预检。权限列表见 README。

## Skills 维护

- 默认扩展现有领域 Skill，在 `references/workflows/` 中增加按需工作流；不要按单个命令或接口新建顶层 Skill。只有语义独立且无法归入现有领域时才新增，并更新 manifest、README、评测和结构检查。
- 改顶层 Skill 的 `description` 时同步更新 `skills/trigger-evals.json`：每领域保留 8 个正例，使用 `python3 scripts/build_trigger_eval_set.py <skill-name>` 生成评测集，并按 Skill Creator 流程以 `--num-workers 1` 运行。
- Markdown 导入兼容规则以 `skills/feishu-cli-docs/references/workflows/import/references/doc-guide.md` 为准。
- 飞书操作权限、创建前规范遵循 `~/.claude/rules/lark-config.md`（若存在）。新文档 owner 邮箱依次读 `FEISHU_OWNER_EMAIL`、配置项 `owner_email`，均未配置时询问；启用 `transfer_ownership` 时执行所有权转移。

## 发布

发版前运行格式检查、全量测试、vet、`make check-skills` 和隐私扫描。多平台构建必须显式传版本：`VERSION=vX.Y.Z make build-all VERSION=vX.Y.Z`。资产须为 `feishu-cli_{version}_{platform}.tar.gz`，包内目录与二进制名符合 `README.md`/`install.sh` 约定，并附 `checksums.txt`。完整步骤以仓库发布文档和当前 Makefile 为准；不要在未获授权时推送 tag 或发布 Release。
