import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { CartItem } from './cart'

const STORAGE_KEY = 'buy_now_draft'

interface BuyNowDraft {
    item: CartItem
    manualFormValues: Record<string, any> | null
}

/** 只存在当前标签页：刷新结算页不丢单，关闭标签页即清除填写过的邮箱等信息 */
const readDraft = (): BuyNowDraft | null => {
    try {
        const parsed = JSON.parse(sessionStorage.getItem(STORAGE_KEY) || 'null')
        return parsed?.item && Number(parsed.item.productId) > 0 && Number(parsed.item.quantity) > 0 ? parsed : null
    } catch {
        return null
    }
}

const writeDraft = (draft: BuyNowDraft | null) => {
    try {
        if (draft) {
            sessionStorage.setItem(STORAGE_KEY, JSON.stringify(draft))
        } else {
            sessionStorage.removeItem(STORAGE_KEY)
        }
    } catch {
        /* 存储不可用时退回内存态 */
    }
}

export const useBuyNowStore = defineStore('buyNow', () => {
    const draft = readDraft()
    const item = ref<CartItem | null>(draft?.item ?? null)
    const manualFormValues = ref<Record<string, any> | null>(draft?.manualFormValues ?? null)

    const hasItem = computed(() => item.value !== null)

    const setItem = (newItem: CartItem, prefilledManualForm?: Record<string, any> | null) => {
        item.value = { ...newItem }
        manualFormValues.value = prefilledManualForm && Object.keys(prefilledManualForm).length > 0
            ? JSON.parse(JSON.stringify(prefilledManualForm))
            : null
        writeDraft({ item: item.value, manualFormValues: manualFormValues.value })
    }

    const clear = () => {
        item.value = null
        manualFormValues.value = null
        writeDraft(null)
    }

    return {
        item,
        manualFormValues,
        hasItem,
        setItem,
        clear,
    }
})
