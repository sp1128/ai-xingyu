<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Ellipsis } from 'lucide-vue-next'
import type { AdminOrder } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { canCancelOrder, canMarkPartiallyRefunded, canMarkRefunded, startableOrders } from '@/utils/orderActions'

const props = defineProps<{ order: AdminOrder; disabled?: boolean }>()
const emit = defineEmits<{
  start: []
  cancel: []
  refunded: []
  partiallyRefunded: []
}>()

const { t } = useI18n()
const open = ref(false)

const actions = computed(() => {
  const list: Array<{ label: string; run: () => void; danger?: boolean }> = []
  if (startableOrders(props.order).length > 0) {
    list.push({ label: t('admin.orders.startProcessing'), run: () => emit('start') })
  }
  if (canMarkPartiallyRefunded(props.order)) {
    list.push({ label: t('admin.orders.markPartiallyRefunded'), run: () => emit('partiallyRefunded') })
  }
  if (canMarkRefunded(props.order)) {
    list.push({ label: t('admin.orders.markRefunded'), run: () => emit('refunded') })
  }
  if (canCancelOrder(props.order)) {
    list.push({ label: t('admin.orders.cancelOrder'), run: () => emit('cancel'), danger: true })
  }
  return list
})

const select = (run: () => void) => {
  open.value = false
  run()
}
</script>

<template>
  <Popover v-if="actions.length" v-model:open="open">
    <PopoverTrigger as-child>
      <Button size="icon-sm" variant="ghost" :disabled="disabled" :aria-label="t('admin.common.more')" :title="t('admin.common.more')" @click.stop>
        <Ellipsis />
      </Button>
    </PopoverTrigger>
    <PopoverContent align="end" class="w-48 p-1.5" @click.stop>
      <button
        v-for="action in actions"
        :key="action.label"
        type="button"
        class="menu-item"
        :class="action.danger ? 'text-destructive' : ''"
        @click="select(action.run)"
      >
        {{ action.label }}
      </button>
    </PopoverContent>
  </Popover>
</template>
