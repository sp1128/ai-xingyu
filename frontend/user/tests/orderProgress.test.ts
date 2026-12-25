import test from 'node:test'
import assert from 'node:assert/strict'
import { receiptPlaceholderKey, resolveOrderProgress } from '../src/utils/orderProgress.ts'

const delivered = { status: 'delivered' }

test('部分退款但已交付的订单视为已交付', () => {
  assert.deepEqual(resolveOrderProgress({ status: 'partially_refunded', fulfillment: delivered }), { phase: 'delivered', delivered: true })
  assert.deepEqual(
    resolveOrderProgress({ status: 'partially_refunded', children: [{ status: 'partially_refunded', fulfillment: delivered }, { status: 'completed' }] }),
    { phase: 'delivered', delivered: true },
  )
})

test('部分退款且未全部交付的订单仍在处理中', () => {
  assert.equal(resolveOrderProgress({ status: 'partially_refunded' }).phase, 'processing')
  assert.equal(
    resolveOrderProgress({ status: 'partially_refunded', children: [{ status: 'partially_refunded', fulfillment: delivered }, { status: 'paid' }] }).phase,
    'processing',
  )
})

test('全额退款订单已关闭，并保留退款前是否交付', () => {
  assert.deepEqual(resolveOrderProgress({ status: 'refunded' }), { phase: 'closed', delivered: false })
  assert.deepEqual(resolveOrderProgress({ status: 'refunded', fulfillment: delivered }), { phase: 'closed', delivered: true })
})

test('普通状态的进度', () => {
  assert.equal(resolveOrderProgress({ status: 'pending_payment' }).phase, 'pending')
  assert.equal(resolveOrderProgress({ status: 'paid' }).phase, 'processing')
  assert.equal(resolveOrderProgress({ status: 'partially_delivered', children: [{ status: 'delivered' }, { status: 'paid' }] }).phase, 'processing')
  assert.equal(resolveOrderProgress({ status: 'completed' }).phase, 'delivered')
  assert.equal(resolveOrderProgress({ status: 'canceled' }).phase, 'closed')
})

test('已关闭的订单不提示稍后展示交付内容', () => {
  assert.equal(receiptPlaceholderKey('paid'), 'storefront.timeline.waitingReceiptPlaceholder')
  assert.equal(receiptPlaceholderKey('refunded'), 'storefront.timeline.noReceiptPlaceholder')
  assert.equal(receiptPlaceholderKey('canceled'), 'storefront.timeline.noReceiptPlaceholder')
})
