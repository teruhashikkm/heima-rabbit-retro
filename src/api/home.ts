import { request } from '@/infra/http'

import type { ApiQuery } from '@/types/schema'

export function getBanner(
  params?: ApiQuery<'/home/banner', 'get'>
) {
  return request('/home/banner', 'get', {
    params
  })
}

/**
 * @description: 获取新鲜好物
 * @param {*}
 * @return {*}
 */
export function findNew() {
  return request('/home/new', 'get');
}