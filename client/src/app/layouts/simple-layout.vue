<script setup lang="ts">
import { useRoute } from 'vue-router'

const route = useRoute()
</script>

<template>
  <div class="min-h-svh bg-muted/40">
    <header class="border-b bg-background">
      <div class="mx-auto flex h-14 max-w-6xl items-center px-4 font-bold">
        {{ route.meta.title }}
      </div>
    </header>
    <main class="px-4 py-10">
      <slot />
    </main>
  </div>
</template>
