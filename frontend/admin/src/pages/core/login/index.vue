<template>
  <div class="login-layout">
    <!-- 顶部工具栏（对齐 react：仅右上角主题/语言，不放品牌信息） -->
    <div class="login-header">
      <div class="header-right">
        <ThemeSwitch class="header-icon" />
        <LangSelect class="header-icon" size="text-20px" />
      </div>
    </div>

    <!-- 主内容区 -->
    <div class="login-content">
      <!-- 左侧品牌展示 -->
      <div class="login-brand">
        <div class="brand-grid" />
        <div class="brand-orb brand-orb--primary" />
        <div class="brand-orb brand-orb--accent" />

        <div class="brand-shell">
          <!-- 顶部品牌标识条 -->
          <div class="brand-topbar">
            <div class="brand-logo-mark">
              <MallIcon class="brand-logo-svg" />
            </div>
            <span class="brand-logo-name">GoWind Shop</span>
            <span class="brand-env-badge">Enterprise Commerce</span>
          </div>

          <!-- 中部主视觉与核心能力矩阵 -->
          <div class="brand-main">
            <div class="brand-eyebrow">
              <span class="brand-eyebrow__dot" />
              <span>{{ t("core.login.brandWordmark", "CROSS-BORDER COMMERCE PLATFORM") }}</span>
            </div>

            <div class="brand-hero-row">
              <div class="brand-hero-text">
                <h1 class="brand-title">
                  {{ t("core.login.brandTitle") }}
                </h1>
                <p class="brand-desc">
                  {{ t("core.login.brandDesc") }}
                </p>
              </div>
              <div class="brand-hero-visual">
                <div class="visual-halo" />
                <MallIcon class="slogan-icon" />
              </div>
            </div>

            <!-- 2×2 商城核心能力卡片 -->
            <div class="brand-cards">
              <div class="brand-cap-card">
                <div class="brand-cap-card__icon brand-cap-card__icon--blue">
                  <Icon icon="lucide:package" width="18" height="18" />
                </div>
                <div class="brand-cap-card__body">
                  <div class="brand-cap-card__title">{{ t("core.login.capSkuTitle") }}</div>
                  <div class="brand-cap-card__desc">{{ t("core.login.capSkuDesc") }}</div>
                </div>
              </div>

              <div class="brand-cap-card">
                <div class="brand-cap-card__icon brand-cap-card__icon--emerald">
                  <Icon icon="lucide:credit-card" width="18" height="18" />
                </div>
                <div class="brand-cap-card__body">
                  <div class="brand-cap-card__title">{{ t("core.login.capTradeTitle") }}</div>
                  <div class="brand-cap-card__desc">{{ t("core.login.capTradeDesc") }}</div>
                </div>
              </div>

              <div class="brand-cap-card">
                <div class="brand-cap-card__icon brand-cap-card__icon--amber">
                  <Icon icon="lucide:sparkles" width="18" height="18" />
                </div>
                <div class="brand-cap-card__body">
                  <div class="brand-cap-card__title">{{ t("core.login.capMarketingTitle") }}</div>
                  <div class="brand-cap-card__desc">{{ t("core.login.capMarketingDesc") }}</div>
                </div>
              </div>

              <div class="brand-cap-card">
                <div class="brand-cap-card__icon brand-cap-card__icon--violet">
                  <Icon icon="lucide:shield-check" width="18" height="18" />
                </div>
                <div class="brand-cap-card__body">
                  <div class="brand-cap-card__title">{{ t("core.login.capSecurityTitle") }}</div>
                  <div class="brand-cap-card__desc">{{ t("core.login.capSecurityDesc") }}</div>
                </div>
              </div>
            </div>

            <!-- 底部能力标签栏 -->
            <div class="brand-stats">
              <div class="brand-stat">
                <span class="brand-stat__value">{{ t("core.login.statLangValue") }}</span>
                <span class="brand-stat__label">{{ t("core.login.statLangLabel") }}</span>
              </div>
              <div class="brand-stat__divider" />
              <div class="brand-stat">
                <span class="brand-stat__value">{{ t("core.login.statCurrencyValue") }}</span>
                <span class="brand-stat__label">CNY · USD · EUR</span>
              </div>
              <div class="brand-stat__divider" />
              <div class="brand-stat">
                <span class="brand-stat__value">{{ t("core.login.statAiValue") }}</span>
                <span class="brand-stat__label">{{ t("core.login.statAiLabel") }}</span>
              </div>
            </div>
          </div>

          <!-- 桌面端版权信息 -->
          <div class="brand-copyright">
            <el-text size="small">{{ t("core.login.copyright") }}</el-text>
          </div>
        </div>
      </div>

      <!-- 右侧登录表单 -->
      <div class="login-form-wrapper">
        <div class="login-form-container">
          <!-- 窄屏品牌头（桌面端左侧品牌区可见时隐藏） -->
          <div class="mobile-brand-header">
            <span class="mobile-brand-wordmark">GOWIND</span>
            <span class="mobile-brand-title">{{ t("core.login.brandTitle") }}</span>
          </div>

          <!-- 登录表单卡片（对齐 react：标题收进 24px 卡片内部） -->
          <div class="form-card">
            <!-- MFA/找回密码模式的标题/说明由各自面板自带，不再叠欢迎语 -->
            <div v-if="mode === 'login'" class="form-header">
              <template v-if="tenantBranding">
                <img
                  v-if="tenantBranding.logoUrl"
                  :src="tenantBranding.logoUrl"
                  :alt="tenantBranding.name"
                  class="tenant-logo"
                />
                <h2 class="form-title">{{ tenantBranding.name }}</h2>
                <p class="form-subtitle">{{ t("core.login.welcomeTitle") }}</p>
              </template>
              <template v-else>
                <h2 class="form-title">
                  {{ t("core.login.welcomeTitle") }}
                </h2>
                <p class="form-subtitle">{{ t("core.login.welcomeSubtitle") }}</p>
              </template>
            </div>

            <transition name="fade-slide" mode="out-in">
              <component
                :is="formComponents[mode]"
                class="auth-panel__form"
                @tenant-branding="tenantBranding = $event"
              />
            </transition>
          </div>

          <div v-if="mode === 'login'" class="form-admin-hint">
            {{ t("core.login.contactAdminHint") }}
          </div>
        </div>

        <!-- 窄屏（品牌区隐藏时）保留版权信息 -->
        <div class="form-copyright form-copyright-mobile">
          <el-text size="small">{{ t("core.login.copyright") }}</el-text>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Icon } from "@iconify/vue";
