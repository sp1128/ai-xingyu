<template>
  <div class="rounded-xl border bg-card px-4 py-3 text-xs">
    <div class="flex flex-wrap items-center justify-between gap-x-4 gap-y-2">
      <p class="min-w-0 text-muted-foreground">
        {{ t('storefront.guestCode.label') }}
        <span class="ml-1 font-mono text-sm font-bold tracking-wide text-foreground">{{ auth.order_password }}</span>
      </p>
      <Button variant="secondary" size="sm" class="h-8 rounded-lg px-3 text-xs font-semibold" @click="copyLookup">
        <Copy class="h-3.5 w-3.5" aria-hidden="true" />
        {{ t('storefront.guestCode.copy') }}
      </Button>
    </div>
    <p class="mt-1.5 leading-relaxed text-muted-foreground">{{ t('storefront.guestCode.hint') }}</p>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Copy } from 'lucide-vue-next'
import type { GuestOrderAuth } from '../../utils/guestOrderAuth'
import { copyText } from '../../utils/clipboard'
import { toast } from '../../composables/useToast'
import { Button } from '@/components/ui/button'

const props = defineProps<{
  orderNo: string
  auth: GuestOrderAuth
}>()

const { t } = useI18n()

const copyLookup = async () => {
  try {
    await copyText(t('storefront.guestCode.copyText', {
      orderNo: props.orderNo,
      email: props.auth.email,
      code: props.auth.order_password,
    }))
    toast.success(t('payment.copied'))
  } catch {
    toast.error(t('payment.copyFailed'))
  }
}
</script>
