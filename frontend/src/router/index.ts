import { createRouter, createWebHashHistory, type RouteRecordRaw } from 'vue-router'
import { toolRegistry } from '@/registry/tools'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    name: 'home',
    component: () => import('@/views/HomeView.vue'),
    meta: { title: '全部工具' },
  },
  {
    path: '/favorites',
    name: 'favorites',
    component: () => import('@/views/FavoritesView.vue'),
    meta: { title: '我的收藏' },
  },
  {
    path: '/recent',
    name: 'recent',
    component: () => import('@/views/RecentView.vue'),
    meta: { title: '最近使用' },
  },
  {
    path: '/settings',
    name: 'settings',
    component: () => import('@/views/SettingsView.vue'),
    meta: { title: '设置' },
  },
  ...toolRegistry.map((tool) => ({
    path: tool.route,
    name: `tool-${tool.id}`,
    component: tool.component,
    meta: {
      title: tool.name,
      toolId: tool.id,
      category: tool.category,
    },
  })),
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
})

export default router
