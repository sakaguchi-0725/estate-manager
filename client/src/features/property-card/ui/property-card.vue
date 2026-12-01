<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { formatYen } from '@/shared/lib/price'
import { Badge } from '@/shared/ui/badge'
import { Photo } from '@/shared/ui/photo'
import type { PropertySummary } from '../model/property-summary'

const props = defineProps<{
  property: PropertySummary
  ended?: boolean
  showAddress?: boolean
}>()
</script>

<template>
  <article
    class="relative flex flex-col gap-3 rounded-xl border bg-card p-3 sm:flex-row sm:items-center"
    :class="props.ended ? 'opacity-70' : 'transition-colors hover:border-foreground/30'"
  >
    <Photo :hue="props.property.hue" class="aspect-video w-full shrink-0 sm:aspect-4/3 sm:w-40" />
    <div class="min-w-0 flex-1 space-y-1">
      <div class="flex items-center gap-2">
        <h3 class="font-semibold">
          <RouterLink
            v-if="!props.ended"
            :to="{ name: 'property-detail', params: { id: props.property.id } }"
            class="after:absolute after:inset-0 hover:underline"
          >
            {{ props.property.name }}
          </RouterLink>
          <span v-else>{{ props.property.name }}</span>
        </h3>
        <Badge v-if="props.ended" variant="destructive">掲載終了</Badge>
      </div>
      <p>
        <span class="text-lg font-bold">{{ formatYen(props.property.rent) }}</span>
        <span class="text-sm text-muted-foreground">
          / 管理費 {{ formatYen(props.property.managementFee) }} / {{ props.property.layout }}
        </span>
      </p>
      <p class="text-sm">{{ props.property.station }}駅 徒歩{{ props.property.walkMinutes }}分</p>
      <p v-if="props.showAddress" class="text-sm text-muted-foreground">
        {{ props.property.address }}
      </p>
    </div>
    <div v-if="$slots.action" class="relative z-10 self-end sm:self-center">
      <slot name="action" />
    </div>
  </article>
</template>
