<script setup lang="ts">
import { computed } from 'vue'
import { RouterView, useRoute } from 'vue-router'
import AdminLayout from './layouts/admin-layout.vue'
import BlankLayout from './layouts/blank-layout.vue'
import SimpleLayout from './layouts/simple-layout.vue'
import StaffLayout from './layouts/staff-layout.vue'
import UserLayout from './layouts/user-layout.vue'

const layouts = {
  user: UserLayout,
  staff: StaffLayout,
  admin: AdminLayout,
  simple: SimpleLayout,
  blank: BlankLayout,
}

const route = useRoute()
const layout = computed(() => (route.meta.layout ? layouts[route.meta.layout] : null))
</script>

<template>
  <component :is="layout" v-if="layout">
    <RouterView />
  </component>
  <RouterView v-else />
</template>
