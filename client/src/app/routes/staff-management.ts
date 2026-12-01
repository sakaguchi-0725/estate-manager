import type { RouteRecordRaw } from 'vue-router'
import { StaffListPage } from '@/pages/staff-list'

export const staffManagementRoutes: RouteRecordRaw[] = [
  {
    path: '/staff/members',
    name: 'staff-list',
    component: StaffListPage,
    meta: { layout: 'staff' },
  },
]
