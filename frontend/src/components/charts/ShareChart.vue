<script setup lang="ts">
import { computed } from 'vue'
import { VisSingleContainer, VisDonut, VisTooltip } from '@unovis/vue'

type Row = { level: number; amount: string | number }
const props = defineProps<{ data: Row[] }>()

const colors = ['#4a787c', '#b8a06a', '#6d9498', '#c4b48a']

const chartData = computed(() =>
  (props.data || []).map((d) => ({
    key: `L${d.level}`,
    label: `${d.level} 级代理`,
    value: Number(d.amount || 0),
  })),
)

const value = (d: any) => d.value
const color = (_: any, i: number) => colors[i % colors.length]
</script>

<template>
  <div class="anim-chart flex h-64 flex-col">
    <div class="relative mx-auto h-48 w-48">
      <VisSingleContainer :duration="200" :data="chartData" :height="192" :width="192">
        <VisDonut
          :value="value"
          :color="color"
          :arc-width="22"
          :pad-angle="0.03"
          :corner-radius="6"
        />
        <VisTooltip />
      </VisSingleContainer>
    </div>
    <div class="mt-auto flex flex-wrap justify-center gap-3 text-xs text-muted">
      <span v-for="(d, i) in chartData" :key="d.key" class="inline-flex items-center gap-2">
        <i class="h-2.5 w-2.5 rounded-full" :style="{ background: colors[i % colors.length] }" />
        {{ d.label }}
      </span>
    </div>
  </div>
</template>
