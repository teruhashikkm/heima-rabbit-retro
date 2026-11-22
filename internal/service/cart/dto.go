package cart

// Item 购物车条目。
type Item struct {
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
