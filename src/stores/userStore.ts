import { computed } from 'vue'
import { defineStore } from 'pinia'
import { useLocalStorage } from '@vueuse/core'
import { login } from '@/api/user'
import { useCartStore } from '@/stores/cartStore'
import type { ApiResult } from '@/types/schema'

export type UserInfo = Partial<ApiResult<'/login', 'post'>>

export const useUserStore = defineStore('user', () => {
  // 持久化用户信息，刷新不丢
  const userInfo = useLocalStorage<UserInfo>('userInfo', {})

  const isLogin = computed(() => Boolean(userInfo.value.token))

  // 账号密码登录，同时把 token 写一份给请求拦截器读取
  async function getUserInfo(payload: { account: string; password: string }) {
    const res = await login(payload)
    userInfo.value = res
    if (res.token) {
      localStorage.setItem('token', res.token)
    }
    // 登录后把本地离线购物车合并到服务端，再以服务端列表为准
    const cartStore = useCartStore()
    await cartStore.mergeCart()
    await cartStore.updateNewList()
  }

  // 退出登录：清用户信息、token 与购物车
  function clearUserInfo() {
    userInfo.value = {}
    localStorage.removeItem('token')
    useCartStore().clearCart()
  }

  return {
    userInfo,
    isLogin,
    getUserInfo,
    clearUserInfo,
  }
})
