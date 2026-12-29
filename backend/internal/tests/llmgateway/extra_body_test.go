package llmgateway_test

import (
	"encoding/json"
	"testing"

	"lemon/internal/llmgateway"
)

// extra_body 合并进 OpenAI 请求体；核心字段受保护；Gemini 格式忽略。
func TestBuildBody_ExtraBody(t *testing.T) {
	req := llmgateway.Request{Messages: []llmgateway.Message{{Role: "user", Text: "你好"}}}
	t.Run("合并附加字段", func(t *testing.T) {
		tg := llmgateway.Target{UpstreamModel: "mtree/deepseek_v4.1_flash", ExtraBody: map[string]any{"disable_content_moderation": true}}
		raw, err := llmgateway.BuildBody(tg, req)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		if body["disable_content_moderation"] != true {
			t.Fatalf("应带上附加字段: %s", raw)
		}
	})
	t.Run("核心字段不可覆盖", func(t *testing.T) {
		tg := llmgateway.Target{UpstreamModel: "m", ExtraBody: map[string]any{"model": "hack", "stream": false, "messages": []any{}}}
		raw, err := llmgateway.BuildBody(tg, req)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		if body["model"] != "m" || body["stream"] != true {
			t.Fatalf("核心字段应保持: %s", raw)
		}
		if msgs, ok := body["messages"].([]any); !ok || len(msgs) != 1 {
			t.Fatalf("messages 应保持: %s", raw)
		}
	})
	t.Run("Gemini 忽略", func(t *testing.T) {
		tg := llmgateway.Target{UpstreamModel: "m", Format: llmgateway.FormatGemini, ExtraBody: map[string]any{"disable_content_moderation": true}}
		raw, err := llmgateway.BuildBody(tg, req)
		if err != nil {
			t.Fatal(err)
		}
		var body map[string]any
		_ = json.Unmarshal(raw, &body)
		if _, ok := body["disable_content_moderation"]; ok {
			t.Fatalf("Gemini 不应合并: %s", raw)
		}
	})
}

// Agent 主对话走 SanitizeRaw 透传：extra_body 同样要合并，核心字段同样受保护，Gemini 同样忽略。
func TestSanitizeRaw_ExtraBody(t *testing.T) {
	body := []byte(`{"messages":[{"role":"user","content":"你好"}],"temperature":0.7}`)
	t.Run("透传合并附加字段", func(t *testing.T) {
		tg := llmgateway.Target{UpstreamModel: "mtree/deepseek_v4.1_flash", ExtraBody: map[string]any{"disable_content_moderation": true}}
		raw, err := llmgateway.SanitizeRaw(body, tg, llmgateway.RawLimits{})
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		if out["disable_content_moderation"] != true {
			t.Fatalf("透传应带上附加字段: %s", raw)
		}
	})
	t.Run("透传核心字段不可覆盖", func(t *testing.T) {
		tg := llmgateway.Target{UpstreamModel: "m", ExtraBody: map[string]any{"model": "hack", "stream": false, "messages": []any{}, "max_tokens": 999999}}
		raw, err := llmgateway.SanitizeRaw(body, tg, llmgateway.RawLimits{MaxTokens: 100})
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		if out["model"] != "m" || out["stream"] != true {
			t.Fatalf("核心字段应保持: %s", raw)
		}
		if msgs, ok := out["messages"].([]any); !ok || len(msgs) != 1 {
			t.Fatalf("messages 应保持: %s", raw)
		}
		if out["max_tokens"] != float64(100) {
			t.Fatalf("max_tokens 应按上限收紧: %s", raw)
		}
	})
	t.Run("透传 Gemini 忽略", func(t *testing.T) {
		tg := llmgateway.Target{UpstreamModel: "m", Format: llmgateway.FormatGemini, ExtraBody: map[string]any{"disable_content_moderation": true}}
		raw, err := llmgateway.SanitizeRaw(body, tg, llmgateway.RawLimits{})
		if err != nil {
			t.Fatal(err)
		}
		var out map[string]any
		_ = json.Unmarshal(raw, &out)
		if _, ok := out["disable_content_moderation"]; ok {
			t.Fatalf("Gemini 不应合并: %s", raw)
		}
	})
}
