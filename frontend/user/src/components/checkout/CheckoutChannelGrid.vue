<template>
  <div v-if="channels.length > 0" class="grid grid-cols-2 gap-2">
    <button
      v-for="channel in channels"
      :key="channel.id"
      type="button"
      role="radio"
      :disabled="isDisabled(channel)"
      :aria-checked="selectedId === channel.id"
      class="min-h-[46px] rounded-xl border px-3 py-2 text-left transition-all focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary disabled:cursor-not-allowed disabled:opacity-50"
      :class="selectedId === channel.id && !isDisabled(channel) ? 'border-primary bg-primary-soft ring-1 ring-primary' : 'bg-secondary/60 hover:border-hairline-strong hover:bg-secondary'"
      @click="$emit('select', channel)"
    >
      <span class="flex items-center gap-2">
        <PaymentChannelIcon :icon="channel.icon" :type="channel.channel_type" />
        <span class="min-w-0 flex-1 truncate text-[13.5px] font-semibold">{{ channel.name }}</span>
        <Check v-if="selectedId === channel.id && !isDisabled(channel)" class="h-4 w-4 shrink-0" :stroke-width="3" aria-hidden="true" />
      </span>
      <span v-if="channel.fee_policy === 'customer_surcharge'" class="mt-1 block space-y-0.5 text-xs text-warning">
        <span class="block">{{ t('payment.feeLabel') }}：{{ feeRate(channel) }}</span>
        <span class="block">{{ t('payment.fixedFeeLabel') }}：{{ fixedFee(channel) }}</span>
      </span>
      <span v-if="isDisabled(channel)" class="mt-1 block text-xs text-warning">{{ limitHint(channel) }}</span>
    </button>
  </div>
  <p v-else class="text-xs text-muted-foreground">{{ t('checkout.noPaymentChannels') }}</p>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import { Check } from 'lucide-vue-next'
import PaymentChannelIcon from '../payment/PaymentChannelIcon.vue'

defineProps<{
  channels: any[]
  selectedId: number | null
  isDisabled: (channel?: any) => boolean
  limitHint: (channel?: any) => string
  feeRate: (channel?: any) => string
  fixedFee: (channel?: any) => string
}>()

defineEmits<{
  select: [channel: any]
}>()

const { t } = useI18n()
</script>
