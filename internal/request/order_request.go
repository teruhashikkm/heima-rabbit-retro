package request

import "strconv"

// SubmitOrderRequest 提交订单。
type SubmitOrderRequest struct {
	DeliveryTimeType int              `json:"deliveryTimeType"`
	PayType          int              `json:"payType"`
	PayChannel       int              `json:"payChannel"`
	BuyerMessage     string           `json:"buyerMessage"`
	Goods            []SubmitOrderSku `json:"goods" binding:"required"`
	AddressId        string           `json:"addressId" binding:"required"`
}

// SubmitOrderSku 下单商品。
type SubmitOrderSku struct {
	SkuId string `json:"skuId" binding:"required"`
	Count int    `json:"count" binding:"required"`
}

// OrderListQuery 订单列表。前端 tab 传的是字符串（unpay/deliver...），
// 文档写的是数字，两种都要吃。
type OrderListQuery struct {
	OrderState string `form:"orderState"`
	Page       int    `form:"page"`
	PageSize   int    `form:"pageSize"`
}

// State 把 tab 名或数字统一成 1~6，0 表示全部。
func (q OrderListQuery) State() int {
	switch q.OrderState {
	case "unpay":
		return 1
	case "deliver":
		return 2
	case "receive":
		return 3
	case "comment":
		return 4
	case "complete":
		return 5
	case "cancel":
		return 6
	case "", "all", "0":
		return 0
	}
	if n, err := strconv.Atoi(q.OrderState); err == nil && n >= 1 && n <= 6 {
		return n
	}
	return 0
}

// Normalize 分页兜底。
func (q *OrderListQuery) Normalize() {
	if q.Page <= 0 {
		q.Page = 1
	}
	if q.PageSize <= 0 {
		q.PageSize = 5
	}
	if q.PageSize > 50 {
		q.PageSize = 50
	}
}
