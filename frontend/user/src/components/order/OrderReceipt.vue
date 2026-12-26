<template>
  <section class="theme-float rounded-2xl bg-card p-5 md:p-6">
    <div class="flex flex-wrap items-center gap-2.5">
      <h2 class="text-lg font-bold tracking-tight">{{ t('storefront.receipt.title') }}</h2>
      <Badge :variant="delivered ? 'success' : 'neutral'" size="xs">{{ statusText }}</Badge>
    </div>

    <p v-if="truncated" class="mt-3 rounded-lg border border-warning/40 bg-warning/10 px-3 py-2 text-xs text-warning">
      {{ t('orderDetail.fulfillmentTotalLines', { count: fulfillment.payload_line_count }) }} · {{ t('orderDetail.fulfillmentTruncatedHint') }}
    </p>
    <div
      v-if="content"
      class="mt-3 max-h-72 overflow-y-auto whitespace-pre-wrap break-all rounded-xl bg-secondary/60 p-4 font-mono text-[15px] leading-relaxed text-foreground"
    >{{ content }}</div>
    <p v-else class="mt-3 rounded-xl border border-dashed bg-secondary/35 p-4 text-xs leading-relaxed text-muted-foreground">{{ placeholder }}</p>

    <div v-if="delivered && content" class="mt-3 flex flex-col gap-2 sm:flex-row">
      <Button v-if="truncated" class="h-11 rounded-xl px-6 font-semibold" :disabled="downloading" @click="$emit('download')">
        <Download class="h-4 w-4" aria-hidden="true" />
        {{ downloading ? t('orderDetail.fulfillmentDownloading') : t('orderDetail.fulfillmentDownload') }}
      </Button>
      <Button v-else class="h-11 rounded-xl px-6 font-semibold" @click="$emit('copy')">
        <component :is="copied ? Check : Copy" class="h-4 w-4" aria-hidden="true" />
        {{ copied ? t('orderDetail.fulfillmentCopied') : t('storefront.receipt.copy') }}
      </Button>
      <Button v-if="deliveryUrl" as-child variant="outline" class="h-11 rounded-xl px-6 font-semibold">
        <a :href="deliveryUrl" target="_blank" rel="noopener noreferrer">
          <ExternalLink class="h-4 w-4" aria-hidden="true" />
          {{ t('storefront.receipt.openLink') }}
        </a>
      </Button>
    </div>

    <template v-if="delivered">
      <div v-for="(block, index) in instructions" :key="index" class="mt-4 rounded-xl bg-secondary/60 p-4">
        <h3 class="mb-2 flex items-center gap-2 text-sm font-semibold text-foreground">
          <Info class="h-4 w-4" aria-hidden="true" />
          {{ t('orderDetail.instructionsTitle') }}
        </h3>
        <div class="prose prose-sm max-w-none break-words text-muted-foreground dark:prose-invert [&_img]:max-h-80 [&_img]:w-auto" v-html="block.html"></div>
      </div>
    </template>
  </section>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, Copy, Download, ExternalLink, Info } from 'lucide-vue-next'
import { extractDeliveryUrl } from '../../utils/deliveryLink'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'

const props = defineProps<{
  fulfillment: any
  /** 结构化交付信息；没有时显示原始交付内容 */
  lines: string[]
  instructions: Array<{ html: string }>
  statusText: string
  placeholder: string
  truncated: boolean
  copied: boolean
  downloading: boolean
}>()

defineEmits<{
  copy: []
  download: []
}>()

const { t } = useI18n()

const delivered = computed(() => props.fulfillment?.status === 'delivered')
const content = computed(() => props.truncated || !props.lines.length ? String(props.fulfillment?.payload || '') : props.lines.join('\n'))
const deliveryUrl = computed(() => extractDeliveryUrl(content.value))
</script>
