package cmd

import (
	"strings"

	"github.com/kalandramo/bald/cobramcp"
	"github.com/spf13/cobra"
)

// 本文件把 feishu-cli 的可执行命令树以 MCP server 形式暴露给外部 AI 客户端。
// 每次工具调用都以子进程重新执行当前 CLI 二进制，复用现有的命令实现。
//
// MCP 默认只暴露文档工作流需要的 Docx、原生 Markdown、Wiki 文档创建/读取和 Sheet 读写工具。
// 新增命令必须显式加入 allowlist，避免意外扩大工具面。
// 本机认证、凭证配置与诊断命令不会暴露，避免工具读取或修改本地账号状态。
// MCP 自身命令也被排除，避免递归启动 server 或暴露客户端配置。
var mcpAllowedCommandPaths = map[string]struct{}{
	"doc add":            {},
	"doc blocks":         {},
	"doc content-update": {},
	"doc create":         {},
	"doc export":         {},
	"doc get":            {},
	"doc read":           {},
	"markdown create":    {},
	"markdown diff":      {},
	"markdown fetch":     {},
	"markdown overwrite": {},
	"markdown patch":     {},
	"wiki create":        {},
	"wiki export":        {},
	"wiki get":           {},
	"wiki nodes":         {},
	"wiki space-get":     {},
	"wiki space-list":    {},
	"wiki spaces":        {},
	"sheet export":       {},
	"sheet find":         {},
	"sheet get":          {},
	"sheet list-sheets":  {},
	"sheet meta":         {},
	"sheet read":         {},
	"sheet read-plain":   {},
	"sheet read-rich":    {},
	"sheet write":        {},
	"sheet append":       {},
	"sheet table-get":    {},
}

// mcpExcludedFlags 隐藏凭证参数与本机配置覆盖参数。
// CLI 运行时仍从启动 MCP server 时选定的本机配置读取凭证。
var mcpExcludedFlags = []string{
	"app-secret",
	"bot-app-secret",
	"user-access-token",
	"config",
	"profile",
	"bot-app-id",
	"debug",
}

// newMCPCommand 构造挂载到 root 的 `mcp` 命令。
func newMCPCommand() *cobra.Command {
	return cobramcp.Command(&cobramcp.Config{
		CommandName: "mcp",
		Selectors: []cobramcp.Selector{
			{
				CmdSelector:           mcpCmdSelector,
				LocalFlagSelector:     cobramcp.ExcludeFlags(mcpExcludedFlags...),
				InheritedFlagSelector: cobramcp.ExcludeFlags(mcpExcludedFlags...),
			},
		},
	})
}

// mcpCmdSelector 决定是否将可执行的 Feishu 命令暴露为 MCP 工具。
func mcpCmdSelector(cmd *cobra.Command) bool {
	// 命令守卫会在 Execute 时给分组注入 RunE；annotation 用来排除这些空容器。
	if cmd.Annotations[groupGuardAnnotation] == "1" {
		return false
	}
	if cmd.Run == nil && cmd.RunE == nil && cmd.PreRun == nil && cmd.PreRunE == nil {
		return false
	}

	return mcpIsAllowedCommand(cmd) && mcpWikiSpacePolicyAllows(cmd)
}

func mcpIsAllowedCommand(cmd *cobra.Command) bool {
	parts := strings.Fields(cmd.CommandPath())
	if len(parts) < 2 {
		return false
	}
	_, allowed := mcpAllowedCommandPaths[strings.Join(parts[1:], " ")]
	return allowed
}

func init() {
	rootCmd.AddCommand(newMCPCommand())
}
