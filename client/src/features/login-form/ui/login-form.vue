<script setup lang="ts">
import { ref } from 'vue'
import { Button } from '@/shared/ui/button'
import { Input } from '@/shared/ui/input'
import { Label } from '@/shared/ui/label'

const emit = defineEmits<{ submit: [email: string] }>()

const email = ref('')
const password = ref('')
</script>

<template>
  <form class="space-y-4" @submit.prevent="emit('submit', email)">
    <div class="space-y-2">
      <Label for="login-email">メールアドレス</Label>
      <Input id="login-email" v-model="email" type="email" required autocomplete="email" />
    </div>
    <div class="space-y-2">
      <Label for="login-password">パスワード</Label>
      <Input
        id="login-password"
        v-model="password"
        type="password"
        required
        autocomplete="current-password"
      />
    </div>
    <Button type="submit" class="w-full">ログイン</Button>
  </form>
</template>
