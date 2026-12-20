import { request } from '@/infra/http'
import type { ApiBody, ApiQuery } from '@/types/schema'

// 结算页预览
export function getPreOrder() {
  return request('/member/order/pre', 'get')
}

// 提交订单
export function submitOrder(data: ApiBody<'/member/order', 'post'>) {
  return request('/member/order', 'post', { data })
}

// 订单列表
export function getOrderList(params: ApiQuery<'/member/order', 'get'>) {
  return request('/member/order', 'get', { params })
}

// 订单详情
export function getOrderDetail(id: string) {
  return request('/member/order/{id}', 'get', { path: { id } })
}
