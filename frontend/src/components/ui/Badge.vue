<script setup lang="ts">
import { cn } from '@/lib/utils'
const props = defineProps<{ tone?: 'default' | 'success' | 'warning' | 'danger' | 'info'; class?: string }>()
</script>

<template>
  <span
    :class="cn(
      'inline-flex items-center rounded-full border px-2.5 py-0.5 text-xs font-medium tracking-[0.04em] transition-[transform,border-color] duration-300',
      (!tone || tone === 'default') && 'border-[rgba(74,120,124,0.14)] bg-[rgba(238,244,243,0.9)] text-[#4a6270]',
      tone === 'success' && 'border-[rgba(63,122,92,0.22)] bg-[rgba(63,122,92,0.08)] text-[#2f6a4a]',
      tone === 'warning' && 'border-[rgba(184,160,106,0.28)] bg-[rgba(184,160,106,0.09)] text-[#8a7340]',
      tone === 'danger' && 'border-[rgba(180,90,78,0.24)] bg-[rgba(180,90,78,0.08)] text-[#9a4a40]',
      tone === 'info' && 'border-[rgba(74,120,124,0.22)] bg-[rgba(74,120,124,0.08)] text-[#4a787c]',
      props.class,
    )"
  >
    <slot />
  </span>
</template>
