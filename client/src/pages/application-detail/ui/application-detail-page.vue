<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ExternalLinkIcon } from '@lucide/vue'
import { Badge } from '@/shared/ui/badge'
import { Button } from '@/shared/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/shared/ui/dialog'
import { Label } from '@/shared/ui/label'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/shared/ui/table'
import { Textarea } from '@/shared/ui/textarea'

type Status = 'pending' | 'approved' | 'rejected'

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

const LICENSE_SEARCH_URL = 'https://etsuran2.mlit.go.jp/TAKKEN/takkenKensaku.do'

const application = ref({
  appliedAt: '2026-11-20',
  status: 'pending' as Status,
  reviewedAt: '',
  rejectReason: '',
  storeName: 'あおば不動産 岡本店',
  address: '神戸市東灘区岡本2-3-4',
  license: '兵庫県知事(1)第20002号',
  managerName: '高橋 健',
  email: 'takahashi@example.com',
})
const histories = ref([
  {
    id: 3,
    appliedAt: '2026-11-10',
    storeName: 'あおば不動産 岡本店',
    status: 'rejected' as Status,
    rejectReason: '宅建業の免許番号を確認できない',
  },
])

const approveOpen = ref(false)
const rejectOpen = ref(false)
const rejectReason = ref('')

watch(rejectOpen, (open) => {
  if (open) rejectReason.value = ''
})

const details = computed(() => [
  { label: '申請日', value: application.value.appliedAt },
  ...(application.value.status !== 'pending'
    ? [{ label: '審査日', value: application.value.reviewedAt }]
    : []),
  ...(application.value.status === 'rejected'
    ? [{ label: '却下理由', value: application.value.rejectReason }]
    : []),
  { label: '店舗名', value: application.value.storeName },
  { label: '住所', value: application.value.address },
  { label: '免許番号', value: application.value.license },
  { label: '管理責任者', value: application.value.managerName },
  { label: 'メールアドレス', value: application.value.email },
])

function today() {
  return new Date().toLocaleDateString('sv-SE')
}

function approve() {
  application.value.status = 'approved'
  application.value.reviewedAt = today()
  approveOpen.value = false
}

function reject() {
  application.value.status = 'rejected'
  application.value.reviewedAt = today()
  application.value.rejectReason = rejectReason.value
  rejectOpen.value = false
}
</script>

<template>
  <div class="max-w-3xl space-y-6">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <h1 class="text-xl font-bold">利用申請詳細</h1>
      <Button as-child variant="outline" size="sm">
        <a :href="LICENSE_SEARCH_URL" target="_blank" rel="noopener noreferrer">
          宅建業者検索を開く
          <ExternalLinkIcon />
        </a>
      </Button>
    </div>

    <dl class="divide-y rounded-xl border bg-card text-sm">
      <div class="grid grid-cols-[8rem_1fr] px-4 py-2.5">
        <dt class="text-muted-foreground">審査状態</dt>
        <dd>
          <Badge :variant="statusVariants[application.status]">
            {{ statusLabels[application.status] }}
          </Badge>
        </dd>
      </div>
      <div v-for="item in details" :key="item.label" class="grid grid-cols-[8rem_1fr] px-4 py-2.5">
        <dt class="text-muted-foreground">{{ item.label }}</dt>
        <dd class="break-all">{{ item.value }}</dd>
      </div>
    </dl>

    <section class="space-y-2">
      <h2 class="font-semibold">同じ免許番号の過去の申請</h2>
      <div class="rounded-xl border bg-card">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>申請日</TableHead>
              <TableHead>店舗名</TableHead>
              <TableHead>審査状態</TableHead>
              <TableHead>却下理由</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="history in histories" :key="history.id">
              <TableCell>{{ history.appliedAt }}</TableCell>
              <TableCell>{{ history.storeName }}</TableCell>
              <TableCell>
                <Badge :variant="statusVariants[history.status]">
                  {{ statusLabels[history.status] }}
                </Badge>
              </TableCell>
              <TableCell>{{ history.rejectReason }}</TableCell>
            </TableRow>
            <TableRow v-if="histories.length === 0">
              <TableCell colspan="4" class="py-6 text-center text-muted-foreground">
                過去の申請はありません
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
      </div>
    </section>

    <div v-if="application.status === 'pending'" class="flex justify-end gap-2">
      <Button variant="destructive" @click="rejectOpen = true">却下</Button>
      <Button @click="approveOpen = true">承認</Button>
    </div>

    <Dialog v-model:open="approveOpen">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>承認</DialogTitle>
          <DialogDescription>
            「{{ application.storeName }}」を承認しますか？<br />
            管理責任者に仮パスワードが送られます。
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" @click="approveOpen = false">キャンセル</Button>
          <Button @click="approve">承認する</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Dialog v-model:open="rejectOpen">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>却下</DialogTitle>
          <DialogDescription>「{{ application.storeName }}」を却下します。</DialogDescription>
        </DialogHeader>
        <form id="reject-form" class="space-y-2" @submit.prevent="reject">
          <Label for="reject-reason">却下理由 <span class="text-destructive">*</span></Label>
          <Textarea id="reject-reason" v-model="rejectReason" required rows="3" />
        </form>
        <DialogFooter>
          <Button variant="outline" @click="rejectOpen = false">キャンセル</Button>
          <Button type="submit" form="reject-form" variant="destructive">却下する</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
