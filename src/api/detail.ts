import {request} from '@/infra/http'
import type { ApiQuery } from '@/types/schema';

export async function getDetail(
    params: ApiQuery<'/goods', 'get'>
){
  return request(
    '/goods',
    'get',
    {params}
  )
}

// 猜你喜欢
export function getRelevant(params?: ApiQuery<'/goods/relevant', 'get'>) {
  return request('/goods/relevant', 'get', { params })
}