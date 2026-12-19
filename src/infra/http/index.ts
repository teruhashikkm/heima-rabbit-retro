import axios from 'axios'

import type {
  ApiPath,
  ApiMethod,
  ApiQuery,
  ApiPathParams,
  ApiBody,
  ApiResult,
} from '@/types/schema'

interface ResponseBody<T = unknown> {
  code?: string
  message?: string
  msg?: string
  result?: T
}

type RequestOptions<
  P extends ApiPath,
  M extends ApiMethod<P>,
> = {
  params?: ApiQuery<P, M>
  path?: ApiPathParams<P, M>
  data?: ApiBody<P, M>
}

const http = axios.create({
  baseURL: '/api',
  timeout: 10000,
})

// 请求拦截器
http.interceptors.request.use(config => {
  const token = localStorage.getItem('token')

  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }

  return config
})

// 响应拦截器
http.interceptors.response.use(
  response => {
    const data: ResponseBody = response.data

    if (data.code !== undefined && data.code !== '1') {
      throw new Error(
        data.message ?? data.msg ?? '请求失败'
      )
    }

    return response
  },
  (error: unknown) => {
    if (axios.isAxiosError(error)) {
      const data = error.response?.data as ResponseBody | undefined
      return Promise.reject(
        new Error(data?.message ?? data?.msg ?? '请求失败')
      )
    }
    return Promise.reject(error)
  }
)

// 填充路径参数
function fillPath(
  url: string,
  params?: object,
): string {
  if (!params) return url

  return Object.entries(params).reduce(
    (path, [key, value]) =>
      path.replaceAll(
        `{${key}}`,
        encodeURIComponent(String(value))
      ),
    url
  )
}

// 泛型请求函数
export async function request<
  P extends ApiPath,
  M extends ApiMethod<P>,
>(
  url: P,
  method: M,
  options?: RequestOptions<P, M>,
): Promise<ApiResult<P, M>> {
  const response = await http.request<
    ResponseBody<ApiResult<P, M>>
  >({
    url: fillPath(url, options?.path),
    method,
    params: options?.params,
    data: options?.data,
  })

  const result = response.data.result

  if (result == null) {
    return undefined as unknown as ApiResult<P, M>
  }

  return result
}

export { http }