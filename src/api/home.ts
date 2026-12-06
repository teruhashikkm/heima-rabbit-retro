import { request } from '@/infra/http'

import type { ApiQuery } from '@/types/schema'

export function getBanner(
  params?: ApiQuery<'/home/banner', 'get'>
) {
  return request('/home/banner', 'get', {
    params
  })
}