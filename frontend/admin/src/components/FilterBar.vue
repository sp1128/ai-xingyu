<script setup lang="ts">
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { ListFilter } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'

// 列表筛选栏：常用条件直接显示，其余收进「更多筛选」。
const props = defineProps<{
  /** 「更多筛选」里已填写的条件数；大于 0 时默认展开 */
  activeCount: number
}>()

const { t } = useI18n()
const expanded = ref(props.activeCount > 0)
</script>

<template>
  <div class="rounded-xl border border-border bg-card p-3">
    <div class="flex flex-wrap items-center gap-2">
      <div class="min-w-0 flex-1 basis-40 md:max-w-md"><slot name="main" /></div>
      <Button variant="outline" :aria-expanded="expanded" @click="expanded = !expanded">
        <ListFilter />
        <span class="max-sm:sr-only">{{ t('admin.common.moreFilters') }}</span>
        <span v-if="activeCount" class="rounded-full bg-primary px-1.5 text-[11px] leading-5 text-primary-foreground">{{ activeCount }}</span>
      </Button>
      <div class="ml-auto flex gap-2"><slot name="actions" /></div>
    </div>
    <div v-if="expanded" class="mt-3 flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center"><slot name="more" /></div>
  </div>
</template>
