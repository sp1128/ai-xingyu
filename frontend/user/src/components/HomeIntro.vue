<template>
  <section :class="compact ? 'pt-3' : 'pt-22'">
    <div class="container mx-auto px-4">
      <div class="theme-float overflow-hidden rounded-2xl bg-card">
        <!-- 完整首屏主视觉（无轮播横幅时展示） -->
        <div
          v-if="!compact"
          class="flex flex-col gap-5 p-6 sm:p-8 lg:flex-row lg:items-end lg:justify-between"
        >
          <div class="max-w-2xl">
            <h1 class="text-balance text-[26px] font-bold leading-tight tracking-tight text-foreground sm:text-4xl">
              {{ t('home.intro.title') }}
            </h1>
            <p class="mt-2.5 max-w-xl text-sm leading-relaxed text-muted-foreground sm:text-[15px]">
              {{ t('home.intro.lede') }}
            </p>
          </div>

          <!-- 右侧可选最新公告槽位；若无公告则展示简洁服务承诺 -->
          <div class="shrink-0 lg:max-w-xs">
            <slot name="aside">
              <div class="inline-flex items-center gap-2 rounded-lg bg-secondary px-3 py-2 text-xs font-medium text-foreground">
                <span class="h-2 w-2 shrink-0 rounded-full bg-success" aria-hidden="true"></span>
                <span>{{ t('storefront.trust.liveBadge') }}</span>
              </div>
            </slot>
          </div>
        </div>

        <!-- 常驻三项信任保障条（无论是否配置 Banner 始终可见，不丢失代充规则） -->
        <ol
          class="grid grid-cols-1 gap-3 px-6 py-4 sm:grid-cols-3 sm:gap-6 sm:px-8"
          :class="!compact && 'border-t bg-secondary/45'"
          :aria-label="t('home.intro.stepsLabel')"
        >
          <li
            v-for="(item, index) in trustItems"
            :key="item.key"
            class="flex items-start gap-3"
          >
            <span
              class="mt-0.5 inline-flex h-5 min-w-5 shrink-0 items-center justify-center rounded bg-primary/8 px-1.5 font-mono text-[11px] font-bold tabular-nums text-foreground"
              aria-hidden="true"
            >
              0{{ index + 1 }}
            </span>
            <div class="min-w-0">
              <div class="text-[13.5px] font-semibold leading-snug text-foreground">{{ item.title }}</div>
              <p class="mt-0.5 text-xs leading-relaxed text-muted-foreground">{{ item.desc }}</p>
            </div>
          </li>
        </ol>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

withDefaults(defineProps<{
  /** compact 模式下仅渲染常驻三项信任护栏，供有轮播横幅时紧接在横幅下方展示 */
  compact?: boolean
}>(), {
  compact: false,
})

const { t } = useI18n()

const trustItems = computed(() => [
  {
    key: 'no-pwd',
    title: t('storefront.trust.item1Title'),
    desc: t('storefront.trust.item1Desc'),
  },
  {
    key: 'instant',
    title: t('storefront.trust.item2Title'),
    desc: t('storefront.trust.item2Desc'),
  },
  {
    key: 'track',
    title: t('storefront.trust.item3Title'),
    desc: t('storefront.trust.item3Desc'),
  },
])
</script>
