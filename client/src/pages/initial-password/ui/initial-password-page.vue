<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { Input } from '@/shared/ui/input'
import { Label } from '@/shared/ui/label'

const router = useRouter()

const password = ref('')
const confirmation = ref('')
const mismatch = computed(() => confirmation.value !== '' && password.value !== confirmation.value)

function onSubmit() {
  if (password.value !== confirmation.value) return
  router.push({ name: 'staff-verification-code' })
}
</script>

<template>
  <Card class="mx-auto max-w-md">
    <CardHeader>
      <CardTitle>パスワードの変更</CardTitle>
      <CardDescription>仮パスワードを新しいパスワードに変更してください。</CardDescription>
    </CardHeader>
    <CardContent>
      <form class="space-y-4" @submit.prevent="onSubmit">
        <div class="space-y-2">
          <Label for="new-password">新しいパスワード</Label>
          <Input
            id="new-password"
            v-model="password"
            type="password"
            required
            autocomplete="new-password"
          />
        </div>
        <div class="space-y-2">
          <Label for="new-password-confirmation">新しいパスワード（確認）</Label>
          <Input
            id="new-password-confirmation"
            v-model="confirmation"
            type="password"
            required
            autocomplete="new-password"
            :aria-invalid="mismatch"
          />
          <p v-if="mismatch" class="text-sm text-destructive">パスワードが一致しません</p>
        </div>
        <Button type="submit" class="w-full">変更する</Button>
      </form>
    </CardContent>
  </Card>
</template>
