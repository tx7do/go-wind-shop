<template>
  <div class="app-container product-edit-page">
    <!-- 顶部粘性操作栏（单一保存入口，消除原顶部/底部双确定按钮） -->
    <div class="editor-topbar">
      <div class="editor-topbar__left">
        <ElButton text class="back-btn" @click="handleCancel">
          <IconifyIcon icon="lucide:arrow-left" width="18" height="18" />
        </ElButton>
        <div class="editor-topbar__title-group">
          <div class="editor-topbar__title-row">
            <span class="editor-topbar__title">{{ pageTitle }}</span>
            <ElTag v-if="!isCreate" size="small" effect="plain" type="info" class="tabular-nums">
              #{{ currentId }}
            </ElTag>
            <ElTag size="small" effect="plain" :type="statusTagType(formData.status)">
              {{ statusLabel(formData.status) }}
            </ElTag>
          </div>
          <span v-if="!isCreate && formData.name" class="editor-topbar__sub">
            {{ formData.name }}
          </span>
        </div>
      </div>

      <div class="editor-topbar__right">
        <div class="section-switch">
          <button
            type="button"
            class="section-switch__btn"
            :class="{ 'is-active': activeTab === 'content' }"
            @click="activeTab = 'content'"
          >
            <IconifyIcon icon="lucide:file-text" width="14" height="14" />
            <span>{{ $t("pages.mall.product.tabContent") }}</span>
          </button>
          <button
            type="button"
            class="section-switch__btn"
            :class="{ 'is-active': activeTab === 'sales' }"
            @click="handleOpenSalesTab"
          >
            <IconifyIcon icon="lucide:layers" width="14" height="14" />
            <span>{{ $t("pages.mall.product.tabSales") }}</span>
          </button>
        </div>

        <ElButton @click="handleCancel">{{ $t("common.button.cancel") }}</ElButton>
        <ElButton type="primary" :loading="submitLoading" @click="handleSubmit">
          {{ isCreate ? $t("pages.mall.product.button.create") : $t("pages.mall.product.saveProduct") }}
        </ElButton>
      </div>
    </div>

    <!-- ── 视图 1：基础信息 + 图文详情（现代双栏布局） ── -->
    <div v-show="activeTab === 'content'" class="editor-grid">
      <!-- 左侧主内容区 -->
      <div class="editor-main">
        <!-- 卡片 1：多语言基本信息 -->
        <section
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 flex flex-wrap items-center justify-between gap-2 border-b border-slate-200 pb-2.5 dark:border-[#243247]"
          >
            <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
              {{ $t("pages.mall.product.basicMultilingual") }}
            </span>

            <!-- 可扩展语言选择器：无论 2 种还是 30 种语言始终单行，带完成度徽标与搜索 -->
            <div class="lang-switcher">
              <span class="lang-counter tabular-nums">
                {{
                  $t("pages.mall.product.filledCount", {
                    filled: filledLangCount,
                    total: languageOptions.length,
                  })
                }}
              </span>
              <ElButton
                size="small"
                :loading="translateLoading"
                @click="handleOneClickTranslate"
              >
                <IconifyIcon icon="lucide:languages" class="mr-1 h-3.5 w-3.5" />
                {{ $t("pages.mall.product.oneClickTranslate") }}
              </ElButton>
              <ElSelect
                :model-value="editingLocale"
                size="small"
                filterable
                style="width: 176px"
                @change="handleEditingLocaleChange"
              >
                <template #prefix>
                  <span
                    class="lang-pill__dot"
                    :class="currentLangFilled ? 'is-filled' : 'is-empty'"
                  />
                </template>
                <ElOption
                  v-for="lang in languageOptions"
                  :key="lang.code"
                  :value="lang.code"
                  :label="lang.label"
                >
                  <div class="lang-option">
                    <div class="lang-option__left">
                      <span
                        class="lang-pill__dot"
                        :class="lang.hasTranslation ? 'is-filled' : 'is-empty'"
                      />
                      <span>{{ lang.label }}</span>
                    </div>
                    <span class="lang-option__meta">
                      {{ lang.hasTranslation ? $t("pages.mall.product.filledTag") : lang.code }}
                    </span>
                  </div>
                </ElOption>
              </ElSelect>
            </div>
          </div>

          <ElForm
            ref="formRef"
            :model="formData"
            :rules="formRules"
            label-position="top"
            class="editor-form"
          >
            <div class="grid grid-cols-1 gap-x-4 sm:grid-cols-3">
              <ElFormItem :label="$t('pages.mall.product.name')" prop="name" class="sm:col-span-2">
                <ElInput
                  v-model="formData.name"
                  :placeholder="$t('pages.mall.product.namePlaceholder')"
                  maxlength="200"
                  clearable
                />
              </ElFormItem>

              <ElFormItem :label="$t('pages.mall.product.slug')" prop="slug">
                <ElInput
                  v-model="formData.slug"
                  :placeholder="$t('pages.mall.product.slugPlaceholder')"
                  maxlength="200"
                  clearable
                />
              </ElFormItem>
            </div>

            <ElFormItem :label="$t('pages.mall.product.shortDescription')" prop="shortDescription">
              <ElInput
                v-model="formData.shortDescription"
                type="textarea"
                :rows="3"
                :placeholder="$t('pages.mall.product.shortDescPlaceholder')"
                maxlength="500"
                show-word-limit
              />
            </ElFormItem>
          </ElForm>
        </section>

        <!-- 卡片 2：图文详情（拉满剩余高度，与右栏底部齐平） -->
        <section
          class="editor-rich-card flex flex-1 flex-col rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 flex items-center justify-between gap-2 border-b border-slate-200 pb-2.5 dark:border-[#243247]"
          >
            <span class="text-xs font-semibold tracking-wider text-slate-500 uppercase dark:text-slate-400">
              {{ $t("pages.mall.product.longDescription") }}
            </span>
            <ElButton
              size="small"
              type="primary"
              plain
              :loading="aiCopyLoading"
              @click="handleAiGenerateCopy"
            >
              <IconifyIcon icon="lucide:sparkles" class="mr-1 h-3.5 w-3.5" />
              {{ $t("pages.mall.product.aiGenerate") }}
            </ElButton>
          </div>
          <div class="editor-rich-body">
            <Editor
              v-model="formData.longDescription"
              :editor-type="EditorType.RICH_TEXT"
              height="100%"
              :placeholder="$t('pages.mall.product.longDescPlaceholder')"
            />
          </div>
        </section>
      </div>

      <!-- 右侧粘性设置栏 -->
      <aside class="editor-side">
        <!-- 卡片 A：商品主图 -->
        <section
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.mall.product.coverImage") }}
          </div>

          <div class="cover-preview">
            <img
              v-if="formData.imageUrl && !imgBroken"
              :src="formData.imageUrl"
              alt="product cover"
              class="cover-preview__img"
              @error="imgBroken = true"
            />
            <div v-else class="cover-preview__empty">
              <IconifyIcon
                :icon="imgBroken ? 'lucide:image-off' : 'lucide:image'"
                width="28"
                height="28"
              />
              <span>
                {{
                  imgBroken
                    ? $t("pages.mall.product.coverLoadFailed")
                    : $t("pages.mall.product.coverEmpty")
                }}
              </span>
            </div>
          </div>

          <ElInput
            v-model="formData.imageUrl"
            :placeholder="$t('pages.mall.product.coverUrlPlaceholder')"
            clearable
            class="mt-3"
            @input="imgBroken = false"
          />
        </section>

        <!-- 卡片 B：发布设置 -->
        <section
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.mall.product.publishSettings") }}
          </div>

          <ElForm :model="formData" label-position="top" class="editor-form">
            <ElFormItem :label="$t('pages.mall.product.status')">
              <div class="status-segmented">
                <button
                  v-for="opt in statusOptions"
                  :key="opt.value"
                  type="button"
                  class="status-segmented__btn"
                  :class="[
                    `is-${opt.tone}`,
                    { 'is-active': formData.status === opt.value },
                  ]"
                  @click="formData.status = opt.value"
                >
                  {{ opt.label }}
                </button>
              </div>
            </ElFormItem>

            <ElFormItem :label="$t('common.table.sortOrder')">
              <ElInputNumber
                v-model="formData.sortOrder"
                :min="1"
                :max="9999"
                style="width: 100%"
              />
            </ElFormItem>
          </ElForm>
        </section>

        <!-- 卡片 C：商品归属（修复子类目显示原始 ID 106 的问题） -->
        <section
          class="rounded-lg border border-slate-200 bg-slate-50/70 p-4 dark:border-[#243247] dark:bg-[#0f172a]/55"
        >
          <div
            class="mb-3 border-b border-slate-200 pb-2 text-xs font-semibold tracking-wider text-slate-500 uppercase dark:border-[#243247] dark:text-slate-400"
          >
            {{ $t("pages.mall.product.ownership") }}
          </div>

          <ElForm :model="formData" label-position="top" class="editor-form">
            <ElFormItem :label="$t('pages.mall.product.category')">
              <ElTreeSelect
                v-model="formData.categoryId"
                :data="categoryTreeOptions"
                :props="{ label: 'label', children: 'children' }"
                :placeholder="$t('pages.mall.product.categoryPlaceholder')"
                clearable
                filterable
                check-strictly
                default-expand-all
                style="width: 100%"
              />
            </ElFormItem>

            <ElFormItem :label="$t('pages.mall.product.brand')">
              <ElSelect
                v-model="formData.brandId"
                :placeholder="$t('pages.mall.product.brandPlaceholder')"
                clearable
                filterable
                style="width: 100%"
              >
                <ElOption
                  v-for="item in brandOptions"
                  :key="item.value"
                  :label="item.label"
                  :value="item.value"
                />
              </ElSelect>
            </ElFormItem>
          </ElForm>
        </section>
      </aside>
    </div>

    <!-- ── 视图 2：销售信息（属性规格 + SKU 矩阵） ── -->
    <div v-show="activeTab === 'sales'" class="sales-tab-wrap">
      <StepSalesInfo
        ref="salesStepRef"
        :product-id="currentId"
        @loaded="handleSalesLoaded"
      />
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, onMounted } from "vue";
import { useRoute, useRouter, onBeforeRouteLeave } from "vue-router";
import { ElMessage, ElMessageBox, type FormInstance, type FormRules } from "element-plus";

