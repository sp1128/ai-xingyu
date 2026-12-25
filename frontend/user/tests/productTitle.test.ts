import test from 'node:test'
import assert from 'node:assert/strict'
import { splitProductTitle } from '../src/utils/productTitle.ts'

test('product title: bracketed notes are separated from the name', () => {
  assert.deepEqual(splitProductTitle('ChatGPT Plus（菲区）'), { name: 'ChatGPT Plus', notes: ['菲区'] })
  assert.deepEqual(splitProductTitle('Claude Pro 官方正规充值【质保30天】'), { name: 'Claude Pro 官方正规充值', notes: ['质保30天'] })
  assert.deepEqual(splitProductTitle('【热卖】Plus (iOS) 1个月'), { name: 'Plus 1个月', notes: ['热卖', 'iOS'] })
})

test('product title: titles without usable notes stay intact', () => {
  assert.deepEqual(splitProductTitle('Claude KYC'), { name: 'Claude KYC', notes: [] })
  assert.deepEqual(splitProductTitle('【质保30天】'), { name: '【质保30天】', notes: [] })
  assert.deepEqual(splitProductTitle('Plan (a long explanation that belongs to the title)'), {
    name: 'Plan (a long explanation that belongs to the title)',
    notes: [],
  })
  assert.deepEqual(splitProductTitle(''), { name: '', notes: [] })
})
