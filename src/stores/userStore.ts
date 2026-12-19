import { computed } from 'vue'
import { defineStore } from 'pinia'
import { useLocalStorage } from '@vueuse/core'
import { login } from '@/api/user'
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
  }

  // 退出登录：清用户信息与 token
  function clearUserInfo() {
    userInfo.value = {}
    localStorage.removeItem('token')
  }

  return {
    userInfo,
    isLogin,
    getUserInfo,
    clearUserInfo,
  }
})