import {
  useCreateProduct,
  useUpdateProduct,
  fetchGetProduct,
  fetchListProducts,
  fetchListCategories,
  fetchListBrands,
  fetchListLanguages,
} from "@/api/composables";
import { Editor, EditorType } from "@/components/Editor";
import { $t, useI18n } from "@/core/i18n";
import { PaginationQuery } from "@/core/transport/rest";
import { generateAiText } from "@/api/composables/ai-chat";
import { translateText } from "@/api/composables/translator";
import { Icon as IconifyIcon } from "@iconify/vue";
import StepSalesInfo from "./steps/StepSalesInfo.vue";

defineOptions({ name: "MallProductEdit" });

const route = useRoute();
const router = useRouter();
const { locale } = useI18n();

const { mutateAsync: createProduct } = useCreateProduct();
const { mutateAsync: updateProduct } = useUpdateProduct();

const currentId = ref<number | undefined>(route.params.id ? Number(route.params.id) : undefined);
const isCreate = computed(() => !currentId.value);
const imgBroken = ref(false);

const pageTitle = computed(() =>
  isCreate.value ? $t("pages.mall.product.button.create") : $t("pages.mall.product.button.update")
);

// 支持外部 ?step=1 直接打开「销售与 SKU」视图
const initialStep = Number(route.query.step);
const activeTab = ref<"content" | "sales">(initialStep === 1 ? "sales" : "content");

