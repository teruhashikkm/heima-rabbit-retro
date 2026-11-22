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
- 楼层图 `assets/images/panel/p1..p3.jpg` 取自接口里的真实图：居家是楼层接口给的
  480×1220 竖版原图（`tuxian/home_goods_cover.jpg`），美食/数码用同品类商品主图
  （800×800）拉成同样的 480×1220 —— 楼层接口只给方图，直接放进 240×610 的槽位会被
  CSS 裁成一条，索性统一拉伸，全图能看见
- 登录账号：`xiaotuxian001 / 123456`，或手机号 `13888888888` + 验证码 `123456`
- 每个账号第一次打开订单接口时，会把 `fakedb/order.go` 里的 36 条演示订单
  （6 种状态各 6 条，前端每页 2 条即每个 tab 3 页）拷一份记到自己名下，
  所以用验证码随手注册的新账号进「我的订单」也不是空的
- 收货地址同理：第一次打开地址接口时把 `fakedb/user.go` 里的两条演示地址拷给该账号
- 购物车、新下的订单只在内存，进程重启即恢复成上面这份初始数据

## 前端改动

`web/` 是用 `vue-rabbit` 源码构建的，源码侧一共动了 6 处，都是接本地后端必须的：

| 文件 | 改动 | 原因 |
| --- | --- | --- |
| `src/utils/http.js` | `baseURL: '/api'` | 指向本地后端，不再连线上接口 |
| `vite.config.js` | 加 `server.proxy['/api']` | 只影响 `npm run dev`，构建产物同源不需要 |
| `src/views/Pay/index.vue` | `baseURL = location.origin + '/api/'` | 收银台跟当前站点同源 |
| `src/views/Layout/components/LayoutNav.vue` | 会员中心 / 我的订单 由 `<a href="javascript:;">` 换成 `<RouterLink>` | 原项目这里就是死链，点不动 |
| `src/views/Checkout/index.vue` | 找不到默认地址时退回第一条 | 原来拿到 undefined 会让 `curAddress.id` 报错，整页白掉 |
| `index.html` | 标题改成「小兔鲜儿」，图标字体改指 `/iconfont.css` | 原来标题是 Vite App，字体从 alicdn 外链加载，离线会掉图标 |

图标字体已落到 `public/iconfont.css`（woff2 是内嵌 data URI，整站零外链）。

重新构建：

```bash
cd ../vue-rabbit && npm ci && npm run build   # node 16.20.2
rm -rf ../vue-rabbit-server/web && cp -r dist ../vue-rabbit-server/web
```

