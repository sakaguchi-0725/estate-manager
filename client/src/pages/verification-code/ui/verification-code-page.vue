<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSession } from '@/features/session'
import { Button } from '@/shared/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/shared/ui/card'
import { Input } from '@/shared/ui/input'

const props = defineProps<{ role: 'user' | 'staff' | 'admin' }>()

const route = useRoute()
const router = useRouter()
const { login } = useSession()

const defaultEmails = ref({
  user: 'sato@example.com',
  staff: 'yamada@example.com',
  admin: 'admin@example.com',
})
const code = ref('')
const resent = ref(false)

const email = computed(() =>
  typeof route.query.email === 'string' && route.query.email
    ? route.query.email
    : defaultEmails.value[props.role],
)

function onConfirm() {
  if (props.role === 'user') {
    login()
    router.push({ name: 'property-search' })
  } else if (props.role === 'staff') {
    router.push({ name: 'property-list' })
  } else {
    router.push({ name: 'application-list' })
  }
}
</script>

<template>
  <Card class="mx-auto max-w-md">
    <CardHeader>
      <CardTitle>本人確認</CardTitle>
      <CardDescription> {{ email }} に届いた6桁の数字を入力してください </CardDescription>
    </CardHeader>
    <CardContent>
      <form class="space-y-4" @submit.prevent="onConfirm">
        <Input
          v-model="code"
          inputmode="numeric"
          autocomplete="one-time-code"
          maxlength="6"
          pattern="\d{6}"
          required
          placeholder="123456"
          class="h-12 text-center text-2xl tracking-[0.5em]"
        />
        <Button type="submit" class="w-full">確認する</Button>
        <Button type="button" variant="link" class="w-full" @click="resent = true">
          もう一度送る
        </Button>
        <p v-if="resent" class="text-center text-sm text-muted-foreground">
          新しい数字をメールで送りました
        </p>
      </form>
    </CardContent>
  </Card>
</template>
