<script setup lang="ts">
import { Motion } from 'motion-v'
</script>

<template>
  <Motion
    :initial="{ opacity: 0.65, y: 7 }"
    :animate="{ opacity: 1, y: 0 }"
    :transition="{ duration: 0.22, ease: [0.22, 1, 0.36, 1] }"
    class="h-full"
  >
    <slot />
  </Motion>
</template>
