import type { AdminOrder, AdminOrderItem } from '@/api/types'

// 已付款、还没有全部交付的订单，对应「待交付」。
export const ORDER_TODO_STATUS = 'paid,fulfilling,partially_delivered'

const isDeliverable = (order: AdminOrder) => {
  if (order.fulfillment) return false
  if (order.status !== 'paid' && order.status !== 'fulfilling') return false
  const items = order.items || []
  return items.every((item: AdminOrderItem) => item.fulfillment_type === 'manual')
}

// 后端只接受对子订单录入交付；没有子订单时才对订单本身录入。
export const deliverableOrders = (order: AdminOrder | null | undefined): AdminOrder[] => {
  if (!order) return []
  const targets = order.children?.length ? order.children : [order]
  return targets.filter(isDeliverable)
}

// 尚未开始处理的可交付订单，用于「开始处理」。
export const startableOrders = (order: AdminOrder | null | undefined): AdminOrder[] =>
  deliverableOrders(order).filter((item) => item.status === 'paid')

export const canCompleteOrder = (order: AdminOrder) => order.status === 'delivered'

export const canCancelOrder = (order: AdminOrder) => order.status === 'pending_payment'

// 只改订单状态、不产生退款记录的入口，与后端 allowedTransitions 保持一致。
export const canMarkRefunded = (order: AdminOrder) =>
  ['paid', 'fulfilling', 'partially_delivered', 'delivered', 'completed', 'partially_refunded'].includes(order.status)

export const canMarkPartiallyRefunded = (order: AdminOrder) =>
  canMarkRefunded(order) && order.status !== 'partially_refunded'
