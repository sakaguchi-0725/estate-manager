<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronDownIcon, SearchIcon } from '@lucide/vue'
import { PropertyCard, type PropertySummary } from '@/features/property-card'
import { Button } from '@/shared/ui/button'
import { Checkbox } from '@/shared/ui/checkbox'
import { Label } from '@/shared/ui/label'
import { NativeSelect, NativeSelectOption } from '@/shared/ui/native-select'
import { Pager } from '@/shared/ui/pager'
import { Separator } from '@/shared/ui/separator'

type LineId = 'kyoto' | 'kobe' | 'takarazuka'
type NearestStation = { line: LineId; name: string; walk: number }
type Property = Omit<PropertySummary, 'station' | 'walkMinutes'> & { stations: NearestStation[] }
type Condition = {
  line: LineId | ''
  stations: string[]
  rentMin: number | null
  rentMax: number | null
  layouts: string[]
  walk: number | null
}

const PAGE_SIZE = 20

const lines = ref<{ id: LineId; name: string; stations: string[] }[]>([
  {
    id: 'kyoto',
    name: '京都線',
    stations: [
      '大阪梅田',
      '十三',
      '南方',
      '崇禅寺',
      '淡路',
      '上新庄',
      '相川',
      '正雀',
      '摂津市',
      '南茨木',
      '茨木市',
    ],
  },
  {
    id: 'kobe',
    name: '神戸線',
    stations: [
      '大阪梅田',
      '中津',
      '十三',
      '神崎川',
      '園田',
      '塚口',
      '武庫之荘',
      '西宮北口',
      '夙川',
      '芦屋川',
      '岡本',
      '御影',
      '六甲',
      '王子公園',
      '春日野道',
      '神戸三宮',
    ],
  },
  {
    id: 'takarazuka',
    name: '宝塚線',
    stations: [
      '大阪梅田',
      '中津',
      '十三',
      '三国',
      '庄内',
      '服部天神',
      '曽根',
      '岡町',
      '豊中',
      '蛍池',
      '石橋阪大前',
      '池田',
      '川西能勢口',
    ],
  },
])
const layoutOptions = ref(['1R', '1K', '1DK', '1LDK', '2K', '2DK', '2LDK', '3LDK以上'])
const rentOptions = ref(Array.from({ length: 18 }, (_, i) => (i + 3) * 10000))
const walkOptions = ref([5, 10, 15, 20])

