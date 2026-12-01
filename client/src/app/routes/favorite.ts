import type { RouteRecordRaw } from 'vue-router'
import { FavoritesPage } from '@/pages/favorites'

export const favoriteRoutes: RouteRecordRaw[] = [
  { path: '/favorites', name: 'favorites', component: FavoritesPage, meta: { layout: 'user' } },
]
