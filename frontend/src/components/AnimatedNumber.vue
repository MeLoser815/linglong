<script setup lang="ts">
import { ref, watch, onMounted } from 'vue'
import gsap from 'gsap'
import { formatMoney } from '@/lib/utils'

const props = defineProps<{ value: number | string; prefix?: string; duration?: number }>()
const display = ref('0.00')
const el = ref<HTMLElement | null>(null)

function animateTo(target: number) {
  const obj = { n: Number(String(display.value).replace(/,/g, '')) || 0 }
  gsap.to(obj, {
    n: target,
    duration: props.duration ?? 0.85,
    ease: 'power2.out',
    onUpdate: () => {
      display.value = formatMoney(obj.n)
    },
  })
  if (el.value) {
    gsap.fromTo(el.value, { opacity: 1, y: 3 }, { opacity: 1, y: 0, duration: 0.25, ease: 'power2.out' })
  }
}

onMounted(() => animateTo(Number(props.value || 0)))
watch(
  () => props.value,
  (v) => animateTo(Number(v || 0)),
)
</script>

<template>
  <span ref="el" class="inline-block tabular-nums">{{ prefix || '' }}{{ display }}</span>
</template>
