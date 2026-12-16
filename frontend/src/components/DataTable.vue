<script setup lang="ts" generic="T extends { id: string | number }">
import { computed, h } from 'vue'
import {
  FlexRender,
  getCoreRowModel,
  useVueTable,
  type ColumnDef,
} from '@tanstack/vue-table'

const props = defineProps<{
  columns: ColumnDef<T, any>[]
  data: T[]
  loading?: boolean
}>()

const table = useVueTable({
  get data() {
    return props.data
  },
  get columns() {
    return props.columns
  },
  getCoreRowModel: getCoreRowModel(),
  getRowId: (row) => String(row.id),
})

const rows = computed(() => table.getRowModel().rows)

function rowDelay(idx: number) {
  return Math.min(idx * 0.025, 0.28)
}
</script>

<template>
  <div class="overflow-x-auto">
    <table class="w-full min-w-[720px] border-collapse text-sm">
      <thead>
        <tr class="border-b border-[rgba(74,120,124,0.10)] bg-[rgba(238,244,243,0.55)]">
          <th
            v-for="header in table.getFlatHeaders()"
            :key="header.id"
            class="px-4 py-3.5 text-left text-[12px] font-medium tracking-[0.1em] text-muted"
          >
            <FlexRender :render="header.column.columnDef.header" :props="header.getContext()" />
          </th>
        </tr>
      </thead>
      <tbody>
        <tr v-if="loading">
          <td :colspan="columns.length" class="px-4 py-12 text-center text-muted">加载中…</td>
        </tr>
        <tr v-else-if="!rows.length">
          <td :colspan="columns.length" class="px-4 py-12 text-center text-muted">暂无数据</td>
        </tr>
        <tr
          v-for="(row, idx) in rows"
          :key="row.id"
          class="anim-row border-b border-[rgba(74,120,124,0.06)] transition-[background-color,transform,box-shadow] duration-300 ease-out hover:bg-[rgba(74,120,124,0.045)] hover:translate-x-[1px] hover:shadow-[inset_3px_0_0_rgba(184,160,106,0.7)]"
          :style="{ animationDelay: rowDelay(idx) + 's' }"
        >
          <td v-for="cell in row.getVisibleCells()" :key="cell.id" class="px-4 py-3.5 text-foreground/90">
            <FlexRender :render="cell.column.columnDef.cell" :props="cell.getContext()" />
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
