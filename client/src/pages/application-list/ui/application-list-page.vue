<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Badge } from '@/shared/ui/badge'
import { Label } from '@/shared/ui/label'
import { NativeSelect, NativeSelectOption } from '@/shared/ui/native-select'
import { Pager } from '@/shared/ui/pager'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/shared/ui/table'

type Status = 'pending' | 'approved' | 'rejected'

const PAGE_SIZE = 20

const statusLabels: Record<Status, string> = {
  pending: '審査中',
  approved: '承認',
  rejected: '却下',
}
const statusVariants = {
  pending: 'outline',
  approved: 'default',
  rejected: 'destructive',
} as const

const router = useRouter()

const applications = ref<
  { id: number; appliedAt: string; storeName: string; license: string; status: Status }[]
>([
  {
    id: 5,
    appliedAt: '2026-11-20',
    storeName: 'あおば不動産 岡本店',
    license: '兵庫県知事(1)第20002号',
    status: 'pending',
  },
  {
    id: 4,
    appliedAt: '2026-11-15',
    storeName: 'みどり不動産 梅田店',
    license: '大阪府知事(2)第10001号',
    status: 'pending',
  },
  {
    id: 3,
    appliedAt: '2026-11-10',
    storeName: 'あおば不動産 岡本店',
    license: '兵庫県知事(1)第20002号',
    status: 'rejected',
  },
  {
    id: 2,
    appliedAt: '2026-10-28',
    storeName: 'さくら住宅 豊中店',
    license: '大阪府知事(3)第30567号',
    status: 'approved',
  },
  {
    id: 1,
    appliedAt: '2026-10-02',
    storeName: 'みどり不動産 十三店',
    license: '大阪府知事(2)第10001号',
    status: 'approved',
  },
])
const filter = ref<Status | 'all'>('pending')
const page = ref(1)

const filtered = computed(() =>
  filter.value === 'all'
    ? applications.value
    : applications.value.filter((a) => a.status === filter.value),
)
const totalPages = computed(() => Math.ceil(filtered.value.length / PAGE_SIZE))
const pageItems = computed(() =>
  filtered.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE),
)

watch(filter, () => {
  page.value = 1
})
</script>

<template>
  <div class="space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h1 class="text-xl font-bold">利用申請一覧</h1>
      <div class="flex items-center gap-2">
        <Label for="status-filter">審査状態</Label>
        <NativeSelect id="status-filter" v-model="filter">
          <NativeSelectOption value="all">すべて</NativeSelectOption>
          <NativeSelectOption value="pending">審査中</NativeSelectOption>
          <NativeSelectOption value="approved">承認</NativeSelectOption>
          <NativeSelectOption value="rejected">却下</NativeSelectOption>
        </NativeSelect>
      </div>
    </div>

    <div class="rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>申請日</TableHead>
            <TableHead>店舗名</TableHead>
            <TableHead>免許番号</TableHead>
            <TableHead>審査状態</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="application in pageItems"
            :key="application.id"
            class="cursor-pointer"
            @click="router.push({ name: 'application-detail', params: { id: application.id } })"
          >
            <TableCell>{{ application.appliedAt }}</TableCell>
            <TableCell class="font-medium">{{ application.storeName }}</TableCell>
            <TableCell>{{ application.license }}</TableCell>
            <TableCell>
              <Badge :variant="statusVariants[application.status]">
                {{ statusLabels[application.status] }}
              </Badge>
            </TableCell>
          </TableRow>
          <TableRow v-if="pageItems.length === 0">
            <TableCell colspan="4" class="py-8 text-center text-muted-foreground">
              該当する申請はありません
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <Pager v-model="page" :total-pages="totalPages" />
  </div>
</template>
