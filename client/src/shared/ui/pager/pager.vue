<script setup lang="ts">
import { ChevronLeftIcon, ChevronRightIcon } from '@lucide/vue'
import { Button } from '@/shared/ui/button'

const props = defineProps<{ totalPages: number }>()
const page = defineModel<number>({ required: true })
</script>

<template>
  <nav class="flex items-center justify-center gap-1">
    <Button variant="ghost" size="icon-sm" :disabled="page <= 1" @click="page--">
      <ChevronLeftIcon />
    </Button>
    <Button
      v-for="n in Math.max(props.totalPages, 1)"
      :key="n"
      :variant="n === page ? 'outline' : 'ghost'"
      size="icon-sm"
      @click="page = n"
    >
      {{ n }}
    </Button>
    <Button variant="ghost" size="icon-sm" :disabled="page >= props.totalPages" @click="page++">
      <ChevronRightIcon />
    </Button>
  </nav>
</template>
