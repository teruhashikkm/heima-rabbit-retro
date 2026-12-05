package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/middleware"
	"vue-rabbit-server/internal/request"
	"vue-rabbit-server/internal/service/cart"
	"vue-rabbit-server/internal/vo"
	"vue-rabbit-server/internal/vo/result"
)

// CartController 购物车接口，全部需要登录。
type CartController struct {
	svc *cart.Service
}

func NewCartController(svc *cart.Service) *CartController {
	return &CartController{svc: svc}
}

// Register 挂在 /member 分组下（已过 Auth 拦截器）。
func (h *CartController) Register(g *gin.RouterGroup) {
	g.POST("/cart", h.add)
	g.GET("/cart", h.list)
	g.DELETE("/cart", h.del)
	g.PUT("/cart/selected", h.selected)
	g.PUT("/cart/:id", h.update)
	g.POST("/cart/merge", h.merge)
}

// @Summary      加入购物车
// @Tags         购物车
// @Accept       json
// @Produce      json
// @Param        body  body  request.AddCartRequest  true  "skuId 与数量"
// @Success      200  {object}  result.Body{result=vo.CartItemVO}
// @Router       /member/cart [post]
func (h *CartController) add(c *gin.Context) {
	var req request.AddCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	it, err := h.svc.Add(middleware.UserId(c), req.SkuId, req.Count)
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "商品不存在", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(toCartVO(it)))
}

// @Summary      购物车列表
// @Tags         购物车
// @Produce      json
// @Success      200  {object}  result.Body{result=[]vo.CartItemVO}
// @Router       /member/cart [get]
func (h *CartController) list(c *gin.Context) {
	list := h.svc.List(middleware.UserId(c))
	out := make([]vo.CartItemVO, 0, len(list))
	for _, it := range list {
		out = append(out, toCartVO(it))
	}
	c.JSON(http.StatusOK, result.OK(out))
}

// @Summary      删除购物车商品
// @Tags         购物车
// @Accept       json
// @Produce      json
// @Param        body  body  request.DeleteCartRequest  true  "skuId 集合"
// @Success      200  {object}  result.Body
// @Router       /member/cart [delete]
func (h *CartController) del(c *gin.Context) {
	var req request.DeleteCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(h.svc.Delete(middleware.UserId(c), req.Ids)))
}

// @Summary      修改购物车商品
// @Tags         购物车
// @Accept       json
// @Produce      json
// @Param        id    path  string  true  "skuId"
// @Param        body  body  request.UpdateCartRequest  true  "选中状态或数量"
// @Success      200  {object}  result.Body{result=vo.CartItemVO}
// @Router       /member/cart/{id} [put]
func (h *CartController) update(c *gin.Context) {
	var req request.UpdateCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	it, ok := h.svc.Update(middleware.UserId(c), c.Param("id"), req.Selected, req.Count)
	if !ok {
		c.JSON(http.StatusBadRequest, result.Of("10017", "购物车中没有该商品", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(toCartVO(it)))
}

// @Summary      全选/取消全选
// @Tags         购物车
// @Accept       json
// @Produce      json
// @Param        body  body  request.SelectedRequest  true  "选中状态与 skuId 集合"
// @Success      200  {object}  result.Body
// @Router       /member/cart/selected [put]
func (h *CartController) selected(c *gin.Context) {
	var req request.SelectedRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	h.svc.UpdateSelected(middleware.UserId(c), req.Ids, req.Selected)
	c.JSON(http.StatusOK, result.OK(nil))
}

// @Summary      合并本地购物车
// @Tags         购物车
// @Accept       json
// @Produce      json
// @Param        body  body  []request.MergeItem  true  "本地购物车条目"
// @Success      200  {object}  result.Body
// @Router       /member/cart/merge [post]
func (h *CartController) merge(c *gin.Context) {
	var req []request.MergeItem
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	items := make([]cart.MergeItem, 0, len(req))
	for _, it := range req {
		items = append(items, cart.MergeItem{SkuId: it.SkuId, Count: it.Count, Selected: it.Selected})
	}
	h.svc.Merge(middleware.UserId(c), items)
	c.JSON(http.StatusOK, result.OK(nil))
}

func toCartVO(it cart.Item) vo.CartItemVO {
	return vo.CartItemVO{
		Id: it.Id, SkuId: it.SkuId, Name: it.Name, AttrsText: it.AttrsText, Specs: it.Specs,
		Picture: it.Picture, Price: it.Price, NowPrice: it.NowPrice, NowOriginalPrice: it.NowOriginalPrice,
		Selected: it.Selected, Stock: it.Stock, Count: it.Count, IsEffective: it.IsEffective,
		IsCollect: it.IsCollect, PostFee: it.PostFee,
	}
}
