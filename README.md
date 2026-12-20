# heima-rabbit-retro

黑马「小兔鲜」电商前端的 Vue 3 复刻项目，覆盖首页、分类、商品详情（多规格 SKU）、购物车、结算、支付回调与会员中心等完整购物链路。

## 技术栈

- Vue 3 + TypeScript + Vite
- Vue Router、Pinia
- Element Plus、Sass
- Axios（统一封装请求与错误转换）
- openapi-typescript（由后端 OpenAPI 生成 `src/types/api.d.ts`）

## 本地运行

需要后端服务运行在 `http://127.0.0.1:9999`（`/api` 与 `/images` 已通过 Vite proxy 转发到该地址）。

```sh
pnpm install
pnpm dev
```

其他脚本：

```sh
pnpm type-check   # vue-tsc 类型检查
pnpm build        # 类型检查并构建
pnpm preview      # 预览构建产物
```

## 目录结构

```
src/
├── api/          # 接口函数，按业务拆分
├── component/    # 公共组件（商品卡片、图片懒加载组件）
├── directives/   # 自定义指令（v-img-lazy）
├── infra/        # 基础设施（HTTP 请求封装）
├── router/       # 路由与登录拦截
├── stores/       # Pinia 状态（用户、购物车、分类等）
├── styles/       # 全局样式与 Element Plus 主题变量
├── types/        # OpenAPI 生成的接口类型与提取工具
└── views/        # 页面（Home / Category / Detail / CartList / Checkout / Pay / Member / Login）
```

## 说明

- 支付使用本地模拟收银台，不接入真实支付宝。
- 接口类型统一从 `src/types/api.d.ts` 反推，不在业务代码中手写接口字段。

## License

[Apache-2.0](./LICENSE)
