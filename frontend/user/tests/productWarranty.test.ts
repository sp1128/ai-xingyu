import test from 'node:test'
import assert from 'node:assert/strict'
import { resolveWarrantyDays, summarizeWarranty } from '../src/utils/productWarranty.ts'

test('从商品名称解析质保天数', () => {
  assert.equal(resolveWarrantyDays({ 'zh-CN': 'Claude Pro 官方正规充值【质保30天】' }), 30)
  assert.equal(resolveWarrantyDays('Claude Max 20X（质保30天）'), 30)
  assert.equal(resolveWarrantyDays({ 'zh-TW': 'Claude Pro【質保 7 天】' }), 7)
  assert.equal(resolveWarrantyDays('Claude Pro (30-day warranty)'), 30)
})

test('没有标注质保的商品不显示质保', () => {
  assert.equal(resolveWarrantyDays({ 'zh-CN': 'ChatGPT Plus（菲区）' }), null)
  assert.equal(resolveWarrantyDays('月卡 30天'), null)
  assert.equal(resolveWarrantyDays(undefined), null)
})

test('购物车混有无质保商品时标记适用范围', () => {
  assert.deepEqual(summarizeWarranty(['A【质保30天】', 'B【质保30天】']), { days: [30], partial: false })
  assert.deepEqual(summarizeWarranty(['A【质保30天】', 'B']), { days: [30], partial: true })
  assert.deepEqual(summarizeWarranty(['A', 'B']), { days: [], partial: false })
})
