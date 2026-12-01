import type { RouteRecordRaw } from 'vue-router'
import { PropertyFormPage } from '@/pages/property-form'
import { PropertyListPage } from '@/pages/property-list'

export const propertyManagementRoutes: RouteRecordRaw[] = [
  {
    path: '/staff/properties',
    name: 'property-list',
    component: PropertyListPage,
    meta: { layout: 'staff' },
  },
  {
    path: '/staff/properties/new',
    name: 'property-new',
    component: PropertyFormPage,
    meta: { layout: 'staff' },
  },
  {
    path: '/staff/properties/:id/edit',
    name: 'property-edit',
    component: PropertyFormPage,
    props: true,
    meta: { layout: 'staff' },
  },
]
