package vo

// SpecValueVO 规格可选值。
type SpecValueVO struct {
	Name    string `json:"name"`
	Picture any    `json:"picture"`
	Desc    string `json:"desc"`
}

// SpecVO 规格维度，id 供前端做 key。
type SpecVO struct {
	Id     string        `json:"id"`
	Name   string        `json:"name"`
	Values []SpecValueVO `json:"values"`
}

// SkuSpecVO 某个 SKU 上的规格取值。
type SkuSpecVO struct {
	Name      string `json:"name"`
	ValueName string `json:"valueName"`
}

// SkuVO 可下单的规格组合。
type SkuVO struct {
	Id        string      `json:"id"`
	SkuCode   string      `json:"skuCode"`
	Price     string      `json:"price"`
	OldPrice  string      `json:"oldPrice"`
	Inventory int         `json:"inventory"`
	Specs     []SkuSpecVO `json:"specs"`
}

// GoodsCategoryVO 商品所属分类，数组顺序为 [二级, 一级]。
type GoodsCategoryVO struct {
	Id     string `json:"id"`
	Name   string `json:"name"`
	Layer  int    `json:"layer"`
	Parent any    `json:"parent"`
}

// PropertyVO 商品属性。
type PropertyVO struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// GoodsDetailsVO 商品详情长图与属性表。
type GoodsDetailsVO struct {
	Pictures   []string     `json:"pictures"`
	Properties []PropertyVO `json:"properties"`
}

// GoodsDetailVO 商品详情。
type GoodsDetailVO struct {
	Id              string            `json:"id"`
	Name            string            `json:"name"`
	SpuCode         string            `json:"spuCode"`
	Desc            string            `json:"desc"`
	Price           string            `json:"price"`
	OldPrice        string            `json:"oldPrice"`
	Discount        any               `json:"discount"`
	Inventory       int               `json:"inventory"`
	Brand           BrandVO           `json:"brand"`
	SalesCount      int               `json:"salesCount"`
	CommentCount    int               `json:"commentCount"`
	CollectCount    int               `json:"collectCount"`
	MainVideos      []string          `json:"mainVideos"`
	VideoScale      int               `json:"videoScale"`
	MainPictures    []string          `json:"mainPictures"`
	Specs           []SpecVO          `json:"specs"`
	Skus            []SkuVO           `json:"skus"`
	Categories      []GoodsCategoryVO `json:"categories"`
	Details         GoodsDetailsVO    `json:"details"`
	IsPreSale       bool              `json:"isPreSale"`
	IsCollect       any               `json:"isCollect"`
	Recommends      any               `json:"recommends"`
	UserAddresses   any               `json:"userAddresses"`
	SimilarProducts []GoodsItemVO     `json:"similarProducts"`
	HotByDay        []GoodsItemVO     `json:"hotByDay"`
}

// StockVO 商品库存。
type StockVO struct {
	NowPrice    string `json:"nowPrice"`
	OldPrice    any    `json:"oldPrice"`
	Stock       int    `json:"stock"`
	Discount    any    `json:"discount"`
	IsEffective bool   `json:"isEffective"`
}
