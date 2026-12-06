import { request } from '@/infra/http'

export function getCategoryHead() {
  return request('/home/category/head', 'get')
}