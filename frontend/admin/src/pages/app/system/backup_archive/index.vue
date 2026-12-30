<template>
  <div class="backup-page h-full flex flex-1 flex-col gap-4">
    <!-- 顶部说明与立即备份按钮 -->
    <div class="backup-topbar">
      <div class="backup-notice">
        <Icon icon="lucide:shield-check" width="16" height="16" class="backup-notice__icon" />
        <div class="min-w-0">
          <div class="text-xs font-medium">
            平台核心表逻辑备份（仅平台超管 · 隔离路径
            <code class="backup-code">{{ summary?.bucket || "backups/shop/" }}</code>）
          </div>
          <div class="mt-0.5 text-[11.5px] opacity-75">
            覆盖表：{{ (summary?.coveredTables ?? []).join("、") || "—" }}。仅支持校验/下载与删除历史备份（最新一份受保护），不提供在线恢复入口。
          </div>
        </div>
      </div>
      <el-button type="primary" :loading="triggerMutation.isPending.value" @click="triggerVisible = true">
        <Icon icon="lucide:archive" width="14" height="14" class="mr-1.5" />
        立即备份
      </el-button>
    </div>

    <el-alert
      v-if="summary && !summary.storageConfigured"
      type="warning"
      :closable="false"
      show-icon
      title="对象存储未就绪"
      description="当前服务未配置 MinIO/SeaweedFS 客户端，无法列举或生成备份档案。"
    />

    <!-- 4 个 KPI 统计卡片 -->
    <div class="kpi-grid">
      <div class="kpi-card">
        <div class="kpi-card__label">档案总数</div>
        <div class="kpi-card__value tabular-nums">{{ summary?.totalCount ?? 0 }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-card__label">总占用空间</div>
        <div class="kpi-card__value tabular-nums">{{ formatBytes(summary?.totalSize) }}</div>
      </div>
      <div class="kpi-card">
        <div class="kpi-card__label">最近备份时间</div>
        <div class="kpi-card__value kpi-card__value--sm tabular-nums">
          {{ summary?.latestBackupAt ? formatTime(summary.latestBackupAt) : "暂无备份" }}
        </div>
      </div>
      <div class="kpi-card">
        <div class="kpi-card__label">自动清理保留策略</div>
        <div class="kpi-card__value tabular-nums">
          {{ summary?.retentionEnabled ? `${summary.retentionDays} 天` : "手动管理" }}
        </div>
      </div>
    </div>

    <!-- 备份列表 -->
    <div class="min-h-0 flex-1">
      <ProPage ref="pageRef" :config="pageConfig">
        <template #fileName="scope: any">
          <div class="flex items-center gap-2">
            <el-tooltip :content="scope.row.key" placement="top">
              <span class="font-mono text-[12.5px]">{{ scope.row.fileName }}</span>
            </el-tooltip>
            <el-tag v-if="scope.row.isLatest" type="success" size="small" effect="plain">
              最新 · 受保护
            </el-tag>
          </div>
        </template>

        <template #size="scope: any">
          <span class="font-mono text-xs tabular-nums">{{ formatBytes(scope.row.size) }}</span>
        </template>

        <template #contentType="scope: any">
          <el-tag type="info" size="small" effect="plain" class="font-mono">
            {{ scope.row.contentType || "application/gzip" }}
          </el-tag>
        </template>

        <template #etag="scope: any">
          <el-tooltip v-if="scope.row.etag" :content="scope.row.etag" placement="top">
            <span class="font-mono text-xs opacity-70">{{ String(scope.row.etag).slice(0, 12) }}</span>
          </el-tooltip>
          <span v-else class="opacity-40">—</span>
        </template>

        <template #action="scope: any">
          <div class="flex items-center justify-center gap-2">
            <el-button link type="primary" size="small" @click="handleVerify(scope.row.key)">
              校验
            </el-button>
            <el-button link type="primary" size="small" @click="handleDownload(scope.row.key)">
              下载
            </el-button>
            <el-button
              v-if="!scope.row.isLatest"
              link
              type="danger"
              size="small"
              @click="handleDelete(scope.row.key)"
            >
              删除
            </el-button>
          </div>
        </template>
      </ProPage>
    </div>

    <!-- 手动备份弹窗 -->
    <el-dialog v-model="triggerVisible" title="手动立即备份" width="460px">
      <el-form ref="triggerFormRef" :model="triggerForm" :rules="triggerRules" label-position="top">
        <el-form-item label="自定义名称前缀（可选）" prop="name">
          <el-input
            v-model="triggerForm.name"
            placeholder="例如：before-upgrade"
            maxlength="48"
            clearable
          />
          <div class="mt-1.5 text-xs opacity-60">
            留空默认 manual-YYYYMMDD-HHMMSS；仅允许字母、数字、短横线、下划线，最长 48 字符。
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="triggerVisible = false">取消</el-button>
        <el-button
          type="primary"
          :loading="triggerMutation.isPending.value"
          @click="handleTrigger"
        >
          开始备份
        </el-button>
      </template>
    </el-dialog>

    <!-- 校验结果弹窗（使用 vxe-table） -->
    <el-dialog v-model="verifyVisible" title="备份完整性校验结果" width="680px">
      <div v-if="verifyResult" class="flex flex-col gap-4">
        <el-alert
          :type="verifyResult.valid ? 'success' : 'error'"
          :closable="false"
          show-icon
          :title="verifyResult.valid ? '校验通过：压缩包结构与核心表齐全' : '校验未通过'"
          :description="verifyResult.errorMessage || undefined"
        />

        <el-descriptions :column="2" border size="small">
          <el-descriptions-item label="对象键" :span="2">
            <code class="font-mono text-xs">{{ verifyResult.key }}</code>
          </el-descriptions-item>
          <el-descriptions-item label="备份名称">
            {{ verifyResult.backupName || "—" }}
          </el-descriptions-item>
          <el-descriptions-item label="导出时间">
            {{ verifyResult.exportedAt ? formatTime(verifyResult.exportedAt) : "—" }}
          </el-descriptions-item>
          <el-descriptions-item label="压缩大小">
            {{ formatBytes(verifyResult.compressedSize) }}
          </el-descriptions-item>
          <el-descriptions-item label="解压后大小">
            {{ formatBytes(verifyResult.rawSize) }}
          </el-descriptions-item>
          <el-descriptions-item label="SHA-256" :span="2">
            <span class="break-all font-mono text-xs">{{ verifyResult.sha256 || "—" }}</span>
          </el-descriptions-item>
        </el-descriptions>

        <vxe-table
          v-if="verifyTableRows.length > 0"
          :data="verifyTableRows"
          border
          size="small"
          max-height="300"
          :row-config="{ isHover: true, keyField: 'name' }"
        >
          <vxe-column field="name" title="核心表名">
            <template #default="{ row }">
              <span class="font-mono text-xs">{{ row.name }}</span>
            </template>
          </vxe-column>
          <vxe-column field="rowCount" title="记录行数" width="140" align="right">
            <template #default="{ row }">
              <span class="font-mono text-xs tabular-nums">{{ row.rowCount }}</span>
            </template>
          </vxe-column>
        </vxe-table>
      </div>
      <template #footer>
        <el-button type="primary" @click="verifyVisible = false">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { Icon } from "@iconify/vue";
import { ElMessage, ElMessageBox } from "element-plus";
import type { FormInstance, FormRules } from "element-plus";

import ProPage from "@/components/Pro/ProPage/index.vue";
import type { ProPageConfig } from "@/components/Pro/ProPage/types";
import {
  downloadBackupArchive,
  fetchBackupArchives,
  useDeleteBackupArchive,
  useTriggerBackupArchive,
  useVerifyBackupArchive,
  type BackupArchiveSummary,
  type VerifyBackupArchiveResponse,
} from "@/api/composables/backup-archive";

const pageRef = ref();
const summary = ref<BackupArchiveSummary | undefined>(undefined);

const triggerVisible = ref(false);
const triggerFormRef = ref<FormInstance>();
const triggerForm = ref({ name: "" });
const triggerRules: FormRules = {
  name: [
    {
      pattern: /^[A-Za-z0-9_-]{1,48}$/,
      message: "仅允许字母、数字、短横线、下划线（1-48 字符）",
      trigger: "blur",
    },
  ],
};

const verifyVisible = ref(false);
const verifyResult = ref<VerifyBackupArchiveResponse | null>(null);
const verifyTableRows = computed(() =>
  (verifyResult.value?.tables ?? []).map((t) => ({ ...t }))
);

const verifyMutation = useVerifyBackupArchive();
const triggerMutation = useTriggerBackupArchive();
const deleteMutation = useDeleteBackupArchive();

function formatTime(ts?: string): string {
  if (!ts) return "—";
  return String(ts).replace("T", " ").slice(0, 19);
}

function formatBytes(bytes?: number | string): string {
  const num = typeof bytes === "string" ? Number(bytes) : bytes;
  if (!num || !Number.isFinite(num) || num <= 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let idx = 0;
  let value = num;
  while (value >= 1024 && idx < units.length - 1) {
    value /= 1024;
    idx += 1;
  }
  return `${value >= 10 || idx === 0 ? value.toFixed(1) : value.toFixed(2)} ${units[idx]}`;
}

const pageConfig = computed<ProPageConfig>(() => ({
  skeleton: true,
  search: {
    grid: true,
    fields: [
      {
        type: "input",
        label: "关键词",
        field: "keyword",
        attrs: { placeholder: "搜索文件名或路径", clearable: true },
      },
    ],
  },
  table: {
    listAction: async (query: any) => {
      const { page = 1, pageSize = 20, keyword = "" } = query ?? {};
      const res = await fetchBackupArchives(String(keyword ?? ""));
      summary.value = res.summary;
      const allItems = res.items ?? [];
      const start = (Number(page) - 1) * Number(pageSize);
      return {
        items: allItems.slice(start, start + Number(pageSize)),
        total: allItems.length,
      };
    },
    toolbar: [],
    toolbarRight: [],
    defaultToolbar: ["refresh", "filter"],
    tableAttrs: { border: true, stripe: false },
    columns: [
      {
        prop: "fileName",
        label: "文件名",
        minWidth: 280,
        slotName: "fileName",
      },
      {
        prop: "size",
        label: "大小",
        width: 112,
        align: "right",
        slotName: "size",
      },
      {
        prop: "lastModified",
        label: "上传时间",
        width: 168,
        cellType: "date",
        dateFormat: "YYYY-MM-DD HH:mm",
      },
      {
        prop: "contentType",
        label: "格式",
        width: 145,
        align: "center",
        slotName: "contentType",
      },
      {
        prop: "etag",
        label: "ETag",
        width: 132,
        align: "center",
        slotName: "etag",
      },
      {
        prop: "action",
        label: "操作",
        fixed: "right",
        width: 180,
        align: "center",
        slotName: "action",
      },
    ],
  },
}));

async function handleVerify(key: string) {
  try {
    const res = await verifyMutation.mutateAsync(key);
    verifyResult.value = res;
    verifyVisible.value = true;
  } catch (err) {
    console.error("verify backup archive failed:", err);
    ElMessage.error("校验失败，请检查对象存储状态");
  }
}

async function handleDownload(key: string) {
  try {
    await downloadBackupArchive(key);
    ElMessage.success("备份档案下载已开始");
  } catch (err) {
    console.error("download backup archive failed:", err);
    ElMessage.error("下载失败，请确认权限或稍后重试");
  }
}

async function handleDelete(key: string) {
  try {
    await ElMessageBox.confirm(`确认删除备份档案：${key}？`, "确认删除", {
      type: "warning",
      confirmButtonText: "确认删除",
      cancelButtonText: "取消",
      confirmButtonClass: "el-button--danger",
    });
  } catch {
    return;
  }
  try {
    await deleteMutation.mutateAsync(key);
    ElMessage.success("备份档案已删除");
    pageRef.value?.refresh();
  } catch (err) {
    console.error("delete backup archive failed:", err);
    ElMessage.error("删除失败（最新一份备份受保护不可删除）");
  }
}

async function handleTrigger() {
  const form = triggerFormRef.value;
  if (form && triggerForm.value.name.trim()) {
    const valid = await form.validate().catch(() => false);
    if (!valid) return;
  }
  try {
    const res = await triggerMutation.mutateAsync(triggerForm.value.name);
    ElMessage.success(`备份已完成：${res.objectKey}`);
    triggerVisible.value = false;
    triggerForm.value.name = "";
    pageRef.value?.refresh();
  } catch (err) {
    console.error("trigger backup archive failed:", err);
    ElMessage.error("手动备份失败，请确认数据库与对象存储已就绪");
  }
}
</script>

<style lang="scss" scoped>
.backup-page {
  padding: 20px;
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.backup-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 14px;
  flex-wrap: wrap;
}

.backup-notice {
  flex: 1 1 420px;
  min-width: 0;
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 10px 14px;
  border-radius: 10px;
  color: #475569;
  background: rgba(59, 130, 246, 0.08);
  border: 1px solid rgba(59, 130, 246, 0.2);

  html.dark & {
    color: #cbd5e1;
    background: rgba(59, 130, 246, 0.08);
    border-color: rgba(59, 130, 246, 0.2);
  }

  &__icon {
    flex-shrink: 0;
    margin-top: 2px;
    color: #3b82f6;
  }
}

.backup-code {
  padding: 1px 6px;
  border-radius: 4px;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 11.5px;
  background: rgba(59, 130, 246, 0.14);
  color: #3b82f6;

  html.dark & {
    color: #60a5fa;
  }
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;

  @media (max-width: 1100px) {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  @media (max-width: 640px) {
    grid-template-columns: 1fr;
  }
}

.kpi-card {
  padding: 16px 18px;
  border-radius: 12px;
  border: 1px solid var(--el-border-color-lighter);
  background-color: var(--el-bg-color);

  &__label {
    font-size: 12.5px;
    color: var(--el-text-color-secondary);
  }

  &__value {
    margin-top: 6px;
    font-size: 22px;
    font-weight: 700;
    line-height: 1.2;
    color: var(--el-text-color-primary);

    &--sm {
      font-size: 17px;
      line-height: 26px;
    }
  }
}
</style>
