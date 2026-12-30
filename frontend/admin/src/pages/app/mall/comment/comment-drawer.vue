<template>
  <ProModal
    v-model:visible="visible"
    :title="title"
    :config="{ component: 'drawer', drawer: { size: DRAWER_WIDTH } }"
    :close-guard="guard.allowClose"
  >
    <div class="space-y-4">
      <!-- 卡片 1：评论内容与审核 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]"
        >
          <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
            {{ $t("pages.mall.comment.title") }}
          </span>
          <span v-if="currentId" class="text-xs text-slate-400 tabular-nums">#{{ currentId }}</span>
        </div>

        <ElForm
          ref="formRef"
          :model="formData"
          :rules="formRules"
          label-position="top"
          class="drawer-form"
        >
          <ElFormItem :label="$t('pages.mall.comment.content')">
            <div class="readonly-content">{{ formData.content || "—" }}</div>
          </ElFormItem>

          <ElFormItem :label="$t('pages.mall.comment.status')" prop="status">
            <div class="status-segmented">
              <button
                v-for="opt in statusOptions"
                :key="opt.value"
                type="button"
                class="status-segmented__btn"
                :class="[`is-${opt.tone}`, { 'is-active': formData.status === opt.value }]"
                @click="formData.status = opt.value"
              >
                {{ opt.label }}
              </button>
            </div>
          </ElFormItem>
        </ElForm>
      </div>

      <!-- 卡片 2：已有回复与商家回复 -->
      <div
        class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
      >
        <div
          class="mb-3 flex items-center justify-between border-b border-slate-200 pb-2 dark:border-[#243247]"
        >
          <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
            {{ $t("pages.mall.comment.replySection") }}
          </span>
          <span class="text-xs text-slate-400 tabular-nums">
            {{ $t("pages.mall.comment.replyCount", { count: replies.length }) }}
          </span>
        </div>

        <div v-if="replies.length > 0" class="replies-list">
          <div v-for="r in replies" :key="r.id" class="reply-item">
            <div class="reply-item__meta">
              <span class="tabular-nums">#{{ r.id }}</span>
              <span class="reply-item__author">
                {{ r.createdBy ? $t("pages.mall.common.userRef", { id: r.createdBy }) : "—" }}
              </span>
              <span v-if="r.createdAt" class="reply-item__time tabular-nums">
                {{ String(r.createdAt).slice(0, 16).replace("T", " ") }}
              </span>
            </div>
            <div class="reply-item__content">{{ r.content }}</div>
          </div>
        </div>
        <div v-else class="replies-empty">{{ $t("pages.mall.comment.noReplies") }}</div>

        <ElForm :model="formData" label-position="top" class="drawer-form">
          <ElFormItem prop="replyContent">
            <template #label>
              <div class="flex w-full items-center justify-between">
                <span>{{ $t("pages.mall.comment.replyContent") }}</span>
                <AiGenerateButton
                  scene="REPLY"
                  :context="formData.content"
                  :default-topic="formData.content"
                  :label="$t('pages.mall.comment.aiReply')"
                  @generate="(txt) => (formData.replyContent = txt)"
                />
              </div>
            </template>
            <ElInput
              v-model="formData.replyContent"
              type="textarea"
              :rows="3"
              :maxlength="500"
              show-word-limit
              :placeholder="$t('pages.mall.comment.replyPlaceholder')"
            />
            <div class="form-tip">{{ $t("pages.mall.comment.replyTip") }}</div>
          </ElFormItem>

          <ElButton
            type="primary"
            :loading="replyLoading"
            :disabled="!formData.replyContent.trim()"
            @click="handleReply"
          >
            {{ $t("pages.mall.comment.replySubmit") }}
          </ElButton>
        </ElForm>
      </div>
    </div>

    <template #footer>
      <div class="drawer-footer">
        <ElButton @click="guard.requestClose(handleClose)">
          {{ $t("common.button.cancel") }}
        </ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ $t("pages.mall.comment.saveReviewStatus") }}
        </ElButton>
      </div>
    </template>
  </ProModal>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from "vue";
