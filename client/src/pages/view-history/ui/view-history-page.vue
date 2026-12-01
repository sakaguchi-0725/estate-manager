<script setup lang="ts">
import { ref } from 'vue'
import { PropertyCard, type PropertySummary } from '@/features/property-card'

const histories = ref<PropertySummary[]>([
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
  },
  {
    id: 2,
    name: '南方レジデンス 305',
    rent: 75000,
    managementFee: 4000,
    layout: '1LDK',
    station: '南方',
    walkMinutes: 3,
    address: '大阪市淀川区西中島1-2-3',
    hue: 210,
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
  },
  {
    id: 12,
    name: '塚口ステーションハイム 602',
    rent: 82000,
    managementFee: 6000,
    layout: '2LDK',
    station: '塚口',
    walkMinutes: 3,
    address: '尼崎市南塚口町2-1-1',
    hue: 15,
  },
])
</script>

<template>
  <div class="space-y-4">
    <h1 class="text-xl font-bold">閲覧履歴</h1>
    <p v-if="histories.length === 0" class="py-12 text-center text-muted-foreground">
      閲覧した物件はまだありません
    </p>
    <PropertyCard v-for="property in histories" :key="property.id" :property="property" />
  </div>
</template>
