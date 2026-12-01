<script setup lang="ts">
import { computed, ref } from 'vue'
import { UserPlusIcon } from '@lucide/vue'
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
import { Input } from '@/shared/ui/input'
import { Label } from '@/shared/ui/label'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/shared/ui/table'

type Staff = { id: number; name: string; email: string; isManager: boolean }

const members = ref<Staff[]>([
  { id: 1, name: '山田 太郎', email: 'yamada@example.com', isManager: true },
  { id: 2, name: '鈴木 花子', email: 'suzuki@example.com', isManager: false },
  { id: 3, name: '高田 誠', email: 'takada@example.com', isManager: false },
])

const addOpen = ref(false)
const newMember = ref({ lastName: '', firstName: '', email: '' })
const deleteTarget = ref<Staff | null>(null)
const deleteOpen = computed({
  get: () => deleteTarget.value !== null,
  set: (open) => {
    if (!open) deleteTarget.value = null
  },
})

function openAdd() {
  newMember.value = { lastName: '', firstName: '', email: '' }
  addOpen.value = true
}

function add() {
  members.value.push({
    id: Math.max(0, ...members.value.map((m) => m.id)) + 1,
    name: `${newMember.value.lastName} ${newMember.value.firstName}`,
    email: newMember.value.email,
    isManager: false,
  })
  addOpen.value = false
}

function remove() {
  const target = deleteTarget.value
  if (target) members.value = members.value.filter((m) => m.id !== target.id)
  deleteTarget.value = null
}
</script>

<template>
  <div class="space-y-4">
    <div class="flex items-center justify-between">
      <h1 class="text-xl font-bold">スタッフ一覧</h1>
      <Button @click="openAdd">
        <UserPlusIcon />
        スタッフを追加
      </Button>
    </div>

    <div class="rounded-xl border bg-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>氏名</TableHead>
            <TableHead>メールアドレス</TableHead>
            <TableHead>区分</TableHead>
            <TableHead />
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="member in members" :key="member.id">
            <TableCell class="font-medium">{{ member.name }}</TableCell>
            <TableCell>{{ member.email }}</TableCell>
            <TableCell>
              <Badge :variant="member.isManager ? 'default' : 'secondary'">
                {{ member.isManager ? '管理責任者' : '一般' }}
              </Badge>
            </TableCell>
            <TableCell class="text-right">
              <Button
                v-if="!member.isManager"
                variant="destructive"
                size="sm"
                @click="deleteTarget = member"
              >
                削除
              </Button>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
    </div>

    <Dialog v-model:open="addOpen">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>スタッフの追加</DialogTitle>
        </DialogHeader>
        <form id="add-staff-form" class="space-y-4" @submit.prevent="add">
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-2">
              <Label for="staff-last-name">姓</Label>
              <Input id="staff-last-name" v-model="newMember.lastName" required />
            </div>
            <div class="space-y-2">
              <Label for="staff-first-name">名</Label>
              <Input id="staff-first-name" v-model="newMember.firstName" required />
            </div>
          </div>
          <div class="space-y-2">
            <Label for="staff-email">メールアドレス</Label>
            <Input id="staff-email" v-model="newMember.email" type="email" required />
          </div>
        </form>
        <DialogFooter>
          <Button variant="outline" @click="addOpen = false">キャンセル</Button>
          <Button type="submit" form="add-staff-form">追加する</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Dialog v-model:open="deleteOpen">
      <DialogContent>
        <DialogHeader>
          <DialogTitle>スタッフの削除</DialogTitle>
          <DialogDescription v-if="deleteTarget">
            「{{ deleteTarget.name }}」を削除しますか？
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" @click="deleteOpen = false">キャンセル</Button>
          <Button variant="destructive" @click="remove">削除する</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
