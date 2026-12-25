import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { adminAPI } from '@/api/admin'
import type { AdminOrder } from '@/api/types'
import { usePendingOrdersStore } from '@/stores/pendingOrders'
import { confirmAction } from '@/utils/confirm'
import { notifySuccess } from '@/utils/notify'
import { startableOrders } from '@/utils/orderActions'

// 订单列表与订单详情共用的状态操作；失败提示由请求层统一弹出。
export const useOrderActions = (onChanged: () => void | Promise<void>) => {
  const { t } = useI18n()
  const pendingOrders = usePendingOrdersStore()
  const acting = ref(false)

  const run = async (task: () => Promise<unknown>) => {
    if (acting.value) return
    acting.value = true
    try {
      await task()
      notifySuccess(t('admin.common.operationSuccess'))
    } catch {
      // 批量处理子订单时可能已有部分成功，仍需刷新
    } finally {
      acting.value = false
    }
    void pendingOrders.refresh(true)
    await onChanged()
  }

  const setStatus = (order: AdminOrder, status: string) =>
    run(() => adminAPI.updateOrderStatus(order.id, { status }))

  const startProcessing = (order: AdminOrder) =>
    run(async () => {
      for (const target of startableOrders(order)) {
        await adminAPI.updateOrderStatus(target.id, { status: 'fulfilling' })
      }
    })

  const complete = (order: AdminOrder) => setStatus(order, 'completed')

  const cancel = async (order: AdminOrder) => {
    const confirmed = await confirmAction({
      title: t('admin.orders.cancelOrder'),
      description: t('admin.orders.cancelOrderConfirm', { no: order.order_no }),
      confirmText: t('admin.orders.cancelOrder'),
      cancelText: t('admin.common.close'),
      variant: 'destructive',
    })
    if (confirmed) await setStatus(order, 'canceled')
  }

  const markRefunded = async (order: AdminOrder, status: 'refunded' | 'partially_refunded') => {
    const label = t(status === 'refunded' ? 'admin.orders.markRefunded' : 'admin.orders.markPartiallyRefunded')
    const confirmed = await confirmAction({
      title: label,
      description: t('admin.orders.markRefundedConfirm', { no: order.order_no }),
      confirmText: label,
      variant: 'destructive',
    })
    if (confirmed) await setStatus(order, status)
  }

  return { acting, startProcessing, complete, cancel, markRefunded }
}
