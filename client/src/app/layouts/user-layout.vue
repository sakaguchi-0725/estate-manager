<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { RouterLink, useRoute, useRouter } from 'vue-router'
import {
  HeartIcon,
  HistoryIcon,
  LogInIcon,
  LogOutIcon,
  MenuIcon,
  SettingsIcon,
  XIcon,
} from '@lucide/vue'
import { useSession } from '@/features/session'
import { Button } from '@/shared/ui/button'

const { isLoggedIn, logout } = useSession()
const route = useRoute()
const router = useRouter()

const menuOpen = ref(false)
watch(
  () => route.fullPath,
  () => {
    menuOpen.value = false
  },
)

const links = computed(() =>
  isLoggedIn.value
    ? [
        { label: '閲覧履歴', to: { name: 'view-history' }, icon: HistoryIcon },
        { label: 'お気に入り', to: { name: 'favorites' }, icon: HeartIcon },
        { label: '設定', to: { name: 'account-settings' }, icon: SettingsIcon },
      ]
    : [
        { label: '閲覧履歴', to: { name: 'view-history' }, icon: HistoryIcon },
        { label: 'ログイン', to: { name: 'user-login' }, icon: LogInIcon },
      ],
)

function onLogout() {
  logout()
  router.push({ name: 'property-search' })
}
</script>

<template>
  <div class="min-h-svh bg-muted/30">
    <header class="sticky top-0 z-40 border-b bg-background/95 backdrop-blur">
      <div class="mx-auto flex h-14 max-w-6xl items-center px-4">
        <RouterLink :to="{ name: 'property-search' }" class="font-bold"
          >阪急沿線 賃貸検索</RouterLink
        >
        <nav class="ml-auto hidden items-center gap-1 md:flex">
          <Button v-for="link in links" :key="link.label" as-child variant="ghost" size="sm">
            <RouterLink :to="link.to">
              <component :is="link.icon" />
              {{ link.label }}
            </RouterLink>
          </Button>
          <Button v-if="isLoggedIn" variant="ghost" size="sm" @click="onLogout">
            <LogOutIcon />
            ログアウト
          </Button>
        </nav>
        <Button variant="ghost" size="icon" class="ml-auto md:hidden" @click="menuOpen = !menuOpen">
          <XIcon v-if="menuOpen" />
          <MenuIcon v-else />
        </Button>
      </div>
      <nav v-if="menuOpen" class="flex flex-col gap-1 border-t p-2 md:hidden">
        <Button
          v-for="link in links"
          :key="link.label"
          as-child
          variant="ghost"
          class="justify-start"
        >
          <RouterLink :to="link.to">
            <component :is="link.icon" />
            {{ link.label }}
          </RouterLink>
        </Button>
        <Button v-if="isLoggedIn" variant="ghost" class="justify-start" @click="onLogout">
          <LogOutIcon />
          ログアウト
        </Button>
      </nav>
    </header>
    <main class="mx-auto max-w-6xl px-4 py-6">
      <slot />
    </main>
  </div>
</template>
