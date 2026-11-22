package entity

// User 用户。
type User struct {
	Id           string
	Account      string
	Mobile       string
	Password     string
	Avatar       string
	Nickname     string
	Gender       string
	Birthday     string
	CityCode     string
	ProvinceCode string
	Profession   string
}

// Address 收货地址，IsDefault 为 0 表示默认（与原接口一致）。
type Address struct {
	Id           string
	UserId       string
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

// CartItem 购物车条目，Id 为 skuId。
type CartItem struct {
	UserId           string
	Id               string
	SkuId            string
	Name             string
	AttrsText        string
	Specs            []string
	Picture          string
	Price            string
	NowPrice         string
	NowOriginalPrice string
	Selected         bool
	Stock            int
	Count            int
	IsEffective      bool
	IsCollect        bool
	PostFee          int
}

// Order 订单。
type Order struct {
	Id               string
	UserId           string
	CreateTime       string
	PayType          int
	OrderState       int
	PayLatestTime    string
	PayTime          string
	PostFee          int
	PayMoney         float64
	TotalMoney       float64
	TotalNum         int
	PayChannel       int
	DeliveryTimeType int
	BuyerMessage     string
	ReceiverContact  string
	ReceiverMobile   string
	ProvinceCode     string
	CityCode         string
	CountyCode       string
	ReceiverAddress  string
	Skus             []OrderSku
}

// OrderSku 订单里的商品行。
type OrderSku struct {
	Id         string
	SpuId      string
	Name       string
	Quantity   int
	Image      string
	RealPay    float64
	CurPrice   float64
	AttrsText  string
	Properties []OrderSkuProperty
}

// OrderSkuProperty 订单商品属性，如 颜色:瓷白。
type OrderSkuProperty struct {
	PropertyMainName  string
	PropertyValueName string
}
