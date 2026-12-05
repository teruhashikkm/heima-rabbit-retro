package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/middleware"
	"vue-rabbit-server/internal/request"
	"vue-rabbit-server/internal/service/order"
	"vue-rabbit-server/internal/vo"
	"vue-rabbit-server/internal/vo/result"
)

// OrderController 订单接口，全部需要登录。
type OrderController struct {
	svc *order.Service
}

func NewOrderController(svc *order.Service) *OrderController {
	return &OrderController{svc: svc}
}

func (h *OrderController) Register(g *gin.RouterGroup) {
	g.GET("/order/pre", h.pre)
	g.POST("/order", h.submit)
	g.GET("/order", h.list)
	g.GET("/order/:id", h.detail)
}

// @Summary      结算页预览
// @Tags         订单
// @Produce      json
// @Success      200  {object}  result.Body{result=vo.PreOrderVO}
// @Router       /member/order/pre [get]
func (h *OrderController) pre(c *gin.Context) {
	p, err := h.svc.Pre(middleware.UserId(c))
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "请先在购物车中选择商品", nil))
		return
	}
	out := vo.PreOrderVO{
		Summary: vo.OrderSummaryVO{
			GoodsCount: p.Summary.GoodsCount, TotalPrice: p.Summary.TotalPrice,
			TotalPayPrice: p.Summary.TotalPayPrice, PostFee: p.Summary.PostFee,
			DiscountPrice: p.Summary.DiscountPrice,
		},
	}
	for _, a := range p.Addresses {
		out.UserAddresses = append(out.UserAddresses, vo.PreOrderAddressVO{
			Id: a.Id, Receiver: a.Receiver, Contact: a.Contact, ProvinceCode: a.ProvinceCode,
			CityCode: a.CityCode, CountyCode: a.CountyCode, Address: a.Address,
			IsDefault: a.IsDefault, FullLocation: a.FullLocation, PostalCode: a.PostalCode,
			AddressTags: a.AddressTags,
		})
	}
	for _, g := range p.Goods {
		out.Goods = append(out.Goods, vo.PreOrderGoodsVO{
			Id: g.Id, Name: g.Name, Picture: g.Picture, Count: g.Count, SkuId: g.SkuId,
			AttrsText: g.AttrsText, Price: g.Price, PayPrice: g.PayPrice,
			TotalPrice: g.TotalPrice, TotalPayPrice: g.TotalPayPrice,
		})
	}
	c.JSON(http.StatusOK, result.OK(out))
}

// @Summary      提交订单
// @Tags         订单
// @Accept       json
// @Produce      json
// @Param        body  body  request.SubmitOrderRequest  true  "下单参数"
// @Success      200  {object}  result.Body{result=vo.OrderVO}
// @Router       /member/order [post]
func (h *OrderController) submit(c *gin.Context) {
	var req request.SubmitOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	items := make([]order.SkuInput, 0, len(req.Goods))
	for _, g := range req.Goods {
		items = append(items, order.SkuInput{SkuId: g.SkuId, Count: g.Count})
	}
	o, err := h.svc.Submit(middleware.UserId(c), req.AddressId, items,
		req.PayType, req.PayChannel, req.DeliveryTimeType, req.BuyerMessage)
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", err.Error(), nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(toOrderVO(o)))
}

// @Summary      订单列表
// @Tags         订单
// @Produce      json
// @Param        orderState  query  string  false  "unpay/deliver/receive/comment/complete/cancel 或 1~6"
// @Param        page        query  int     false  "页码"
// @Param        pageSize    query  int     false  "每页条数"
// @Success      200  {object}  result.Body{result=vo.OrderPageVO}
// @Router       /member/order [get]
func (h *OrderController) list(c *gin.Context) {
	var q request.OrderListQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	q.Normalize()
	p := h.svc.List(middleware.UserId(c), q.State(), q.Page, q.PageSize)
	// Items 必须初始化成空切片：nil 会序列化成 null，
	// 前端 orderList.value = res.result.items 后取 orderList.length 会抛错，整块渲染不出来。
	out := vo.OrderPageVO{
		Counts: p.Counts, PageSize: p.PageSize, Pages: p.Pages, Page: p.Page,
		Items: make([]vo.OrderVO, 0, len(p.Items)),
	}
	for _, o := range p.Items {
		out.Items = append(out.Items, toOrderVO(o))
	}
	c.JSON(http.StatusOK, result.OK(out))
}

// @Summary      订单详情
// @Tags         订单
// @Produce      json
// @Param        id  path  string  true  "订单 id"
// @Success      200  {object}  result.Body{result=vo.OrderVO}
// @Router       /member/order/{id} [get]
func (h *OrderController) detail(c *gin.Context) {
	o, err := h.svc.Detail(middleware.UserId(c), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "订单不存在", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(toOrderVO(o)))
}

func toOrderVO(o order.Order) vo.OrderVO {
	out := vo.OrderVO{
		Id: o.Id, CreateTime: o.CreateTime, PayType: o.PayType, OrderState: o.OrderState,
		PayState: o.OrderState, PayLatestTime: o.PayLatestTime, Countdown: o.Countdown,
		PostFee: o.PostFee, PayMoney: o.PayMoney, PayChannel: o.PayChannel,
		TotalMoney: o.TotalMoney, TotalNum: o.TotalNum, DeliveryTimeType: o.DeliveryTimeType,
		ReceiverContact: o.ReceiverContact, ReceiverMobile: o.ReceiverMobile,
		ProvinceCode: o.ProvinceCode, CityCode: o.CityCode, CountyCode: o.CountyCode,
		ReceiverAddress: o.ReceiverAddress, BuyerMessage: o.BuyerMessage,
		CloseTime: o.PayLatestTime,
	}
	if o.PayTime != "" {
		out.PayTime = o.PayTime
	}
	for _, sk := range o.Skus {
		item := vo.OrderSkuVO{
			Id: sk.Id, SpuId: sk.SpuId, Name: sk.Name, Quantity: sk.Quantity, Image: sk.Image,
			RealPay: sk.RealPay, CurPrice: sk.CurPrice, AttrsText: sk.AttrsText,
		}
		for _, p := range sk.Properties {
			item.Properties = append(item.Properties, vo.OrderSkuPropertyVO{
				PropertyMainName: p.Name, PropertyValueName: p.ValueName,
			})
		}
		out.Skus = append(out.Skus, item)
	}
	return out
}
