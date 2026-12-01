<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { LoginForm } from '@/features/login-form'
import { useSession } from '@/features/session'
import { Button } from '@/shared/ui/button'
import { Card, CardContent } from '@/shared/ui/card'
import { Input } from '@/shared/ui/input'
import { Label } from '@/shared/ui/label'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/shared/ui/tabs'

const router = useRouter()
const { isOneTimeCodeEnabled, login } = useSession()

const tab = ref('login')
const registration = ref({ lastName: '', firstName: '', email: '', phone: '', password: '' })

function onLogin(email: string) {
  if (isOneTimeCodeEnabled.value) {
    router.push({ name: 'verification-code', query: { email } })
    return
  }
  login()
  router.push({ name: 'property-search' })
}

function onRegister() {
  router.push({ name: 'verification-code', query: { email: registration.value.email } })
}
</script>

<template>
  <Card class="mx-auto max-w-md">
    <CardContent>
      <Tabs v-model="tab">
        <TabsList class="mb-4 w-full">
          <TabsTrigger value="login">ログイン</TabsTrigger>
          <TabsTrigger value="register">新規登録</TabsTrigger>
        </TabsList>
        <TabsContent value="login">
          <LoginForm @submit="onLogin" />
        </TabsContent>
        <TabsContent value="register">
          <form class="space-y-4" @submit.prevent="onRegister">
            <div class="grid grid-cols-2 gap-3">
              <div class="space-y-2">
                <Label for="register-last-name">姓</Label>
                <Input id="register-last-name" v-model="registration.lastName" required />
              </div>
              <div class="space-y-2">
                <Label for="register-first-name">名</Label>
                <Input id="register-first-name" v-model="registration.firstName" required />
              </div>
            </div>
            <div class="space-y-2">
              <Label for="register-email">メールアドレス</Label>
              <Input id="register-email" v-model="registration.email" type="email" required />
            </div>
            <div class="space-y-2">
              <Label for="register-phone">電話番号</Label>
              <Input id="register-phone" v-model="registration.phone" type="tel" required />
            </div>
            <div class="space-y-2">
              <Label for="register-password">パスワード</Label>
              <Input
                id="register-password"
                v-model="registration.password"
                type="password"
                required
                autocomplete="new-password"
              />
            </div>
            <Button type="submit" class="w-full">登録する</Button>
          </form>
        </TabsContent>
      </Tabs>
    </CardContent>
  </Card>
</template>
