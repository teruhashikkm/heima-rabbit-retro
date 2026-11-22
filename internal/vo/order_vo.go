package vo

// PreOrderAddressVO 结算页地址。
type PreOrderAddressVO struct {
	Id           string `json:"id"`
	Receiver     string `json:"receiver"`
	Contact      string `json:"contact"`
	ProvinceCode string `json:"provinceCode"`
	CityCode     string `json:"cityCode"`
	CountyCode   string `json:"countyCode"`
	Address      string `json:"address"`
	IsDefault    int    `json:"isDefault"`
	FullLocation string `json:"fullLocation"`
	PostalCode   string `json:"postalCode"`
	AddressTags  string `json:"addressTags"`
}

// PreOrderGoodsVO 结算页商品行。
type PreOrderGoodsVO struct {
	Id            string `json:"id"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
	Count         int    `json:"count"`
	SkuId         string `json:"skuId"`
	AttrsText     string `json:"attrsText"`
	Price         string `json:"price"`
	PayPrice      string `json:"payPrice"`
	TotalPrice    string `json:"totalPrice"`
	TotalPayPrice string `json:"totalPayPrice"`
}

// OrderSummaryVO 结算页合计。
type OrderSummaryVO struct {
	GoodsCount    int     `json:"goodsCount"`
	TotalPrice    float64 `json:"totalPrice"`
	TotalPayPrice float64 `json:"totalPayPrice"`
	PostFee       int     `json:"postFee"`
	DiscountPrice int     `json:"discountPrice"`
}

// PreOrderVO 结算页整体。
type PreOrderVO struct {
	UserAddresses []PreOrderAddressVO `json:"userAddresses"`
	Goods         []PreOrderGoodsVO   `json:"goods"`
	Summary       OrderSummaryVO      `json:"summary"`
}

// OrderSkuPropertyVO 订单商品属性。
type OrderSkuPropertyVO struct {
	PropertyMainName  string `json:"propertyMainName"`
	PropertyValueName string `json:"propertyValueName"`
}

// OrderSkuVO 订单商品行。
type OrderSkuVO struct {
	Id         string               `json:"id"`
	SpuId      string               `json:"spuId"`
	Name       string               `json:"name"`
	Quantity   int                  `json:"quantity"`
	Image      string               `json:"image"`
	RealPay    float64              `json:"realPay"`
	CurPrice   float64              `json:"curPrice"`
	AttrsText  string               `json:"attrsText"`
	Properties []OrderSkuPropertyVO `json:"properties"`
}

// OrderVO 订单，列表与详情共用字段。
type OrderVO struct {
	Id               string       `json:"id"`
	CreateTime       string       `json:"createTime"`
	PayType          int          `json:"payType"`
	OrderState       int          `json:"orderState"`
	PayState         int          `json:"payState"`
	PayLatestTime    string       `json:"payLatestTime"`
	Countdown        int          `json:"countdown"`
	PostFee          int          `json:"postFee"`
	PayMoney         float64      `json:"payMoney"`
	PayChannel       int          `json:"payChannel"`
	TotalMoney       float64      `json:"totalMoney"`
	TotalNum         int          `json:"totalNum"`
	DeliveryTimeType int          `json:"deliveryTimeType"`
	ReceiverContact  string       `json:"receiverContact"`
	ReceiverMobile   string       `json:"receiverMobile"`
	ProvinceCode     string       `json:"provinceCode"`
	CityCode         string       `json:"cityCode"`
	CountyCode       string       `json:"countyCode"`
	ReceiverAddress  string       `json:"receiverAddress"`
	BuyerMessage     string       `json:"buyerMessage"`
	PayTime          any          `json:"payTime"`
	CloseTime        any          `json:"closeTime"`
	Skus             []OrderSkuVO `json:"skus"`
}

// OrderPageVO 订单分页。
type OrderPageVO struct {
	Counts   int       `json:"counts"`
	PageSize int       `json:"pageSize"`
	Pages    int       `json:"pages"`
	Page     int       `json:"page"`
	Items    []OrderVO `json:"items"`
}
