import { createRouter, createWebHashHistory } from 'vue-router'
import type { RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: { name: 'todos.index' },
  },
  {
    path: '/todos',
    name: 'todos.index',
    component: () => import('../pages/todos/Index.vue'),
  },
  {
    path: '/todos/create',
    name: 'todos.create',
    component: () => import('../pages/todos/Create.vue'),
  },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
})

export default router