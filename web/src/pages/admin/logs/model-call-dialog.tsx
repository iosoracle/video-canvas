import { Clock } from "lucide-react";
import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";

import { getModelCall } from "@/api/admin/logs";
import type { ModelCallDetail, ModelCallItem } from "@/api/admin/logs/type";
import { CopyButton } from "@/components/admin-ui/copy-button";
import {
  DetailDialog,
  DetailDialogBody,
  DetailDialogHeader,
} from "@/components/admin-ui/detail-dialog";
import { Tag } from "@/components/admin-ui/tag";
import { formatFullTime } from "@/utils/admin/log-rules";

/** 正文尽量按 JSON 美化；不是 JSON 就原样展示 */
function prettyBody(text: string): string {
  try {
    return JSON.stringify(JSON.parse(text), null, 2);
  } catch {
    return text;
  }
}

/** 一张信息卡：标题小灰字，内容大一点，下面可带小字 */
function InfoCard({
  title,
  children,
  hint,
}: {
  title: string;
  children: React.ReactNode;
  hint?: React.ReactNode;
}) {
  return (
    <div className="bg-muted/50 flex min-w-0 flex-col gap-1 rounded-xl p-4">
      <span className="text-muted-foreground text-xs">{title}</span>
      <span className="text-sm font-semibold break-words">{children}</span>
      {hint && <span className="text-muted-foreground text-xs break-words">{hint}</span>}
    </div>
  );
}

/** 一段正文（请求 / 响应 / 步骤）：标题 + 可复制 + 等宽代码块 */
function BodySection({ title, text }: { title: string; text: string }) {
  const { t } = useTranslation("admin");
  return (
    <section className="flex flex-col gap-2">
      <div className="flex items-center gap-2">
        <h3 className="text-sm font-semibold">{title}</h3>
        <CopyButton text={text} label={t("screens.copy")} iconOnly />
      </div>
      {text ? (
        <pre className="bg-muted/50 text-foreground max-h-96 overflow-auto rounded-xl p-4 font-mono text-xs leading-5 break-all whitespace-pre-wrap">
          {prettyBody(text)}
        </pre>
      ) : (
        <p className="text-muted-foreground text-sm">{t("modelCall.noBody")}</p>
      )}
    </section>
  );
}

/**
 * 模型日志详情弹窗（居中，不写进 URL）：状态结论卡、模型 / 关联 / 请求三张信息卡、
 * 错误原文、完整请求体与响应体、插件步骤。打开时按 call_id 拉完整详情，列表行先兜底展示。
 * @param item 要看的调用；弹窗关闭后保留，等关闭动画播完
 */