const salesStepRef = ref<InstanceType<typeof StepSalesInfo>>();
const submitLoading = ref(false);
const formRef = ref<FormInstance>();

const categoryTreeOptions = ref<any[]>([]);
const categoryLabelMap = ref<Map<number, string>>(new Map());
const brandOptions = ref<{ value: any; label: string }[]>([]);

const statusOptions = computed(() => [
  { value: "PRODUCT_STATUS_DRAFT", label: $t("common.status.draft"), tone: "warning" },
  { value: "PRODUCT_STATUS_ACTIVE", label: $t("common.status.active"), tone: "success" },
  { value: "PRODUCT_STATUS_INACTIVE", label: $t("common.status.inactive"), tone: "info" },
]);

function statusLabel(status: string): string {
  return statusOptions.value.find((s) => s.value === status)?.label ?? $t("common.text.unknown");
}

function statusTagType(status: string): "success" | "warning" | "info" {
  if (status === "PRODUCT_STATUS_ACTIVE") return "success";
  if (status === "PRODUCT_STATUS_DRAFT") return "warning";
  return "info";
}

// ── 多语言切换（当前界面语言置顶） ──
const editingLocale = ref(locale.value);
const languages = ref<any[]>([]);
const languageOptions = computed(() =>
  languages.value
    .map((l: any) => ({
      code: l.languageCode,
      label: l.nativeName || l.languageName || l.languageCode,
      hasTranslation:
        (formData.translations || []).some(
          (t: any) => t?.languageCode === l.languageCode && !!t?.name
        ) ||
        (isCreate.value && l.languageCode === editingLocale.value && !!formData.name),
    }))
    .sort((a, b) => {
      if (a.code === locale.value) return -1;
      if (b.code === locale.value) return 1;
      if (a.hasTranslation !== b.hasTranslation) return a.hasTranslation ? -1 : 1;
      return 0;
    })
);

