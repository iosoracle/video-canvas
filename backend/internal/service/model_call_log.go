package service

import (
	"bufio"
	"encoding/json"
	"os"
	"regexp"
	"sort"
	"strings"

	"lemon/internal/model"
	"lemon/internal/pkg/errcode"
)

// ModelCallLogService 是后台「模型日志」：只读 payload.log 的最近一段，把每次上游调用整理成一行，
// 不写库、不发请求。文件没开启或不存在时列表为空。
type ModelCallLogService struct {
	filename string
}

// NewModelCallLogService 创建模型日志服务；filename 是 payload.log 的路径（config.Log.Payload.Filename）。
func NewModelCallLogService(filename string) *ModelCallLogService {
	return &ModelCallLogService{filename: filename}
}

const (
	// modelCallScanBytes 是从文件末尾往前读的上限：够覆盖最近几千次调用，又不至于把整个滚动文件读进内存
	modelCallScanBytes = 32 << 20
	// modelCallMaxRecords 是扫描窗口内保留的记录条数上限（保留最新的）
	modelCallMaxRecords = 20000
	// modelCallPreviewBytes 是列表里请求 / 响应正文的预览长度（字节，按 rune 边界截断）
	modelCallPreviewBytes = 2000
)

// List 返回扫描窗口内符合条件的调用，按时间倒序，页码分页。
func (s *ModelCallLogService) List(req *model.ListModelCallReq) (*model.ModelCallPage, error) {
	recs, err := s.read()
	if err != nil {
		return nil, err
	}
	page, pageSize := req.Page, req.PageSize
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	purposeSet := map[string]bool{}
	items := make([]model.ModelCallItem, 0, len(recs))
	for i := len(recs) - 1; i >= 0; i-- {
		it := normalizeModelCall(recs[i])
		if it.Purpose != "" {
			purposeSet[it.Purpose] = true
		}
		if !matchModelCall(&it, req) {
			continue
		}
		it.ReqBody, it.ReqTruncated = previewText(it.ReqBody, modelCallPreviewBytes)
		it.RespBody, it.RespTruncated = previewText(it.RespBody, modelCallPreviewBytes)
		items = append(items, it)
	}
	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	purposes := make([]string, 0, len(purposeSet))
	for p := range purposeSet {
		purposes = append(purposes, p)
	}
	sort.Strings(purposes)
	return &model.ModelCallPage{List: items[start:end], Total: total, Page: page, PageSize: pageSize, Purposes: purposes}, nil
}

// Get 返回一次调用的完整详情（完整正文、头、插件步骤）；call_id 找不到时报资源不存在。
func (s *ModelCallLogService) Get(callID string) (*model.ModelCallDetail, error) {
	recs, err := s.read()
	if err != nil {
		return nil, err
	}
	for i := len(recs) - 1; i >= 0; i-- {
		rec := recs[i]
		if mcStr(rec, "call_id") != callID {
			continue
		}
		it := normalizeModelCall(rec)
		detail := &model.ModelCallDetail{ModelCallItem: it}
		if req := mcMap(rec, "request"); req != nil {
			detail.ReqHeaders = mcStrMap(req, "headers")
		}
		if resp := mcMap(rec, "response"); resp != nil {
			detail.RespHeaders = mcStrMap(resp, "headers")
		} else if resp := providerResp(rec); resp != nil {
			detail.RespHeaders = mcStrMap(resp, "headers")
		}
		if steps, ok := rec["steps"]; ok && steps != nil {
			if raw, err := json.Marshal(steps); err == nil {
				detail.Steps = raw
			}
		}
		return detail, nil
	}
	return nil, errcode.ErrNotFound
}

