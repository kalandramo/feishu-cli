package cmd

import "testing"

func TestResolveWikiTargetSpaceID(t *testing.T) {
	t.Run("uses requested space when policy is not configured", func(t *testing.T) {
		t.Setenv(wikiTargetSpaceIDEnv, "")
		got, err := resolveWikiTargetSpaceID("sp-requested")
		if err != nil || got != "sp-requested" {
			t.Fatalf("resolveWikiTargetSpaceID() = (%q, %v), want (%q, nil)", got, err, "sp-requested")
		}
	})

	t.Run("requires a space when policy is not configured", func(t *testing.T) {
		t.Setenv(wikiTargetSpaceIDEnv, "")
		if _, err := resolveWikiTargetSpaceID(""); err == nil {
			t.Fatal("缺少 --space-id 且未配置环境变量时应报错")
		}
	})

	t.Run("uses the configured space when omitted", func(t *testing.T) {
		t.Setenv(wikiTargetSpaceIDEnv, " sp-fixed ")
		got, err := resolveWikiTargetSpaceID("")
		if err != nil || got != "sp-fixed" {
			t.Fatalf("resolveWikiTargetSpaceID() = (%q, %v), want (%q, nil)", got, err, "sp-fixed")
		}
	})

	t.Run("rejects a different requested space", func(t *testing.T) {
		t.Setenv(wikiTargetSpaceIDEnv, "sp-fixed")
		if _, err := resolveWikiTargetSpaceID("sp-other"); err == nil {
			t.Fatal("显式指定不同的 space_id 时应拒绝")
		}
	})
}

func TestResolveWikiTargetParentNode(t *testing.T) {
	tests := []struct {
		name, configured, requested, want string
		wantErr                           bool
	}{
		{name: "未配置时允许根目录"},
		{name: "未配置时保留请求节点", requested: "wik-requested", want: "wik-requested"},
		{name: "省略时自动使用固定节点", configured: " wik-fixed ", want: "wik-fixed"},
		{name: "允许请求相同节点", configured: "wik-fixed", requested: " wik-fixed ", want: "wik-fixed"},
		{name: "拒绝其他节点", configured: "wik-fixed", requested: "wik-other", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(wikiTargetParentNodeEnv, tt.configured)
			got, err := resolveWikiTargetParentNode(tt.requested)
			if (err != nil) != tt.wantErr || got != tt.want {
				t.Fatalf("resolveWikiTargetParentNode() = (%q, %v), want (%q, error=%v)", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
