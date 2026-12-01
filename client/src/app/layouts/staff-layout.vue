<script setup lang="ts">
import { computed, ref } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import { Building2Icon, LogOutIcon, MessageSquareIcon, UsersIcon } from '@lucide/vue'
import { Button } from '@/shared/ui/button'

const router = useRouter()

const staff = ref({
  storeName: 'みどり不動産 十三店',
  name: '山田 太郎',
  isManager: true,
})

const links = computed(() => [
  { label: '物件一覧', to: { name: 'property-list' }, icon: Building2Icon },
  { label: '問い合わせ一覧', to: { name: 'inquiry-list' }, icon: MessageSquareIcon },
  ...(staff.value.isManager
    ? [{ label: 'スタッフ一覧', to: { name: 'staff-list' }, icon: UsersIcon }]
    : []),
])
</script>

<template>
  <div class="min-h-svh bg-muted/30">
    <header class="sticky top-0 z-40 border-b bg-background">
      <div class="flex h-14 items-center gap-4 px-4">
        <span class="font-bold">阪急沿線 賃貸検索 管理</span>
        <span class="ml-auto hidden text-sm text-muted-foreground sm:inline">
          {{ staff.storeName }}
        </span>
        <span class="ml-auto text-sm sm:ml-0">{{ staff.name }}</span>
        <Button variant="ghost" size="sm" @click="router.push({ name: 'staff-login' })">
          <LogOutIcon />
          ログアウト
        </Button>
      </div>
    </header>
    <div class="flex flex-col md:flex-row">
      <nav
        class="flex gap-1 overflow-x-auto border-b bg-background p-2 md:min-h-[calc(100svh-3.5rem)] md:w-56 md:flex-col md:border-r md:border-b-0"
      >
        <Button
          v-for="link in links"
          :key="link.label"
          as-child
          variant="ghost"
          class="justify-start"
        >
          <RouterLink :to="link.to" active-class="bg-muted text-foreground">
            <component :is="link.icon" />
            {{ link.label }}
          </RouterLink>
        </Button>
      </nav>
      <main class="min-w-0 flex-1 p-4 md:p-6">
        <slot />
      </main>
    </div>
  </div>
</template>