// read 读文件末尾最多 modelCallScanBytes 字节，逐行解析 JSON，保留最新的 modelCallMaxRecords 条。
func (s *ModelCallLogService) read() ([]map[string]any, error) {
	if s.filename == "" {
		return nil, nil
	}
	f, err := os.Open(s.filename)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	skipFirst := false
	if info.Size() > modelCallScanBytes {
		if _, err := f.Seek(info.Size()-modelCallScanBytes, 0); err != nil {
			return nil, err
		}
		skipFirst = true // 落点大概率在半行上，丢掉第一段
	}
	reader := bufio.NewReaderSize(f, 1<<20)
	if skipFirst {
		if _, err := reader.ReadBytes('\n'); err != nil {
			return nil, nil // 尾巴里没有完整行
		}
	}
	var recs []map[string]any
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			var rec map[string]any
			// 轮询折叠行（folded=N，call_id 为空）只是中间重复轮询的计数，首末两次已单独记录，这里跳过
			if json.Unmarshal(line, &rec) == nil && rec["msg"] == "payload" && mcStr(rec, "call_id") != "" {
				recs = append(recs, rec)
			}
		}
		if err != nil {
			break // EOF 或读错误：已读到的部分照常返回
		}
	}
	if len(recs) > modelCallMaxRecords {
		recs = recs[len(recs)-modelCallMaxRecords:]
	}
	return recs, nil
}

// matchModelCall 判断一行是否命中筛选；q 是大小写不敏感的子串搜索。
func matchModelCall(it *model.ModelCallItem, req *model.ListModelCallReq) bool {
	if req.Kind != "" && it.Kind != req.Kind {
		return false
	}
	if req.Status != "" && it.Status != req.Status {
		return false
	}
	if req.Purpose != "" && it.Purpose != req.Purpose {
		return false
	}
	if m := strings.ToLower(strings.TrimSpace(req.Model)); m != "" &&
		!strings.Contains(strings.ToLower(it.UpstreamModel), m) && !strings.Contains(strings.ToLower(it.ModelKey), m) {
		return false
	}
	if q := strings.ToLower(strings.TrimSpace(req.Q)); q != "" {
		hay := strings.ToLower(strings.Join([]string{it.CallID, it.RequestID, it.UpstreamRequestID, it.RunID, it.ModelKey, it.UpstreamModel,
			it.URL, it.Purpose, it.ProviderTaskID, it.Error, it.ReqBody, it.RespBody}, "\n"))
		if !strings.Contains(hay, q) {
			return false
		}
	}
	return true
}

// normalizeModelCall 把 payload.log 的一行整理成列表行：
// llm / http 直接用 request / response；provider 从 build*Request 钩子取请求、parse*Response 钩子取响应。
func normalizeModelCall(rec map[string]any) model.ModelCallItem {
	it := model.ModelCallItem{
		Time:      mcStr(rec, "time"),
		CallID:    mcStr(rec, "call_id"),
		RequestID: mcStr(rec, "request_id"),
		UserID:    int64(mcNum(rec, "user_id")),
		Kind:      mcStr(rec, "kind"),
		Purpose:   mcStr(rec, "purpose"),
		RunKind:   mcStr(rec, "run_kind"),
		RunID:     mcStr(rec, "run_id"),
		LatencyMs: int64(mcNum(rec, "latency_ms")),
		Error:     mcStr(rec, "error"),
	}
	build := providerHook(rec, "buildSubmitRequest", "buildQueryRequest")
	if build != nil {
		in := mcMap(build, "input")
		if m := mcMap(in, "model"); m != nil {
			it.ModelKey = mcStr(m, "key")
			it.UpstreamModel = mcStr(m, "upstreamModel")
		}
		if task := mcMap(in, "task"); task != nil {
			it.TaskID = int64(mcNum(task, "id"))
			it.ProviderTaskID = mcStr(task, "providerTaskId")
		}
		out := mcMap(build, "output")
		it.Method = mcStr(out, "method")
		base := strings.TrimRight(mcStr(mcMap(in, "channel"), "baseUrl"), "/")
		it.URL = base + mcStr(out, "path")
		it.ReqBody = hookRequestBody(out)
	}
	if req := mcMap(rec, "request"); req != nil {
		it.Method = mcStr(req, "method")
		it.URL = mcStr(req, "url")
		it.ReqBody = mcStr(req, "body")
	}
	if resp := mcMap(rec, "response"); resp != nil {
		it.RespStatus = int(mcNum(resp, "status"))
		it.RespBody = firstNonEmpty(mcStr(resp, "body"), mcStr(resp, "text"), mcStr(resp, "error_body"))
	} else if resp := providerResp(rec); resp != nil {
		it.RespStatus = int(mcNum(resp, "status"))
		it.RespBody = mcStr(resp, "text")
		if it.RespBody == "" {
			it.RespBody = mcJSON(resp["body"])
		}
	}
	if it.UpstreamModel == "" && it.ReqBody != "" {
		var body map[string]any
		if json.Unmarshal([]byte(it.ReqBody), &body) == nil {
			it.UpstreamModel = mcStr(body, "model")
		}
	}
	it.UpstreamRequestID = upstreamRequestID(rec, it.RespBody)
	it.Status = "ok"
	if it.Error != "" || it.RespStatus >= 400 {
		it.Status = "error"
	}
	return it
}

