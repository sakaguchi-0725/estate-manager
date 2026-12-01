<script setup lang="ts">
import { useRouter } from 'vue-router'
import { LoginForm } from '@/features/login-form'
import { Card, CardContent, CardHeader, CardTitle } from '@/shared/ui/card'

const router = useRouter()

function onLogin(email: string) {
  router.push({ name: 'admin-verification-code', query: { email } })
}
</script>

<template>
  <Card class="mx-auto max-w-md">
    <CardHeader>
      <CardTitle>システム管理者 ログイン</CardTitle>
    </CardHeader>
    <CardContent>
      <LoginForm @submit="onLogin" />
    </CardContent>
  </Card>
</template>
