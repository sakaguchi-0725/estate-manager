<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ChevronLeftIcon, ChevronRightIcon, PlusIcon, Trash2Icon, XIcon } from '@lucide/vue'
import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'
import { Label } from '@/shared/ui/label'
import { NativeSelect, NativeSelectOption } from '@/shared/ui/native-select'
import { Photo } from '@/shared/ui/photo'
import { Separator } from '@/shared/ui/separator'

type StationRow = { key: number; line: string; station: string; walk: number | '' }
type Image = { key: number; hue: number; src?: string }

const props = defineProps<{ id?: string }>()
const router = useRouter()

const MAX_STATIONS = 3

const lines = ref([
  {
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

const isEdit = computed(() => props.id !== undefined)

const form = ref(
  isEdit.value
    ? {
        name: '十三グリーンハイツ 201',
        address: '大阪市淀川区十三東1-1-1',
        rent: 80000 as number | '',
        managementFee: 5000 as number | '',
        deposit: 80000 as number | '',
        keyMoney: 80000 as number | '',
        layout: '1LDK',
      }
    : {
        name: '',
        address: '',
        rent: '' as number | '',
        managementFee: '' as number | '',
        deposit: '' as number | '',
        keyMoney: '' as number | '',
        layout: '',
      },
)
const stations = ref<StationRow[]>(
  isEdit.value
    ? [
        { key: 1, line: '京都線', station: '十三', walk: 5 },
        { key: 2, line: '神戸線', station: '神崎川', walk: 12 },
      ]
    : [{ key: 1, line: '', station: '', walk: '' }],
)
const images = ref<Image[]>(
  isEdit.value
    ? [
        { key: 1, hue: 140 },
        { key: 2, hue: 200 },
        { key: 3, hue: 35 },
      ]
    : [],
)
const fileInput = ref<HTMLInputElement | null>(null)
let nextKey = 100

const moneyFields = [
  { key: 'rent', label: '賃料' },
  { key: 'managementFee', label: '管理費' },
  { key: 'deposit', label: '敷金' },
  { key: 'keyMoney', label: '礼金' },
] as const

function stationsOf(line: string) {
  return lines.value.find((l) => l.name === line)?.stations ?? []
}

function addStation() {
  if (stations.value.length >= MAX_STATIONS) return
  stations.value.push({ key: nextKey++, line: '', station: '', walk: '' })
}

function removeStation(key: number) {
  stations.value = stations.value.filter((row) => row.key !== key)
}

function onFilesSelected(event: Event) {
  const files = (event.target as HTMLInputElement).files
  if (!files) return
  for (const file of files) {
    images.value.push({ key: nextKey++, hue: 0, src: URL.createObjectURL(file) })
  }
  ;(event.target as HTMLInputElement).value = ''
}

function moveImage(index: number, offset: -1 | 1) {
  const list = images.value
  const target = index + offset
  const a = list[index]
  const b = list[target]
  if (!a || !b) return
  list[index] = b
  list[target] = a
}

function removeImage(key: number) {
  images.value = images.value.filter((image) => image.key !== key)
}

function backToList() {
  router.push({ name: 'property-list' })
}
</script>

<template>
  <form class="max-w-3xl space-y-6" @submit.prevent="backToList">
    <h1 class="text-xl font-bold">{{ isEdit ? '物件の編集' : '物件の登録' }}</h1>

    <section class="space-y-4 rounded-xl border bg-card p-4">
      <h2 class="font-semibold">基本情報</h2>
      <div class="grid gap-4 sm:grid-cols-2">
        <div class="space-y-2 sm:col-span-2">
          <Label for="property-name">物件名</Label>
          <Input id="property-name" v-model="form.name" required />
        </div>
        <div class="space-y-2 sm:col-span-2">
          <Label for="property-address">住所</Label>
          <Input id="property-address" v-model="form.address" required />
        </div>
        <div v-for="field in moneyFields" :key="field.key" class="space-y-2">
          <Label :for="`property-${field.key}`">{{ field.label }}</Label>
          <div class="flex items-center gap-2">
            <Input
              :id="`property-${field.key}`"
              v-model.number="form[field.key]"
              type="number"
              min="0"
              required
            />
            <span class="text-sm">円</span>
          </div>
        </div>
        <div class="space-y-2">
          <Label for="property-layout">間取り</Label>
          <NativeSelect id="property-layout" v-model="form.layout" required class="w-full">
            <NativeSelectOption value="" disabled>選択してください</NativeSelectOption>
            <NativeSelectOption v-for="layout in layoutOptions" :key="layout" :value="layout">
              {{ layout }}
            </NativeSelectOption>
          </NativeSelect>
        </div>
      </div>
    </section>

    <section class="space-y-4 rounded-xl border bg-card p-4">
      <h2 class="font-semibold">最寄り駅（最大{{ MAX_STATIONS }}件）</h2>
      <div v-for="row in stations" :key="row.key" class="flex flex-wrap items-center gap-2 text-sm">
        <NativeSelect v-model="row.line" required aria-label="路線" @change="row.station = ''">
          <NativeSelectOption value="" disabled>路線</NativeSelectOption>
          <NativeSelectOption v-for="line in lines" :key="line.name" :value="line.name">
            {{ line.name }}
          </NativeSelectOption>
        </NativeSelect>
        <NativeSelect v-model="row.station" required aria-label="駅" :disabled="!row.line">
          <NativeSelectOption value="" disabled>駅</NativeSelectOption>
          <NativeSelectOption
            v-for="station in stationsOf(row.line)"
            :key="station"
            :value="station"
          >
            {{ station }}
          </NativeSelectOption>
        </NativeSelect>
        徒歩
        <Input
          v-model.number="row.walk"
          type="number"
          min="1"
          required
          class="w-16"
          aria-label="徒歩分数"
        />
        分
        <Button
          type="button"
          variant="ghost"
          size="icon-sm"
          :disabled="stations.length <= 1"
          aria-label="削除"
          @click="removeStation(row.key)"
        >
          <Trash2Icon />
        </Button>
      </div>
      <Button
        type="button"
        variant="outline"
        size="sm"
        :disabled="stations.length >= MAX_STATIONS"
        @click="addStation"
      >
        <PlusIcon />
        最寄り駅を追加
      </Button>
    </section>

    <section class="space-y-4 rounded-xl border bg-card p-4">
      <h2 class="font-semibold">画像</h2>
      <div class="grid grid-cols-2 gap-3 sm:grid-cols-4">
        <div v-for="(image, index) in images" :key="image.key" class="space-y-1">
          <Photo :hue="image.hue" :src="image.src" class="aspect-4/3 w-full" />
          <div class="flex justify-center gap-1">
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              :disabled="index === 0"
              aria-label="前へ"
              @click="moveImage(index, -1)"
            >
              <ChevronLeftIcon />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              :disabled="index === images.length - 1"
              aria-label="後ろへ"
              @click="moveImage(index, 1)"
            >
              <ChevronRightIcon />
            </Button>
            <Button
              type="button"
              variant="ghost"
              size="icon-xs"
              aria-label="削除"
              @click="removeImage(image.key)"
            >
              <XIcon />
            </Button>
          </div>
        </div>
        <button
          type="button"
          class="flex aspect-4/3 flex-col items-center justify-center gap-1 rounded-lg border-2 border-dashed text-sm text-muted-foreground hover:bg-muted"
          @click="fileInput?.click()"
        >
          <PlusIcon class="size-5" />
          追加
        </button>
      </div>
      <input
        ref="fileInput"
        type="file"
        accept="image/*"
        multiple
        class="hidden"
        @change="onFilesSelected"
      />
    </section>

    <Separator />

    <div class="flex justify-end gap-2">
      <Button type="button" variant="outline" @click="backToList">キャンセル</Button>
      <Button type="submit">保存</Button>
    </div>
  </form>
</template>
