export interface DeliveryForm {
  cardKey: string
  redeemUrl: string
  note: string
  entries: Array<{ key: string; value: string }>
}

export const isRedeemUrlValid = (value: string) => {
  const text = value.trim()
  if (!text) return true
  if (/\s/.test(text)) return false
  try {
    return ['http:', 'https:'].includes(new URL(text).protocol)
  } catch {
    return false
  }
}

/** 充值地址会自动带出，所以只有地址不算填写了交付内容 */
export const hasDeliveryContent = (form: DeliveryForm) =>
  Boolean(form.cardKey.trim() || form.note.trim() || form.entries.some((entry) => entry.value.trim()))

export const buildDeliveryData = (form: DeliveryForm, labels: { cardKey: string; redeemUrl: string }) => {
  const entries = [
    { key: labels.cardKey, value: form.cardKey.trim() },
    { key: labels.redeemUrl, value: form.redeemUrl.trim() },
  ].filter((entry) => entry.value)
  for (const entry of form.entries) {
    const key = entry.key.trim()
    const value = entry.value.trim()
    if (key || value) entries.push({ key, value })
  }
  const data: Record<string, unknown> = {}
  const note = form.note.trim()
  if (note) data.note = note
  if (entries.length) data.entries = entries
  return data
}

const redeemUrlKey = (productId: number) => `dj-admin-redeem-url:${productId}`

/** 同一商品的充值地址通常不变，记在本机，下次发货自动带出 */
export const loadRedeemUrl = (productId?: number) => {
  if (!productId) return ''
  try {
    return localStorage.getItem(redeemUrlKey(productId)) ?? ''
  } catch {
    return ''
  }
}

export const saveRedeemUrl = (productId: number | undefined, url: string) => {
  if (!productId) return
  try {
    if (url.trim()) localStorage.setItem(redeemUrlKey(productId), url.trim())
  } catch {
    // 存不了只是下次不能自动带出，不影响发货
  }
}
