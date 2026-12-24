package modelcfg_test

import (
	"strings"
	"testing"

	"lemon/internal/provider/modelcfg"
)

// extra_body 是 Agent 模型的附加请求体字段（如 disable_content_moderation），只有 agent + openai 生效，核心字段不可覆盖。
func TestParseModel_ExtraBody(t *testing.T) {
	t.Run("合法：agent + openai 配置布尔字段", func(t *testing.T) {
		m := mcLoadFixture(t, "model_video.json")
		mcAsAgent(m)
		m["extra_body"] = map[string]any{"disable_content_moderation": true}
		got, issues := modelcfg.ParseModel(mcMarshal(t, m))
		if got == nil || len(issues) != 0 {
			t.Fatalf("应通过: %v", mcIssueList(issues))
		}
		if got.ExtraBody["disable_content_moderation"] != true {
			t.Fatalf("extra_body 应保留: %+v", got.ExtraBody)
		}
	})
	t.Run("非 agent 拒绝", func(t *testing.T) {
		m := mcLoadFixture(t, "model_video.json")
		mcAsText(m)
		m["extra_body"] = map[string]any{"disable_content_moderation": true}
		_, issues := modelcfg.ParseModel(mcMarshal(t, m))
		if !mcHasIssuePath(issues, "extra_body") {
			t.Fatalf("非 agent 应报错: %v", mcIssueList(issues))
		}
	})
	t.Run("gemini 格式拒绝", func(t *testing.T) {
		m := mcLoadFixture(t, "model_video.json")
		mcAsAgent(m)
		mcChannel0(m)["api_format"] = "gemini"
		m["extra_body"] = map[string]any{"disable_content_moderation": true}
		_, issues := modelcfg.ParseModel(mcMarshal(t, m))
		if !mcHasIssuePath(issues, "extra_body") {
			t.Fatalf("gemini 应报错: %v", mcIssueList(issues))
		}
	})
	t.Run("核心字段不可覆盖", func(t *testing.T) {
		m := mcLoadFixture(t, "model_video.json")
		mcAsAgent(m)
		m["extra_body"] = map[string]any{"model": "hack", "stream": false}
		_, issues := modelcfg.ParseModel(mcMarshal(t, m))
		if !mcHasIssuePath(issues, "extra_body.model") || !mcHasIssuePath(issues, "extra_body.stream") {
			t.Fatalf("核心字段应逐个报错: %v", mcIssueList(issues))
		}
	})
	t.Run("超过 4KB 拒绝", func(t *testing.T) {
		m := mcLoadFixture(t, "model_video.json")
		mcAsAgent(m)
		m["extra_body"] = map[string]any{"big": strings.Repeat("x", 5000)}
		_, issues := modelcfg.ParseModel(mcMarshal(t, m))
		if !mcHasIssuePath(issues, "extra_body") {
			t.Fatalf("超大应报错: %v", mcIssueList(issues))
		}
	})
}

func mcHasIssuePath(issues []modelcfg.Issue, path string) bool {
	for _, i := range issues {
		if i.Path == path {
			return true
		}
	}
	return false
}
