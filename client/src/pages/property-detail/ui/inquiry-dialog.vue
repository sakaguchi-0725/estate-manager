<script setup lang="ts">
import { ref, watch } from 'vue'
import { CheckCircle2Icon } from '@lucide/vue'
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
import { Textarea } from '@/shared/ui/textarea'

const props = defineProps<{ propertyName: string }>()
const open = defineModel<boolean>('open', { required: true })

const sent = ref(false)
const form = ref({ lastName: '', firstName: '', email: '', phone: '', body: '' })

watch(open, (value) => {
  if (!value) return
  sent.value = false
  form.value = { lastName: '', firstName: '', email: '', phone: '', body: '' }
})
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent
      class="sm:max-w-lg max-sm:inset-0 max-sm:h-svh max-sm:max-w-none max-sm:translate-x-0 max-sm:translate-y-0 max-sm:content-start max-sm:overflow-y-auto max-sm:rounded-none"
    >
      <template v-if="!sent">
        <DialogHeader>
          <DialogTitle>お問い合わせ</DialogTitle>
          <DialogDescription>{{ props.propertyName }}</DialogDescription>
        </DialogHeader>
        <form id="inquiry-form" class="space-y-4" @submit.prevent="sent = true">
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-2">
              <Label for="inquiry-last-name">姓 <span class="text-destructive">*</span></Label>
              <Input id="inquiry-last-name" v-model="form.lastName" required placeholder="山田" />
            </div>
            <div class="space-y-2">
              <Label for="inquiry-first-name">名 <span class="text-destructive">*</span></Label>
              <Input id="inquiry-first-name" v-model="form.firstName" required placeholder="太郎" />
            </div>
          </div>
          <div class="space-y-2">
            <Label for="inquiry-email">
              メールアドレス <span class="text-destructive">*</span>
            </Label>
            <Input id="inquiry-email" v-model="form.email" type="email" required />
          </div>
          <div class="space-y-2">
            <Label for="inquiry-phone">電話番号</Label>
            <Input id="inquiry-phone" v-model="form.phone" type="tel" />
          </div>
          <div class="space-y-2">
            <Label for="inquiry-body">内容 <span class="text-destructive">*</span></Label>
            <Textarea id="inquiry-body" v-model="form.body" required rows="5" />
          </div>
        </form>
        <DialogFooter>
          <Button variant="outline" @click="open = false">キャンセル</Button>
          <Button type="submit" form="inquiry-form">送信する</Button>
        </DialogFooter>
      </template>
      <template v-else>
        <DialogHeader>
          <DialogTitle>お問い合わせ</DialogTitle>
        </DialogHeader>
        <div class="flex flex-col items-center gap-3 py-6 text-center">
          <CheckCircle2Icon class="size-10 text-green-600" />
          <p>送信しました。<br />店舗から連絡があるまでお待ちください。</p>
        </div>
        <DialogFooter>
          <Button @click="open = false">閉じる</Button>
        </DialogFooter>
      </template>
    </DialogContent>
  </Dialog>
</template>
