package handler

import (
	"github.com/gin-gonic/gin"

	"lemon/internal/model"
	"lemon/internal/pkg/response"
	"lemon/internal/service"
)

// AdminModelLogHandler 处理后台「模型日志」接口（/admin/logs/model-calls）。
// 必须挂在 JWTAuth + RequireActive + RequireAdmin 之后，全部只读，数据来自 payload.log。
type AdminModelLogHandler struct {
	svc *service.ModelCallLogService
}

// NewAdminModelLogHandler 创建模型日志 handler。
func NewAdminModelLogHandler(svc *service.ModelCallLogService) *AdminModelLogHandler {
	return &AdminModelLogHandler{svc: svc}
}

// List 返回最近的上游调用列表（GET /admin/logs/model-calls），页码分页，时间倒序。
func (h *AdminModelLogHandler) List(c *gin.Context) {
	var req model.ListModelCallReq
	if !BindQuery(c, &req) {
		return
	}
	page, err := h.svc.List(&req)
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, page)
}

// Get 返回一次调用的完整详情（GET /admin/logs/model-calls/:call_id）：完整请求响应正文与插件步骤。
func (h *AdminModelLogHandler) Get(c *gin.Context) {
	detail, err := h.svc.Get(c.Param("call_id"))
	if err != nil {
		response.Fail(c, err)
		return
	}
	response.OK(c, detail)
}
