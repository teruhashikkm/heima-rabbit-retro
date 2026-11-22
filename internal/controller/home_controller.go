package controller

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/request"
	"vue-rabbit-server/internal/service/home"
	"vue-rabbit-server/internal/vo"
	"vue-rabbit-server/internal/vo/result"
)

// HomeController 首页相关接口。
type HomeController struct {
	svc *home.Service
}

func NewHomeController(svc *home.Service) *HomeController {
	return &HomeController{svc: svc}
}

// Register 注册首页路由。
func (h *HomeController) Register(g *gin.RouterGroup) {
	g.GET("/home/category/head", h.categoryHead)
	g.GET("/home/banner", h.banner)
	g.GET("/home/new", h.newGoods)
	g.GET("/home/hot", h.hot)
	g.GET("/home/brand", h.brand)
	g.GET("/home/goods", h.goods)
}

func (h *HomeController) categoryHead(c *gin.Context) {
	list := h.svc.CategoryHead()
	out := make([]vo.CategoryHeadVO, 0, len(list))
	for _, it := range list {
		node := vo.CategoryHeadVO{Id: it.Id, Name: it.Name, Picture: it.Picture}
		for _, ch := range it.Children {
			node.Children = append(node.Children, vo.CategoryChildVO{Id: ch.Id, Name: ch.Name, Picture: ch.Picture})
		}
		node.Goods = toGoodsVOs(it.Goods)
		out = append(out, node)
	}
	c.JSON(http.StatusOK, result.OK(out))
}

func (h *HomeController) banner(c *gin.Context) {
	var q request.BannerQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	list := h.svc.Banners(q.DistributionSite, refererCategory(c.Request.Referer()))
	out := make([]vo.BannerVO, 0, len(list))
	for _, b := range list {
		out = append(out, vo.BannerVO{Id: b.Id, ImgUrl: b.ImgUrl, HrefUrl: b.HrefUrl, Type: b.Type})
	}
	c.JSON(http.StatusOK, result.OK(out))
}

// refererCategory 分类页广告位：前端调接口时不带分类 id，
// 只能从来源页地址里取，形如 /category/1005000 或 /category/sub/1005003。
func refererCategory(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] != "category" {
		return ""
	}
	last := parts[len(parts)-1]
	for _, r := range last {
		if r < '0' || r > '9' {
			return ""
		}
	}
	return last
}

func (h *HomeController) newGoods(c *gin.Context) {
	var q request.LimitQuery
	_ = c.ShouldBindQuery(&q)
	c.JSON(http.StatusOK, result.OK(toGoodsVOs(h.svc.NewGoods(q.Normalize(4, 30)))))
}

func (h *HomeController) hot(c *gin.Context) {
	list := h.svc.Hot()
	out := make([]vo.HotItemVO, 0, len(list))
	for _, it := range list {
		out = append(out, vo.HotItemVO{Id: it.Id, Picture: it.Picture, Title: it.Title, Alt: it.Alt})
	}
	c.JSON(http.StatusOK, result.OK(out))
}

func (h *HomeController) brand(c *gin.Context) {
	var q request.LimitQuery
	_ = c.ShouldBindQuery(&q)
	list := h.svc.Brands(q.Normalize(10, 30))
	out := make([]vo.BrandVO, 0, len(list))
	for _, b := range list {
		out = append(out, vo.BrandVO{
			Id: b.Id, Name: b.Name, NameEn: b.NameEn, Logo: b.Logo, Picture: b.Logo,
			Desc: b.Desc, Place: b.Place,
		})
	}
	c.JSON(http.StatusOK, result.OK(out))
}

func (h *HomeController) goods(c *gin.Context) {
	list := h.svc.Panels()
	out := make([]vo.HomePanelVO, 0, len(list))
	for _, p := range list {
		out = append(out, vo.HomePanelVO{
			Id: p.Id, Name: p.Name, Picture: p.Picture, SaleInfo: p.SaleInfo, Goods: toGoodsVOs(p.Goods),
		})
	}
	c.JSON(http.StatusOK, result.OK(out))
}

// toGoodsVOs dto → vo，列表卡片在多个模块复用。
func toGoodsVOs(items []home.GoodsItem) []vo.GoodsItemVO {
	out := make([]vo.GoodsItemVO, 0, len(items))
	for _, g := range items {
		out = append(out, vo.GoodsItemVO{
			Id: g.Id, Name: g.Name, Desc: g.Desc, Price: g.Price, Picture: g.Picture, OrderNum: g.OrderNum,
		})
	}
	return out
}
