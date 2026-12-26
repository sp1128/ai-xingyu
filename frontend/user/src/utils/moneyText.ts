/** 金额展示：人民币用 ¥ 并省略整数后的 .00，其他币种保持「金额 币种」。英文界面用 CN¥，避免和日元混淆 */
export const moneyText = (amount: string | number, currency: unknown, locale = 'zh-CN'): string => {
  const text = String(amount)
  const code = String(currency ?? '').trim().toUpperCase()
  if (!code) return text
  if (code !== 'CNY' || !/^-?\d+(\.\d+)?$/.test(text)) return `${text} ${code}`
  const symbol = locale.startsWith('zh') ? '¥' : 'CN¥'
  const trimmed = text.replace(/\.0+$/, '')
  return trimmed.startsWith('-') ? `-${symbol}${trimmed.slice(1)}` : `${symbol}${trimmed}`
}
