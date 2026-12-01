<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { PencilIcon, PlusIcon } from '@lucide/vue'
import { formatYen } from '@/shared/lib/price'
import { Button } from '@/shared/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/shared/ui/dialog'
import { Pager } from '@/shared/ui/pager'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/shared/ui/table'

type Property = {
  id: number
  name: string
  rent: number
  layout: string
  station: string
  walkMinutes: number
  published: boolean
}

const PAGE_SIZE = 20

const properties = ref<Property[]>([
  {
    id: 1,
    name: '十三グリーンハイツ 201',
    rent: 80000,
    layout: '1LDK',
    station: '十三',
    walkMinutes: 5,
    published: true,
  },
  {
    id: 3,
    name: '十三ハイツ 102',
    rent: 90000,
    layout: '2LDK',
    station: '十三',
    walkMinutes: 8,
    published: true,
  },
  {
    id: 10,
    name: '神崎川コート 303',
    rent: 60000,
    layout: '1K',
    station: '神崎川',
    walkMinutes: 4,
    published: false,
  },
  {
    id: 2,
    name: '南方レジデンス 305',
    rent: 75000,
    layout: '1LDK',
    station: '南方',
    walkMinutes: 3,
    published: true,
  },
  {
    id: 4,
    name: '崇禅寺メゾン 203',
    rent: 62000,
    layout: '1K',
    station: '崇禅寺',
    walkMinutes: 4,
    published: true,
  },
  {
    id: 19,
    name: '三国リーフ 206',
    rent: 61000,
    layout: '1K',
    station: '三国',
    walkMinutes: 4,
    published: false,
  },
  {
    id: 9,
    name: '中津リバーサイド 1102',
    rent: 115000,
    layout: '1LDK',
    station: '中津',
    walkMinutes: 3,
    published: true,
  },
])
const page = ref(1)
const target = ref<Property | null>(null)

const totalPages = computed(() => Math.ceil(properties.value.length / PAGE_SIZE))
const pageItems = computed(() =>
  properties.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE),
)
const dialogOpen = computed({
  get: () => target.value !== null,
  set: (open) => {
    if (!open) target.value = null
  },
})

function confirmToggle() {
  if (target.value) target.value.published = !target.value.published
  target.value = null
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-xl font-bold">物件一覧</h1>
      <Button as-child>
        <RouterLink :to="{ name: 'property-new' }">
          <PlusIcon />
          新規登録
        </RouterLink>
      </Button>
    </div>

    <div class="rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>物件名</TableHead>
            <TableHead>賃料</TableHead>
            <TableHead>間取り</TableHead>
            <TableHead>最寄り駅</TableHead>
            <TableHead>公開状態</TableHead>
            <TableHead />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="property in pageItems" :key="property.id">
            <TableCell class="font-medium">{{ property.name }}</TableCell>
            <TableCell>{{ formatYen(property.rent) }}</TableCell>
            <TableCell>{{ property.layout }}</TableCell>
            <TableCell>{{ property.station }}駅 徒歩{{ property.walkMinutes }}分</TableCell>
            <TableCell>
              <Button
                size="xs"
                :variant="property.published ? 'default' : 'outline'"
                @click="target = property"
              >
                {{ property.published ? '公開' : '非公開' }}
              </Button>
            </TableCell>
            <TableCell class="text-right">
              <Button as-child variant="ghost" size="sm">
                <RouterLink :to="{ name: 'property-edit', params: { id: property.id } }">
                  <PencilIcon />
                  編集
                </RouterLink>
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <Pager v-model="page" :total-pages="totalPages" />

    <Dialog v-model:open="dialogOpen">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>公開状態の変更</DialogTitle>
          <DialogDescription v-if="target">
            「{{ target.name }}」を{{ target.published ? '非公開' : '公開' }}にしますか？
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" @click="dialogOpen = false">キャンセル</Button>
          <Button @click="confirmToggle">
            {{ target?.published ? '非公開にする' : '公開にする' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
