<script setup lang="ts">
import { computed, ref } from 'vue'

export interface TrendSeries {
  label: string
  /** 色块的背景类名，图例、柱子和提示框共用 */
  color: string
  values: number[]
}

const props = defineProps<{
  title: string
  labels: string[]
  /** 自下而上堆叠 */
  series: TrendSeries[]
  /** 只在提示框和表格里出现的附加信息 */
  details?: Array<{ label: string; values: string[] }>
}>()

const activeIndex = ref<number | null>(null)

const totals = computed(() => props.labels.map((_, index) => props.series.reduce((sum, item) => sum + (item.values[index] || 0), 0)))

// 计数类数据：刻度取整，顶端不低于最大值
const ticks = computed(() => {
  const max = Math.max(1, ...totals.value)
  const rough = max / 4
  const base = 10 ** Math.floor(Math.log10(Math.max(rough, 1)))
  const step = [1, 2, 5, 10].map((factor) => factor * base).find((value) => value >= rough) || base
  const count = Math.ceil(max / step)
  return Array.from({ length: count + 1 }, (_, index) => index * step)
})
const top = computed(() => ticks.value[ticks.value.length - 1] || 1)

// 日期多时隔几个显示一个，避免重叠
const labelEvery = computed(() => Math.ceil(props.labels.length / 8))
const heightOf = (value: number) => `${(value / top.value) * 100}%`
const tooltipAlign = (index: number) => {
  const ratio = index / Math.max(1, props.labels.length - 1)
  if (ratio < 0.25) return 'left-0'
  if (ratio > 0.75) return 'right-0'
  return 'left-1/2 -translate-x-1/2'
}
const topSeriesAt = (index: number) => {
  for (let i = props.series.length - 1; i >= 0; i -= 1) {
    if ((props.series[i]?.values[index] || 0) > 0) return i
  }
  return -1
}
</script>

<template>
  <figure class="relative flex flex-col gap-4">
    <figcaption class="flex flex-wrap items-center justify-between gap-x-4 gap-y-1">
      <span class="font-semibold">{{ title }}</span>
      <span class="flex flex-wrap gap-x-4 gap-y-1 text-xs text-muted-foreground">
        <span v-for="item in series" :key="item.label" class="inline-flex items-center gap-1.5">
          <span class="h-2.5 w-2.5 rounded-sm" :class="item.color"></span>{{ item.label }}
        </span>
      </span>
    </figcaption>

    <div class="flex gap-2 text-[11px] tabular-nums text-muted-foreground" aria-hidden="true">
      <div class="relative h-44 w-6 shrink-0">
        <span v-for="tick in ticks" :key="tick" class="absolute right-0 translate-y-1/2 leading-none" :style="{ bottom: heightOf(tick) }">{{ tick }}</span>
      </div>
      <div class="min-w-0 flex-1">
        <div class="relative h-44">
          <div v-for="tick in ticks" :key="tick" class="absolute inset-x-0 border-t border-border" :style="{ bottom: heightOf(tick) }"></div>
          <div class="absolute inset-0 flex">
            <div
              v-for="(label, index) in labels"
              :key="`${label}-${index}`"
              class="relative flex h-full flex-1 flex-col-reverse items-center gap-0.5 rounded-sm"
              :class="activeIndex === index ? 'bg-secondary/70' : ''"
              @pointerenter="activeIndex = index"
              @pointerdown="activeIndex = index"
              @pointerleave="activeIndex = null"
            >
              <template v-for="(item, seriesIndex) in series" :key="item.label">
                <div
                  v-if="(item.values[index] || 0) > 0"
                  class="w-3/5 max-w-6"
                  :class="[item.color, topSeriesAt(index) === seriesIndex ? 'rounded-t' : '']"
                  :style="{ height: heightOf(item.values[index] || 0) }"
                ></div>
              </template>
              <div
                v-if="activeIndex === index"
                class="pointer-events-none absolute bottom-full z-10 mb-1 w-max space-y-1 rounded-md border border-border bg-popover px-3 py-2 text-xs text-popover-foreground shadow-md"
                :class="tooltipAlign(index)"
              >
                <div class="text-muted-foreground">{{ label }}</div>
                <div v-for="item in series" :key="item.label" class="flex items-center gap-2">
                  <span class="h-0.5 w-3" :class="item.color"></span>
                  <span class="font-semibold">{{ item.values[index] || 0 }}</span>
                  <span class="text-muted-foreground">{{ item.label }}</span>
                </div>
                <div v-for="detail in details" :key="detail.label" class="flex items-center gap-2">
                  <span class="w-3"></span>
                  <span class="font-semibold">{{ detail.values[index] }}</span>
                  <span class="text-muted-foreground">{{ detail.label }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
        <div class="mt-2 flex">
          <span v-for="(label, index) in labels" :key="`${label}-${index}`" class="flex-1 whitespace-nowrap text-center">
            <template v-if="index % labelEvery === 0">{{ label }}</template>
          </span>
        </div>
      </div>
    </div>

    <table class="sr-only">
      <caption>{{ title }}</caption>
      <thead>
        <tr>
          <th></th>
          <th v-for="item in series" :key="item.label">{{ item.label }}</th>
          <th v-for="detail in details" :key="detail.label">{{ detail.label }}</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="(label, index) in labels" :key="`${label}-${index}`">
          <th>{{ label }}</th>
          <td v-for="item in series" :key="item.label">{{ item.values[index] || 0 }}</td>
          <td v-for="detail in details" :key="detail.label">{{ detail.values[index] }}</td>
        </tr>
      </tbody>
    </table>
  </figure>
</template>
