export interface ManualFormField {
  key: string
  type: string
  required: boolean
  label?: Record<string, string>
  placeholder?: Record<string, string>
  regex?: string
  min?: number
  max?: number
  max_len?: number
  options: string[]
}

const MANUAL_FIELD_TYPES = new Set([
  'text',
  'textarea',
  'phone',
  'email',
  'number',
  'select',
  'radio',
  'checkbox',
])

const EMAIL_PATTERN = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const PHONE_PATTERN = /^\+?[0-9\-()\s]{6,20}$/

const findLastUnescapedSlash = (value: string) => {
  for (let index = value.length - 1; index > 0; index -= 1) {
    if (value[index] !== '/') continue
    let backslashes = 0
    for (let cursor = index - 1; cursor >= 0 && value[cursor] === '\\'; cursor -= 1) {
      backslashes += 1
    }
    if (backslashes % 2 === 0) return index
  }
  return -1
}

export const compileManualRegex = (rawRegex?: string): RegExp | null => {
  const text = String(rawRegex || '').trim()
  if (!text) return null

  if (text.startsWith('/')) {
    const lastSlashIndex = findLastUnescapedSlash(text)
    if (lastSlashIndex > 0) {
      const pattern = text.slice(1, lastSlashIndex)
      const flags = text.slice(lastSlashIndex + 1)
      if (/^[gimsuy]*$/.test(flags)) {
        try {
          return new RegExp(pattern, flags)
        } catch {
          return null
        }
      }
    }
  }

  try {
    return new RegExp(text)
  } catch {
    return null
  }
}

export const normalizeManualFormSchema = (rawSchema: any): ManualFormField[] => {
  const rawFields = Array.isArray(rawSchema?.fields) ? rawSchema.fields : []
  return rawFields
    .map((rawField: any) => {
      const key = String(rawField?.key || '').trim()
      const type = String(rawField?.type || '').trim()
      if (!key || !MANUAL_FIELD_TYPES.has(type)) return null

      const options = Array.isArray(rawField?.options)
        ? rawField.options.map((item: any) => String(item || '').trim()).filter(Boolean)
        : []
      const minValue = Number(rawField?.min)
      const maxValue = Number(rawField?.max)
      const maxLenValue = Number(rawField?.max_len)

      return {
        key,
        type,
        required: Boolean(rawField?.required),
        label: rawField?.label || undefined,
        placeholder: rawField?.placeholder || undefined,
        regex: String(rawField?.regex || '').trim() || undefined,
        min: Number.isFinite(minValue) ? minValue : undefined,
        max: Number.isFinite(maxValue) ? maxValue : undefined,
        max_len: Number.isFinite(maxLenValue) ? maxLenValue : undefined,
        options: Array.from(new Set(options)),
      } as ManualFormField
    })
    .filter(Boolean) as ManualFormField[]
}

export const resolveManualLocalizedText = (
  jsonData: Record<string, string> | undefined,
  locale: string,
  fallback = '',
): string => {
  if (!jsonData) return fallback
  return jsonData[locale] || jsonData['zh-CN'] || jsonData['en-US'] || fallback
}

export const createInitialManualValues = (
  fields: ManualFormField[],
  seed?: Record<string, any> | null,
): Record<string, any> => {
  const result: Record<string, any> = {}
  const source = seed && typeof seed === 'object' ? seed : {}
  fields.forEach((field) => {
    const raw = source[field.key]
    if (field.type === 'checkbox') {
      result[field.key] = Array.isArray(raw)
        ? raw.map((item: any) => String(item)).filter(Boolean)
        : []
    } else {
      result[field.key] = raw == null ? '' : String(raw)
    }
  })
  return result
}

export const validateSingleProductManualValues = (
  fields: ManualFormField[],
  values: Record<string, any>,
  locale: string,
  t: (key: string, params?: Record<string, any>) => string,
): { valid: boolean; errors: Record<string, string>; firstError: string } => {
  const errors: Record<string, string> = {}
  let firstError = ''

  const setError = (key: string, message: string) => {
    if (!errors[key]) {
      errors[key] = message
      if (!firstError) firstError = message
    }
  }

  fields.forEach((field) => {
    const fieldLabel = resolveManualLocalizedText(field.label, locale, field.key)
    const rawValue = values?.[field.key]

    if (field.type === 'checkbox') {
      const list = Array.isArray(rawValue)
        ? rawValue.map((item: any) => String(item).trim()).filter(Boolean)
        : []
      if (field.required && list.length === 0) {
        setError(field.key, t('checkout.manualFormFieldRequired', { name: fieldLabel }))
        return
      }
      if (list.length > 0 && field.options.length > 0 && list.some((item) => !field.options.includes(item))) {
        setError(field.key, t('checkout.manualFormFieldOptionInvalid', { name: fieldLabel }))
      }
      return
    }

    const text = rawValue == null ? '' : String(rawValue).trim()
    if (field.required && !text) {
      setError(field.key, t('checkout.manualFormFieldRequired', { name: fieldLabel }))
      return
    }
    if (!text) return

    if (
      (field.type === 'text' || field.type === 'textarea' || field.type === 'phone' || field.type === 'email') &&
      field.max_len &&
      text.length > field.max_len
    ) {
      setError(field.key, t('checkout.manualFormFieldMaxLength', { name: fieldLabel, max: field.max_len }))
      return
    }
    if ((field.type === 'phone' && !PHONE_PATTERN.test(text)) || (field.type === 'email' && !EMAIL_PATTERN.test(text))) {
      setError(field.key, t('checkout.manualFormFieldInvalid', { name: fieldLabel }))
      return
    }
    if (field.type === 'number') {
      const numberValue = Number(text)
      if (!Number.isFinite(numberValue)) {
        setError(field.key, t('checkout.manualFormFieldNumberInvalid', { name: fieldLabel }))
        return
      }
      if ((field.min !== undefined && numberValue < field.min) || (field.max !== undefined && numberValue > field.max)) {
        setError(field.key, t('checkout.manualFormFieldNumberRange', { name: fieldLabel }))
        return
      }
    }
    if ((field.type === 'select' || field.type === 'radio') && field.options.length > 0 && !field.options.includes(text)) {
      setError(field.key, t('checkout.manualFormFieldOptionInvalid', { name: fieldLabel }))
      return
    }
    if (field.regex) {
      const regex = compileManualRegex(field.regex)
      if (!regex || !regex.test(text)) {
        setError(field.key, t('checkout.manualFormFieldInvalid', { name: fieldLabel }))
      }
    }
  })

  return {
    valid: Object.keys(errors).length === 0,
    errors,
    firstError,
  }
}

/**
 * 从订单信息表单填写值中提取有效邮箱（优先 type=email 字段，其次任意符合邮箱格式的文本字段），
 * 供游客下单时一键复用为查单与通知邮箱，免去重复输入两次邮箱。
 */
export const extractEmailFromManualValues = (
  fields: ManualFormField[],
  values: Record<string, any> | null | undefined,
): string => {
  if (!values || typeof values !== 'object') return ''
  for (const field of fields) {
    if (field.type === 'email') {
      const text = String(values[field.key] ?? '').trim()
      if (EMAIL_PATTERN.test(text)) return text
    }
  }
  for (const field of fields) {
    if (field.type === 'text' || field.type === 'textarea') {
      const text = String(values[field.key] ?? '').trim()
      if (EMAIL_PATTERN.test(text)) return text
    }
  }
  return ''
}