const filledLangCount = computed(() => languageOptions.value.filter((l) => l.hasTranslation).length);
const currentLangFilled = computed(
  () => languageOptions.value.find((l) => l.code === editingLocale.value)?.hasTranslation ?? false
);

async function loadLanguages() {
  try {
    const resp = await fetchListLanguages(
      new PaginationQuery({ paging: { page: 1, pageSize: 999 } })
    );
    languages.value = (resp.items || [])
      .filter((l: any) => l.isEnabled === true)
      .sort((a: any, b: any) => {
        if (a.languageCode === locale.value) return -1;
        if (b.languageCode === locale.value) return 1;
        return 0;
      });
  } catch {
    languages.value = [];
  }
}

function handleEditingLocaleChange(newLocale: string) {
  if (!newLocale || newLocale === editingLocale.value) return;
  syncLocaleIntoTranslations(editingLocale.value);
  editingLocale.value = newLocale;
  loadLocaleIntoForm(newLocale);
}

function loadLocaleIntoForm(code: string) {
  const entry = (formData.translations || []).find((t: any) => t?.languageCode === code);
  formData.name = entry?.name ?? "";
  formData.slug = entry?.slug ?? "";
  formData.shortDescription = entry?.shortDescription ?? "";
  formData.longDescription = entry?.longDescription ?? "";
  formRef.value?.clearValidate();
}

function syncLocaleIntoTranslations(code: string) {
  if (!Array.isArray(formData.translations)) {
    formData.translations = [];
  }
  const empty =
    !formData.name && !formData.slug && !formData.shortDescription && !formData.longDescription;
  let entry = formData.translations.find((t: any) => t?.languageCode === code);
  if (!entry) {
    if (empty) return;
    entry = { languageCode: code };
    formData.translations.push(entry);
  }
  entry.name = formData.name;
  entry.slug = formData.slug;
  entry.shortDescription = formData.shortDescription;
  entry.longDescription = formData.longDescription;
}

const formData = reactive<{
  name: string;
  slug: string;
  shortDescription: string;
  longDescription: string;
  status: string;
  categoryId: any;
  brandId: any;
  sortOrder: number;
  imageUrl: string;
  translations: any[];
}>({
  name: "",
  slug: "",
  shortDescription: "",
  longDescription: "",
  status: "PRODUCT_STATUS_DRAFT",
  categoryId: undefined,
  brandId: undefined,
  sortOrder: 1,
  imageUrl: "",
  translations: [],
});

