import type { RouteRecordRaw } from 'vue-router'
import { ViewHistoryPage } from '@/pages/view-history'

export const viewHistoryRoutes: RouteRecordRaw[] = [
  { path: '/history', name: 'view-history', component: ViewHistoryPage, meta: { layout: 'user' } },
]
