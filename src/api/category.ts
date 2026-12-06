import { request } from '@/infra/http'
import type { ApiQuery } from '@/types/schema'

export function getHotGoods(
  params: ApiQuery<'/goods/hot', 'get'>
) {
  return request('/goods/hot', 'get', {
    params,
  })
}