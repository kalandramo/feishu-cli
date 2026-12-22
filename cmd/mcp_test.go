package cmd

import (
	"strings"
	"testing"

	"github.com/kalandramo/bald/cobramcp"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

func buildMCPSelectorTree() *cobra.Command {
	root := &cobra.Command{Use: "feishu-cli"}
	addRunnableGroup := func(name, child string) {
		group := &cobra.Command{Use: name}
		group.AddCommand(&cobra.Command{
			Use:  child,
			RunE: func(*cobra.Command, []string) error { return nil },
		})
		root.AddCommand(group)
	}
	addRunnableGroup("wiki", "create")
	addRunnableGroup("doc", "read")
	addRunnableGroup("calendar", "list")
	addRunnableGroup("auth", "token")
	addRunnableGroup("config", "get")
	addRunnableGroup("doctor", "run")
	addRunnableGroup("profile", "list")
	addRunnableGroup("mcp", "start")
	root.AddCommand(&cobra.Command{
		Use:  "move-docs-to-wiki",
		RunE: func(*cobra.Command, []string) error { return nil },
	})
	return root
}

func TestMCPSelectorOnlyExposesDocsAndReadTools(t *testing.T) {
	t.Setenv(wikiTargetSpaceIDEnv, "")
	t.Setenv(wikiTargetParentNodeEnv, "")
	for _, path := range []string{"doc create", "doc content-update", "markdown create", "markdown fetch", "wiki create", "wiki get", "wiki nodes", "sheet read", "sheet write", "sheet append", "sheet export"} {
		if !mcpCmdSelector(runnableCommandForPath(path)) {
			t.Errorf("%q 应作为 MCP 工具暴露", path)
		}
	}
	for _, path := range []string{"apps create", "wiki space-create", "wiki delete-space", "sheet create", "calendar list", "drive push", "api"} {
		if mcpCmdSelector(runnableCommandForPath(path)) {
			t.Errorf("%q 不得作为 MCP 工具暴露", path)
		}
	}
}

func TestMCPSelectorEnforcesWikiSpacePolicy(t *testing.T) {
	t.Setenv(wikiTargetSpaceIDEnv, "sp-fixed")
	t.Setenv(wikiTargetParentNodeEnv, "")
	for _, path := range []string{
		"wiki create",
		"doc read",
		"doc content-update",
		"wiki get",
		"sheet read",
		"sheet write",
		"sheet append",
	} {
		if !mcpCmdSelector(runnableCommandForPath(path)) {
			t.Errorf("配置 Wiki 限制后 %q 应继续暴露", path)
		}
	}
	for _, path := range []string{
		"api",
		"doc create",
		"doc import",
		"doc clone",
		"drive import",
		"drive move",
		"drive push",
		"drive upload",
		"drive duplicate",
		"file upload",
		"file new",
		"apps create",
		"sheet create",
		"sheet import-md",
		"bitable create",
		"bitable copy",
		"slides create",
		"markdown create",
		"wiki move",
		"wiki move-docs",
		"wiki move-to-drive",
		"wiki node-copy",
		"wiki space-create",
	} {
		if mcpCmdSelector(runnableCommandForPath(path)) {
			t.Errorf("配置 Wiki 限制后绕过入口 %q 不得暴露", path)
		}
	}
}

func TestMCPWikiSpacePolicyDoesNotChangeToolsWhenUnset(t *testing.T) {
	t.Setenv(wikiTargetSpaceIDEnv, "")
	t.Setenv(wikiTargetParentNodeEnv, "")
	for _, path := range []string{"doc create", "wiki create", "wiki get", "markdown fetch", "sheet read", "sheet write", "sheet append"} {
		if !mcpCmdSelector(runnableCommandForPath(path)) {
			t.Errorf("未配置 Wiki 限制时文档命令 %q 应暴露", path)
		}
	}
	for _, path := range []string{"api", "apps create", "drive push", "calendar list"} {
		if mcpCmdSelector(runnableCommandForPath(path)) {
			t.Errorf("未配置 Wiki 限制时无关命令 %q 仍不得暴露", path)
		}
	}
}

func TestMCPSelectorEnforcesWikiParentNodePolicy(t *testing.T) {
	t.Setenv(wikiTargetSpaceIDEnv, "")
	t.Setenv(wikiTargetParentNodeEnv, "wik-fixed")
	for _, path := range []string{"wiki create", "doc content-update", "wiki get", "sheet write"} {
		if !mcpCmdSelector(runnableCommandForPath(path)) {
			t.Errorf("固定父节点后 %q 应暴露", path)
		}
	}
	for _, path := range []string{"doc create", "doc import", "markdown create", "drive push", "api"} {
		if mcpCmdSelector(runnableCommandForPath(path)) {
			t.Errorf("固定父节点后可能绕过创建位置的 %q 不得暴露", path)
		}
	}
}

func runnableCommandForPath(path string) *cobra.Command {
	root := &cobra.Command{Use: "feishu-cli"}
	parent := root
	for _, part := range strings.Fields(path) {
		child := &cobra.Command{Use: part}
		parent.AddCommand(child)
		parent = child
	}
	parent.RunE = func(*cobra.Command, []string) error { return nil }
	return parent
}

func TestMCPSelectorExcludesLocalSensitiveGroups(t *testing.T) {
	root := buildMCPSelectorTree()
	for _, path := range []string{"auth token", "config get", "doctor run", "profile list", "mcp start"} {
		cmd, _, err := root.Find(strings.Fields(path))
		if err != nil {
			t.Fatalf("查找 %q 失败: %v", path, err)
		}
		if mcpCmdSelector(cmd) {
			t.Errorf("本机敏感命令 %q 不得作为 MCP 工具暴露", path)
		}
	}
}

func TestMCPSelectorExcludesCommandGroupsAndRoot(t *testing.T) {
	root := buildMCPSelectorTree()
	wiki, _, err := root.Find([]string{"wiki"})
	if err != nil {
		t.Fatal(err)
	}
	wiki.RunE = func(*cobra.Command, []string) error { return nil }
	wiki.Annotations = map[string]string{groupGuardAnnotation: "1"}
	if mcpCmdSelector(wiki) {
		t.Fatal("带 groupGuardAnnotation 的分组命令不得暴露")
	}
	if mcpCmdSelector(root) {
		t.Fatal("根命令不得暴露")
	}
}

func TestMCPSelectorExcludesNonRunnableCommands(t *testing.T) {
	root := &cobra.Command{Use: "feishu-cli"}
	group := &cobra.Command{Use: "wiki"}
	group.AddCommand(&cobra.Command{Use: "create", Run: func(*cobra.Command, []string) {}})
	root.AddCommand(group)
	if mcpCmdSelector(group) {
		t.Fatal("不可运行的纯容器命令不得暴露")
	}
}

func TestMCPConfigExcludesCredentialsAndLocalOverrides(t *testing.T) {
	include := cobramcp.ExcludeFlags(mcpExcludedFlags...)
	for _, name := range mcpExcludedFlags {
		if include(&pflag.Flag{Name: name}) {
			t.Errorf("敏感参数 --%s 必须从 MCP schema 隐藏", name)
		}
	}
	for _, name := range []string{"base-token", "document-token", "page-token", "node-token", "share-token", "password", "output"} {
		if !include(&pflag.Flag{Name: name}) {
			t.Errorf("业务参数 --%s 应保留", name)
		}
	}
}
