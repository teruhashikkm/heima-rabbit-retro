# vue-rabbit-server

小兔鲜商城（vue-rabbit）的 Go 后端 + 静态托管。数据全部落在内存里，重启即回到初始状态。

## 启动

```bash
go run .
```

打开 <http://localhost:9999> 就是小兔鲜前端。

可覆盖的参数：

```bash
go run . -addr :8080 -web ./web
```

## 结构

```
main.go                 入口，默认 :9999
internal/
  router/               路由表 + 前端产物托管（SPA fallback）
  middleware/           拦截器：Recovery → AccessLog → CORS → Auth
  controller/           一层一模块，解包 request、装配 vo、写 result
  request/              前端入参 1:1 结构体
  vo/                   出参结构体，公共字段在 vo/result
  service/<模块>/       业务逻辑，模块自带 dto
  dao/                  数据访问，内存实现
  dao/entity/           表结构
  fakedb/               初始数据（全部写死在 Go 里）
  assets/images/        商品图与静态图，go:embed 进二进制
  assets/templates/     服务端渲染模板（模拟收银台），同样 embed
  pkg/                  jwt、resp 等基础设施
web/                    前端构建产物（不进 git）
```

## 数据说明

- 3 个一级分类 × 3 个二级分类，共 220 个商品（收纳 60 个用于演示分页）
- 商品图只有 9 套，按 `crc32(spuId) % 9` 固定分配，构建期一次算好
- 登录账号：`xiaotuxian001 / 123456`，或手机号 `13888888888` + 验证码 `123456`
- 订单、购物车等运行时数据只在内存，进程重启即清空
