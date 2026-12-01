import type { RouteRecordRaw } from 'vue-router'
import { ApplicationPage } from '@/pages/application'
import { ApplicationDetailPage } from '@/pages/application-detail'
import { ApplicationListPage } from '@/pages/application-list'

export const applicationRoutes: RouteRecordRaw[] = [
  {
    path: '/staff/apply',
    name: 'application',
    component: ApplicationPage,
    meta: { layout: 'simple', title: '阪急沿線 賃貸検索 管理' },
  },
  {
    path: '/admin/applications',
    name: 'application-list',
    component: ApplicationListPage,
    meta: { layout: 'admin' },
  },
  {
    path: '/admin/applications/:id',
    name: 'application-detail',
    component: ApplicationDetailPage,
    meta: { layout: 'admin' },
  },
]
