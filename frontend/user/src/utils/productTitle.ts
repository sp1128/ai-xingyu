export interface ProductTitleParts {
  name: string
  notes: string[]
}

/** 超过这个长度的括号内容更像正文，留在标题里 */
const MAX_NOTE_LENGTH = 14
const BRACKET_PATTERN = /【([^【】]*)】|（([^（）]*)）|\(([^()]*)\)|\[([^[\]]*)\]/g

/**
 * 把标题里的括号备注拆出来，列表里就能先比较套餐名，再看地区、质保等差异。
 * 例：`ChatGPT Plus（菲区）` → 名称 `ChatGPT Plus`，备注 `菲区`
 */
export const splitProductTitle = (title: string): ProductTitleParts => {
  const source = String(title ?? '').trim()
  const notes: string[] = []
  const name = source
    .replace(BRACKET_PATTERN, (match, ...groups) => {
      const note = String(groups.slice(0, 4).find((item) => item !== undefined) ?? '').trim()
      if (!note || Array.from(note).length > MAX_NOTE_LENGTH) return match
      notes.push(note)
      return ' '
    })
    .replace(/\s+/g, ' ')
    .trim()
  // 整个标题都在括号里时没有名称可用，保持原样
  return name ? { name, notes } : { name: source, notes: [] }
}
