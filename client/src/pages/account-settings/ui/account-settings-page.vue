<script setup lang="ts">
import { ref } from 'vue'
import { useSession } from '@/features/session'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/shared/ui/card'
import { Checkbox } from '@/shared/ui/checkbox'
import { Label } from '@/shared/ui/label'

const { isOneTimeCodeEnabled, setOneTimeCode } = useSession()

const profile = ref({
  name: '佐藤 一郎',
  email: 'sato@example.com',
  phone: '080-1111-1111',
})
const oneTimeCode = ref<boolean | 'indeterminate'>(isOneTimeCodeEnabled.value)
const saved = ref(false)

function save() {
  setOneTimeCode(oneTimeCode.value === true)
  saved.value = true
}
</script>

<template>
  <Card class="mx-auto max-w-lg">
    <CardHeader>
      <CardTitle>アカウント設定</CardTitle>
    </CardHeader>
    <CardContent class="space-y-6">
      <dl class="divide-y rounded-lg border text-sm">
        <div class="grid grid-cols-[8rem_1fr] px-3 py-2">
          <dt class="text-muted-foreground">氏名</dt>
          <dd>{{ profile.name }}</dd>
        </div>
        <div class="grid grid-cols-[8rem_1fr] px-3 py-2">
          <dt class="text-muted-foreground">メールアドレス</dt>
          <dd class="break-all">{{ profile.email }}</dd>
        </div>
        <div class="grid grid-cols-[8rem_1fr] px-3 py-2">
          <dt class="text-muted-foreground">電話番号</dt>
          <dd>{{ profile.phone }}</dd>
        </div>
      </dl>
      <Label class="font-normal">
        <Checkbox v-model="oneTimeCode" @update:model-value="saved = false" />
        ログイン時にメールで本人確認する
      </Label>
      <div class="space-y-2">
        <Button class="w-full" @click="save">保存</Button>
        <p v-if="saved" class="text-center text-sm text-muted-foreground">保存しました</p>
      </div>
    </CardContent>
  </Card>
</template>
