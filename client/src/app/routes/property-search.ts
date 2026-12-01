import type { RouteRecordRaw } from 'vue-router'
import { PropertyDetailPage } from '@/pages/property-detail'
import { PropertySearchPage } from '@/pages/property-search'

export const propertySearchRoutes: RouteRecordRaw[] = [
  { path: '/', name: 'property-search', component: PropertySearchPage, meta: { layout: 'user' } },
  {
    path: '/properties/:id',
    name: 'property-detail',
    component: PropertyDetailPage,
    meta: { layout: 'user' },
  },
]
