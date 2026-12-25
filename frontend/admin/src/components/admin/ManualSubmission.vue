<script setup lang="ts">
import { computed } from 'vue'
import type { AdminOrderItem } from '@/api/types'
import CopyButton from '@/components/CopyButton.vue'
import { manualSubmissionRows } from '@/utils/manualSubmission'

const props = defineProps<{ item: AdminOrderItem }>()

// 没填的选填项不占位置
const rows = computed(() =>
  manualSubmissionRows(props.item.manual_form_submission, props.item.manual_form_schema_snapshot).filter(
    (row) => row.value.trim() !== '' && row.value !== '-',
  ),
)
</script>

<template>
  <dl v-if="rows.length" class="space-y-0.5 text-sm">
    <div v-for="row in rows" :key="row.key" class="flex items-start gap-x-2">
      <dt class="shrink-0 leading-6 text-muted-foreground">{{ row.label }}</dt>
      <dd class="flex min-w-0 items-start gap-0.5">
        <span class="min-w-0 break-all leading-6 text-foreground">{{ row.value }}</span>
        <CopyButton :value="row.value" />
      </dd>
    </div>
  </dl>
</template>
