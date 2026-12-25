import test from 'node:test'
import assert from 'node:assert/strict'
import {
  createInitialManualValues,
  extractEmailFromManualValues,
  normalizeManualFormSchema,
  validateSingleProductManualValues,
} from '../src/utils/manualForm.ts'

const t = (key: string, params?: Record<string, any>) => `${key}:${params?.name ?? ''}`

test('normalizeManualFormSchema drops invalid fields and dedupes options', () => {
  const fields = normalizeManualFormSchema({
    fields: [
      { key: 'email', type: 'email', required: true },
      { key: '', type: 'text' },
      { key: 'bad', type: 'password' },
      { key: 'plan', type: 'select', options: ['a', 'a', ' ', 'b'], max_len: '' },
    ],
  })
  assert.equal(fields.length, 2)
  assert.equal(fields[0].key, 'email')
  assert.equal(fields[0].required, true)
  assert.deepEqual(fields[1].options, ['a', 'b'])
  assert.deepEqual(normalizeManualFormSchema(null), [])
})

test('createInitialManualValues seeds strings and checkbox arrays', () => {
  const fields = normalizeManualFormSchema({
    fields: [
      { key: 'email', type: 'email' },
      { key: 'tags', type: 'checkbox', options: ['x', 'y'] },
    ],
  })
  assert.deepEqual(createInitialManualValues(fields), { email: '', tags: [] })
  assert.deepEqual(createInitialManualValues(fields, { email: 'a@b.co', tags: ['x'] }), {
    email: 'a@b.co',
    tags: ['x'],
  })
})

test('validateSingleProductManualValues reports required, format and option errors', () => {
  const fields = normalizeManualFormSchema({
    fields: [
      { key: 'email', type: 'email', required: true, label: { 'zh-CN': '邮箱' } },
      { key: 'plan', type: 'select', options: ['plus', 'pro'] },
      { key: 'qty', type: 'number', min: 1, max: 3 },
    ],
  })

  const empty = validateSingleProductManualValues(fields, { email: '', plan: '', qty: '' }, 'zh-CN', t)
  assert.equal(empty.valid, false)
  assert.equal(empty.errors.email, 'checkout.manualFormFieldRequired:邮箱')
  assert.equal(empty.firstError, 'checkout.manualFormFieldRequired:邮箱')

  const invalid = validateSingleProductManualValues(fields, { email: 'nope', plan: 'max', qty: '9' }, 'zh-CN', t)
  assert.equal(invalid.errors.email, 'checkout.manualFormFieldInvalid:邮箱')
  assert.equal(invalid.errors.plan, 'checkout.manualFormFieldOptionInvalid:plan')
  assert.equal(invalid.errors.qty, 'checkout.manualFormFieldNumberRange:qty')

  const ok = validateSingleProductManualValues(fields, { email: 'user@example.com', plan: 'pro', qty: '2' }, 'zh-CN', t)
  assert.equal(ok.valid, true)
  assert.equal(ok.firstError, '')
})

test('extractEmailFromManualValues prefers email fields then text fields', () => {
  const fields = normalizeManualFormSchema({
    fields: [
      { key: 'note', type: 'text' },
      { key: 'account', type: 'email' },
    ],
  })
  assert.equal(extractEmailFromManualValues(fields, { note: 'n@x.io', account: 'a@x.io' }), 'a@x.io')
  assert.equal(extractEmailFromManualValues(fields, { note: 'n@x.io', account: 'bad' }), 'n@x.io')
  assert.equal(extractEmailFromManualValues(fields, { note: 'hello', account: '' }), '')
  assert.equal(extractEmailFromManualValues(fields, null), '')
})