import { ElMessage, type FormInstance, type FormRules } from "element-plus";
import AiGenerateButton from "@/components/AiGenerateButton/index.vue";

import {
  useUpdateComment,
  useCreateComment,
  fetchGetComment,
  fetchListComments,
} from "@/api/composables";
import { PaginationQuery } from "@/core/transport/rest";
import { $t } from "@/core/i18n";
import { DRAWER_WIDTH } from "@/constants";
import ProModal from "@/components/Pro/ProModal/index.vue";
import { useDrawerCloseGuard } from "@/components/Pro/composables/use-drawer-close-guard";

const emit = defineEmits<{
  success: [];
}>();

const { mutateAsync: updateComment } = useUpdateComment();
const { mutateAsync: createComment } = useCreateComment();

const visible = ref(false);
const submitLoading = ref(false);
const replyLoading = ref(false);
const currentId = ref<number>();
const formRef = ref<FormInstance>();

const statusOptions = computed(() => [
  {
    value: "STATUS_PENDING",
    label: $t("pages.mall.comment.statusLabel.STATUS_PENDING"),
    tone: "warning",
  },
  {
    value: "STATUS_APPROVED",
    label: $t("pages.mall.comment.statusLabel.STATUS_APPROVED"),
    tone: "success",
  },
  {
    value: "STATUS_REJECTED",
    label: $t("pages.mall.comment.statusLabel.STATUS_REJECTED"),
    tone: "danger",
  },
  {
    value: "STATUS_SPAM",
    label: $t("pages.mall.comment.statusLabel.STATUS_SPAM"),
    tone: "info",
  },
]);

const parentContext = reactive<{
  objectId: number | undefined;
  contentType: string;
}>({
  objectId: undefined,
  contentType: "CONTENT_TYPE_PRODUCT",
});

const replies = ref<
  Array<{ id?: number; content?: string; createdBy?: number; createdAt?: string }>
>([]);

const formData = reactive<{
  content: string;
  status: string;
  replyContent: string;
}>({
  content: "",
  status: "STATUS_PENDING",
  replyContent: "",
});

const formRules = computed<FormRules>(() => ({
  status: [{ required: true, message: $t("common.validation.required"), trigger: "change" }],
}));

const title = computed(() => $t("pages.mall.comment.title"));

function loadReplies(commentId: number) {
  fetchListComments(
    new PaginationQuery({
      paging: { page: 1, pageSize: 50 },
      formValues: { parentId: commentId },
    })
  )
    .then((resp: any) => {
      replies.value = (resp.items ?? []) as Array<{
        id?: number;
        content?: string;
        createdBy?: number;
        createdAt?: string;
      }>;
    })
    .catch(() => {
      replies.value = [];
    });
}

const guard = useDrawerCloseGuard(() => ({ ...formData }));

function open(row?: any) {
  visible.value = true;

  if (row) {
    currentId.value = row.id;
    parentContext.objectId = row.objectId;
    parentContext.contentType = row.contentType || "CONTENT_TYPE_PRODUCT";
    loadReplies(row.id);
    fetchGetComment({ id: row.id })
      .then((resp: any) => {
        formData.content = resp.content ?? "";
        formData.status = resp.status ?? "STATUS_PENDING";
        parentContext.objectId = resp.objectId ?? parentContext.objectId;
        guard.syncBaseline();
      })
      .catch(() => {
        ElMessage.error($t("common.message.error"));
      });
  } else {
    currentId.value = undefined;
    resetForm();
  }

  guard.syncBaseline();
}

function handleClose() {
  visible.value = false;
  resetForm();
}

function resetForm() {
  formData.content = "";
  formData.status = "STATUS_PENDING";
  formData.replyContent = "";
  replies.value = [];
  parentContext.objectId = undefined;
  formRef.value?.clearValidate();
}