const properties = ref<Property[]>([
  {
    id: 1,
    name: '十三グリーンハイツ 201',
    rent: 80000,
    managementFee: 5000,
    layout: '1LDK',
    address: '大阪市淀川区十三東1-1-1',
    hue: 140,
    stations: [
      { line: 'kyoto', name: '十三', walk: 5 },
      { line: 'kobe', name: '十三', walk: 5 },
      { line: 'takarazuka', name: '十三', walk: 5 },
      { line: 'kobe', name: '神崎川', walk: 12 },
    ],
  },
  {
    id: 2,
    name: '南方レジデンス 305',
    rent: 75000,
    managementFee: 4000,
    layout: '1LDK',
    address: '大阪市淀川区西中島1-2-3',
    hue: 210,
    stations: [{ line: 'kyoto', name: '南方', walk: 3 }],
  },
  {
    id: 3,
    name: '十三ハイツ 102',
    rent: 90000,
    managementFee: 6000,
    layout: '2LDK',
    address: '大阪市淀川区十三本町2-3-4',
    hue: 25,
    stations: [
      { line: 'kyoto', name: '十三', walk: 8 },
      { line: 'kobe', name: '十三', walk: 8 },
      { line: 'takarazuka', name: '十三', walk: 8 },
    ],
  },
  {
    id: 4,
    name: '崇禅寺メゾン 203',
    rent: 62000,
    managementFee: 3000,
    layout: '1K',
    address: '大阪市東淀川区柴島1-4-5',
    hue: 330,
    stations: [
      { line: 'kyoto', name: '崇禅寺', walk: 4 },
      { line: 'kyoto', name: '南方', walk: 11 },
    ],
  },
  {
    id: 5,
    name: '淡路駅前コーポ 401',
    rent: 58000,
    managementFee: 3000,
    layout: '1DK',
    address: '大阪市東淀川区淡路4-2-1',
    hue: 50,
    stations: [{ line: 'kyoto', name: '淡路', walk: 2 }],
  },
  {
    id: 6,
    name: '上新庄パークサイド 105',
    rent: 68000,
    managementFee: 4000,
    layout: '2K',
    address: '大阪市東淀川区瑞光1-6-8',
    hue: 170,
    stations: [{ line: 'kyoto', name: '上新庄', walk: 7 }],
  },
  {
    id: 7,
    name: '正雀ガーデン 302',
    rent: 72000,
    managementFee: 5000,
    layout: '2DK',
    address: '摂津市正雀本町1-3-3',
    hue: 95,
    stations: [{ line: 'kyoto', name: '正雀', walk: 6 }],
  },
  {
    id: 8,
    name: '南茨木ソレイユ 501',
    rent: 98000,
    managementFee: 8000,
    layout: '3LDK以上',
    address: '茨木市天王2-5-10',
    hue: 40,
    stations: [{ line: 'kyoto', name: '南茨木', walk: 9 }],
  },
  {
    id: 9,
    name: '中津リバーサイド 1102',
    rent: 115000,
    managementFee: 10000,
    layout: '1LDK',
    address: '大阪市北区中津3-8-2',
    hue: 230,
    stations: [
      { line: 'kobe', name: '中津', walk: 3 },
      { line: 'takarazuka', name: '中津', walk: 3 },
    ],
  },
  {
    id: 10,
    name: '神崎川コート 303',
    rent: 60000,
    managementFee: 3000,
    layout: '1K',
    address: '大阪市淀川区新高1-9-4',
    hue: 190,
    stations: [{ line: 'kobe', name: '神崎川', walk: 4 }],
  },
  {
    id: 11,
    name: '園田ヒルズ 204',
    rent: 66000,
    managementFee: 4000,
    layout: '1DK',
    address: '尼崎市南園田1-2-7',
    hue: 300,
    stations: [{ line: 'kobe', name: '園田', walk: 6 }],
  },
  {
    id: 12,
    name: '塚口ステーションハイム 602',
    rent: 82000,
    managementFee: 6000,
    layout: '2LDK',
    address: '尼崎市南塚口町2-1-1',
    hue: 15,
    stations: [{ line: 'kobe', name: '塚口', walk: 3 }],
  },
  {
    id: 13,
    name: '武庫之荘フラット 101',
    rent: 55000,
    managementFee: 3000,
    layout: '1R',
    address: '尼崎市武庫之荘1-12-4',
    hue: 260,
    stations: [{ line: 'kobe', name: '武庫之荘', walk: 8 }],
  },
  {
    id: 14,
    name: '西宮北口テラス 703',
    rent: 128000,
    managementFee: 12000,
    layout: '3LDK以上',
    address: '西宮市高松町5-22',
    hue: 120,
    stations: [{ line: 'kobe', name: '西宮北口', walk: 5 }],
  },
  {
    id: 15,
    name: '夙川ブランシェ 202',
    rent: 95000,
    managementFee: 7000,
    layout: '1LDK',
    address: '西宮市相生町3-14',
    hue: 350,
    stations: [{ line: 'kobe', name: '夙川', walk: 4 }],
  },
  {
    id: 16,
    name: '岡本テラス 102',
    rent: 100000,
    managementFee: 8000,
    layout: '2LDK',
    address: '神戸市東灘区岡本1-5-6',
    hue: 75,
    stations: [{ line: 'kobe', name: '岡本', walk: 7 }],
  },
  {
    id: 17,
    name: '御影グランメール 305',
    rent: 87000,
    managementFee: 6000,
    layout: '1LDK',
    address: '神戸市東灘区御影2-3-9',
    hue: 200,
    stations: [{ line: 'kobe', name: '御影', walk: 5 }],
  },
  {
    id: 18,
    name: '六甲アベニュー 402',
    rent: 64000,
    managementFee: 4000,
    layout: '1K',
    address: '神戸市灘区宮山町3-1-2',
    hue: 155,
    stations: [{ line: 'kobe', name: '六甲', walk: 3 }],
  },
  {
    id: 19,
    name: '三国リーフ 206',
    rent: 61000,
    managementFee: 3000,
    layout: '1K',
    address: '大阪市淀川区新高3-4-11',
    hue: 100,
    stations: [{ line: 'takarazuka', name: '三国', walk: 4 }],
  },
  {
    id: 20,
    name: '服部天神ハウス 301',
    rent: 70000,
    managementFee: 4000,
    layout: '1DK',
    address: '豊中市服部元町1-6-3',
    hue: 280,
    stations: [{ line: 'takarazuka', name: '服部天神', walk: 2 }],
  },
  {
    id: 21,
    name: '岡町レジデンス 503',
    rent: 89000,
    managementFee: 6000,
    layout: '2LDK',
    address: '豊中市中桜塚1-2-8',
    hue: 10,
    stations: [{ line: 'takarazuka', name: '岡町', walk: 6 }],
  },
  {
    id: 22,
    name: '豊中ヴィラ 201',
    rent: 76000,
    managementFee: 5000,
    layout: '2K',
    address: '豊中市本町1-10-5',
    hue: 180,
    stations: [{ line: 'takarazuka', name: '豊中', walk: 4 }],
  },
  {
    id: 23,
    name: '石橋キャンパスサイド 108',
    rent: 49000,
    managementFee: 2000,
    layout: '1R',
    address: '池田市石橋1-7-2',
    hue: 60,
    stations: [{ line: 'takarazuka', name: '石橋阪大前', walk: 3 }],
  },
  {
    id: 24,
    name: '池田ルミエール 402',
    rent: 83000,
    managementFee: 6000,
    layout: '2DK',
    address: '池田市栄町5-1',
    hue: 240,
    stations: [{ line: 'takarazuka', name: '池田', walk: 9 }],
  },
])

