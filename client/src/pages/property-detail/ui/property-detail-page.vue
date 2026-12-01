<script setup lang="ts">
import { computed, ref } from 'vue'
import { MailIcon, MapPinIcon, StarIcon, StoreIcon, TrainFrontIcon } from '@lucide/vue'
import { useSession } from '@/features/session'
import { formatYen } from '@/shared/lib/price'
import { Button } from '@/shared/ui/button'
import { Photo } from '@/shared/ui/photo'
import InquiryDialog from './inquiry-dialog.vue'
import LoginRequiredDialog from './login-required-dialog.vue'

const { isLoggedIn } = useSession()

const property = ref({
  name: '十三グリーンハイツ 201',
  rent: 80000,
  managementFee: 5000,
  deposit: 80000,
  keyMoney: 80000,
  layout: '1LDK',
  address: '大阪市淀川区十三東1-1-1',
  images: [140, 200, 35, 280, 90],
  stations: [
    { name: '神崎川', walk: 12 },
    { name: '十三', walk: 5 },
  ],
  store: { name: 'みどり不動産 十三店', address: '大阪市淀川区十三本町1-2-3' },
})

const isFavorite = ref(false)
const imageIndex = ref(0)
const inquiryOpen = ref(false)
const loginRequiredOpen = ref(false)

const mainHue = computed(() => property.value.images[imageIndex.value] ?? 0)
const sortedStations = computed(() => [...property.value.stations].sort((a, b) => a.walk - b.walk))
const specs = computed(() => [
  { label: '賃料', value: formatYen(property.value.rent) },
  { label: '管理費', value: formatYen(property.value.managementFee) },
  { label: '敷金', value: formatYen(property.value.deposit) },
  { label: '礼金', value: formatYen(property.value.keyMoney) },
  { label: '間取り', value: property.value.layout },
  { label: '住所', value: property.value.address },
])

function onFavorite() {
  if (!isLoggedIn.value) {
    loginRequiredOpen.value = true
    return
  }
  isFavorite.value = !isFavorite.value
}
</script>

<template>
  <div class="grid gap-6 md:grid-cols-[3fr_2fr]">
    <section class="space-y-2">
      <Photo :hue="mainHue" class="aspect-4/3 w-full rounded-xl" />
      <div class="grid grid-cols-5 gap-2">
        <button
          v-for="(hue, index) in property.images"
          :key="index"
          type="button"
          class="rounded-lg ring-offset-2 transition"
          :class="index === imageIndex ? 'ring-2 ring-foreground' : 'opacity-70 hover:opacity-100'"
          @click="imageIndex = index"
        >
          <Photo :hue="hue" class="aspect-4/3 w-full" />
        </button>
      </div>
    </section>

    <section class="space-y-5">
      <div class="flex items-start justify-between gap-2">
        <h1 class="text-xl font-bold">{{ property.name }}</h1>
        <Button variant="outline" size="sm" @click="onFavorite">
          <StarIcon :class="{ 'fill-amber-400 text-amber-400': isFavorite }" />
          <span class="hidden sm:inline">お気に入り</span>
        </Button>
      </div>

      <dl class="divide-y rounded-xl border bg-card text-sm">
        <div v-for="spec in specs" :key="spec.label" class="grid grid-cols-[6rem_1fr] px-3 py-2">
          <dt class="text-muted-foreground">{{ spec.label }}</dt>
          <dd :class="{ 'text-lg font-bold': spec.label === '賃料' }">{{ spec.value }}</dd>
        </div>
      </dl>

      <div class="space-y-1">
        <h2 class="flex items-center gap-1 font-semibold">
          <TrainFrontIcon class="size-4" />
          最寄り駅
        </h2>
        <p v-for="station in sortedStations" :key="station.name" class="text-sm">
          {{ station.name }}駅 徒歩{{ station.walk }}分
        </p>
      </div>

      <div class="space-y-1">
        <h2 class="flex items-center gap-1 font-semibold">
          <StoreIcon class="size-4" />
          取り扱い店舗
        </h2>
        <p class="text-sm">{{ property.store.name }}</p>
        <p class="flex items-center gap-1 text-sm text-muted-foreground">
          <MapPinIcon class="size-3.5" />
          {{ property.store.address }}
        </p>
      </div>

      <Button size="lg" class="w-full" @click="inquiryOpen = true">
        <MailIcon />
        この物件に問い合わせる
      </Button>
    </section>

    <InquiryDialog v-model:open="inquiryOpen" :property-name="property.name" />
    <LoginRequiredDialog v-model:open="loginRequiredOpen" />
  </div>
</template>
