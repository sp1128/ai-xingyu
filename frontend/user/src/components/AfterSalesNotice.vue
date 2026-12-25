<template>
  <!-- 售后规则：付款前必须能看到 -->
  <div class="rounded-xl border border-warning/30 bg-warning/10 px-3.5 py-3 text-xs leading-relaxed">
    <p class="flex items-center gap-1.5 font-semibold text-warning">
      <Info class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
      {{ t('storefront.afterSales.title') }}
    </p>
    <p class="mt-1 text-ink-secondary">{{ t('storefront.afterSales.body') }}</p>
  </div>
</template>

<script setup lang="ts">
import { Info } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>
