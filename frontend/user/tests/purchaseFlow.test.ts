import assert from 'node:assert/strict'
import test from 'node:test'
import { moneyText } from '../src/utils/moneyText.ts'
import { pickFallbackChannelId, publicChannelName, withPublicChannelNames } from '../src/utils/paymentChannels.ts'
import { createGuestLookupCode } from '../src/utils/guestLookupCode.ts'
import { extractDeliveryUrl } from '../src/utils/deliveryLink.ts'
import { closePaymentWindow, navigatePaymentWindow, reservePaymentWindow } from '../src/utils/paymentWindow.ts'
import { resolvePaymentBrand } from '../src/utils/paymentBrands.ts'

test('CNY amounts use a symbol and drop only an all-zero fraction', () => {
  assert.equal(moneyText('136.00', 'CNY'), '¥136')
  assert.equal(moneyText('136.50', 'cny'), '¥136.50')
  assert.equal(moneyText('-13.60', 'CNY'), '-¥13.60')
  assert.equal(moneyText('136.00', 'CNY', 'en-US'), 'CN¥136')
  assert.equal(moneyText('9.00', 'USD'), '9.00 USD')
  assert.equal(moneyText('9.00', ''), '9.00')
})

const channels = [
  { id: 2, name: '微信-TY', channel_type: 'wxpay' },
  { id: 3, name: '支付宝-YC', channel_type: 'alipay' },
  { id: 1, name: '支付宝-TY', channel_type: 'alipay' },
]

test('merchant codes are hidden and duplicates become backups', () => {
  const named = withPublicChannelNames(channels, (name, index) => `${name} backup ${index}`)
  assert.deepEqual(named.map((c) => c.name), ['微信', '支付宝', '支付宝 backup 1'])
  assert.deepEqual(named.map((c) => c.id), [2, 3, 1])
  assert.equal(publicChannelName('USDT-TRC', 'usdt'), 'USDT-TRC')
  assert.equal(publicChannelName('支付宝扫码', 'alipay'), '支付宝扫码')
})

test('fallback channel prefers a usable alipay, then the first usable one', () => {
  assert.equal(pickFallbackChannelId(channels, () => false), 3)
  assert.equal(pickFallbackChannelId(channels, (c) => c.id === 3), 1)
  assert.equal(pickFallbackChannelId(channels, (c) => c.channel_type === 'alipay'), 2)
  assert.equal(pickFallbackChannelId(channels, () => true), undefined)
})

test('lookup codes are readable and not repeated', () => {
  const codes = Array.from({ length: 200 }, createGuestLookupCode)
  codes.forEach((code) => assert.match(code, /^[2-9A-HJKMNP-Z]{10}$/))
  assert.equal(new Set(codes).size, codes.length)
})

test('delivery link only accepts web addresses', () => {
  assert.equal(extractDeliveryUrl('卡密：ABC\n充值地址：https://example.com/redeem。'), 'https://example.com/redeem')
  assert.equal(extractDeliveryUrl('javascript:alert(1)'), '')
  assert.equal(extractDeliveryUrl(undefined), '')
})

test('payment page fills the reserved tab, or reports that none is available', () => {
  const opened: string[] = []
  const tab = { closed: false, opener: {} as unknown, location: { replace: (url: string) => opened.push(url) }, close() { this.closed = true } }
  ;(globalThis as any).window = { open: () => tab }
  reservePaymentWindow('loading')
  assert.equal(navigatePaymentWindow('https://pay.example/1'), true)
  assert.deepEqual(opened, ['https://pay.example/1'])
  assert.equal(tab.opener, null)
  assert.equal(navigatePaymentWindow('https://pay.example/2'), false)

  reservePaymentWindow('loading')
  closePaymentWindow()
  assert.equal(tab.closed, true)
  assert.equal(navigatePaymentWindow('https://pay.example/3'), false)

  ;(globalThis as any).window = { open: () => null }
  reservePaymentWindow('loading')
  assert.equal(navigatePaymentWindow('https://pay.example/4'), false)
  delete (globalThis as any).window
})

test('payment brand icons follow the channel type', () => {
  assert.equal(resolvePaymentBrand('alipay'), 'alipay')
  assert.equal(resolvePaymentBrand('wxpay'), 'wechat')
  assert.equal(resolvePaymentBrand('WeChat'), 'wechat')
  assert.equal(resolvePaymentBrand('usdt'), null)
  assert.equal(resolvePaymentBrand(undefined), null)
})