const formRules = computed<FormRules>(() => ({
  name: [{ required: true, message: $t("pages.mall.product.nameRequired"), trigger: "blur" }],
  status: [{ required: true, message: $t("common.validation.selectRequired"), trigger: "change" }],
}));

// ── 一键翻译（从已有非空语言翻译到当前语言） ──
const translateLoading = ref(false);

async function handleOneClickTranslate() {
  syncLocaleIntoTranslations(editingLocale.value);
  const targetLang = editingLocale.value;
  const source = (formData.translations || []).find(
    (t: any) =>
      t?.languageCode &&
      t.languageCode !== targetLang &&
      (String(t.name || "").trim() ||
        String(t.shortDescription || "").trim() ||
        String(t.longDescription || "").trim())
  );
  if (!source) {
    ElMessage.warning($t("pages.mall.product.translateNeedSource"));
    return;
  }

  translateLoading.value = true;
  try {
    const srcLang = source.languageCode;
    const [name, shortDescription, longDescription] = await Promise.all([
      source.name
        ? translateText({ sourceLanguage: srcLang, targetLanguage: targetLang, content: source.name })
        : Promise.resolve(""),
      source.shortDescription
        ? translateText({ sourceLanguage: srcLang, targetLanguage: targetLang, content: source.shortDescription })
        : Promise.resolve(""),
      source.longDescription
        ? translateText({ sourceLanguage: srcLang, targetLanguage: targetLang, content: source.longDescription })
        : Promise.resolve(""),
    ]);
    if (name) formData.name = name;
    if (shortDescription) formData.shortDescription = shortDescription;
    if (longDescription) formData.longDescription = longDescription;
    syncLocaleIntoTranslations(targetLang);
    ElMessage.success($t("pages.mall.product.translateSuccess", { src: srcLang, target: targetLang }));
  } catch (err) {
    console.error("one-click translate failed:", err);
    ElMessage.error($t("pages.mall.product.translateFailed"));
  } finally {
    translateLoading.value = false;
  }
}

// ── AI 文案生成 ──
const aiCopyLoading = ref(false);

async function handleAiGenerateCopy() {
  const name = formData.name.trim();
  const shortDescription = formData.shortDescription.trim();
  const longDescription = formData.longDescription.trim();
  if (!name && !shortDescription) {
    ElMessage.warning($t("pages.mall.product.aiNeedName"));
    return;
  }
  if (
    (shortDescription || longDescription) &&
    !(await ElMessageBox.confirm($t("pages.mall.product.aiOverwriteConfirm"), {
      type: "warning",
    }).catch(() => false))
  ) {
    return;
  }

  const categoryLabel = categoryLabelMap.value.get(Number(formData.categoryId)) ?? "";
  const brandLabel = brandOptions.value.find((b) => b.value === formData.brandId)?.label ?? "";

  aiCopyLoading.value = true;
  try {
    const resp: any = await generateAiText({
      system:
        "你是电商文案专家。根据商品信息输出 JSON 对象：" +
        '{"shortDescription": "60字左右的中文卖点简述", "longDescription": "300字左右的中文商品详情，用简单 HTML 段落书写（只允许 <p> 标签分段，如 "<p>第一段</p><p>第二段</p>"，禁止其他标签与属性）}。' +
        "只输出 JSON 本身，不要 Markdown 代码块标记或任何解释。",
      prompt:
        `商品名称：${name || "（未命名，参考下方提示）"}\n` +
        (categoryLabel ? `分类：${categoryLabel}\n` : "") +
        (brandLabel ? `品牌：${brandLabel}\n` : "") +
        (shortDescription ? `已有简述（可参考扩展）：${shortDescription}\n` : ""),
      maxTokens: 1200,
    });

    const text = String(resp?.text ?? "");
    const begin = text.indexOf("{");
    const end = text.lastIndexOf("}");
    if (!text || begin < 0 || end <= begin) {
      throw new Error("invalid ai output");
    }
    const parsed = JSON.parse(text.slice(begin, end + 1));
    if (parsed.shortDescription) formData.shortDescription = String(parsed.shortDescription);
    if (parsed.longDescription) formData.longDescription = String(parsed.longDescription);
    ElMessage.success($t("pages.mall.product.aiGenerateSuccess"));
  } catch {
    ElMessage.error($t("pages.mall.product.aiGenerateFailed"));
  } finally {
    aiCopyLoading.value = false;
  }
}

