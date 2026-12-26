<template>
  <div v-if="fields.length > 0" class="space-y-3">
    <div v-if="!compact" class="flex items-center justify-between gap-2">
      <h3 class="text-xs font-semibold text-muted-foreground">
        {{ t('storefront.directBuy.manualSectionTitle') }}
      </h3>
    </div>

    <div class="space-y-3">
      <div v-for="field in fields" :key="field.key" class="space-y-1.5">
        <label class="block text-[13px] font-medium text-foreground">
          {{ getFieldLabel(field) }}
          <span v-if="field.required" class="ml-0.5 text-destructive">*</span>
        </label>

        <Textarea
          v-if="field.type === 'textarea'"
          :model-value="getFieldValue(field.key)"
          rows="2"
          class="bg-card text-sm"
          :placeholder="getFieldPlaceholder(field)"
          @update:model-value="updateField(field.key, $event)"
        />

        <Select
          v-else-if="field.type === 'select'"
          :model-value="getFieldValue(field.key)"
          @update:model-value="updateField(field.key, $event)"
        >
          <SelectTrigger class="h-10 w-full bg-card">
            <SelectValue :placeholder="t('checkout.manualFormSelectPlaceholder')" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem v-for="option in field.options" :key="option" :value="option">
              {{ option }}
            </SelectItem>
          </SelectContent>
        </Select>

        <div v-else-if="field.type === 'radio'" class="flex flex-wrap gap-2">
          <label
            v-for="option in field.options"
            :key="option"
            class="inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border bg-card px-3 text-xs font-medium text-foreground transition-colors hover:border-hairline-strong"
            :class="getFieldValue(field.key) === option && 'border-primary bg-primary-soft font-semibold'"
          >
            <input
              type="radio"
              :name="`direct-manual-radio-${field.key}`"
              :value="option"
              :checked="getFieldValue(field.key) === option"
              class="h-3.5 w-3.5 accent-[var(--ui-accent)]"
              @change="updateField(field.key, option)"
            />
            <span>{{ option }}</span>
          </label>
        </div>

        <div v-else-if="field.type === 'checkbox'" class="flex flex-wrap gap-2">
          <label
            v-for="option in field.options"
            :key="option"
            class="inline-flex h-9 cursor-pointer items-center gap-2 rounded-lg border bg-card px-3 text-xs font-medium text-foreground transition-colors hover:border-hairline-strong"
          >
            <Checkbox
              :model-value="isCheckboxChecked(field.key, option)"
              @update:model-value="toggleCheckbox(field.key, option, $event === true)"
            />
            <span>{{ option }}</span>
          </label>
        </div>

        <Input
          v-else
          :model-value="getFieldValue(field.key)"
          :type="field.type === 'number' ? 'number' : field.type === 'email' ? 'email' : field.type === 'phone' ? 'tel' : 'text'"
          :autocomplete="field.type === 'email' ? 'email' : undefined"
          :placeholder="getFieldPlaceholder(field)"
          class="h-11 bg-card text-base sm:text-sm"
          @update:model-value="updateField(field.key, $event)"
        />

        <p
          v-if="showErrors && errors[field.key]"
          data-direct-field-error
          class="text-xs font-medium text-destructive"
        >
          {{ errors[field.key] }}
        </p>
      </div>
    </div>

    <!-- 安全提示 -->
    <p v-if="compact" class="text-xs leading-relaxed text-muted-foreground">{{ t('storefront.directBuy.safetyGuard') }}</p>
    <div v-else class="flex items-start gap-2 rounded-lg bg-success-soft px-3 py-2 text-xs leading-relaxed text-success">
      <ShieldCheck class="mt-0.5 h-3.5 w-3.5 shrink-0" aria-hidden="true" />
      <span>{{ t('storefront.directBuy.safetyGuard') }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { ShieldCheck } from 'lucide-vue-next'
import { useAppStore } from '../../stores/app'
import { resolveManualLocalizedText, type ManualFormField } from '../../utils/manualForm'
import { Input } from '@/components/ui/input'
import { Checkbox } from '@/components/ui/checkbox'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'

const props = defineProps<{
  fields: ManualFormField[]
  modelValue: Record<string, any>
  errors: Record<string, string>
  showErrors: boolean
  /** 付款面板用：省掉小标题，提示改为一行小字 */
  compact?: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: Record<string, any>]
}>()

const { t } = useI18n()
const appStore = useAppStore()

const getFieldLabel = (field: ManualFormField) =>
  resolveManualLocalizedText(field.label, appStore.locale, field.key)

const getFieldPlaceholder = (field: ManualFormField) =>
  resolveManualLocalizedText(field.placeholder, appStore.locale, '')

const getFieldValue = (key: string) => props.modelValue?.[key] ?? ''

const updateField = (key: string, value: any) => {
  emit('update:modelValue', {
    ...props.modelValue,
    [key]: value,
  })
}

const isCheckboxChecked = (key: string, option: string) => {
  const list = props.modelValue?.[key]
  return Array.isArray(list) && list.includes(option)
}

const toggleCheckbox = (key: string, option: string, checked: boolean) => {
  const raw = props.modelValue?.[key]
  const list = Array.isArray(raw) ? [...raw] : []
  if (checked) {
    if (!list.includes(option)) list.push(option)
  } else {
    const idx = list.indexOf(option)
    if (idx !== -1) list.splice(idx, 1)
  }
  updateField(key, list)
}
</script>