const form = ref<Condition>({
  line: '',
  stations: [],
  rentMin: null,
  rentMax: null,
  layouts: [],
  walk: null,
})
function clone(c: Condition): Condition {
  return { ...c, stations: [...c.stations], layouts: [...c.layouts] }
}

const applied = ref<Condition>(clone(form.value))
const page = ref(1)
const conditionOpen = ref(false)

const stationOptions = computed(
  () => lines.value.find((line) => line.id === form.value.line)?.stations ?? [],
)

function onLineChange() {
  form.value.stations = []
}

function toggle(list: string[], value: string, checked: boolean | 'indeterminate') {
  const index = list.indexOf(value)
  if (checked === true && index < 0) list.push(value)
  if (checked !== true && index >= 0) list.splice(index, 1)
}

function matches(property: Property, c: Condition) {
  const stationOk = property.stations.some(
    (s) =>
      (!c.line || s.line === c.line) &&
      (c.stations.length === 0 || c.stations.includes(s.name)) &&
      (c.walk === null || s.walk <= c.walk),
  )
  return (
    stationOk &&
    (c.rentMin === null || property.rent >= c.rentMin) &&
    (c.rentMax === null || property.rent <= c.rentMax) &&
    (c.layouts.length === 0 || c.layouts.includes(property.layout))
  )
}

const results = computed<PropertySummary[]>(() =>
  properties.value
    .filter((p) => matches(p, applied.value))
    .map(({ stations, ...rest }) => {
      const nearest = stations.reduce((a, b) => (b.walk < a.walk ? b : a))
      return { ...rest, station: nearest.name, walkMinutes: nearest.walk }
    }),
)
const totalPages = computed(() => Math.ceil(results.value.length / PAGE_SIZE))
const pageItems = computed(() =>
  results.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE),
)

function search() {
  applied.value = clone(form.value)
  page.value = 1
  conditionOpen.value = false
}
</script>

