package router

import (
	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/controller"
	"vue-rabbit-server/internal/service/category"
	"vue-rabbit-server/internal/service/goods"
	"vue-rabbit-server/internal/service/home"
	"vue-rabbit-server/internal/service/login"
)

// registerRoutes 逐模块登记路由，一个模块一行。
func registerRoutes(api *gin.RouterGroup, d Deps) {
	// 首页
	controller.NewHomeController(home.New(d.Store.Category, d.Store.Goods, d.Store.Home)).Register(api)

	// 分类
	controller.NewCategoryController(category.New(d.Store.Category, d.Store.Goods)).Register(api)

	// 商品
	controller.NewGoodsController(goods.New(d.Store.Goods, d.Store.Category, d.Store.Home)).Register(api)

	// 登录
	controller.NewLoginController(login.New(d.Store.User)).Register(api)
}
