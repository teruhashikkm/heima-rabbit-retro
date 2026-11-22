package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/request"
	"vue-rabbit-server/internal/service/category"
	"vue-rabbit-server/internal/vo"
	"vue-rabbit-server/internal/vo/result"
)

// CategoryController 分类页相关接口。
type CategoryController struct {
	svc *category.Service
}

func NewCategoryController(svc *category.Service) *CategoryController {
	return &CategoryController{svc: svc}
}

func (h *CategoryController) Register(g *gin.RouterGroup) {
	g.GET("/category", h.tree)
	g.GET("/category/sub/filter", h.subFilter)
	g.POST("/category/goods/temporary", h.page)
}

func (h *CategoryController) tree(c *gin.Context) {
	var q request.CategoryQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	t, err := h.svc.Tree(q.Id)
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	out := vo.CategoryTreeVO{Id: t.Id, Name: t.Name, Picture: t.Picture}
	for _, ch := range t.Children {
		out.Children = append(out.Children, vo.SubCategoryVO{
			Id: ch.Id, Name: ch.Name, Picture: ch.Picture,
			ParentId: ch.ParentId, ParentName: ch.ParentName,
			Goods: toCategoryGoods(ch.Goods),
		})
	}
	c.JSON(http.StatusOK, result.OK(out))
}

func (h *CategoryController) subFilter(c *gin.Context) {
	var q request.SubFilterQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	sub, err := h.svc.SubFilter(q.Id)
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(vo.SubFilterVO{
		Id: sub.Id, Name: sub.Name, Picture: sub.Picture,
		ParentId: sub.ParentId, ParentName: sub.ParentName,
		Goods: toCategoryGoods(sub.Goods),
	}))
}

func (h *CategoryController) page(c *gin.Context) {
	var req request.GoodsPageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	req.Normalize()
	p, err := h.svc.Page(req.CategoryId, req.Page, req.PageSize, req.SortField)
	if err != nil {
		if errors.Is(err, category.ErrNotFound) {
			c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
			return
		}
		c.JSON(http.StatusInternalServerError, result.Of("10001", "服务器内部错误", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(vo.GoodsPageVO{
		Counts: p.Counts, PageSize: p.PageSize, Pages: p.Pages, Page: p.Page,
		Items: toCategoryGoods(p.Items),
	}))
}

func toCategoryGoods(items []category.GoodsItem) []vo.GoodsItemVO {
	out := make([]vo.GoodsItemVO, 0, len(items))
	for _, g := range items {
		out = append(out, vo.GoodsItemVO{
			Id: g.Id, Name: g.Name, Desc: g.Desc, Price: g.Price, Picture: g.Picture, OrderNum: g.OrderNum,
		})
	}
	return out
}