import ThemeSwitch from "@/components/ThemeSwitch/index.vue";
import MallIcon from "./icons/mall.vue";

const { t } = useI18n();

// mode：login = 账密登录；mfa = 二次验证（/auth/mfa-challenge 复用本壳，卡片内换面板）；
// forgot = 找回密码（/auth/forgot-password 复用本壳，对齐 react 基准）
const props = defineProps<{ mode?: "login" | "mfa" }>();
const mode = computed(() => props.mode ?? "login");

// 租户白标：由 Login 子组件在租户编号失焦时经 provide/inject 上报。
// 更简单的做法：白标状态放这里，经 props 传给子组件由其触发回调。
const tenantBranding = ref<{ found: boolean; name: string; logoUrl: string } | null>(null);

const formComponents = {
  login: defineAsyncComponent(() => import("./components/Login.vue")),
  mfa: defineAsyncComponent(() => import("./components/MfaChallenge.vue")),
};
</script>

<style lang="scss" scoped>
.login-layout {
  display: flex;
  flex-direction: column;
  width: 100%;
  min-height: 100vh;
  background-color: #0b0f19;

  html:not(.dark) & {
    background-color: #f7f9fc;
  }
}

// 顶部 Header
.login-header {
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding: 20px 40px;

  .header-right {
    display: flex;
    align-items: center;
    gap: 12px;

    .header-icon {
      display: inline-flex;
      align-items: center;
      justify-content: center;
      width: 32px;
      height: 32px;
      font-size: 18px;
      cursor: pointer;
      transition: opacity 0.3s ease;

      &:hover {
        opacity: 0.7;
      }
    }
  }
}

