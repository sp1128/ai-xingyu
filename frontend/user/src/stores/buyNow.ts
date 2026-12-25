import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { CartItem } from './cart'

export const useBuyNowStore = defineStore('buyNow', () => {
    const item = ref<CartItem | null>(null)
    const manualFormValues = ref<Record<string, any> | null>(null)

    const hasItem = computed(() => item.value !== null)

    const setItem = (newItem: CartItem, prefilledManualForm?: Record<string, any> | null) => {
        item.value = { ...newItem }
        manualFormValues.value = prefilledManualForm && Object.keys(prefilledManualForm).length > 0
            ? JSON.parse(JSON.stringify(prefilledManualForm))
            : null
    }

    const clear = () => {
        item.value = null
        manualFormValues.value = null
    }

    return {
        item,
        manualFormValues,
        hasItem,
        setItem,
        clear,
    }
})
