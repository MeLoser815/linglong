<script setup lang="ts">
import { cn } from '@/lib/utils'
defineProps<{ modelValue?: string; type?: string; placeholder?: string; class?: string }>()
defineEmits<{ 'update:modelValue': [string] }>()
</script>

<template>
  <input
    :type="type || 'text'"
    :value="modelValue"
    :placeholder="placeholder"
    class="h-11 w-full rounded-xl border border-[rgba(74,120,124,0.16)] bg-white/90 px-4 text-sm text-foreground outline-none transition-[border-color,box-shadow,background-color] duration-300 placeholder:text-muted/80 focus:border-[rgba(74,120,124,0.45)] focus:ring-4 focus:ring-[rgba(74,120,124,0.10)]"
    :class="cn($props.class)"
    @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
  />
</template>
