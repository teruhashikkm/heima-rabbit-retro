package router

import (
	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/controller"
	"vue-rabbit-server/internal/middleware"
	"vue-rabbit-server/internal/service/address"
	"vue-rabbit-server/internal/service/cart"
	"vue-rabbit-server/internal/service/category"
	"vue-rabbit-server/internal/service/goods"
	"vue-rabbit-server/internal/service/home"
	"vue-rabbit-server/internal/service/login"
	"vue-rabbit-server/internal/service/order"
)

// registerRoutes 逐模块登记路由，一个模块一段。
func registerRoutes(api *gin.RouterGroup, d Deps) {
	// 首页
	controller.NewHomeController(home.New(d.Store.Category, d.Store.Goods, d.Store.Home)).Register(api)

	// 分类
	controller.NewCategoryController(category.New(d.Store.Category, d.Store.Goods)).Register(api)

	// 商品
	controller.NewGoodsController(goods.New(d.Store.Goods, d.Store.Category, d.Store.Home)).Register(api)

	// 登录
	controller.NewLoginController(login.New(d.Store.User)).Register(api)

	// 需要登录的接口统一挂 /member 分组，走 Auth 拦截器
	member := api.Group("/member", middleware.Auth())
	controller.NewCartController(cart.New(d.Store.Cart, d.Store.Goods)).Register(member)
	controller.NewAddressController(address.New(d.Store.Address)).Register(member)

	// 订单
	orderSvc := order.New(d.Store.Order, d.Store.Cart, d.Store.Address, d.Store.Goods)
	controller.NewOrderController(orderSvc).Register(member)

	// 支付：收银台由浏览器直接打开，拿不到 Authorization，不挂 Auth
	controller.NewPayController(orderSvc).Register(api)
}
