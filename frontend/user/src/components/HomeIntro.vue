<template>
  <section class="home-intro text-white">
    <div class="relative isolate overflow-hidden">
      <!-- 岛屿等高线，峰顶一颗星 -->
      <svg class="intro-map" viewBox="0 0 600 400" fill="none" aria-hidden="true">
        <g stroke="currentColor" vector-effect="non-scaling-stroke">
          <path v-for="scale in contours" :key="scale" :d="ISLAND" :transform="`translate(320 200) scale(${scale})`" :stroke-width="1.2 / scale" />
        </g>
        <path d="M338 166c1.7 10.2 5.3 13.8 15.5 15.5-10.2 1.7-13.8 5.3-15.5 15.5-1.7-10.2-5.3-13.8-15.5-15.5 10.2-1.7 13.8-5.3 15.5-15.5Z" fill="var(--ui-star)" />
      </svg>

      <div class="container mx-auto px-4 pb-7 pt-24 lg:pb-10 lg:pt-28">
        <h1 class="max-w-[16em] text-[28px] font-bold leading-tight sm:text-4xl lg:text-[44px]">{{ t('home.intro.title') }}</h1>
        <p class="mt-3 max-w-md text-[15px] leading-relaxed text-white/80">{{ t('home.intro.lede') }}</p>
      </div>
    </div>

    <!-- 购买流程：像地图图例一样压在下沿 -->
    <div class="intro-legend">
      <ol class="container mx-auto grid grid-cols-3 gap-3 px-4 py-4 sm:gap-8" :aria-label="t('home.intro.stepsLabel')">
        <li v-for="(step, index) in steps" :key="step" class="flex gap-2 sm:gap-3">
          <span class="text-sm font-bold tabular-nums leading-snug text-[var(--ui-star)] sm:text-[15px]" aria-hidden="true">{{ index + 1 }}</span>
          <span>
            <span class="block text-sm font-semibold leading-snug sm:text-[15px]">{{ t(`home.intro.steps.${step}`) }}</span>
            <span class="mt-0.5 hidden text-[13px] leading-relaxed text-white/75 sm:block">{{ t(`home.intro.steps.${step}Desc`) }}</span>
          </span>
        </li>
      </ol>
    </div>
  </section>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

const steps = ['choose', 'pay', 'track'] as const

const ISLAND = 'M-210 12c-14-62 34-118 98-132 52-11 86-46 148-34 74 14 96 58 142 92 44 33 52 96 8 134-40 34-92 30-138 58-48 29-118 34-166 4-44-27-80-68-92-122Z'
const contours = [1.5, 1.24, 1, 0.78, 0.58, 0.4, 0.24]
</script>

<style scoped>
.home-intro {
  background: var(--ui-sea);
}
.intro-legend {
  background: color-mix(in srgb, var(--ui-sea) 78%, #000);
}
.intro-map {
  position: absolute;
  z-index: -1;
  top: 60%;
  right: max(-4rem, calc(50% - 44rem));
  height: 190%;
  transform: translateY(-50%);
  color: rgba(255, 255, 255, 0.2);
}
@media (max-width: 639.98px) {
  .intro-legend {
  background: color-mix(in srgb, var(--ui-sea) 78%, #000);
}
.intro-map {
    right: -18rem;
    height: 160%;
    color: rgba(255, 255, 255, 0.12);
  }
}
</style>
