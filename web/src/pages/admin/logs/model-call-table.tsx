import { Eye } from "lucide-react";
import type { KeyboardEvent } from "react";
import { useTranslation } from "react-i18next";

import type { ModelCallItem } from "@/api/admin/logs/type";
import { TableSkeletonRows } from "@/components/admin-ui/table-skeleton-rows";
import { Tag } from "@/components/admin-ui/tag";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useNow } from "@/hooks/use-now";
import { agoText, formatFullTime } from "@/utils/admin/log-rules";

/** 每格上下两行：主信息 + 次要小字 */
function Cell({ main, sub }: { main: React.ReactNode; sub: React.ReactNode }) {
  return (
    <div className="flex min-w-0 flex-col gap-0.5">
      <div className="text-sm">{main}</div>
      <div className="text-muted-foreground text-xs">{sub}</div>
    </div>
  );
}

/**
 * 模型日志表格：时间 / 模型 / 用途 / 请求 / 状态 / 操作，每格上下两行。
 * 整行可点（Enter / Space 同样）打开详情弹窗，最右一列的「详情」按钮效果相同。
 * @param loading 首次加载显示骨架行
 */
function ModelCallTable({
  items,
  loading,
  onOpen,
}: {
  items: ModelCallItem[];
  loading: boolean;
  onOpen: (item: ModelCallItem) => void;
}) {
  const { t } = useTranslation("admin");
  const now = useNow(false);
  const onKey = (event: KeyboardEvent, item: ModelCallItem) => {
    if (event.target !== event.currentTarget) return;
    if (event.key === "Enter" || event.key === " ") {
      event.preventDefault();
      onOpen(item);
    }
  };
  return (
    <Table data-slot="model-call-table">
      <TableHeader>
        <TableRow className="bg-muted/50 hover:bg-muted/50">
          <TableHead className="pl-4">{t("modelCall.time")}</TableHead>
          <TableHead>{t("modelCall.model")}</TableHead>
          <TableHead>{t("modelCall.purpose")}</TableHead>
          <TableHead>{t("modelCall.request")}</TableHead>
          <TableHead>{t("modelCall.status")}</TableHead>
          <TableHead className="pr-4 text-right">{t("modelCall.operations")}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {loading ? (
          <TableSkeletonRows columns={6} rows={8} />
        ) : (
          items.map((item) => (
            <TableRow
              key={item.call_id}
              tabIndex={0}
              className="cursor-pointer"
              onClick={() => onOpen(item)}
              onKeyDown={(event) => onKey(event, item)}
            >
              <TableCell className="pl-4 align-top whitespace-nowrap">
                <Cell
                  main={<span className="font-mono tabular-nums">{formatFullTime(item.time)}</span>}
                  sub={agoText(item.time, now)}
                />
              </TableCell>
              <TableCell className="max-w-52 align-top">
                <Cell
                  main={
                    <span className="block truncate font-mono" title={item.upstream_model}>
                      {item.upstream_model || "—"}
                    </span>
                  }
                  sub={
                    <span className="block truncate font-mono" title={item.model_key}>
                      {item.model_key || t(`modelCall.kind.${item.kind}`, item.kind)}
                    </span>
                  }
                />
              </TableCell>
              <TableCell className="max-w-44 align-top">
                <Cell
                  main={
                    <span className="block truncate font-mono" title={item.purpose}>
                      {item.purpose || "—"}
                    </span>
                  }
                  sub={t(`modelCall.kind.${item.kind}`, item.kind)}
                />
              </TableCell>
              <TableCell className="max-w-72 align-top">
                <Cell
                  main={
                    <span className="block truncate font-mono text-xs" title={item.url}>
                      {item.method} {item.url}
                    </span>
                  }
                  sub={
                    <span className="block truncate font-mono" title={item.call_id}>
                      {item.call_id}
                    </span>
                  }
                />
              </TableCell>
              <TableCell className="align-top whitespace-nowrap">
                <Cell
                  main={
                    <Tag tone={item.status === "ok" ? "success" : "danger"}>
                      {t(`modelCall.${item.status}`)}
                      {item.resp_status > 0 && ` · ${item.resp_status}`}
                    </Tag>
                  }
                  sub={
                    <span className="tabular-nums">
                      {item.latency_ms} ms
                      {item.task_id > 0 && ` · #${item.task_id}`}
                    </span>
                  }
                />
              </TableCell>
              <TableCell className="pr-4 text-right align-top">
                <Button
                  variant="ghost"
                  size="xs"
                  className="text-primary hover:text-primary"
                  onClick={(event) => {
                    event.stopPropagation();
                    onOpen(item);
                  }}
                  onKeyDown={(event) => event.stopPropagation()}
                >
                  <Eye />
                  {t("screens.details")}
                </Button>
              </TableCell>
            </TableRow>
          ))
        )}
      </TableBody>
    </Table>
  );
}

export { ModelCallTable };
