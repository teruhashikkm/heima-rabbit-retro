import { request } from '@/infra/http'
import type { ApiQuery } from '@/types/schema';

export function getCategoryHead() {
  return request('/home/category/head', 'get')
}

export function getCategoryById(
  params: ApiQuery<'/category', 'get'>
) {
  return request('/category', 'get', {
    params
  })
}