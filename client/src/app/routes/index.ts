import { createRouter, createWebHistory } from 'vue-router'
import { applicationRoutes } from './application'
import { authRoutes } from './auth'
import { favoriteRoutes } from './favorite'
import { inquiryRoutes } from './inquiry'
import { propertyManagementRoutes } from './property-management'
import { propertySearchRoutes } from './property-search'
import { staffManagementRoutes } from './staff-management'
import { viewHistoryRoutes } from './view-history'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  scrollBehavior: () => ({ top: 0 }),
  routes: [
    ...propertySearchRoutes,
    ...viewHistoryRoutes,
    ...inquiryRoutes,
    ...favoriteRoutes,
    ...propertyManagementRoutes,
    ...applicationRoutes,
    ...staffManagementRoutes,
    ...authRoutes,
  ],
})

export default router
