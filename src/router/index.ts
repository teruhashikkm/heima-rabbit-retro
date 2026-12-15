import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/views/Login/index.vue'
import Layout from '@/views/Layout/index.vue'
import Home from '@/views/Home/index.vue'
import Category from '@/views/Category/index.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      component: Layout,
      children: [
        {
          path: '',
          component: Home,
          meta: { title: '首页' }
        },
        {
          path: 'category/:id',
          component: Category,
          meta: { title: '分类' }
        }
      ]
    },
    {
      path: '/login',
      component: Login
    }
  ],
  
})

export default router
