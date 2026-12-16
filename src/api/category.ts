import { request } from '@/infra/http'
import type { ApiBody, ApiQuery } from '@/types/schema';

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

/**
 * @description: 获取二级分类列表数据
 * @param {*} id 分类id 
 * @return {*}
 */

export function getCategoryFilter(
  params: ApiQuery<'/category/sub/filter', 'get'>
){
  return request('/category/sub/filter', 'get', {
    params
  })
}

/**
 * @description: 获取导航数据
 * @data { 
     categoryId: 1005000 ,
     page: 1,
     pageSize: 20,
     sortField: 'publishTime' | 'orderNum' | 'evaluateNum'
   } 
 * @return {*}
 */
export async function getSubCategory (
  data: ApiBody<'/category/goods/temporary', 'post'>
) {
  return request(
    '/category/goods/temporary',
    'post',
    {data}
  )
}