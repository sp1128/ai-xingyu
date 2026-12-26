interface PaymentChannelLike {
  id: number
  name?: string
  channel_type?: string
}

const WALLET_CHANNEL_TYPES = new Set(['alipay', 'wechat', 'wxpay', 'qqpay'])
/** 店主用来区分商户的内部代号，如「支付宝-YC」里的 YC，买家看不懂 */
const MERCHANT_CODE_SUFFIX = /\s*[-_]\s*[A-Z]{2,3}$/

const channelType = (channel: PaymentChannelLike) => String(channel.channel_type || '').toLowerCase()

export const publicChannelName = (name: unknown, type: unknown): string => {
  const text = String(name ?? '').trim()
  if (!WALLET_CHANNEL_TYPES.has(String(type || '').toLowerCase())) return text
  return text.replace(MERCHANT_CODE_SUFFIX, '') || text
}

/** 去掉内部代号；去掉后重名的，从第二个起标为备用 */
export const withPublicChannelNames = <T extends PaymentChannelLike>(
  channels: readonly T[],
  backupName: (name: string, index: number) => string,
): T[] => {
  const seen = new Map<string, number>()
  return channels.map((channel) => {
    const name = publicChannelName(channel.name, channel.channel_type)
    const count = seen.get(name) ?? 0
    seen.set(name, count + 1)
    // 原本就同名的渠道不是代号造成的，保持店主的写法
    const renamed = name !== String(channel.name ?? '').trim()
    return { ...channel, name: count > 0 && renamed ? backupName(name, count) : name }
  })
}

/** 店主没有设置默认渠道时的预选项：优先支付宝，其次第一个可用渠道 */
export const pickFallbackChannelId = <T extends PaymentChannelLike>(
  channels: readonly T[],
  disabled: (channel: T) => boolean,
): number | undefined => {
  const usable = channels.filter((channel) => !disabled(channel))
  const picked = usable.find((channel) => channelType(channel) === 'alipay') ?? usable[0]
  return picked ? Number(picked.id) : undefined
}
