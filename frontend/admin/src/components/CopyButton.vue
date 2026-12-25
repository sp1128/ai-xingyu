<script setup lang="ts">
import { onBeforeUnmount, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Check, Copy } from 'lucide-vue-next'
import { copyText } from '@/utils/clipboard'
import { notifyError } from '@/utils/notify'

const props = defineProps<{ value: string | number; label?: string }>()

const { t } = useI18n()
const copied = ref(false)
let timer: ReturnType<typeof setTimeout> | undefined

const handleCopy = async () => {
  try {
    await copyText(String(props.value))
    copied.value = true
    clearTimeout(timer)
    timer = setTimeout(() => { copied.value = false }, 1500)
  } catch {
    notifyError(t('admin.common.copyFailed'))
  }
}

onBeforeUnmount(() => clearTimeout(timer))
</script>

<template>
  <button
    type="button"
    class="inline-flex h-6 shrink-0 items-center justify-center gap-1 rounded text-muted-foreground transition-colors hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring"
    :class="label ? 'px-1.5 text-xs' : 'w-6'"
    :title="copied ? t('admin.common.copied') : t('admin.common.copy')"
    :aria-label="copied ? t('admin.common.copied') : t('admin.common.copy')"
    @click.stop="handleCopy"
  >
    <Check v-if="copied" class="h-3.5 w-3.5 text-primary" />
    <Copy v-else class="h-3.5 w-3.5" />
    <span v-if="label">{{ copied ? t('admin.common.copied') : label }}</span>
  </button>
</template>
