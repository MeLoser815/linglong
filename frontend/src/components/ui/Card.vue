<script setup lang="ts">
import { cn } from '@/lib/utils'
defineProps<{ class?: string; layer?: 1 | 2 | 3; eave?: boolean }>()
</script>

<template>
  <div
    :class="cn(
      'pagoda-card p-5',
      eave === false && 'no-eave',
      layer === 2 && 'tower-shadow-2',
      layer === 3 && 'tower-shadow-3',
      (!layer || layer === 1) && 'tower-shadow-1',
      $props.class,
    )"
  >
    <slot />
  </div>
</template>
