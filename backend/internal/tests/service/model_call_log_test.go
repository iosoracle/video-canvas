package service_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lemon/internal/model"
	"lemon/internal/pkg/errcode"
	. "lemon/internal/service"
)

// writePayloadLog 把若干条记录写成 payload.log 样式的 JSON 行，返回文件路径。
func writePayloadLog(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "payload.log")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("写测试日志失败：%v", err)
	}
	return path
}

// llmLine 是一条文本模型调用记录。
func llmLine(callID, purpose, model string, status int, errMsg string) string {
	rec := map[string]any{
		"msg": "payload", "time": "2026-12-23T03:00:00.000Z", "call_id": callID, "kind": "llm",
		"purpose": purpose, "request_id": "req-" + callID, "user_id": 1, "run_kind": "agent", "run_id": "r1",
		"request":    map[string]any{"method": "POST", "url": "https://up.example/v1/chat/completions", "body": `{"model":"` + model + `","messages":[]}`, "headers": map[string]any{"Authorization": "***"}},
		"response":   map[string]any{"status": status, "text": "ok-text"},
		"latency_ms": 120,
	}
	if errMsg != "" {
		rec["error"] = errMsg
	}
	raw, _ := json.Marshal(rec)
	return string(raw)
}

// providerLine 是一条插件（生成任务）调用记录：buildSubmitRequest + parseSubmitResponse。
func providerLine(callID string, respStatus int) string {
	ctx := map[string]any{
		"task":    map[string]any{"id": 80, "providerTaskId": "task_abc"},
		"model":   map[string]any{"key": "m-1", "kind": "video", "upstreamModel": "Strawberry1.0"},
		"channel": map[string]any{"baseUrl": "https://api.up.example/"},
	}
	rec := map[string]any{
		"msg": "payload", "time": "2026-12-23T03:10:00.000Z", "call_id": callID, "kind": "provider",
		"purpose": "gen.submit", "run_kind": "gen", "run_id": "g1", "latency_ms": 700,
		"steps": []any{
			map[string]any{"name": "hook:buildSubmitRequest", "kind": "hook", "hook": map[string]any{
				"name": "buildSubmitRequest", "input": ctx,
				"output": map[string]any{"method": "POST", "path": "/v1/generation", "json": map[string]any{"model": "mtree/Strawberry1.0"}},
			}},
			map[string]any{"name": "hook:parseSubmitResponse", "kind": "hook", "hook": map[string]any{
				"name": "parseSubmitResponse",
				"input": []any{ctx, map[string]any{"status": respStatus, "text": `{"output":{"task_id":"task_abc"}}`,
					"headers": map[string]any{"x-request-id": "up-req-1"}}},
				"output": map[string]any{"providerTaskId": "task_abc"},
			}},
		},
	}
	raw, _ := json.Marshal(rec)
	return string(raw)
}

func TestModelCallLogList(t *testing.T) {
	path := writePayloadLog(t,
		`{"msg":"other","call_id":"skip"}`,
		`{"msg":"payload","kind":"provider","call_id":"","folded":10,"latency_ms":0}`,
		llmLine("a1", "agent.title", "mtree/Papaya2.0", 200, ""),
		llmLine("a2", "drama.scripts", "mtree/Papaya2.0", 403, "AccessDenied"),
		providerLine("b1", 200),
	)
	svc := NewModelCallLogService(path)
	page, err := svc.List(&model.ListModelCallReq{})
	if err != nil {
		t.Fatalf("List：%v", err)
	}
	if page.Total != 3 || len(page.List) != 3 {
		t.Fatalf("应命中 3 条，got total=%d len=%d", page.Total, len(page.List))
	}
	// 时间倒序：provider 最新在最前
	first := page.List[0]
	if first.CallID != "b1" || first.Kind != "provider" || first.UpstreamModel != "Strawberry1.0" || first.ModelKey != "m-1" {
		t.Fatalf("provider 行整理不对：%+v", first)
	}
	if first.URL != "https://api.up.example/v1/generation" || first.Method != "POST" || first.TaskID != 80 || first.ProviderTaskID != "task_abc" {
		t.Fatalf("provider 请求信息不对：%+v", first)
	}
	if first.UpstreamRequestID != "up-req-1" {
		t.Fatalf("provider 应提取上游请求 ID：%+v", first)
	}
	if !strings.Contains(first.ReqBody, "mtree/Strawberry1.0") || !strings.Contains(first.RespBody, "task_abc") || first.RespStatus != 200 || first.Status != "ok" {
		t.Fatalf("provider 正文 / 状态不对：%+v", first)
	}
	last := page.List[2]
	if last.CallID != "a1" || last.UpstreamModel != "mtree/Papaya2.0" || last.Status != "ok" {
		t.Fatalf("llm 行整理不对：%+v", last)
	}
	if page.List[1].Status != "error" || page.List[1].Error != "AccessDenied" {
		t.Fatalf("403 应标为 error：%+v", page.List[1])
	}
	wantPurposes := []string{"agent.title", "drama.scripts", "gen.submit"}
	if strings.Join(page.Purposes, ",") != strings.Join(wantPurposes, ",") {
		t.Fatalf("用途清单不对：%v", page.Purposes)
	}
}