// 主内容区
.login-content {
  display: flex;
  flex: 1;
  min-height: 0;
}

// 左侧品牌展示
.login-brand {
  flex: 1;
  display: flex;
  flex-direction: column;
  padding: 40px 56px;
  background:
    radial-gradient(ellipse 80% 65% at 20% 25%, rgba(37, 99, 235, 0.22) 0%, transparent 65%),
    radial-gradient(ellipse 65% 55% at 85% 80%, rgba(16, 185, 129, 0.12) 0%, transparent 60%),
    linear-gradient(160deg, #0c1425 0%, #090f1d 60%, #080d18 100%);
  position: relative;
  overflow: hidden;

  html:not(.dark) & {
    background:
      radial-gradient(ellipse 80% 65% at 15% 20%, rgba(59, 130, 246, 0.14) 0%, transparent 65%),
      radial-gradient(ellipse 60% 50% at 85% 85%, rgba(16, 185, 129, 0.1) 0%, transparent 60%),
      linear-gradient(145deg, #f0f6ff 0%, #eaf2fd 52%, #e6f0fc 100%);
  }

  .brand-grid {
    position: absolute;
    inset: 0;
    pointer-events: none;
    background-size: 28px 28px;
    background-image: radial-gradient(rgba(148, 163, 184, 0.14) 1px, transparent 1px);
    mask-image: radial-gradient(ellipse 85% 80% at 45% 48%, #000 18%, transparent 88%);
    -webkit-mask-image: radial-gradient(ellipse 85% 80% at 45% 48%, #000 18%, transparent 88%);

    html:not(.dark) & {
      background-image: radial-gradient(rgba(15, 23, 42, 0.08) 1px, transparent 1px);
    }
  }

  .brand-orb {
    position: absolute;
    border-radius: 999px;
    filter: blur(80px);
    pointer-events: none;

    &--primary {
      width: 340px;
      height: 340px;
      top: -60px;
      left: -40px;
      background: rgba(59, 130, 246, 0.18);

      html:not(.dark) & {
        background: rgba(59, 130, 246, 0.14);
      }
    }

    &--accent {
      width: 280px;
      height: 280px;
      bottom: -40px;
      right: 40px;
      background: rgba(16, 185, 129, 0.12);

      html:not(.dark) & {
        background: rgba(16, 185, 129, 0.1);
      }
    }
  }

  .brand-shell {
    position: relative;
    z-index: 1;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    width: 100%;
    max-width: 680px;
    height: 100%;
    margin: 0 auto;
  }

  .brand-topbar {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .brand-logo-mark {
    display: flex;
    align-items: center;
    justify-content: center;
    width: 34px;
    height: 34px;
    border-radius: 9px;
    background: rgba(59, 130, 246, 0.14);
    border: 1px solid rgba(96, 165, 250, 0.25);

    html:not(.dark) & {
      background: #ffffff;
      border-color: rgba(59, 130, 246, 0.2);
      box-shadow: 0 2px 8px rgba(15, 23, 42, 0.06);
    }

    .brand-logo-svg {
      width: 26px;
      height: 26px;
    }
  }

  .brand-logo-name {
    font-size: 15px;
    font-weight: 700;
    letter-spacing: -0.01em;
    color: var(--el-text-color-primary);
  }

  .brand-env-badge {
    padding: 2px 9px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 500;
    letter-spacing: 0.02em;
    color: #60a5fa;
    background: rgba(59, 130, 246, 0.12);
    border: 1px solid rgba(59, 130, 246, 0.24);

    html:not(.dark) & {
      color: #2563eb;
      background: rgba(37, 99, 235, 0.08);
      border-color: rgba(37, 99, 235, 0.18);
    }
  }

  .brand-main {
    display: flex;
    flex-direction: column;
    gap: 28px;
    margin: auto 0;
    padding: 24px 0;
  }

  .brand-eyebrow {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    width: fit-content;
    padding: 5px 12px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 600;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: #93c5fd;
    background: rgba(59, 130, 246, 0.1);
    border: 1px solid rgba(96, 165, 250, 0.2);

    html:not(.dark) & {
      color: #1d4ed8;
      background: rgba(255, 255, 255, 0.8);
      border-color: rgba(37, 99, 235, 0.16);
    }

    &__dot {
      width: 6px;
      height: 6px;
      border-radius: 999px;
      background: #10b981;
      box-shadow: 0 0 0 3px rgba(16, 185, 129, 0.22);
    }
  }

  .brand-hero-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 28px;
  }

  .brand-hero-text {
    flex: 1;
    min-width: 0;
  }

  .brand-title {
    margin: 0 0 12px 0;
    font-size: 38px;
    font-weight: 800;
    line-height: 1.18;
    letter-spacing: -0.02em;
    color: #f8fafc;

    html:not(.dark) & {
      color: #0f172a;
    }
  }

  .brand-desc {
    margin: 0;
    font-size: 15px;
    line-height: 1.7;
    color: #94a3b8;
    max-width: 440px;

    html:not(.dark) & {
      color: #475569;
    }
  }

  .brand-hero-visual {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: center;
    flex-shrink: 0;
    width: 176px;
    height: 176px;

    .visual-halo {
      position: absolute;
      inset: 8px;
      border-radius: 999px;
      background: radial-gradient(circle, rgba(59, 130, 246, 0.26) 0%, transparent 70%);
      filter: blur(10px);
    }

    .slogan-icon {
      position: relative;
      z-index: 1;
      width: 164px;
      height: 164px;
      filter: drop-shadow(0 12px 28px rgba(15, 23, 42, 0.35));
    }
  }

  .brand-cards {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
  }

  .brand-cap-card {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    padding: 16px;
    border-radius: 14px;
    background: rgba(15, 23, 42, 0.56);
    border: 1px solid rgba(148, 163, 184, 0.14);
    backdrop-filter: blur(10px);
    transition: border-color 0.2s ease, transform 0.2s ease, background-color 0.2s ease;

    &:hover {
      border-color: rgba(96, 165, 250, 0.38);
      background: rgba(15, 23, 42, 0.72);
      transform: translateY(-1px);
    }

    html:not(.dark) & {
      background: rgba(255, 255, 255, 0.8);
      border-color: rgba(15, 23, 42, 0.08);
      box-shadow: 0 4px 14px rgba(15, 23, 42, 0.04);

      &:hover {
        background: #ffffff;
        border-color: rgba(59, 130, 246, 0.3);
      }
    }

    &__icon {
      display: flex;
      align-items: center;
      justify-content: center;
      flex-shrink: 0;
      width: 36px;
      height: 36px;
      border-radius: 10px;

      &--blue {
        color: #60a5fa;
        background: rgba(59, 130, 246, 0.14);
      }

      &--emerald {
        color: #34d399;
        background: rgba(16, 185, 129, 0.14);
      }

      &--amber {
        color: #fbbf24;
        background: rgba(245, 158, 11, 0.14);
      }

      &--violet {
        color: #a78bfa;
        background: rgba(139, 92, 246, 0.14);
      }
    }

    &__body {
      min-width: 0;
    }

    &__title {
      margin-bottom: 4px;
      font-size: 13.5px;
      font-weight: 600;
      color: #f1f5f9;

      html:not(.dark) & {
        color: #0f172a;
      }
    }

    &__desc {
      font-size: 12px;
      line-height: 1.5;
      color: #94a3b8;

      html:not(.dark) & {
        color: #64748b;
      }
    }
  }

  .brand-stats {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding-top: 20px;
    border-top: 1px solid rgba(148, 163, 184, 0.14);

    html:not(.dark) & {
      border-top-color: rgba(15, 23, 42, 0.08);
    }
  }

  .brand-stat {
    display: flex;
    flex-direction: column;
    gap: 2px;

    &__value {
      font-size: 15px;
      font-weight: 700;
      color: #f8fafc;

      html:not(.dark) & {
        color: #0f172a;
      }
    }

    &__label {
      font-size: 12px;
      color: #94a3b8;

      html:not(.dark) & {
        color: #64748b;
      }
    }

    &__divider {
      width: 1px;
      height: 28px;
      background: rgba(148, 163, 184, 0.16);

      html:not(.dark) & {
        background: rgba(15, 23, 42, 0.1);
      }
    }
  }

  .brand-copyright {
    text-align: left;

    :deep(.el-text) {
      color: #64748b;
      font-size: 12px;
    }

    html:not(.dark) & :deep(.el-text) {
      color: #64748b;
    }
  }
}

// 右侧登录表单（对齐 react UserLayout / design-language.md §4：56:44 布局，右半区取画布色托起 24px 表单卡片）
.login-form-wrapper {
  width: 44%;
  min-width: 480px;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 56px 48px;
  background-color: #0b0f19;
  border-left: 1px solid rgba(255, 255, 255, 0.06);
  position: relative;

  html:not(.dark) & {
    background-color: #f7f9fc;
    border-left: 1px solid #e5eaf2;
  }

  .login-form-container {
    width: 100%;
    max-width: 440px;
    flex: 1;
    display: flex;
    flex-direction: column;
    justify-content: center;

    .form-header {
      margin-bottom: 24px;

      .tenant-logo {
        max-height: 40px;
        max-width: 200px;
        object-fit: contain;
        margin-bottom: 12px;
      }

      .form-title {
        font-size: 28px;
        font-weight: 700;
        letter-spacing: -0.4px;
        color: var(--el-text-color-primary);
        margin: 0 0 6px 0;
      }

      .form-subtitle {
        font-size: 14px;
        line-height: 1.5;
        color: var(--el-text-color-secondary);
        margin: 0;
      }
    }

    // 登录表单卡片（对齐 react / design-language.md §4：实底表面色 + 24px 大圆角 + 克制阴影）
    .form-card {
      padding: 36px;
      border-radius: 24px;
      background-color: #111827;
      border: 1px solid rgba(255, 255, 255, 0.08);
      box-shadow: 0 12px 40px rgba(0, 0, 0, 0.45);

      html:not(.dark) & {
        background-color: #ffffff;
        border-color: #e5eaf2;
        box-shadow: 0 8px 30px rgba(15, 23, 42, 0.06);
      }
    }

    .form-admin-hint {
      margin-top: 20px;
      text-align: center;
      font-size: 12px;
      color: var(--el-text-color-secondary);
    }
  }
}

// 响应式（对齐 react <1024px 断点）
@media (max-width: 1023px) {
  .login-content {
    flex-direction: column;
  }

  .login-brand {
    display: none;
  }

  .login-form-wrapper {
    width: 100%;
    min-width: 0;
    padding: 32px 20px 56px;

    .form-card {
      padding: 28px 24px;
    }

    .form-copyright-mobile {
      display: block;
    }
  }
}

// 覆盖表单样式
.auth-panel__form {
  :deep(.el-form-item) {
    margin-bottom: 18px;
  }

  :deep(.el-form-item__label) {
    height: auto !important;
    line-height: 1.4 !important;
    padding: 0 0 6px !important;
    font-size: 13px;
    font-weight: 500;
    color: #dce3ed;

    html:not(.dark) & {
      color: var(--el-text-color-regular);
    }
  }

  // 暗色：底/边/hover/focus/错误态统一走全站输入凹槽规范（styles/_dark-mode.scss 末尾，
  // design-language.md §2.3），这里只定登录页尺寸。不要再写 border——EP 的边是 inset
  // box-shadow，再加一圈实 border 会叠成双线、发灰。
  :deep(.el-input__wrapper) {
    border-radius: 8px;
    min-height: 44px;

    .el-input__inner {
      color: var(--el-text-color-primary) !important;
      font-weight: 400;

      &::placeholder {
        color: var(--el-text-color-secondary) !important;
      }
    }
  }

  :deep(input::placeholder),
  :deep(textarea::placeholder) {
    color: var(--el-text-color-secondary) !important;
  }

  // 输入框前缀图标颜色
  :deep(.el-input__prefix) {
    .el-icon {
      color: var(--el-text-color-placeholder) !important;
    }
  }

  // 输入框后缀图标颜色
  :deep(.el-input__suffix) {
    .el-icon {
      color: var(--el-text-color-placeholder) !important;
    }
  }

  :deep(.el-checkbox__label),
  :deep(.el-checkbox.is-checked .el-checkbox__label) {
    color: var(--el-text-color-primary) !important;
    font-weight: 400;
  }

  :deep(.el-checkbox__inner) {
    border-radius: 4px !important;
    border-color: rgba(255, 255, 255, 0.25) !important;
    background-color: #111827 !important;
  }

  :deep(.el-checkbox.is-checked .el-checkbox__inner) {
    background-color: var(--el-color-primary) !important;
    border-color: var(--el-color-primary) !important;
  }

  :deep(.el-link) {
    color: var(--gowind-primary-text) !important;
    font-weight: 400;
    font-size: 13px;
    text-decoration: none;

    &:hover {
      opacity: 0.8;
      text-decoration: none;
    }
  }
}

// 亮色模式下的表单样式
html:not(.dark) {
  .auth-panel__form {
    :deep(.el-input__wrapper) {
      background-color: #ffffff !important;
      border: 1px solid var(--el-border-color) !important;
      box-shadow: none !important;

      &:hover {
        border-color: var(--el-color-primary) !important;
      }

      &.is-focus {
        border-color: var(--el-color-primary) !important;
        box-shadow: 0 0 0 1px var(--el-color-primary) inset !important;
      }

      .el-input__inner {
        color: var(--el-text-color-primary) !important;

        &::placeholder {
          color: var(--el-text-color-placeholder) !important;
        }
      }
    }

    :deep(input::placeholder),
    :deep(textarea::placeholder) {
      color: var(--el-text-color-placeholder) !important;
    }

    // 输入框前缀图标颜色
    :deep(.el-input__prefix) {
      .el-icon {
        color: var(--el-text-color-secondary) !important;
      }
    }

    // 输入框后缀图标颜色
    :deep(.el-input__suffix) {
      .el-icon {
        color: var(--el-text-color-secondary) !important;
      }
    }

    :deep(.el-checkbox__label),
    :deep(.el-checkbox.is-checked .el-checkbox__label) {
      color: var(--el-text-color-regular) !important;
    }

    :deep(.el-checkbox__inner) {
      border-radius: 4px !important;
      border-color: var(--el-border-color) !important;
      background-color: #ffffff !important;
    }

    :deep(.el-link) {
      color: var(--gowind-primary-text) !important;
    }
  }
}

// 版权信息 - 窄屏时显示在底部
.form-copyright {
  position: absolute;
  bottom: 20px;
  left: 0;
  right: 0;
  text-align: center;

  :deep(.el-text) {
    color: var(--el-text-color-secondary);
    font-weight: 300;
  }
}

.form-copyright-mobile {
  display: none;
}

.mobile-brand-header {
  display: none;
  flex-direction: column;
  align-items: center;
  gap: 4px;
  margin-bottom: 20px;
  text-align: center;

  .mobile-brand-wordmark {
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.32em;
    padding-left: 0.32em;
    color: var(--gowind-primary-text);
  }

  .mobile-brand-title {
    font-size: 18px;
    font-weight: 600;
    color: var(--el-text-color-primary);
  }
}

@media (max-width: 1024px) {
  .mobile-brand-header {
    display: flex;
  }

  .login-header {
    padding: 14px 18px;
  }

  .login-form-wrapper {
    padding-top: 64px !important;
  }
}
</style>
