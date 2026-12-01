import type { RouteRecordRaw } from 'vue-router'
import { InquiryListPage } from '@/pages/inquiry-list'

export const inquiryRoutes: RouteRecordRaw[] = [
  {
    path: '/staff/inquiries',
    name: 'inquiry-list',
    component: InquiryListPage,
    meta: { layout: 'staff' },
  },
]