function getTranslationField(row: any, field: string): string {
  const translations = Array.isArray(row?.translations) ? row.translations : [];
  const matched =
    translations.find((t: any) => t?.languageCode === locale.value) || translations[0];
  return matched?.[field] ?? "";
}

// 递归构建类目树选项（修复子类目在 ElSelect 中显示原始 ID 106 的问题）
function buildCategoryTree(items: any[], labelMap: Map<number, string>): any[] {
  const nested = items.some((it) => Array.isArray(it?.children) && it.children.length > 0);
  if (nested) {
    const convert = (list: any[]): any[] =>
      list.map((c) => {
        const label = getTranslationField(c, "name") || `#${c.id}`;
        labelMap.set(Number(c.id), label);
        return {
          value: Number(c.id),
          label,
          children: Array.isArray(c.children) && c.children.length > 0 ? convert(c.children) : undefined,
        };
      });
    return convert(items);
  }
  const nodeMap = new Map<number, any>();
  const roots: any[] = [];
  items.forEach((c) => {
    const label = getTranslationField(c, "name") || `#${c.id}`;
    labelMap.set(Number(c.id), label);
    nodeMap.set(Number(c.id), { value: Number(c.id), label, children: [] });
  });
  items.forEach((c) => {
    const node = nodeMap.get(Number(c.id));
    const pid = c.parentId ? Number(c.parentId) : 0;
    if (pid && nodeMap.has(pid)) {
      nodeMap.get(pid).children.push(node);
    } else if (node) {
      roots.push(node);
    }
  });
  return roots;
}

async function loadOptions() {
  try {
    const [catResp, brandResp] = await Promise.all([
      fetchListCategories(new PaginationQuery({ paging: { page: 1, pageSize: 999 } })),
      fetchListBrands(new PaginationQuery({ paging: { page: 1, pageSize: 999 } })),
    ]);
    const labelMap = new Map<number, string>();
    categoryTreeOptions.value = buildCategoryTree((catResp.items || []) as any[], labelMap);
    categoryLabelMap.value = labelMap;
    brandOptions.value = ((brandResp.items || []) as any[]).map((b) => ({
      value: b.id,
      label: getTranslationField(b, "name") || `#${b.id}`,
    }));
  } catch {
    categoryTreeOptions.value = [];
    brandOptions.value = [];
  }
}

async function loadProduct() {
  if (isCreate.value || !currentId.value) return;
  try {
    const resp: any = await fetchGetProduct({ id: String(currentId.value) });
    formData.translations = Array.isArray(resp.translations) ? resp.translations : [];
    loadLocaleIntoForm(editingLocale.value);
    formData.status = resp.status ?? "PRODUCT_STATUS_DRAFT";
    formData.categoryId = resp.categoryId !== undefined && resp.categoryId !== null ? Number(resp.categoryId) : undefined;
    formData.brandId = resp.brandId;
    formData.sortOrder = resp.sortOrder ?? 1;
    formData.imageUrl = resp.imageUrl ?? "";
    imgBroken.value = false;
    formBaseline = formSnapshot();
  } catch {
    ElMessage.error($t("common.message.error"));
    handleCancel();
  }
}

// ── 脏数据守卫 ──
let formBaseline = "";

function handleSalesLoaded() {
  formBaseline = formSnapshot();
}

function formSnapshot(): string {
  const { status, categoryId, brandId, sortOrder, imageUrl, translations } = formData;
  return JSON.stringify({
    basic: { status, categoryId, brandId, sortOrder, imageUrl, translations },
    sales: salesStepRef.value?.snapshot() ?? "",
  });
}

function isFormDirty(): boolean {
  return formBaseline !== "" && formSnapshot() !== formBaseline;
}

