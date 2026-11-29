import http from '@/infra/http'

export function getCategoryAPI () {
  return http({
    url: 'home/category/head'
  })
}