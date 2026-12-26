import { describe, expect, it } from 'vitest'
import { buildDeliveryData, hasDeliveryContent, isRedeemUrlValid } from './delivery'

const labels = { cardKey: '卡密', redeemUrl: '自助充值地址' }
const form = (patch = {}) => ({ cardKey: '', redeemUrl: '', note: '', entries: [], ...patch })

describe('delivery form', () => {
  it('puts the card key and redeem url into separate entries', () => {
    expect(buildDeliveryData(form({ cardKey: ' ABC \n DEF ', redeemUrl: 'https://a.example/x ' }), labels)).toEqual({
      entries: [
        { key: '卡密', value: 'ABC \n DEF' },
        { key: '自助充值地址', value: 'https://a.example/x' },
      ],
    })
  })

  it('keeps note and extra fields, dropping empty ones', () => {
    expect(buildDeliveryData(form({ note: ' hi ', entries: [{ key: ' a ', value: ' 1 ' }, { key: '', value: ' ' }] }), labels)).toEqual({
      note: 'hi',
      entries: [{ key: 'a', value: '1' }],
    })
  })

  it('does not treat a prefilled url alone as content', () => {
    expect(hasDeliveryContent(form({ redeemUrl: 'https://a.example' }))).toBe(false)
    expect(hasDeliveryContent(form({ cardKey: 'x' }))).toBe(true)
    expect(hasDeliveryContent(form({ note: 'x' }))).toBe(true)
  })

  it('accepts only http(s) urls', () => {
    expect(isRedeemUrlValid('')).toBe(true)
    expect(isRedeemUrlValid('https://a.example/r?x=1')).toBe(true)
    expect(isRedeemUrlValid('a.example')).toBe(false)
    expect(isRedeemUrlValid('javascript:alert(1)')).toBe(false)
    expect(isRedeemUrlValid('https://a.example 卡密')).toBe(false)
  })
})
