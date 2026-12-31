package model

import "encoding/json"

// ListModelCallReq 是 GET /admin/logs/model-calls 的查询参数：读 payload.log 的最近一段，全部可选。
type ListModelCallReq struct {
	Q        string `form:"q"`         // 模糊搜索：call_id / request_id / run_id / 模型 / URL / 用途 / 请求响应正文
	Kind     string `form:"kind"`      // llm / provider / http，空为全部
	Purpose  string `form:"purpose"`   // 调用用途，如 gen.submit、agent.title，空为全部
	Status   string `form:"status"`    // ok / error，空为全部
	Model    string `form:"model"`     // 上游模型名或模型 key 的子串
	Page     int    `form:"page"`      // 页码，从 1 起，缺省 1
	PageSize int    `form:"page_size"` // 每页条数，缺省 20，最大 100
}

// ModelCallItem 是模型日志的一行：payload.log 里的一次上游调用，正文在列表里只给预览。
type ModelCallItem struct {
	Time              string `json:"time"`
	CallID            string `json:"call_id"`
	RequestID         string `json:"request_id"`
	UserID            int64  `json:"user_id"`
	Kind              string `json:"kind"`    // llm / provider / http
	Purpose           string `json:"purpose"` // gen.submit、agent.title 等
	RunKind           string `json:"run_kind"`
	RunID             string `json:"run_id"`
	TaskID            int64  `json:"task_id"`             // 生成任务数字 id（provider 才有）
	ProviderTaskID    string `json:"provider_task_id"`    // 上游任务 id（provider 才有）
	UpstreamRequestID string `json:"upstream_request_id"` // 上游请求 ID（x-request-id 等），与模型方联调定位用
	ModelKey          string `json:"model_key"`           // 平台模型 key
	UpstreamModel     string `json:"upstream_model"`      // 上游模型名
	Method            string `json:"method"`
	URL               string `json:"url"`
	Status            string `json:"status"`      // ok / error
	RespStatus        int    `json:"resp_status"` // 上游 HTTP 状态码，0 表示没拿到响应
	LatencyMs         int64  `json:"latency_ms"`
	Error             string `json:"error"`
	ReqBody           string `json:"req_body"`
	RespBody          string `json:"resp_body"`
	ReqTruncated      bool   `json:"req_truncated"`
	RespTruncated     bool   `json:"resp_truncated"`
}

// ModelCallPage 是 GET /admin/logs/model-calls 的返回：当页的行、命中总数与扫描窗口内出现过的用途。
type ModelCallPage struct {
	List     []ModelCallItem `json:"list"`
	Total    int             `json:"total"`
	Page     int             `json:"page"`
	PageSize int             `json:"page_size"`
	Purposes []string        `json:"purposes"`
}

// ModelCallDetail 是 GET /admin/logs/model-calls/:call_id 的返回：完整正文、头与插件步骤。
type ModelCallDetail struct {
	ModelCallItem
	ReqHeaders  map[string]string `json:"req_headers,omitempty"`
	RespHeaders map[string]string `json:"resp_headers,omitempty"`
	Steps       json.RawMessage   `json:"steps,omitempty"`
}
