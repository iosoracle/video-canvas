/** 后台分页列表的统一返回：当页的行与命中总数 */
export interface AuditPage {
  list: AuditItem[];
  total: number;
  page: number;
  page_size: number;
}

/** 审计模块：与动作名的前缀一致；不传表示全部 */
export type AuditModule =
  | "user"
  | "settings"
  | "showcase"
  | "system"
  | "payment"
  | "channel"
  | "plugin"
  | "model"
  | "storage";

/** 操作审计列表请求参数 */
export interface ListAuditParams {
  /** 用户名或数字 id */
  actor?: string;
  module?: AuditModule;
  /** 完整动作名 */
  action?: string;
  /** 起止时间（RFC3339）；默认近 30 天 */
  from?: string;
  to?: string;
  /** 页码，从 1 起，缺省 1 */
  page?: number;
  /** 每页条数，缺省 20，最大 100 */
  page_size?: number;
}

/** 合并后的一条审计：admin 来自 admin_audit_logs，ai 来自 ai_audit_logs */
export interface AuditItem {
  source: "admin" | "ai";
  id: number;
  /** 0 表示系统自动操作，此时 actor_name 为空串 */
  actor_id: number;
  actor_name: string;
  action: string;
  target_type: string;
  /** 用户类对象是用户 id 的字符串，渠道、插件等是 key */
  target_ref: string;
  /** 能解析时的展示名（如用户名），否则为空串 */
  target_name: string;
  detail_json: Record<string, unknown> | null;
  created_at: string;
}

/** 模型日志列表请求参数：读 payload.log 最近一段，全部可选 */
export interface ListModelCallParams {
  /** 模糊搜索：call_id / request_id / run_id / 模型 / URL / 用途 / 请求响应正文 */
  q?: string;
  /** 调用类型：llm / provider / http */
  kind?: string;
  /** 调用用途，如 gen.submit、agent.title */
  purpose?: string;
  /** ok / error */
  status?: string;
  /** 上游模型名或模型 key 的子串 */
  model?: string;
  page?: number;
  page_size?: number;
}

/** 模型日志的一行：一次上游调用，正文是预览（可能截断） */
export interface ModelCallItem {
  time: string;
  call_id: string;
  request_id: string;
  user_id: number;
  kind: string;
  purpose: string;
  run_kind: string;
  run_id: string;
  /** 生成任务数字 id（provider 才有，0 表示没有） */
  task_id: number;
  provider_task_id: string;
  /** 上游请求 ID（x-request-id 等），与模型方联调定位用；取不到为空串 */
  upstream_request_id: string;
  model_key: string;
  upstream_model: string;
  method: string;
  url: string;
  status: "ok" | "error";
  /** 上游 HTTP 状态码，0 表示没拿到响应 */
  resp_status: number;
  latency_ms: number;
  error: string;
  req_body: string;
  resp_body: string;
  req_truncated: boolean;
  resp_truncated: boolean;
}

/** 模型日志分页返回：purposes 是扫描窗口内出现过的用途，给筛选用 */
export interface ModelCallPage {
  list: ModelCallItem[];
  total: number;
  page: number;
  page_size: number;
  purposes: string[];
}

/** 一次调用的完整详情：完整正文、遮敏后的头与插件步骤 */
export interface ModelCallDetail extends ModelCallItem {
  req_headers?: Record<string, string>;
  resp_headers?: Record<string, string>;
  steps?: unknown;
}
