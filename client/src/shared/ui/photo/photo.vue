<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Building2Icon } from '@lucide/vue'
import { cn } from 'cn'

const props = defineProps<{
  hue: number
  src?: string
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <img
    v-if="props.src"
    :src="props.src"
    alt=""
    :class="cn('rounded-lg object-cover', props.class)"
  />
  <div
    v-else
    :class="cn('flex items-center justify-center rounded-lg text-white/80', props.class)"
    :style="{
      background: `linear-gradient(135deg, hsl(${props.hue} 45% 68%), hsl(${props.hue + 35} 35% 45%))`,
    }"
  >
    <Building2Icon class="size-1/3 max-h-14 max-w-14" />
  </div>
</template>
