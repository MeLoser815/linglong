<script setup lang="ts">
import { computed } from 'vue'
import { VisXYContainer, VisLine, VisArea, VisAxis, VisTooltip, VisCrosshair } from '@unovis/vue'
import { CurveType } from '@unovis/ts'

type Point = { day: string; order_amount: string | number; commission_amount: string | number }

const props = defineProps<{ data: Point[] }>()

const points = computed(() =>
  (props.data || []).map((d, i) => ({
    x: i,
    label: d.day,
    order: Number(d.order_amount || 0),
    commission: Number(d.commission_amount || 0),
  })),
)

const x = (_: any, i: number) => i
const yOrder = (d: any) => d.order
const yComm = (d: any) => d.commission
const tickFormat = (i: number) => points.value[i]?.label || ''
</script>

<template>
  <div class="anim-chart h-64 w-full">
    <VisXYContainer :duration="200" :data="points" :height="256" :margin="{ top: 10, right: 12, bottom: 28, left: 44 }">
      <VisArea :x="x" :y="yOrder" color="rgba(74,120,124,0.12)" :curve-type="CurveType.MonotoneX" />
      <VisLine :x="x" :y="yOrder" color="#4a787c" :curve-type="CurveType.MonotoneX" :line-width="2.5" />
      <VisLine :x="x" :y="yComm" color="#b8a06a" :curve-type="CurveType.MonotoneX" :line-width="2" />
      <VisAxis type="x" :tick-format="tickFormat" :tick-line="false" :domain-line="false" color="#6a7f84" />
      <VisAxis type="y" :tick-line="false" :domain-line="false" color="#6a7f84" :num-ticks="4" />
      <VisCrosshair color="rgba(184,160,106,0.4)" />
      <VisTooltip />
    </VisXYContainer>
    <div class="mt-2 flex gap-4 text-xs text-muted">
      <span class="inline-flex items-center gap-2"><i class="h-2.5 w-2.5 rounded-full bg-primary" />订单金额</span>
      <span class="inline-flex items-center gap-2"><i class="h-2.5 w-2.5 rounded-full bg-accent" />佣金金额</span>
    </div>
  </div>
</template>
