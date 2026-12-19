import { request } from '@/infra/http'
import type { ApiBody } from '@/types/schema'

// 账号密码登录
export function login(data: ApiBody<'/login', 'post'>) {
  return request('/login', 'post', { data })
}
