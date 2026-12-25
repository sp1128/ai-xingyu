const WARRANTY_PATTERNS = [/[质質]保\s*(\d{1,3})\s*天/, /(\d{1,3})\s*天\s*[质質]保/, /(\d{1,3})[-\s]*day\s+warranty/i]

const toTexts = (title: unknown): string[] => {
  if (typeof title === 'string') return [title]
  if (title && typeof title === 'object') return Object.values(title).filter((text): text is string => typeof text === 'string')
  return []
}

/** 从商品名称解析质保天数（如「Claude Pro【质保30天】」→ 30）；没有标注返回 null */
export const resolveWarrantyDays = (title: unknown): number | null => {
  for (const text of toTexts(title)) {
    for (const pattern of WARRANTY_PATTERNS) {
      const days = Number(text.match(pattern)?.[1])
      if (days > 0) return days
    }
  }
  return null
}

export interface WarrantySummary {
  /** 去重并升序的质保天数 */
  days: number[]
  /** 是否混有没有质保的商品，需要注明适用范围 */
  partial: boolean
}

export const summarizeWarranty = (titles: unknown[]): WarrantySummary => {
  const resolved = titles.map(resolveWarrantyDays)
  const days = [...new Set(resolved.filter((value): value is number => value !== null))].sort((a, b) => a - b)
  return { days, partial: days.length > 0 && resolved.includes(null) }
}
