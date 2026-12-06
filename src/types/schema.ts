import type { paths } from './api'

// 所有接口路径
export type ApiPath = keyof paths

// 提取某个接口支持的请求方法
export type ApiMethod<P extends ApiPath> =
  Extract<keyof paths[P], 'get' | 'post' | 'put' | 'patch' | 'delete'>

// 提取具体接口的 Operation
export type ApiOperation<
  P extends ApiPath,
  M extends ApiMethod<P>,
> = paths[P][M]

// 提取 JSON 响应
export type ApiResponse<
  P extends ApiPath,
  M extends ApiMethod<P>,
> = ApiOperation<P, M> extends {
  responses: infer R
}
  ? {
      [S in keyof R]:
        R[S] extends {
          content: {
            'application/json': infer T
          }
        }
          ? T
          : never
    }[keyof R]
  : never

// 提取后端真正返回的 result
export type ApiResult<
  P extends ApiPath,
  M extends ApiMethod<P>,
> = ApiResponse<P, M> extends {
  result?: infer R
}
  ? NonNullable<R>
  : never

// 提取 query 参数
export type ApiQuery<
  P extends ApiPath,
  M extends ApiMethod<P>,
> = ApiOperation<P, M> extends {
  parameters?: {
    query?: infer Q
  }
}
  ? Q
  : never

// 提取 path 参数
export type ApiPathParams<
  P extends ApiPath,
  M extends ApiMethod<P>,
> = ApiOperation<P, M> extends {
  parameters?: {
    path?: infer Q extends object
  }
}
  ? Q
  : never

// 提取 JSON 请求体
export type ApiBody<
  P extends ApiPath,
  M extends ApiMethod<P>,
> = ApiOperation<P, M> extends {
  requestBody: {
    content: {
      'application/json': infer B
    }
  }
}
  ? B
  : never