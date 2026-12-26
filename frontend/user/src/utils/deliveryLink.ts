/** 从交付内容里取第一个网址，用来显示「打开充值地址」按钮 */
export const extractDeliveryUrl = (text: unknown): string => {
  const match = String(text ?? '').match(/https?:\/\/[^\s<>"'，。；、）】》]+/i)
  if (!match) return ''
  try {
    const url = new URL(match[0].replace(/[.,;:!?)\]]+$/, ''))
    return url.protocol === 'https:' || url.protocol === 'http:' ? url.href : ''
  } catch {
    return ''
  }
}
