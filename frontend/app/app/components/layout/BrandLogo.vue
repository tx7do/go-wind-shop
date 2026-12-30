<script setup lang="ts">
import { useId } from 'vue'

// 同一页会出现两个徽标（登录页的移动条 + 桌面列），再叠上共享布局里的 Header。
// 渐变 id 必须逐个唯一：重复 id 时浏览器会挑文档里第一个，而那个可能正好在
// display:none 的兄弟节点里——会导致图形退化成不绘制。
const gradientId = `gowind-vortex-bg-${useId().replace(/[^a-zA-Z0-9_-]/g, '')}`
</script>

<template>
  <svg
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 512 512"
    role="img"
    aria-label="GoWind"
  >
    <defs>
      <linearGradient :id="gradientId" x1="0" y1="0" x2="1" y2="1">
        <stop offset="0" stop-color="#1E7BFF" />
        <stop offset="1" stop-color="#0053BD" />
      </linearGradient>
    </defs>
    <rect width="512" height="512" rx="116" :fill="`url(#${gradientId})`" />
    <g transform="translate(97,97) scale(0.62)" fill="none" stroke="#FFFFFF" stroke-linecap="round">
      <path d="M241 431 A176 176 0 1 1 408 344" stroke-width="84" />
      <path d="M264 199 A58 58 0 1 1 204 282" stroke-width="54" />
    </g>
  </svg>
</template>
