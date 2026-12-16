<script setup lang="ts">
import { cn } from '@/lib/utils'
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    variant?: 'default' | 'ghost' | 'outline'
    size?: 'sm' | 'md'
    class?: string
    type?: 'button' | 'submit'
    disabled?: boolean
  }>(),
  { variant: 'default', size: 'md', type: 'button' },
)

const classes = computed(() =>
  cn(
    'inline-flex items-center justify-center gap-2 rounded-xl font-medium tracking-[0.12em]',
    'transition-[transform,opacity,box-shadow,background-color,color,border-color] duration-300 ease-out',
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/25',
    'disabled:opacity-50 disabled:pointer-events-none',
    'hover:-translate-y-0.5 active:translate-y-0 active:scale-[0.98]',
    props.variant === 'default' &&
      'border border-[rgba(74,120,124,0.28)] bg-[#4a787c] text-[#f7fbfb] shadow-[0_8px_22px_rgba(74,120,124,0.20)] hover:bg-[#3f6a6e] hover:shadow-[0_12px_28px_rgba(74,120,124,0.26)]',
    props.variant === 'ghost' && 'bg-transparent text-foreground/70 hover:bg-[rgba(74,120,124,0.08)] hover:text-foreground',
    props.variant === 'outline' &&
      'border border-[rgba(74,120,124,0.22)] bg-white/80 hover:bg-white hover:border-[rgba(74,120,124,0.42)] text-[#4a787c]',
    props.size === 'sm' && 'h-9 px-3.5 text-sm',
    props.size === 'md' && 'h-11 px-5 text-sm',
    props.class,
  ),
)
</script>

<template>
  <button :type="type" :disabled="disabled" :class="classes">
    <slot />
  </button>
</template>
