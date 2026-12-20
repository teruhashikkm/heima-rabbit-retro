import { createRouter, createWebHistory } from 'vue-router'
import Login from '@/views/Login/index.vue'
import Layout from '@/views/Layout/index.vue'
import Home from '@/views/Home/index.vue'
import Category from '@/views/Category/index.vue'
import SubCategory from '@/views/SubCategory/index.vue'
import Detail from '@/views/Detail/index.vue'
import CartList from '@/views/CartList/index.vue'
import Checkout from '@/views/Checkout/index.vue'
import Pay from '@/views/Pay/index.vue'
import PayBack from '@/views/Pay/PayBack.vue'
import { useUserStore } from '@/stores/userStore'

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
        },
        {
          path: 'category/sub/:id',
          component: SubCategory
        },
        {
          path: 'detail/:id',
          component: Detail
        },
        {
          path: 'cartlist',
          component: CartList
        },
        {
          path: 'checkout',
          component: Checkout,
          meta: { requiresAuth: true }
        },
        {
          path: 'pay',
          component: Pay,
          meta: { requiresAuth: true }
        },
        {
          path: 'paycallback',
          component: PayBack,
          meta: { requiresAuth: true }
        },
      ]
    },
    {
      path: '/login',
      component: Login
    }
  ],
  // 路由滚动行为定制
  scrollBehavior() {
    return {
      top: 0
    }
  }
})

// 需要登录的页面：未登录跳登录页并带上回跳地址
router.beforeEach((to) => {
  if (to.meta.requiresAuth && !useUserStore().isLogin) {
    return { path: '/login', query: { redirect: to.fullPath } }
  }
})

export default router