function ModelCallDialog({
  open,
  item,
  onClose,
}: {
  open: boolean;
  item: ModelCallItem | null;
  onClose: () => void;
}) {
  const { t } = useTranslation("admin");
  const [detail, setDetail] = useState<ModelCallDetail | null>(null);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    if (!open || !item) return;
    let alive = true;
    setLoading(true);
    setDetail(null);
    getModelCall(item.call_id)
      .then((next) => {
        if (alive) setDetail(next);
      })
      .catch(() => {
        // 全局 toast 已由拦截器弹；详情拉不到就用列表行的预览兜底
      })
      .finally(() => {
        if (alive) setLoading(false);
      });
    return () => {
      alive = false;
    };
  }, [open, item]);

  const view: ModelCallItem | null = detail ?? item;
  const stepsText = detail?.steps != null ? JSON.stringify(detail.steps, null, 2) : "";

  return (
    <DetailDialog open={open} onClose={onClose} className="h-auto max-h-[min(88svh,760px)]">
      <DetailDialogHeader
        fallbackTitle={t("modelCall.details")}
        title={t("modelCall.details")}
        onClose={onClose}
      />

      <DetailDialogBody loading={loading && !view} className="flex flex-col gap-6">
        {view && (
          <>
            <div className="bg-muted flex flex-col gap-3 rounded-xl p-4">
              <div className="flex flex-wrap items-center gap-2">
                <Tag tone={view.status === "ok" ? "success" : "danger"}>
                  {t(`modelCall.${view.status}`)}
                  {view.resp_status > 0 && ` · HTTP ${view.resp_status}`}
                </Tag>
                <b className="text-base font-semibold">{view.purpose || view.kind}</b>
                <Tag>{t(`modelCall.kind.${view.kind}`, view.kind)}</Tag>
              </div>
              <div className="bg-background flex items-center gap-2 rounded-lg border px-2 py-1.5">
                <span className="bg-muted text-muted-foreground shrink-0 rounded px-1.5 py-0.5 text-xs">
                  call_id
                </span>
                <code className="min-w-0 flex-1 truncate font-mono text-xs" title={view.call_id}>
                  {view.call_id}
                </code>
                <CopyButton text={view.call_id} label={t("screens.copy")} iconOnly />
              </div>
              {view.upstream_request_id && (
                <div className="bg-background flex items-center gap-2 rounded-lg border px-2 py-1.5">
                  <span className="bg-muted text-muted-foreground shrink-0 rounded px-1.5 py-0.5 text-xs">
                    {t("modelCall.upstreamId")}
                  </span>
                  <code
                    className="min-w-0 flex-1 truncate font-mono text-xs"
                    title={view.upstream_request_id}
                  >
                    {view.upstream_request_id}
                  </code>
                  <CopyButton text={view.upstream_request_id} label={t("screens.copy")} iconOnly />
                </div>
              )}
              <div className="text-muted-foreground flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
                <span className="inline-flex items-center gap-1 tabular-nums">
                  <Clock className="size-3.5" aria-hidden />
                  {formatFullTime(view.time)}
                </span>
                <span className="tabular-nums">
                  {t("modelCall.latency")} {view.latency_ms} ms
                </span>
                {view.request_id && (
                  <span className="font-mono">request_id: {view.request_id}</span>
                )}
              </div>
            </div>

            <div className="grid gap-3 sm:grid-cols-3">
              <InfoCard title={t("modelCall.model")} hint={view.model_key}>
                <span className="font-mono">{view.upstream_model || "—"}</span>
              </InfoCard>
              <InfoCard
                title={t("modelCall.related")}
                hint={
                  <span className="font-mono break-all">
                    {view.run_kind && `${view.run_kind} · ${view.run_id}`}
                    {view.task_id > 0 && ` · #${view.task_id}`}
                    {view.provider_task_id && ` · ${view.provider_task_id}`}
                  </span>
                }
              >
                {view.user_id > 0 ? `${t("modelCall.user")} #${view.user_id}` : t("screens.auto")}
              </InfoCard>
              <InfoCard
                title={t("modelCall.request")}
                hint={
                  <span className="inline-flex items-start gap-1">
                    <span className="font-mono break-all">{view.url}</span>
                    {view.url && <CopyButton text={view.url} label={t("screens.copy")} iconOnly />}
                  </span>
                }
              >
                {view.method || "—"}
              </InfoCard>
            </div>

            {view.error && (
              <section className="flex flex-col gap-2">
                <h3 className="text-sm font-semibold">{t("modelCall.errorInfo")}</h3>
                <pre className="max-h-48 overflow-auto rounded-xl bg-red-500/10 p-4 font-mono text-xs leading-5 break-all whitespace-pre-wrap text-red-700 dark:text-red-400">
                  {view.error}
                </pre>
              </section>
            )}

            <BodySection title={t("modelCall.reqBody")} text={view.req_body} />
            <BodySection title={t("modelCall.respBody")} text={view.resp_body} />
            {detail?.req_headers && Object.keys(detail.req_headers).length > 0 && (
              <BodySection
                title={t("modelCall.reqHeaders")}
                text={JSON.stringify(detail.req_headers, null, 2)}
              />
            )}
            {detail?.resp_headers && Object.keys(detail.resp_headers).length > 0 && (
              <BodySection
                title={t("modelCall.respHeaders")}
                text={JSON.stringify(detail.resp_headers, null, 2)}
              />
            )}
            {stepsText && <BodySection title={t("modelCall.steps")} text={stepsText} />}
          </>
        )}
      </DetailDialogBody>
    </DetailDialog>
  );
}

export { ModelCallDialog };