async function confirmDiscard(): Promise<boolean> {
  if (!isFormDirty()) return true;
  try {
    await ElMessageBox.confirm($t("pages.mall.product.discardConfirm"), { type: "warning" });
    return true;
  } catch {
    return false;
  }
}

async function handleCancel() {
  if (!(await confirmDiscard())) return;
  router.push("/mall/products");
}

onBeforeRouteLeave(async () => {
  return await confirmDiscard();
});

async function createProductAndGetId(values: Record<string, any>): Promise<number> {
  const beforeQuery = new PaginationQuery({
    paging: { page: 1, pageSize: 50 },
    orderBy: ["-created_at"],
  });
  const before: any = await fetchListProducts(beforeQuery);
  const beforeIds = new Set(((before?.items ?? []) as any[]).map((i) => String(i.id)));

  await createProduct(values);

  const afterQuery = new PaginationQuery({
    paging: { page: 1, pageSize: 10 },
    orderBy: ["-created_at"],
  });
  const after: any = await fetchListProducts(afterQuery);
  const hit = ((after?.items ?? []) as any[]).find((i) => !beforeIds.has(String(i.id)));
  if (!hit?.id) throw new Error("created product not found");
  return Number(hit.id);
}

async function saveProduct(): Promise<boolean> {
  if (!formRef.value) return false;
  try {
    await formRef.value.validate();
  } catch {
    activeTab.value = "content";
    return false;
  }

  submitLoading.value = true;
  try {
    syncLocaleIntoTranslations(editingLocale.value);
    const values: Record<string, any> = { ...formData };
    delete values.name;
    delete values.slug;
    delete values.shortDescription;
    delete values.longDescription;

    if (isCreate.value) {
      currentId.value = await createProductAndGetId(values);
      ElMessage.success($t("common.notification.createSuccess"));
    } else {
      await updateProduct({ id: currentId.value!, values });
      ElMessage.success($t("common.notification.updateSuccess"));
    }
    formBaseline = formSnapshot();
    return true;
  } catch {
    ElMessage.error(
      isCreate.value
        ? $t("common.notification.createFailed")
        : $t("common.notification.updateFailed")
    );
    return false;
  } finally {
    submitLoading.value = false;
  }
}

// 切到「销售与 SKU」：新建商品先引导自动建档，无需多余向导步骤
async function handleOpenSalesTab() {
  if (activeTab.value === "sales") return;
  if (isCreate.value) {
    ElMessage.info($t("pages.mall.product.creatingDraftForSku"));
    if (!(await saveProduct())) return;
  }
  activeTab.value = "sales";
}

async function handleSubmit() {
  if (!(await saveProduct())) return;
  if (salesStepRef.value && !isCreate.value) {
    const salesOk = await salesStepRef.value.persistAll();
    if (!salesOk) {
      activeTab.value = "sales";
      return;
    }
  }
  formBaseline = formSnapshot();
  ElMessage.success($t("common.notification.updateSuccess"));
  router.push("/mall/products");
}

onMounted(() => {
  loadOptions();
  loadLanguages();
  loadProduct();
  if (isCreate.value) {
    formBaseline = formSnapshot();
  }
});
</script>

