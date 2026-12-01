<script setup lang="ts">
import { RouterLink, useRouter } from 'vue-router'
import { FileTextIcon, LogOutIcon } from '@lucide/vue'
import { Button } from '@/shared/ui/button'

const router = useRouter()
</script>

<template>
  <div class="min-h-svh bg-muted/30">
    <header class="sticky top-0 z-40 border-b bg-background">
      <div class="mx-auto flex h-14 max-w-6xl items-center gap-1 px-4">
        <span class="mr-auto font-bold">阪急沿線 賃貸検索 システム管理</span>
        <Button as-child variant="ghost" size="sm">
          <RouterLink :to="{ name: 'application-list' }">
            <FileTextIcon />
            利用申請一覧
          </RouterLink>
        </Button>
        <Button variant="ghost" size="sm" @click="router.push({ name: 'admin-login' })">
          <LogOutIcon />
          ログアウト
        </Button>
      </div>
    </header>
    <main class="mx-auto max-w-6xl px-4 py-6">
      <slot />
    </main>
  </div>
</template>
