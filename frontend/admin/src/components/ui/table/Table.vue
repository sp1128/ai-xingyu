<script setup lang="ts">
import type { HTMLAttributes } from "vue"
import { onBeforeUnmount, onMounted, ref } from "vue"
import { cn } from "@/lib/utils"

const props = defineProps<{
  class?: HTMLAttributes["class"]
  /** 手机上每行显示成一张卡片，不用左右滑动（样式见 style.css 的 .table-cards） */
  cards?: boolean
}>()

const tableRef = ref<HTMLTableElement | null>(null)
let observer: MutationObserver | undefined

// 卡片里没有表头，把列名写到单元格上供样式显示；没有内容的列（空或 -）在卡片里省略
const labelCells = () => {
  const table = tableRef.value
  if (!table) return
  const labels = Array.from(table.tHead?.rows[0]?.cells ?? [], (cell) => cell.textContent?.trim() ?? "")
  for (const body of table.tBodies) {
    for (const row of body.rows) {
      if (row.cells.length !== labels.length) continue
      Array.from(row.cells).forEach((cell, index) => {
        cell.dataset.label = labels[index] ?? ""
        const text = cell.textContent?.trim()
        cell.toggleAttribute("data-empty", text === "-" || (!text && !cell.childElementCount))
      })
    }
  }
}

onMounted(() => {
  if (!props.cards || !tableRef.value) return
  labelCells()
  observer = new MutationObserver(labelCells)
  observer.observe(tableRef.value, { childList: true, subtree: true, characterData: true })
})
onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <div class="relative w-full overflow-auto">
    <table ref="tableRef" :class="cn('w-full caption-bottom text-sm', cards && 'table-cards', props.class)">
      <slot />
    </table>
  </div>
</template>