<style lang="scss" scoped>
.product-edit-page {
  padding: 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.tabular-nums {
  font-variant-numeric: tabular-nums;
}

/* ---------- 顶部粘性操作栏 ---------- */
.editor-topbar {
  position: sticky;
  top: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: 12px;
  padding: 12px 18px;
  border-radius: 10px;
  background: var(--el-bg-color-overlay);
  border: 1px solid var(--el-border-color-lighter);
  backdrop-filter: blur(8px);

  html.dark & {
    background: rgba(17, 24, 39, 0.92);
    border-color: #243247;
  }

  &__left {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }

  &__title-group {
    display: flex;
    flex-direction: column;
    gap: 2px;
    min-width: 0;
  }

  &__title-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  &__title {
    font-size: 16px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }

  &__sub {
    font-size: 12px;
    color: var(--el-text-color-secondary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &__right {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
  }
}

.back-btn {
  padding: 6px;
  height: 32px;
  width: 32px;
}

/* ---------- 分区视图切换胶囊 ---------- */
.section-switch {
  display: inline-flex;
  padding: 3px;
  border-radius: 8px;
  background: var(--el-fill-color-light);
  border: 1px solid var(--el-border-color-lighter);
  margin-right: 6px;

  html.dark & {
    background: rgba(148, 163, 184, 0.06);
    border-color: #243247;
  }

  &__btn {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 12px;
    border: 1px solid transparent;
    border-radius: 6px;
    font-size: 12.5px;
    font-weight: 500;
    color: var(--el-text-color-secondary);
    background: transparent;
    cursor: pointer;
    transition: all 0.15s ease;

    &:hover {
      color: var(--el-text-color-primary);
    }

    &.is-active {
      color: var(--el-color-primary);
      background: var(--el-bg-color-overlay);
      border-color: var(--el-color-primary-light-5);
      box-shadow: 0 1px 2px rgba(0, 0, 0, 0.06);

      html.dark & {
        background: rgba(59, 130, 246, 0.16);
        border-color: rgba(59, 130, 246, 0.35);
        color: #60a5fa;
        box-shadow: none;
      }
    }
  }
}

/* ---------- 现代双栏主体 ---------- */
.editor-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.9fr) minmax(300px, 0.95fr);
  gap: 16px;
  align-items: stretch;

  @media (max-width: 1080px) {
    grid-template-columns: 1fr;
  }
}

.editor-main {
  display: flex;
  flex-direction: column;
  gap: 16px;
  min-width: 0;
  height: 100%;
}

.editor-rich-card {
  min-height: 460px;
}

.editor-rich-body {
  display: flex;
  flex-direction: column;
  flex: 1;
  min-height: 420px;

  > * {
    flex: 1;
    min-height: 420px;
    height: 100% !important;
  }
}

.editor-side {
  display: flex;
  flex-direction: column;
  gap: 16px;
  position: sticky;
  top: 76px;
  min-width: 0;
}

.editor-form {
  :deep(.el-form-item:last-child) {
    margin-bottom: 0;
  }

  :deep(.el-form-item__label) {
    font-size: 12.5px;
    font-weight: 500;
    color: var(--el-text-color-regular);
    padding-bottom: 6px;
  }
}

/* ---------- 可扩展语言选择器 ---------- */
.lang-switcher {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.lang-counter {
  font-size: 11.5px;
  font-weight: 500;
  color: var(--el-text-color-secondary);
  padding: 2px 8px;
  border-radius: 999px;
  background: var(--el-fill-color-light);

  html.dark & {
    background: rgba(255, 255, 255, 0.06);
  }
}

.lang-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  width: 100%;

  &__left {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }

  &__meta {
    font-size: 11px;
    color: var(--el-text-color-secondary);
  }
}

.lang-pill {
  &__dot {
    display: inline-block;
    width: 6px;
    height: 6px;
    border-radius: 999px;
    flex-shrink: 0;

    &.is-filled {
      background: #10b981;
    }

    &.is-empty {
      background: #f43f5e;
    }
  }
}

/* ---------- 商品主图预览 ---------- */
.cover-preview {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  aspect-ratio: 16 / 10;
  border-radius: 8px;
  overflow: hidden;
  border: 1px solid var(--el-border-color-lighter);
  background: var(--el-fill-color-light);

  html.dark & {
    background: var(--dark-bg-drawer-input);
    border-color: #243247;
  }

  &__img {
    width: 100%;
    height: 100%;
    object-fit: cover;
  }

  &__empty {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--el-text-color-placeholder);
  }
}

/* ---------- 状态分段切换 ---------- */
.status-segmented {
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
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

    &.is-active.is-success {
      color: #4ade80;
      background: rgba(34, 197, 94, 0.16);
    }

    &.is-active.is-warning {
      color: #fbbf24;
      background: rgba(245, 158, 11, 0.16);
    }

    &.is-active.is-info {
      color: #cbd5e1;
      background: rgba(148, 163, 184, 0.18);
    }
  }
}

.sales-tab-wrap {
  min-width: 0;
}
</style>
