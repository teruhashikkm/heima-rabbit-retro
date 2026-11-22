package vo

// CartItemVO 购物车条目。
type CartItemVO struct {
	Id               string   `json:"id"`
	SkuId            string   `json:"skuId"`
	Name             string   `json:"name"`
	AttrsText        string   `json:"attrsText"`
	Specs            []string `json:"specs"`
	Picture          string   `json:"picture"`
	Price            string   `json:"price"`
	NowPrice         string   `json:"nowPrice"`
	NowOriginalPrice string   `json:"nowOriginalPrice"`
	Selected         bool     `json:"selected"`
	Stock            int      `json:"stock"`
	Count            int      `json:"count"`
	IsEffective      bool     `json:"isEffective"`
	Discount         any      `json:"discount"`
	IsCollect        bool     `json:"isCollect"`
	PostFee          int      `json:"postFee"`
}
