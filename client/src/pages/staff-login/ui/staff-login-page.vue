<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { LoginForm } from '@/features/login-form'
import { Card, CardContent, CardHeader, CardTitle } from '@/shared/ui/card'

const router = useRouter()
const isFirstLogin = ref(true)

function onLogin(email: string) {
  if (isFirstLogin.value) {
    router.push({ name: 'initial-password' })
    return
  }
  router.push({ name: 'staff-verification-code', query: { email } })
}
</script>

<template>
  <Card class="mx-auto max-w-md">
    <CardHeader>
      <CardTitle>店舗スタッフ ログイン</CardTitle>
    </CardHeader>
    <CardContent>
      <LoginForm @submit="onLogin" />
    </CardContent>
  </Card>
</template>
