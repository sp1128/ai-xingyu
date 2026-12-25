import { describe, expect, it } from 'vitest'
import type { AdminOrder } from '@/api/types'
import { canCancelOrder, canMarkPartiallyRefunded, canMarkRefunded, deliverableOrders, startableOrders } from './orderActions'

const order = (overrides: Partial<AdminOrder>) => ({ id: 1, status: 'paid', items: [], ...overrides }) as AdminOrder
const item = (fulfillment_type: string) => ({ fulfillment_type }) as NonNullable<AdminOrder['items']>[number]

describe('deliverableOrders', () => {
  it('有子订单时只返回可人工交付的子订单', () => {
    const parent = order({
      children: [
        order({ id: 2, items: [item('manual')] }),
        order({ id: 3, items: [item('auto')] }),
        order({ id: 4, status: 'fulfilling', items: [item('manual')] }),
        order({ id: 5, status: 'delivered', items: [item('manual')] }),
      ],
    })
    expect(deliverableOrders(parent).map((o) => o.id)).toEqual([2, 4])
    expect(startableOrders(parent).map((o) => o.id)).toEqual([2])
  })

  it('没有子订单时判断订单本身', () => {
    expect(deliverableOrders(order({ items: [item('manual')] }))).toHaveLength(1)
    expect(deliverableOrders(order({ status: 'pending_payment', items: [item('manual')] }))).toHaveLength(0)
    expect(deliverableOrders(order({ fulfillment: {} as AdminOrder['fulfillment'] }))).toHaveLength(0)
    expect(deliverableOrders(null)).toEqual([])
  })
})

describe('状态操作', () => {
  it('只提供后端允许的状态变更', () => {
    expect(canCancelOrder(order({ status: 'pending_payment' }))).toBe(true)
    expect(canCancelOrder(order({ status: 'paid' }))).toBe(false)
    expect(canMarkRefunded(order({ status: 'pending_payment' }))).toBe(false)
    expect(canMarkRefunded(order({ status: 'refunded' }))).toBe(false)
    expect(canMarkRefunded(order({ status: 'partially_refunded' }))).toBe(true)
    expect(canMarkPartiallyRefunded(order({ status: 'partially_refunded' }))).toBe(false)
  })
})
