package order

// Address 结算页地址。
type Address struct {
	Id           string
	Receiver     string
	Contact      string
	ProvinceCode string
	CityCode     string
	CountyCode   string
	Address      string
	IsDefault    int
	FullLocation string
	PostalCode   string
	AddressTags  string
}

// PreGoods 结算页商品行。
type PreGoods struct {
	Id            string
	Name          string
	Picture       string
	Count         int
	SkuId         string
	AttrsText     string
	Price         string
	PayPrice      string
	TotalPrice    string
	TotalPayPrice string
}

// Summary 结算页合计。
type Summary struct {
	GoodsCount    int
	TotalPrice    float64
	TotalPayPrice float64
	PostFee       int
	DiscountPrice int
}

// PreOrder 结算页。
type PreOrder struct {
	Addresses []Address
	Goods     []PreGoods
	Summary   Summary
}

// SkuProperty 订单商品属性。
type SkuProperty struct {
	Name      string
	ValueName string
}

// Sku 订单商品行。
type Sku struct {
	Id         string
	SpuId      string
	Name       string
	Quantity   int
	Image      string
	RealPay    float64
	CurPrice   float64
	AttrsText  string
	Properties []SkuProperty
}

// Order 订单。
type Order struct {
	Id               string
	CreateTime       string
	PayType          int
	OrderState       int
	PayLatestTime    string
	Countdown        int
	PostFee          int
	PayMoney         float64
	PayChannel       int
	TotalMoney       float64
	TotalNum         int
	DeliveryTimeType int
	ReceiverContact  string
	ReceiverMobile   string
	ProvinceCode     string
	CityCode         string
	CountyCode       string
	ReceiverAddress  string
	BuyerMessage     string
	PayTime          string
	Skus             []Sku
}

// Page 订单分页。
type Page struct {
	Counts   int
	PageSize int
	Pages    int
	Page     int
	Items    []Order
}