<template>
  <div class="flex flex-col gap-6 md:flex-row md:items-start">
    <aside class="md:sticky md:top-20 md:w-72 md:shrink-0">
      <Button
        variant="outline"
        class="w-full justify-between md:hidden"
        @click="conditionOpen = !conditionOpen"
      >
        検索条件を{{ conditionOpen ? '閉じる' : '開く' }}
        <ChevronDownIcon :class="{ 'rotate-180': conditionOpen }" />
      </Button>
      <form
        class="mt-2 space-y-4 rounded-xl border bg-card p-4 md:mt-0 md:block"
        :class="{ hidden: !conditionOpen }"
        @submit.prevent="search"
      >
        <h2 class="font-semibold">検索条件</h2>

        <div class="space-y-2">
          <Label for="line">路線</Label>
          <NativeSelect id="line" v-model="form.line" class="w-full" @change="onLineChange">
            <NativeSelectOption value="">選択してください</NativeSelectOption>
            <NativeSelectOption v-for="line in lines" :key="line.id" :value="line.id">
              {{ line.name }}
            </NativeSelectOption>
          </NativeSelect>
        </div>

        <div class="space-y-2">
          <Label>駅</Label>
          <p v-if="stationOptions.length === 0" class="text-sm text-muted-foreground">
            路線を選ぶと駅を選べます
          </p>
          <div v-else class="grid max-h-48 grid-cols-2 gap-2 overflow-y-auto">
            <Label v-for="station in stationOptions" :key="station" class="font-normal">
              <Checkbox
                :model-value="form.stations.includes(station)"
                @update:model-value="toggle(form.stations, station, $event)"
              />
              {{ station }}
            </Label>
          </div>
        </div>

        <Separator />

        <div class="space-y-2">
          <Label>賃料</Label>
          <div class="flex items-center gap-2">
            <NativeSelect v-model="form.rentMin" class="flex-1">
              <NativeSelectOption :value="null">下限なし</NativeSelectOption>
              <NativeSelectOption v-for="rent in rentOptions" :key="rent" :value="rent">
                {{ rent / 10000 }}万円
              </NativeSelectOption>
            </NativeSelect>
            〜
            <NativeSelect v-model="form.rentMax" class="flex-1">
              <NativeSelectOption :value="null">上限なし</NativeSelectOption>
              <NativeSelectOption v-for="rent in rentOptions" :key="rent" :value="rent">
                {{ rent / 10000 }}万円
              </NativeSelectOption>
            </NativeSelect>
          </div>
        </div>

        <div class="space-y-2">
          <Label>間取り</Label>
          <div class="flex flex-wrap gap-x-4 gap-y-2">
            <Label
              v-for="layout in layoutOptions"
              :key="layout"
              class="font-normal whitespace-nowrap"
            >
              <Checkbox
                :model-value="form.layouts.includes(layout)"
                @update:model-value="toggle(form.layouts, layout, $event)"
              />
              {{ layout }}
            </Label>
          </div>
        </div>

        <div class="space-y-2">
          <Label for="walk">駅徒歩</Label>
          <NativeSelect id="walk" v-model="form.walk" class="w-full">
            <NativeSelectOption :value="null">指定なし</NativeSelectOption>
            <NativeSelectOption v-for="walk in walkOptions" :key="walk" :value="walk">
              {{ walk }}分以内
            </NativeSelectOption>
          </NativeSelect>
        </div>

        <Button type="submit" class="w-full">
          <SearchIcon />
          検索
        </Button>
      </form>
    </aside>

    <section class="min-w-0 flex-1 space-y-4">
      <p>
        <span class="text-2xl font-bold">{{ results.length }}</span>
        件
      </p>
      <p v-if="results.length === 0" class="py-12 text-center text-muted-foreground">
        条件に合う物件がありません
      </p>
      <PropertyCard
        v-for="property in pageItems"
        :key="property.id"
        :property="property"
        show-address
      />
      <Pager v-if="results.length > 0" v-model="page" :total-pages="totalPages" />
    </section>
  </div>
</template>
