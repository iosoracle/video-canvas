import { RefreshCw, SearchX } from "lucide-react";
import { useState } from "react";
import { useTranslation } from "react-i18next";

import { listModelCalls } from "@/api/admin/logs";
import type { ListModelCallParams, ModelCallItem, ModelCallPage } from "@/api/admin/logs/type";
import {
  DataPage,
  DataPanel,
  DataPanelBody,
  DataPanelPagination,
} from "@/components/admin-ui/data-panel";
import {
  EmptyState,
  EmptyStateActions,
  EmptyStateIcon,
  EmptyStateTitle,
} from "@/components/admin-ui/empty-state";
import { FilterSelect } from "@/components/admin-ui/filter-select";
import { ListSearch } from "@/components/admin-ui/list-search";
import { LoadFailed } from "@/components/admin-ui/load-failed";
import { PageHeader, PageHeaderHeading, PageHeaderTitle } from "@/components/admin-ui/page-header";
import { Button } from "@/components/ui/button";
import { cn } from "@/lib/utils";

import { useAdminList } from "../use-admin-list";
import { ModelCallDialog } from "./model-call-dialog";
import { ModelCallTable } from "./model-call-table";

/** 本列表认的 URL 筛选参数 */
const FILTER_KEYS = ["kind", "status", "purpose"] as const;

/**
 * 模型日志页（日志管理 › 模型日志）：payload.log 里每次上游调用的只读列表，按时间倒序，页码分页。
 * 筛选：类型（文本网关 / 插件 / HTTP）、状态、用途；搜索词匹配编号、模型、URL 与请求响应正文。
 * 点行弹窗看完整请求 / 响应与插件步骤。数据是日志文件的最近一段，不是数据库。
 */
export default function ModelCallsPage() {
  const { t } = useTranslation("admin");
  const list = useAdminList<ModelCallItem, ModelCallPage>(FILTER_KEYS, (query) =>
    listModelCalls(query as ListModelCallParams),
  );
  const { q, filters, setQ, setFilter } = list;
  const purposes = list.result?.purposes ?? [];

  const [dialogOpen, setDialogOpen] = useState(false);
  const [selected, setSelected] = useState<ModelCallItem | null>(null);

  const loading = list.state === "loading";
  const filtered = q.trim() !== "" || Object.keys(filters).length > 0;

  return (
    <DataPage>
      <PageHeader>
        <PageHeaderHeading>
          <PageHeaderTitle>{t("modelCall.title")}</PageHeaderTitle>
        </PageHeaderHeading>
        <Button variant="outline" size="sm" onClick={list.reload} disabled={list.refreshing}>
          <RefreshCw className={cn(list.refreshing && "animate-spin")} />
          {t("modelCall.refresh")}
        </Button>
      </PageHeader>

      <DataPanel>
        <div className="flex flex-col gap-2 p-4 sm:flex-row sm:flex-wrap sm:items-center">
          <ListSearch
            value={q}
            onCommit={setQ}
            placeholder={t("modelCall.searchPlaceholder")}
            className="sm:w-72"
          />
          <FilterSelect
            aria-label={t("modelCall.kindFilter")}
            value={filters.kind ?? ""}
            onValueChange={(kind) => setFilter("kind", kind)}
            options={[
              ["", t("modelCall.allKinds")],
              ["llm", t("modelCall.kind.llm")],
              ["provider", t("modelCall.kind.provider")],
              ["http", t("modelCall.kind.http")],
            ]}
          />
          <FilterSelect
            aria-label={t("modelCall.statusFilter")}
            value={filters.status ?? ""}
            onValueChange={(status) => setFilter("status", status)}
            options={[
              ["", t("modelCall.allStatuses")],
              ["ok", t("modelCall.ok")],
              ["error", t("modelCall.error")],
            ]}
          />
          <FilterSelect
            aria-label={t("modelCall.purposeFilter")}
            value={filters.purpose ?? ""}
            onValueChange={(purpose) => setFilter("purpose", purpose)}
            options={[
              ["", t("modelCall.allPurposes")],
              ...purposes.map((p) => [p, p] as [string, string]),
            ]}
          />
        </div>

        <DataPanelBody>
          {list.state === "error" ? (
            <LoadFailed onRetry={list.reload} />
          ) : list.state === "ready" && list.items.length === 0 ? (
            <EmptyState className="m-4">
              <EmptyStateIcon>
                <SearchX />
              </EmptyStateIcon>
              <EmptyStateTitle>
                {filtered ? t("modelCall.noMatch") : t("modelCall.empty")}
              </EmptyStateTitle>
              {filtered && (
                <EmptyStateActions>
                  <Button variant="outline" size="sm" onClick={list.clear}>
                    {t("modelCall.clear")}
                  </Button>
                </EmptyStateActions>
              )}
            </EmptyState>
          ) : (
            <div className={cn(list.refreshing && !loading && "opacity-60 transition-opacity")}>
              <ModelCallTable
                items={list.items}
                loading={loading}
                onOpen={(item) => {
                  setSelected(item);
                  setDialogOpen(true);
                }}
              />
            </div>
          )}
        </DataPanelBody>

        {list.state === "ready" && list.total > 0 && (
          <DataPanelPagination
            page={list.page}
            pageSize={list.pageSize}
            total={list.total}
            onPageChange={list.setPage}
            onPageSizeChange={list.setPageSize}
          />
        )}
      </DataPanel>

      <ModelCallDialog open={dialogOpen} item={selected} onClose={() => setDialogOpen(false)} />
    </DataPage>
  );
}
