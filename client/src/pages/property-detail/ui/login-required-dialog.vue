<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Button } from '@/shared/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/shared/ui/dialog'

const open = defineModel<boolean>('open', { required: true })
const router = useRouter()
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>ログインが必要です</DialogTitle>
        <DialogDescription>お気に入りに追加するにはログインしてください。</DialogDescription>
      </DialogHeader>
      <DialogFooter>
        <Button variant="outline" @click="open = false">閉じる</Button>
        <Button @click="router.push({ name: 'user-login' })">ログイン</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