func TestModelCallLogFilters(t *testing.T) {
	path := writePayloadLog(t,
		llmLine("a1", "agent.title", "mtree/Papaya2.0", 200, ""),
		llmLine("a2", "drama.scripts", "mtree/Papaya2.0", 403, "AccessDenied"),
		providerLine("b1", 200),
	)
	svc := NewModelCallLogService(path)
	cases := []struct {
		name string
		req  model.ListModelCallReq
		want []string
	}{
		{"按类型", model.ListModelCallReq{Kind: "provider"}, []string{"b1"}},
		{"按状态", model.ListModelCallReq{Status: "error"}, []string{"a2"}},
		{"按用途", model.ListModelCallReq{Purpose: "agent.title"}, []string{"a1"}},
		{"按模型", model.ListModelCallReq{Model: "strawberry"}, []string{"b1"}},
		{"搜索正文", model.ListModelCallReq{Q: "task_abc"}, []string{"b1"}},
		{"搜索错误原文", model.ListModelCallReq{Q: "accessdenied"}, []string{"a2"}},
		{"搜索 request_id", model.ListModelCallReq{Q: "req-a1"}, []string{"a1"}},
		{"分页", model.ListModelCallReq{Page: 2, PageSize: 2}, []string{"a1"}},
	}
	for _, c := range cases {
		page, err := svc.List(&c.req)
		if err != nil {
			t.Fatalf("%s：%v", c.name, err)
		}
		got := make([]string, 0, len(page.List))
		for _, it := range page.List {
			got = append(got, it.CallID)
		}
		if strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Fatalf("%s：want %v got %v", c.name, c.want, got)
		}
	}
}

func TestModelCallLogGet(t *testing.T) {
	long := strings.Repeat("x", 5000)
	line := llmLine("a1", "agent.title", "mtree/Papaya2.0", 200, "")
	var rec map[string]any
	_ = json.Unmarshal([]byte(line), &rec)
	rec["request"].(map[string]any)["body"] = long
	raw, _ := json.Marshal(rec)
	path := writePayloadLog(t, string(raw), providerLine("b1", 200))
	svc := NewModelCallLogService(path)

	// 列表里正文截断，详情里完整
	page, _ := svc.List(&model.ListModelCallReq{Kind: "llm"})
	if !page.List[0].ReqTruncated || len(page.List[0].ReqBody) >= 5000 {
		t.Fatalf("列表正文应截断：%+v", page.List[0])
	}
	detail, err := svc.Get("a1")
	if err != nil {
		t.Fatalf("Get：%v", err)
	}
	if len(detail.ReqBody) != 5000 || detail.ReqTruncated {
		t.Fatalf("详情正文应完整：len=%d", len(detail.ReqBody))
	}
	if detail.ReqHeaders["Authorization"] != "***" {
		t.Fatalf("详情应带遮敏后的请求头：%v", detail.ReqHeaders)
	}
	pd, err := svc.Get("b1")
	if err != nil || len(pd.Steps) == 0 || pd.RespHeaders["x-request-id"] != "up-req-1" {
		t.Fatalf("provider 详情应带步骤与响应头：%+v err=%v", pd, err)
	}
	if _, err := svc.Get("nope"); !errors.Is(err, errcode.ErrNotFound) {
		t.Fatalf("不存在的 call_id 应报 ErrNotFound，got %v", err)
	}
}

func TestModelCallLogMissingFile(t *testing.T) {
	svc := NewModelCallLogService(filepath.Join(t.TempDir(), "absent.log"))
	page, err := svc.List(&model.ListModelCallReq{})
	if err != nil || page.Total != 0 || len(page.List) != 0 {
		t.Fatalf("文件不存在应返回空列表：%+v err=%v", page, err)
	}
	empty := NewModelCallLogService("")
	if page, err := empty.List(&model.ListModelCallReq{}); err != nil || page.Total != 0 {
		t.Fatalf("未开启 payload 应返回空列表：%+v err=%v", page, err)
	}
}

// 上游请求 ID：llm 响应头优先；头没有时退回响应体 request_id / Request id 文本；可按它搜索。
func TestModelCallLogUpstreamRequestID(t *testing.T) {
	withHeader := `{"msg":"payload","time":"2026-12-23T04:00:00.000Z","call_id":"h1","kind":"llm","purpose":"agent.main","request":{"method":"POST","url":"https://up.example/v1/chat/completions","body":"{}"},"response":{"status":200,"text":"ok","headers":{"X-Request-Id":"up-llm-1"}},"latency_ms":10}`
	bodyJSON := `{"msg":"payload","time":"2026-12-23T04:01:00.000Z","call_id":"h2","kind":"llm","purpose":"drama.scripts","request":{"method":"POST","url":"https://up.example/v1/chat/completions","body":"{}"},"response":{"status":200,"text":"{\"request_id\":\"dash-req-9\"}"},"latency_ms":10}`
	bodyText := `{"msg":"payload","time":"2026-12-23T04:02:00.000Z","call_id":"h3","kind":"llm","purpose":"gen.submit","request":{"method":"POST","url":"https://up.example/v3/tasks","body":"{}"},"response":{"status":403,"error_body":"The request failed. Request id: 0217973291197844e5"},"error":"AccessDenied","latency_ms":10}`
	svc := NewModelCallLogService(writePayloadLog(t, withHeader, bodyJSON, bodyText))
	page, err := svc.List(&model.ListModelCallReq{})
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]string{}
	for _, it := range page.List {
		byID[it.CallID] = it.UpstreamRequestID
	}
	if byID["h1"] != "up-llm-1" || byID["h2"] != "dash-req-9" || byID["h3"] != "0217973291197844e5" {
		t.Fatalf("上游请求 ID 提取不对：%v", byID)
	}
	hit, err := svc.List(&model.ListModelCallReq{Q: "up-llm-1"})
	if err != nil || hit.Total != 1 || hit.List[0].CallID != "h1" {
		t.Fatalf("应能按上游请求 ID 搜到调用：%+v err=%v", hit, err)
	}
}
