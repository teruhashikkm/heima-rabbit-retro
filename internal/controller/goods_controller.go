package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/request"
	"vue-rabbit-server/internal/service/goods"
	"vue-rabbit-server/internal/vo"
	"vue-rabbit-server/internal/vo/result"
)

// GoodsController 商品详情、热榜、猜你喜欢、库存。
type GoodsController struct {
	svc *goods.Service
}

func NewGoodsController(svc *goods.Service) *GoodsController {
	return &GoodsController{svc: svc}
}

func (h *GoodsController) Register(g *gin.RouterGroup) {
	g.GET("/goods", h.detail)
	g.GET("/goods/hot", h.hot)
	g.GET("/goods/relevant", h.relevant)
	g.GET("/goods/stock/:id", h.stock)
}

// @Summary      商品详情
// @Tags         商品
// @Produce      json
// @Param        id  query  string  true  "spuId"
// @Success      200  {object}  result.Body{result=vo.GoodsDetailVO}
// @Router       /goods [get]
func (h *GoodsController) detail(c *gin.Context) {
	var q request.GoodsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	d, err := h.svc.Detail(q.Id)
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(toDetailVO(d)))
}

// @Summary      详情页热榜
// @Tags         商品
// @Produce      json
// @Param        id     query  string  true   "当前 spuId"
// @Param        type   query  int     false  "1=24小时榜 2=周榜"
// @Param        limit  query  int     false  "数量，默认 3"
// @Success      200  {object}  result.Body{result=[]vo.GoodsItemVO}
// @Router       /goods/hot [get]
func (h *GoodsController) hot(c *gin.Context) {
	var q request.HotGoodsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	if q.Limit <= 0 {
		q.Limit = 3
	}
	list, err := h.svc.Hot(q.Id, q.Type, q.Limit)
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(toItemsVO(list)))
}

// @Summary      猜你喜欢
// @Tags         商品
// @Produce      json
// @Param        limit  query  int  false  "数量，默认 4，上限 20"
// @Success      200  {object}  result.Body{result=[]vo.GoodsItemVO}
// @Router       /goods/relevant [get]
func (h *GoodsController) relevant(c *gin.Context) {
	var q request.LimitQuery
	_ = c.ShouldBindQuery(&q)
	c.JSON(http.StatusOK, result.OK(toItemsVO(h.svc.Relevant(q.Normalize(4, 20)))))
}

// @Summary      商品库存
// @Tags         商品
// @Produce      json
// @Param        id  path  string  true  "spuId"
// @Success      200  {object}  result.Body{result=vo.StockVO}
// @Router       /goods/stock/{id} [get]
func (h *GoodsController) stock(c *gin.Context) {
	s, err := h.svc.Stock(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	out := vo.StockVO{NowPrice: s.NowPrice, Stock: s.Stock, IsEffective: s.IsEffective}
	if s.OldPrice != "" {
		out.OldPrice = s.OldPrice
	}
	c.JSON(http.StatusOK, result.OK(out))
}

func toDetailVO(d goods.Detail) vo.GoodsDetailVO {
	out := vo.GoodsDetailVO{
		Id: d.Id, Name: d.Name, SpuCode: d.SpuCode, Desc: d.Desc,
		Price: d.Price, OldPrice: d.OldPrice, Inventory: d.Inventory,
		Brand:        vo.BrandVO{Id: d.Brand.Id, Name: d.Brand.Name, NameEn: d.Brand.NameEn, Logo: d.Brand.Logo},
		SalesCount:   d.SalesCount,
		CommentCount: d.CommentCount,
		CollectCount: d.CollectCount,
		MainVideos:   []string{},
		VideoScale:   1,
		MainPictures: d.MainPictures,
		IsPreSale:    false,
		Details:      vo.GoodsDetailsVO{Pictures: d.Details.Pictures},
	}
	for _, sp := range d.Specs {
		v := vo.SpecVO{Id: sp.Id, Name: sp.Name}
		for _, val := range sp.Values {
			v.Values = append(v.Values, vo.SpecValueVO{Name: val.Name, Desc: ""})
		}
		out.Specs = append(out.Specs, v)
	}
	for _, sk := range d.Skus {
		v := vo.SkuVO{Id: sk.Id, SkuCode: sk.SkuCode, Price: sk.Price, OldPrice: sk.OldPrice, Inventory: sk.Inventory}
		for _, x := range sk.Specs {
			v.Specs = append(v.Specs, vo.SkuSpecVO{Name: x.Name, ValueName: x.ValueName})
		}
		out.Skus = append(out.Skus, v)
	}
	for _, cat := range d.Categories {
		item := vo.GoodsCategoryVO{Id: cat.Id, Name: cat.Name, Layer: cat.Layer}
		if cat.Parent != nil {
			item.Parent = vo.GoodsCategoryVO{Id: cat.Parent.Id, Name: cat.Parent.Name, Layer: cat.Parent.Layer}
		}
		out.Categories = append(out.Categories, item)
	}
	for _, p := range d.Details.Properties {
		out.Details.Properties = append(out.Details.Properties, vo.PropertyVO{Name: p.Name, Value: p.Value})
	}
	out.SimilarProducts = toItemsVO(d.Similar)
	out.HotByDay = toItemsVO(d.HotByDay)
	return out
}

func toItemsVO(items []goods.Item) []vo.GoodsItemVO {
	out := make([]vo.GoodsItemVO, 0, len(items))
	for _, g := range items {
		out = append(out, vo.GoodsItemVO{
			Id: g.Id, Name: g.Name, Desc: g.Desc, Price: g.Price, Picture: g.Picture, OrderNum: g.OrderNum,
		})
	}
	return out
}
