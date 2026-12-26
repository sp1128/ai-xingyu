<script setup lang="ts">
import { onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminOrder } from '@/api/types'
import ManualSubmission from '@/components/admin/ManualSubmission.vue'
import { Button } from '@/components/ui/button'
import { usePendingOrdersStore } from '@/stores/pendingOrders'
import { deliverableOrders, ORDER_TODO_STATUS } from '@/utils/orderActions'
import { formatDate, formatMoney, formatShortDate, getLocalizedText } from '@/utils/format'
import { formatSkuDisplayLabel } from '@/utils/sku'
import OrderFulfillmentModal from '@/views/admin/components/OrderFulfillmentModal.vue'

// 仪表盘上的待交付订单：打开后台就能直接发货，先付款的排前面
const PAGE_SIZE = 5

const { t, locale } = useI18n()
const router = useRouter()
const pendingOrders = usePendingOrdersStore()

const orders = ref<AdminOrder[]>([])
const selected = ref<AdminOrder | null>(null)
const showModal = ref(false)

const load = async () => {
  try {
    const response = await adminAPI.getOrders({ status: ORDER_TODO_STATUS, sort_by: 'created_at', sort_order: 'asc', page: 1, page_size: PAGE_SIZE })
    orders.value = response.data.data || []
  } catch {
    // 读取失败时保留上一次的列表
  }
}

const deliver = (order: AdminOrder) => {
  const targets = deliverableOrders(order)
  if (targets.length !== 1 || !targets[0]) {
    void router.push(`/orders?tab=todo&order_id=${order.id}`)
    return
  }
  selected.value = targets[0]
  showModal.value = true
}

const handleDelivered = () => {
  void pendingOrders.refresh(true)
  void load()
}

onMounted(load)
watch(() => pendingOrders.count, load)
</script>

<template>
  <section v-if="orders.length" class="rounded-xl border border-border bg-card">
    <div class="flex items-center justify-between gap-3 border-b border-border px-4 py-3 sm:px-5">
      <h2 class="font-semibold">{{ t('admin.dashboard.todo.deliver') }}</h2>
      <router-link to="/orders?tab=todo" class="text-sm text-primary underline-offset-4 hover:underline">{{ t('admin.dashboard.todo.viewAll') }}</router-link>
    </div>
    <ul class="divide-y divide-border">
      <li v-for="order in orders" :key="order.id" class="flex items-center justify-between gap-3 px-4 py-3 sm:px-5">
        <div class="min-w-0">
          <div v-for="item in order.items || []" :key="item.id">
            <p class="font-medium">
              {{ getLocalizedText(item.title) || '-' }}
              <span class="font-normal text-muted-foreground">{{ formatSkuDisplayLabel(item.sku_snapshot, locale) }} ×{{ item.quantity }}</span>
            </p>
            <ManualSubmission :item="item" />
          </div>
          <p class="text-xs text-muted-foreground">
            {{ formatMoney(order.total_amount, order.currency) }} · <span :title="formatDate(order.created_at)">{{ formatShortDate(order.created_at) }}</span>
          </p>
        </div>
        <Button class="shrink-0" @click="deliver(order)">{{ t(deliverableOrders(order).length ? 'admin.orders.deliver' : 'admin.orders.viewShort') }}</Button>
      </li>
    </ul>
    <OrderFulfillmentModal v-model="showModal" :order="selected" site-currency="" @success="handleDelivered" />
  </section>
</template>
