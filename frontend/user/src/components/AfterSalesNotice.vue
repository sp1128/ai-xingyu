<template>
  <!-- 售后规则：付款前必须能看到 -->
  <div class="rounded-xl border border-warning/30 bg-warning/10 px-3.5 py-3 text-xs leading-relaxed">
    <p class="flex items-center gap-1.5 font-semibold text-warning">
      <Info class="h-3.5 w-3.5 shrink-0" aria-hidden="true" />
      {{ t('storefront.afterSales.title') }}
    </p>
    <p class="mt-1 text-ink-secondary">{{ t('storefront.afterSales.body') }}</p>
    <!-- 只在商品名称标有质保时显示 -->
    <p v-for="days in warranty.days" :key="days" class="mt-2 border-t border-warning/20 pt-2 text-ink-secondary">
      <span class="font-semibold text-foreground">{{ t(warranty.partial ? 'storefront.afterSales.warrantyLabelPartial' : 'storefront.afterSales.warrantyLabel', { days }) }}</span>
      {{ t('storefront.afterSales.warrantyBody') }}
    </p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Info } from 'lucide-vue-next'
import { useI18n } from 'vue-i18n'
import { summarizeWarranty } from '../utils/productWarranty'

const props = defineProps<{
  /** 本次购买的商品名称（多语言对象或字符串），用来判断是否带质保 */
  titles: unknown[]
}>()

const { t } = useI18n()
const warranty = computed(() => summarizeWarranty(props.titles))
</script>