// upstreamIDHeaders 是上游常用的请求定位响应头，按优先级取第一个非空。
var upstreamIDHeaders = []string{"x-request-id", "x-trace-id", "request-id", "x-ms-request-id", "x-amzn-requestid", "x-tt-logid"}

var (
	upstreamIDJSONRe = regexp.MustCompile(`"request_id"\s*:\s*"([^"]+)"`)
	upstreamIDTextRe = regexp.MustCompile(`Request id: ([0-9a-zA-Z]+)`)
)

// upstreamRequestID 提取上游请求 ID：先取响应头（llm/http 在 response，provider 在 parse 钩子输入），
// 头里没有再找响应体里的 request_id（DashScope 风格）或错误文本里的 Request id: xxx（BytePlus 风格）。
func upstreamRequestID(rec map[string]any, respBody string) string {
	headers := mcStrMap(mcMap(rec, "response"), "headers")
	if len(headers) == 0 {
		if resp := providerResp(rec); resp != nil {
			headers = mcStrMap(resp, "headers")
		}
	}
	lower := make(map[string]string, len(headers))
	for k, v := range headers {
		lower[strings.ToLower(k)] = v
	}
	for _, k := range upstreamIDHeaders {
		if v := lower[k]; v != "" {
			return v
		}
	}
	if m := upstreamIDJSONRe.FindStringSubmatch(respBody); m != nil {
		return m[1]
	}
	if m := upstreamIDTextRe.FindStringSubmatch(respBody); m != nil {
		return m[1]
	}
	return ""
}

// providerHook 返回 steps 里第一个名字命中的钩子（kind=provider 的记录才有 steps）。
func providerHook(rec map[string]any, names ...string) map[string]any {
	steps, _ := rec["steps"].([]any)
	for _, s := range steps {
		sm, ok := s.(map[string]any)
		if !ok {
			continue
		}
		hook := mcMap(sm, "hook")
		if hook == nil {
			continue
		}
		name := mcStr(hook, "name")
		for _, want := range names {
			if name == want {
				return hook
			}
		}
	}
	return nil
}

// providerResp 从 parse*Response 钩子的 input[1] 取上游响应（status / headers / body / text）。
func providerResp(rec map[string]any) map[string]any {
	hook := providerHook(rec, "parseSubmitResponse", "parseQueryResponse")
	if hook == nil {
		return nil
	}
	in, _ := hook["input"].([]any)
	if len(in) < 2 {
		return nil
	}
	resp, _ := in[1].(map[string]any)
	return resp
}

// hookRequestBody 把 build*Request 钩子输出里的请求体转成文本：json / form 序列化，body 原样。
func hookRequestBody(out map[string]any) string {
	if out == nil {
		return ""
	}
	if body := mcStr(out, "body"); body != "" {
		return body
	}
	if v, ok := out["json"]; ok && v != nil {
		return mcJSON(v)
	}
	if v, ok := out["form"]; ok && v != nil {
		return mcJSON(v)
	}
	return ""
}

func mcStr(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func mcNum(m map[string]any, key string) float64 {
	n, _ := m[key].(float64)
	return n
}

func mcMap(m map[string]any, key string) map[string]any {
	v, _ := m[key].(map[string]any)
	return v
}

func mcStrMap(m map[string]any, key string) map[string]string {
	src := mcMap(m, key)
	if len(src) == 0 {
		return nil
	}
	out := make(map[string]string, len(src))
	for k, v := range src {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}
	return out
}

func mcJSON(v any) string {
	if v == nil {
		return ""
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(raw)
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// previewText 按 rune 边界把正文截到 limit 字节以内，第二个返回值表示是否截断过。
func previewText(s string, limit int) (string, bool) {
	if len(s) <= limit {
		return s, false
	}
	cut := limit
	for cut > 0 && !utf8RuneStart(s[cut]) {
		cut--
	}
	return s[:cut], true
}

func utf8RuneStart(b byte) bool { return b&0xC0 != 0x80 }
