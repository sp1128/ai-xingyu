import { defineStore } from 'pinia'
import { ref } from 'vue'
import { adminAPI } from '@/api/admin'
import { useAdminAuthStore } from '@/stores/auth'
import { ORDER_TODO_STATUS } from '@/utils/orderActions'

const REFRESH_INTERVAL_MS = 15_000

// 待交付订单数：导航角标、仪表盘待办与订单页共用同一份数据。
export const usePendingOrdersStore = defineStore('pending-orders', () => {
  const count = ref(0)
  let lastFetchedAt = 0

  const refresh = async (force = false) => {
    if (!useAdminAuthStore().hasPermission('GET:/admin/orders')) return
    const now = Date.now()
    if (!force && now - lastFetchedAt < REFRESH_INTERVAL_MS) return
    lastFetchedAt = now
    try {
      const response = await adminAPI.getOrders({ status: ORDER_TODO_STATUS, page: 1, page_size: 1 })
      count.value = Number(response.data.pagination?.total || 0)
    } catch {
      // 角标只是提示，失败时保留上一次的数字
    }
  }

  return { count, refresh }
})
