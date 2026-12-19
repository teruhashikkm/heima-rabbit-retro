import { request } from '@/infra/http'
import type { ApiBody, ApiPathParams } from '@/types/schema'

// 加入购物车
export function insertCart(data: ApiBody<'/member/cart', 'post'>) {
  return request('/member/cart', 'post', { data })
}

// 购物车列表
export function findNewCartList() {
  return request('/member/cart', 'get')
}

// 删除购物车商品
export function deleteCart(data: ApiBody<'/member/cart', 'delete'>) {
  return request('/member/cart', 'delete', { data })
}

// 修改购物车商品（选中状态或数量）
export function updateCart(
  id: ApiPathParams<'/member/cart/{id}', 'put'>['id'],
  data: ApiBody<'/member/cart/{id}', 'put'>,
) {
  return request('/member/cart/{id}', 'put', { path: { id }, data })
}

// 全选 / 取消全选
export function selectCart(data: ApiBody<'/member/cart/selected', 'put'>) {
  return request('/member/cart/selected', 'put', { data })
}

// 合并本地购物车
export function mergeLocalCart(data: ApiBody<'/member/cart/merge', 'post'>) {
  return request('/member/cart/merge', 'post', { data })
}
