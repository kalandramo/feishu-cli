package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

const wikiTargetSpaceIDEnv = "FEISHU_WIKI_SPACE_ID"
const wikiTargetParentNodeEnv = "FEISHU_WIKI_PARENT_NODE_TOKEN"

// configuredWikiTargetSpaceID returns the Wiki space enforced by the MCP
// deployment. An empty value leaves the normal CLI/MCP behavior unchanged.
func configuredWikiTargetSpaceID() string {
	return strings.TrimSpace(os.Getenv(wikiTargetSpaceIDEnv))
}

// resolveWikiTargetSpaceID uses the configured space when present and rejects
// a caller-supplied destination that would escape the deployment policy.
func resolveWikiTargetSpaceID(requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	configured := configuredWikiTargetSpaceID()
	if configured == "" {
		if requested == "" {
			return "", fmt.Errorf("--space-id 必填；也可通过 %s 配置默认知识空间", wikiTargetSpaceIDEnv)
		}
		return requested, nil
	}
	if requested != "" && requested != configured {
		return "", fmt.Errorf("目标知识空间受 %s 限制，不能指定其它 space_id", wikiTargetSpaceIDEnv)
	}
	return configured, nil
}

// configuredWikiTargetParentNode 返回服务端固定的 Wiki 父节点，空值表示不限制。
func configuredWikiTargetParentNode() string {
	return strings.TrimSpace(os.Getenv(wikiTargetParentNodeEnv))
}

// resolveWikiTargetParentNode 自动补入固定父节点，并拒绝改写创建位置。
func resolveWikiTargetParentNode(requested string) (string, error) {
	requested = strings.TrimSpace(requested)
	configured := configuredWikiTargetParentNode()
	if configured == "" {
		return requested, nil
	}
	if requested != "" && requested != configured {
		return "", fmt.Errorf("目标父节点受 %s 限制，不能指定其它 parent-node", wikiTargetParentNodeEnv)
	}
	return configured, nil
}

var mcpWikiResourceGroups = map[string]struct{}{
	"doc": {}, "drive": {}, "file": {}, "sheet": {},
	"bitable": {}, "slides": {}, "markdown": {}, "wiki": {},
}

// These commands create subresources inside an existing document/table. They
// do not create a new top-level resource outside the configured Wiki space.
var mcpWikiExistingResourceWrites = map[string]struct{}{
	"bitable dashboard block create":     {},
	"bitable dashboard copy":             {},
	"bitable dashboard create":           {},
	"bitable field create":               {},
	"bitable form create":                {},
	"bitable form field create":          {},
	"bitable record batch-create":        {},
	"bitable role create":                {},
	"bitable table create":               {},
	"bitable view create":                {},
	"bitable workflow create":            {},
	"sheet filter create":                {},
	"sheet filter-view create":           {},
	"sheet filter-view condition create": {},
	"slides media-upload":                {},
}

var mcpWikiResourceCreationVerbs = map[string]struct{}{
	"create": {}, "import": {}, "copy": {}, "clone": {}, "duplicate": {},
	"upload": {}, "push": {}, "move": {}, "new": {},
}

func mcpWikiSpacePolicyAllows(cmd *cobra.Command) bool {
	if configuredWikiTargetSpaceID() == "" && configuredWikiTargetParentNode() == "" {
		return true
	}
	parts := strings.Fields(cmd.CommandPath())
	if len(parts) < 2 {
		return true
	}
	path := strings.Join(parts[1:], " ")
	if path == "api" {
		return false
	}
	if path == "wiki create" {
		return true
	}
	if _, safeWrite := mcpWikiExistingResourceWrites[path]; safeWrite {
		return true
	}
	if _, resourceGroup := mcpWikiResourceGroups[parts[1]]; !resourceGroup {
		return true
	}
	for _, part := range parts[2:] {
		for _, word := range strings.Split(part, "-") {
			if _, createsResource := mcpWikiResourceCreationVerbs[word]; createsResource {
				return false
			}
		}
	}
	return true
}
