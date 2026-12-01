<script setup lang="ts">
import { computed, ref } from 'vue'
import { Button } from '@/shared/ui/button'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/shared/ui/dialog'
import { Pager } from '@/shared/ui/pager'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/shared/ui/table'

type Inquiry = {
  id: number
  sentAt: string
  propertyName: string
  name: string
  email: string
  phone: string
  body: string
}

const PAGE_SIZE = 20

const inquiries = ref<Inquiry[]>([
  {
    id: 6,
    sentAt: '2026-11-28',
    propertyName: '十三グリーンハイツ 201',
    name: '伊藤 美咲',
    email: 'ito@example.com',
    phone: '090-2222-3333',
    body: '空室状況を知りたいです。12月中旬からの入居を考えています。',
  },
  {
    id: 5,
    sentAt: '2026-11-25',
    propertyName: '十三グリーンハイツ 201',
    name: '佐藤 一郎',
    email: 'sato@example.com',
    phone: '080-1111-1111',
    body: '内覧したいです。\n土日の午後で調整できますか。',
  },
  {
    id: 4,
    sentAt: '2026-11-20',
    propertyName: '十三ハイツ 102',
    name: '田中 健',
    email: 'tanaka@example.com',
    phone: '',
    body: '駐車場はありますか。ある場合は月額の料金も教えてください。',
  },
  {
    id: 3,
    sentAt: '2026-11-18',
    propertyName: '南方レジデンス 305',
    name: '中村 さくら',
    email: 'nakamura@example.com',
    phone: '070-4444-5555',
    body: 'ペット（小型犬1匹）の飼育は可能でしょうか。',
  },
  {
    id: 2,
    sentAt: '2026-11-12',
    propertyName: '中津リバーサイド 1102',
    name: '小林 大輔',
    email: 'kobayashi@example.com',
    phone: '090-6666-7777',
    body: 'インターネット設備について詳しく知りたいです。',
  },
  {
    id: 1,
    sentAt: '2026-11-05',
    propertyName: '崇禅寺メゾン 203',
    name: '加藤 由美',
    email: 'kato@example.com',
    phone: '',
    body: '初期費用の総額を教えてください。',
  },
])
const page = ref(1)
const selected = ref<Inquiry | null>(null)

const totalPages = computed(() => Math.ceil(inquiries.value.length / PAGE_SIZE))
const pageItems = computed(() =>
  inquiries.value.slice((page.value - 1) * PAGE_SIZE, page.value * PAGE_SIZE),
)
const dialogOpen = computed({
  get: () => selected.value !== null,
  set: (open) => {
    if (!open) selected.value = null
  },
})
const details = computed(() =>
  selected.value
    ? [
        { label: '送信日', value: selected.value.sentAt },
        { label: '物件名', value: selected.value.propertyName },
        { label: '氏名', value: selected.value.name },
        { label: 'メールアドレス', value: selected.value.email },
        { label: '電話番号', value: selected.value.phone || '—' },
      ]
    : [],
)
</script>

<template>
  <div class="space-y-4">
    <h1 class="text-xl font-bold">問い合わせ一覧</h1>

    <div class="rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>送信日</TableHead>
            <TableHead>物件名</TableHead>
            <TableHead>氏名</TableHead>
            <TableHead>内容</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow
            v-for="inquiry in pageItems"
            :key="inquiry.id"
            class="cursor-pointer"
            @click="selected = inquiry"
          >
            <TableCell>{{ inquiry.sentAt }}</TableCell>
            <TableCell>{{ inquiry.propertyName }}</TableCell>
            <TableCell>{{ inquiry.name }}</TableCell>
            <TableCell class="max-w-64 truncate text-muted-foreground">
              {{ inquiry.body }}
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <Pager v-model="page" :total-pages="totalPages" />

    <Dialog v-model:open="dialogOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>問い合わせ詳細</DialogTitle>
        </DialogHeader>
        <dl class="divide-y rounded-lg border">
          <div
            v-for="item in details"
            :key="item.label"
            class="grid grid-cols-[8rem_1fr] px-3 py-2"
          >
            <dt class="text-muted-foreground">{{ item.label }}</dt>
            <dd class="break-all">{{ item.value }}</dd>
          </div>
        </dl>
        <div class="space-y-1">
          <p class="text-muted-foreground">内容</p>
          <p class="rounded-lg border bg-muted/40 p-3 whitespace-pre-wrap">{{ selected?.body }}</p>
        </div>
        <DialogFooter>
          <Button @click="dialogOpen = false">閉じる</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
