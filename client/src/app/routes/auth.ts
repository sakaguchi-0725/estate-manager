import type { RouteRecordRaw } from 'vue-router'
import { AccountSettingsPage } from '@/pages/account-settings'
import { AdminLoginPage } from '@/pages/admin-login'
import { InitialPasswordPage } from '@/pages/initial-password'
import { StaffLoginPage } from '@/pages/staff-login'
import { UserLoginPage } from '@/pages/user-login'
import { VerificationCodePage } from '@/pages/verification-code'

const userAuth = { layout: 'simple', title: '阪急沿線 賃貸検索' } as const
const staffAuth = { layout: 'simple', title: '阪急沿線 賃貸検索 管理' } as const
const adminAuth = { layout: 'simple', title: '阪急沿線 賃貸検索 システム管理' } as const

export const authRoutes: RouteRecordRaw[] = [
  { path: '/login', name: 'user-login', component: UserLoginPage, meta: { layout: 'blank' } },
  {
    path: '/settings',
    name: 'account-settings',
    component: AccountSettingsPage,
    meta: { layout: 'user' },
  },
  {
    path: '/verify',
    name: 'verification-code',
    component: VerificationCodePage,
    props: { role: 'user' },
    meta: userAuth,
  },
  { path: '/staff', redirect: { name: 'staff-login' } },
  {
    path: '/staff/login',
    name: 'staff-login',
    component: StaffLoginPage,
    meta: { layout: 'blank' },
  },
  {
    path: '/staff/password',
    name: 'initial-password',
    component: InitialPasswordPage,
    meta: staffAuth,
  },
  {
    path: '/staff/verify',
    name: 'staff-verification-code',
    component: VerificationCodePage,
    props: { role: 'staff' },
    meta: staffAuth,
  },
  { path: '/admin', redirect: { name: 'admin-login' } },
  {
    path: '/admin/login',
    name: 'admin-login',
    component: AdminLoginPage,
    meta: { layout: 'blank' },
  },
  {
    path: '/admin/verify',
    name: 'admin-verification-code',
    component: VerificationCodePage,
    props: { role: 'admin' },
    meta: adminAuth,
  },
]
