<template>
  <!-- 后台给渠道上传了图标时用上传的，否则按支付方式显示默认图标 -->
  <img v-if="icon" :src="getImageUrl(icon)" alt="" loading="lazy" class="h-5 w-5 shrink-0 rounded object-contain" />
  <svg v-else-if="brand" viewBox="0 0 24 24" class="h-5 w-5 shrink-0" aria-hidden="true">
    <rect v-if="brand.backdrop" x="2" y="2" width="20" height="20" fill="#fff" />
    <path :d="brand.path" :fill="brand.color" />
  </svg>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { getImageUrl } from '../../utils/image'
import { PAYMENT_BRANDS, resolvePaymentBrand } from '../../utils/paymentBrands'

const props = defineProps<{
  icon?: string
  type?: string
}>()

const brand = computed(() => {
  const key = resolvePaymentBrand(props.type)
  return key ? PAYMENT_BRANDS[key] : null
})
</script>
