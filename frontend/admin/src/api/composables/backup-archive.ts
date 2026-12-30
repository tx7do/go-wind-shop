import { useMutation, useQuery } from "@tanstack/vue-query";
import { computed, type Ref } from "vue";

import { useAccessStore } from "@/stores";
import { queryClient } from "@/plugins/vue-query";
import { newRequestId } from "@/utils/request-id";

export interface BackupArchiveItem {
  key: string;
  fileName: string;
  size: number | string;
  contentType: string;
  lastModified?: string;
  etag?: string;
  isLatest?: boolean;
}

export interface BackupArchiveSummary {
  totalCount: number;
  totalSize: number | string;
  latestBackupAt?: string;
  retentionDays: number;
  retentionEnabled: boolean;
  bucket: string;
  coveredTables: string[];
  storageConfigured: boolean;
}

export interface ListBackupArchivesResponse {
  items: BackupArchiveItem[];
  summary: BackupArchiveSummary;
}

export interface BackupArchiveTableStat {
  name: string;
  rowCount: number | string;
}

export interface VerifyBackupArchiveResponse {
  key: string;
  valid: boolean;
  sha256?: string;
  rawSize: number | string;
  compressedSize: number | string;
  exportedAt?: string;
  backupName?: string;
  tables?: BackupArchiveTableStat[];
  missingTables?: string[];
  errorMessage?: string;
}

export interface TriggerBackupArchiveResponse {
  objectKey: string;
  backupName: string;
  rawSize: number | string;
  compressedSize: number | string;
  exportedAt: string;
  tables: string[];
}

const LIST_KEY = "backupArchives";

function buildHeaders(extra?: Record<string, string>): Record<string, string> {
  const accessStore = useAccessStore();
  const token = accessStore.accessToken;
  const headers: Record<string, string> = {
    "X-Request-ID": newRequestId(),
    ...extra,
  };
  if (token) {
    headers.Authorization = `Bearer ${token}`;
  }
  return headers;
}

function apiBase(): string {
  return (import.meta.env.VITE_APP_API_URL ?? "").replace(/\/$/, "");
}

async function requestJson<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${apiBase()}${path}`, {
    ...init,
    headers: buildHeaders(init?.headers as Record<string, string> | undefined),
  });
  if (!res.ok) {
    const text = await res.text().catch(() => "");
    throw new Error(text || `request failed (${res.status})`);
  }
  const text = await res.text();
  return (text ? JSON.parse(text) : {}) as T;
}

/** 直接拉取备份档案列表与汇总统计（供 ProPage listAction 调用）。 */
export async function fetchBackupArchives(keyword?: string): Promise<ListBackupArchivesResponse> {
  const params = new URLSearchParams();
  if (keyword?.trim()) {
    params.set("keyword", keyword.trim());
  }
  const qs = params.toString();
  return requestJson<ListBackupArchivesResponse>(`/admin/v1/backup-archives${qs ? `?${qs}` : ""}`);
}

/** 列出平台逻辑备份档案与汇总统计。 */
export function useBackupArchives(keyword: Ref<string>) {
  return useQuery({
    queryKey: computed(() => [LIST_KEY, keyword.value.trim()]),
    queryFn: () => fetchBackupArchives(keyword.value),
    staleTime: 0,
  });
}

/** 校验指定备份档案完整性（SHA-256 / 各表行数）。 */
export function useVerifyBackupArchive() {
  return useMutation({
    mutationFn: (key: string) =>
      requestJson<VerifyBackupArchiveResponse>("/admin/v1/backup-archives:verify", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ key }),
      }),
  });
}

/** 手动立即触发一次核心表逻辑备份。 */
export function useTriggerBackupArchive() {
  return useMutation({
    mutationFn: (name?: string) =>
      requestJson<TriggerBackupArchiveResponse>("/admin/v1/backup-archives:trigger", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(name?.trim() ? { name: name.trim() } : {}),
      }),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [LIST_KEY] });
    },
  });
}

/** 删除指定备份档案（后端强制保护最新一份备份不可删除）。 */
export function useDeleteBackupArchive() {
  return useMutation({
    mutationFn: (key: string) => {
      const params = new URLSearchParams({ key });
      return requestJson<Record<string, never>>(`/admin/v1/backup-archives?${params.toString()}`, {
        method: "DELETE",
      });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: [LIST_KEY] });
    },
  });
}

/** 经由受鉴权后端流式下载指定备份档案。 */
export async function downloadBackupArchive(key: string): Promise<void> {
  const params = new URLSearchParams({ key });
  const res = await fetch(`${apiBase()}/admin/v1/backup-archives:download?${params.toString()}`, {
    headers: buildHeaders(),
  });
  if (!res.ok) {
    throw new Error(`download failed (${res.status})`);
  }
  const blob = await res.blob();
  const disposition = res.headers.get("Content-Disposition") || "";
  const fallback = key.split("/").pop() || `backup-${Date.now()}.json.gz`;
  const filename = disposition.match(/filename="(.+)"/)?.[1] ?? fallback;
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = filename;
  a.click();
  URL.revokeObjectURL(a.href);
}
