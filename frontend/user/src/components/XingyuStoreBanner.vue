<template>
  <!-- 引流到星屿机场的横幅：同一账号，点一下直接登录 -->
  <a
    v-if="showXingyuStore"
    :href="storeURL"
    class="group flex items-center gap-3 rounded-2xl bg-[#1d4ed8] p-3.5 text-white transition-colors hover:bg-[#1e40af] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary sm:gap-4 sm:px-6 sm:py-4"
    @click="onClick"
  >
    <span class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-white/15 sm:h-11 sm:w-11">
      <Globe class="h-5 w-5" aria-hidden="true" />
    </span>
    <span class="min-w-0 flex-1">
      <span class="block text-[15px] font-bold leading-snug sm:text-base">{{ t('xingyuStore.title') }}</span>
      <span class="mt-0.5 block text-xs leading-relaxed text-white/85 sm:text-[13px]">{{ t('xingyuStore.desc') }}</span>
    </span>
    <span class="inline-flex h-9 shrink-0 items-center gap-1 rounded-lg bg-white px-3 text-[13px] font-semibold text-[#1d4ed8] sm:px-4">
      {{ jumping ? t('xingyuStore.jumpingShort') : t('xingyuStore.action') }}
      <ArrowRight class="h-3.5 w-3.5 transition-transform group-hover:translate-x-0.5" aria-hidden="true" />
    </span>
  </a>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ArrowRight, Globe } from 'lucide-vue-next'
import { useXingyuStore } from '../composables/useXingyuStore'

const { t } = useI18n()
const { showXingyuStore, storeURL, goXingyuStore, jumping } = useXingyuStore()

// 普通点击走签票跳转；新标签页打开等操作保留链接原本的行为
const onClick = (event: MouseEvent) => {
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.button !== 0) return
  event.preventDefault()
  void goXingyuStore()
}
</script>
