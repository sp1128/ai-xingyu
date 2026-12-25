import { getLocalizedText } from '@/utils/format'

export interface ManualSubmissionRow {
  key: string
  label: string
  value: string
}

const formatManualValue = (value: unknown) => {
  if (Array.isArray(value)) {
    return value.map((item) => String(item)).join(', ')
  }
  if (value === null || value === undefined) {
    return '-'
  }
  if (typeof value === 'object') {
    try {
      return JSON.stringify(value)
    } catch {
      return String(value)
    }
  }
  return String(value)
}

type ManualFormSnapshotField = {
  key: string
  label?: Record<string, unknown> | string
}

const normalizeManualSnapshotFields = (schemaSnapshot: Record<string, unknown> | null | undefined): ManualFormSnapshotField[] => {
  if (!schemaSnapshot || typeof schemaSnapshot !== 'object') return []
  const rawFields = Array.isArray(schemaSnapshot.fields) ? schemaSnapshot.fields : []
  return rawFields
    .map((field) => {
      if (!field || typeof field !== 'object') return null
      const key = String((field as Record<string, unknown>).key || '').trim()
      if (!key) return null
      return {
        key,
        label: (field as Record<string, unknown>).label as Record<string, unknown> | string | undefined,
      } satisfies ManualFormSnapshotField
    })
    .filter(Boolean) as ManualFormSnapshotField[]
}

const resolveManualFieldLabel = (field: ManualFormSnapshotField) => {
  const localized = getLocalizedText(field.label)
  if (localized) return String(localized)
  return field.key
}

export const manualSubmissionRows = (
  submission: Record<string, unknown> | null | undefined,
  schemaSnapshot?: Record<string, unknown> | null
) => {
  if (!submission || typeof submission !== 'object') return []

  const entries = Object.entries(submission).filter(([key]) => String(key).trim() !== '')
  if (entries.length === 0) return []

  const valueMap = new Map(entries.map(([key, value]) => [String(key), value] as const))
  const rows: ManualSubmissionRow[] = []

  normalizeManualSnapshotFields(schemaSnapshot).forEach((field) => {
    if (!valueMap.has(field.key)) return
    rows.push({
      key: field.key,
      label: resolveManualFieldLabel(field),
      value: formatManualValue(valueMap.get(field.key)),
    })
    valueMap.delete(field.key)
  })

  valueMap.forEach((value, key) => {
    rows.push({
      key,
      label: key,
      value: formatManualValue(value),
    })
  })

  return rows
}
