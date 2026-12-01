<script setup lang="ts">
import { ref } from 'vue'
import { PropertyCard, type PropertySummary } from '@/features/property-card'
import { Button } from '@/shared/ui/button'

const favorites = ref<(PropertySummary & { published: boolean })[]>([
  {
    id: 1,
    name: '十三グリーンハイツ 201',
    rent: 80000,
    managementFee: 5000,
    layout: '1LDK',
    station: '十三',
    walkMinutes: 5,
    address: '大阪市淀川区十三東1-1-1',
    hue: 140,
    published: true,
  },
  {
    id: 16,
    name: '岡本テラス 102',
    rent: 100000,
    managementFee: 8000,
    layout: '2LDK',
    station: '岡本',
    walkMinutes: 7,
    address: '神戸市東灘区岡本1-5-6',
    hue: 75,
    published: false,
  },
  {
    id: 15,
    name: '夙川ブランシェ 202',
    rent: 95000,
    managementFee: 7000,
    layout: '1LDK',
    station: '夙川',
    walkMinutes: 4,
    address: '西宮市相生町3-14',
    hue: 350,
    published: true,
  },
])

function remove(id: number) {
  favorites.value = favorites.value.filter((favorite) => favorite.id !== id)
}
</script>

<template>
  <div class="space-y-4">
    <h1 class="text-xl font-bold">お気に入り</h1>
    <p v-if="favorites.length === 0" class="py-12 text-center text-muted-foreground">
      お気に入りの物件はまだありません
    </p>
    <PropertyCard
      v-for="favorite in favorites"
      :key="favorite.id"
      :property="favorite"
      :ended="!favorite.published"
    >
      <template #action>
        <Button variant="outline" size="sm" @click="remove(favorite.id)">解除</Button>
      </template>
    </PropertyCard>
  </div>
</template>
