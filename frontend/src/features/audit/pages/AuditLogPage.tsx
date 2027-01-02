import { useState } from "react";
import { useAuditList } from "../hooks/useAudit";
import { StatusBadge } from "@/components/ui/status-badge";
import { Input } from "@/components/ui/input";
import { PageHeader } from "@/components/shared/PageHeader";
import { EmptyState } from "@/components/shared/EmptyState";
import { Pagination } from "@/components/ui/pagination";
import { TableSkeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { BulkActionsDropdown } from "@/components/shared/BulkActionsDropdown";
import { useTableSelection } from "@/components/shared/useTableSelection";
import { useFormat } from "@/features/branding/hooks/useFormat";

const moduleColor: Record<string, "blue" | "red" | "green" | "amber" | "gray"> = {
  auth: "blue",
  user: "blue",
  division: "gray",
  project_request: "amber",
  project: "blue",
  milestone: "blue",
  task: "blue",
  budget: "red",
  attachment: "gray",
  handover: "green",
};

function actionVariant(action: string): "blue" | "red" | "green" | "amber" | "gray" {
  if (action.includes("DELETE") || action.includes("REJECT") || action.includes("FAILED")) return "red";
  if (action.includes("APPROVE") || action.includes("CREATE") || action.includes("SUCCESS")) return "green";
  if (action.includes("REVOKE") || action.includes("WARNING")) return "amber";
  return "blue";
}

const LIMIT = 20;

export default function AuditLogPage() {
  const { dateTimeWithSeconds } = useFormat();
  const [module, setModule] = useState("");
  const [page, setPage] = useState(1);

  const { data, isLoading } = useAuditList(page, LIMIT, module || undefined);
  const rows = data?.data ?? [];
  const total = data?.meta.total ?? 0;

  const {
    selectedIds,
    toggle,
    toggleAll,
    clear,
    selectedCount,
    isAllSelected,
    isIndeterminate,
  } = useTableSelection<number>();

  return (
    <div>
      <PageHeader
        title="Audit Logs"
        subtitle="Riwayat aktivitas penting di seluruh sistem"
        actions={
          <BulkActionsDropdown selectedCount={selectedCount} />
        }
      />

      <div className="mb-5 max-w-xs">
        <Input
          placeholder="Filter module (cth. auth, budget)"
          value={module}
          onChange={(e) => {
            setModule(e.target.value);
            setPage(1);
            clear();
          }}
        />
      </div>

      {isLoading ? (
        <TableSkeleton rows={8} cols={5} />
      ) : rows.length === 0 ? (
        <EmptyState
          icon={
            <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.8">
              <circle cx="12" cy="12" r="10" />
              <path d="M12 6v6l4 2" />
            </svg>
          }
          title="Tidak ada log ditemukan"
          description={module ? `Tidak ada aktivitas untuk module "${module}".` : undefined}
        />
      ) : (
        <>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead style={{ width: 40 }}>
                  <input
                    type="checkbox"
                    className="h-3.5 w-3.5 accent-primary-600 cursor-pointer"
                    checked={isAllSelected(rows.map((log) => log.id))}
                    ref={(el) => {
                      if (el) el.indeterminate = isIndeterminate(rows.map((log) => log.id));
                    }}
                    onChange={(e) => toggleAll(rows.map((log) => log.id), e.target.checked)}
                  />
                </TableHead>
                <TableHead style={{ width: 50 }}>No</TableHead>
                <TableHead>Module</TableHead>
                <TableHead>Action</TableHead>
                <TableHead>Entity</TableHead>
                <TableHead>User ID</TableHead>
                <TableHead>Timestamp</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {rows.map((log, index) => (
                <TableRow key={log.id}>
                   <TableCell>
                     <input
                       type="checkbox"
                       className="h-3.5 w-3.5 accent-primary-600 cursor-pointer"
                       checked={selectedIds.has(log.id)}
                       onChange={() => toggle(log.id)}
                     />
                   </TableCell>
                  <TableCell className="text-ink-secondary text-[13px]">
                    {(page - 1) * LIMIT + index + 1}
                  </TableCell>
                  <TableCell>
                    <StatusBadge color={moduleColor[log.module] || "gray"}>{log.module}</StatusBadge>
                  </TableCell>
                  <TableCell>
                    <StatusBadge color={actionVariant(log.action)}>{log.action}</StatusBadge>
                  </TableCell>
                  <TableCell className="text-ink-secondary">
                    {log.entity_type} {log.entity_id ? `#${log.entity_id}` : ""}
                  </TableCell>
                  <TableCell className="text-ink-secondary">{log.user_id ?? "—"}</TableCell>
                  <TableCell className="text-ink-tertiary">
                    {dateTimeWithSeconds(log.created_at)}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <Pagination
            page={page}
            total={total}
            limit={LIMIT}
            onPageChange={setPage}
          />
        </>
      )}
    </div>
  );
}
