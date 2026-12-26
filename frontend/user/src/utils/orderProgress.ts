const DELIVERED_STATUSES = new Set(['delivered', 'completed'])
const CLOSED_STATUSES = new Set(['canceled', 'expired', 'refunded'])

export type OrderProgressPhase = 'pending' | 'processing' | 'delivered' | 'closed'

export interface OrderProgress {
  phase: OrderProgressPhase
  delivered: boolean
}

const isUnitDelivered = (unit: any): boolean =>
  DELIVERED_STATUSES.has(String(unit?.status || '')) || String(unit?.fulfillment?.status || '') === 'delivered'

/**
 * 解析订单的交付进度。
 *
 * 退款会把订单状态改成 partially_refunded / refunded，单看状态分不清退款前是否已经交付，
 * 所以这里以交付记录为准：有子订单时要求全部子订单都已交付。
 */
export const resolveOrderProgress = (order: any): OrderProgress => {
  const status = String(order?.status || '')
  const children = Array.isArray(order?.children) ? order.children : []
  const delivered = isUnitDelivered(order) || (children.length > 0 && children.every(isUnitDelivered))

  if (CLOSED_STATUSES.has(status)) return { phase: 'closed', delivered }
  if (status === 'pending_payment') return { phase: 'pending', delivered: false }
  return { phase: delivered ? 'delivered' : 'processing', delivered }
}

/** 还没有交付内容时的占位文案：已关闭或已退款的订单不会再发货，不能提示“稍后展示” */
export const receiptPlaceholderKey = (status?: string): string =>
  CLOSED_STATUSES.has(String(status || ''))
    ? 'storefront.timeline.noReceiptPlaceholder'
    : 'storefront.timeline.waitingReceiptPlaceholder'

export interface OrderReceipt {
  fulfillment: any
  items: any[]
  orderNo: string
}

/** 整单只有一份交付内容时返回它（在主订单上，或在唯一的子订单上）；拆成多单时各自显示，返回 null */
export const resolveOrderReceipt = (order: any): OrderReceipt | null => {
  const children = Array.isArray(order?.children) ? order.children : []
  const unit = order?.fulfillment ? order : children.length === 1 ? children[0] : null
  if (!unit?.fulfillment) return null
  return { fulfillment: unit.fulfillment, items: unit.items ?? [], orderNo: String(unit.order_no || order.order_no || '') }
}
