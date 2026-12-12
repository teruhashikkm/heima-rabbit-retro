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

/**
 * @description: 获取人气推荐
 * @param {*}
 * @return {*}
 */
export function getHot() {
  return request('/home/hot', 'get');
}

/**
 * @description: 获取获取所有商品模块
 * @param {*}
 * @return {*}
 */
export function getGoods() {
  return request('/home/goods', 'get');
}