package cmd

import (
	"strings"

	"github.com/kalandramo/bald/cobramcp"
	"github.com/spf13/cobra"
)

// 本文件把 feishu-cli 的可执行命令树以 MCP server 形式暴露给外部 AI 客户端。
// 每次工具调用都以子进程重新执行当前 CLI 二进制，复用现有的命令实现。
//
// Feishu 业务命令默认全部暴露，新增业务命令也会自动进入 MCP 工具列表。
// 本机认证、凭证配置与诊断命令不会暴露，避免工具读取或修改本地账号状态。
// MCP 自身命令也被排除，避免递归启动 server 或暴露客户端配置。
var mcpExcludedGroups = []string{
	"auth",
	"config",
	"doctor",
	"mcp",
	"profile",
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

	return !mcpIsExcludedGroup(cmd) && mcpWikiSpacePolicyAllows(cmd)
}

// mcpIsExcludedGroup 按顶层命令组精确匹配，不使用子串匹配。
func mcpIsExcludedGroup(cmd *cobra.Command) bool {
	segments := strings.Fields(cmd.CommandPath())
	if len(segments) < 2 {
		// 根命令不是单项 Feishu 操作。
		return true
	}
	topGroup := segments[1]
	for _, excluded := range mcpExcludedGroups {
		if topGroup == excluded {
			return true
		}
	}
	return false
}

func init() {
	rootCmd.AddCommand(newMCPCommand())
}