async function handleReply() {
  const content = formData.replyContent.trim();
  if (!content || !currentId.value) return;

  try {
    replyLoading.value = true;
    await createComment({
      objectId: parentContext.objectId,
      contentType: parentContext.contentType,
      parentId: currentId.value,
      content,
      status: "STATUS_APPROVED",
    } as any);
    ElMessage.success($t("pages.mall.comment.replySuccess"));
    formData.replyContent = "";
    loadReplies(currentId.value);
    emit("success");
  } catch {
    ElMessage.error($t("pages.mall.comment.replyFailed"));
  } finally {
    replyLoading.value = false;
  }
}

async function handleSubmit() {
  if (!formRef.value) return;

  try {
    await formRef.value.validate();
    submitLoading.value = true;

    await updateComment({ id: currentId.value!, values: { status: formData.status } });
    ElMessage.success($t("common.notification.updateSuccess"));

    emit("success");
    handleClose();
  } catch (error) {
    if (error !== false) {
      ElMessage.error($t("common.notification.updateFailed"));
    }
  } finally {
    submitLoading.value = false;
  }
}

watch(visible, (val) => {
  if (!val) resetForm();
});

defineExpose({
  open,
});
</script>

<style lang="scss" scoped>
.tabular-nums {
  font-variant-numeric: tabular-nums;
}

.drawer-form {
  :deep(.el-form-item__label) {
    font-size: 12.5px;
    font-weight: 500;
    color: var(--el-text-color-regular);
    padding-bottom: 6px;
  }
}

.readonly-content {
  width: 100%;
  max-height: 200px;
  overflow-y: auto;
  padding: 10px 14px;
  border-radius: 0 6px 6px 0;
  font-size: 13.5px;
  line-height: 1.65;
  color: var(--el-text-color-regular);
  background: var(--el-fill-color-lighter);
  border: none;
  border-left: 3px solid var(--el-border-color-darker);
  white-space: pre-wrap;
  word-break: break-word;

  html.dark & {
    background: rgba(148, 163, 184, 0.05);
    border-left-color: #3b82f6;
    color: #cbd5e1;
  }
}

.status-segmented {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  width: 100%;
  padding: 3px;
  border-radius: 8px;
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);

  html.dark & {
    background: rgba(148, 163, 184, 0.06);
    border-color: #243247;
  }

  &__btn {
    padding: 6px 8px;
    border: none;
    border-radius: 6px;
    font-size: 12.5px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
    background: transparent;
    cursor: pointer;
    transition: all 0.15s ease;

    &.is-active.is-warning {
      color: #fbbf24;
      background: rgba(245, 158, 11, 0.16);
    }

    &.is-active.is-success {
      color: #4ade80;
      background: rgba(34, 197, 94, 0.16);
    }

    &.is-active.is-danger {
      color: #fb7185;
      background: rgba(244, 63, 94, 0.16);
    }

    &.is-active.is-info {
      color: #cbd5e1;
      background: rgba(148, 163, 184, 0.18);
    }
  }
}

.replies-list {
  width: 100%;
  max-height: 220px;
  overflow-y: auto;
  margin-bottom: 14px;
  border: 1px solid var(--el-border-color-lighter);
  border-radius: 6px;

  html.dark & {
    border-color: #243247;
  }
}

.reply-item {
  padding: 10px 12px;

  & + & {
    border-top: 1px solid var(--el-border-color-extra-light);

    html.dark & {
      border-top-color: #243247;
    }
  }

  &__meta {
    display: flex;
    gap: 8px;
    font-size: 11.5px;
    color: var(--el-text-color-secondary);
  }

  &__content {
    margin-top: 4px;
    font-size: 13px;
    line-height: 1.5;
    color: var(--el-text-color-primary);
    white-space: pre-wrap;
    word-break: break-word;
  }
}

.replies-empty {
  width: 100%;
  margin-bottom: 14px;
  padding: 14px;
  text-align: center;
  font-size: 12px;
  color: var(--el-text-color-secondary);
  background: var(--el-fill-color-lighter);
  border-radius: 6px;

  html.dark & {
    background: var(--dark-bg-drawer-input);
  }
}

.form-tip {
  width: 100%;
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.4;
  color: var(--el-text-color-secondary);
}

.drawer-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
</style>
