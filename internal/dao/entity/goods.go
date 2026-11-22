package entity

// Category 分类，一级 ParentId 为 "0"。
type Category struct {
	Id       string
	Name     string
	ParentId string
	Layer    int
	Picture  string
}

// Spu 商品（标准产品单位），规格与 SKU 内嵌。
type Spu struct {
	Id           string
	Name         string
	Desc         string
	Price        string
	OldPrice     string
	CategoryId   string
	ImageSet     int
	Inventory    int
	SalesCount   int
	CommentCount int
	CollectCount int
	BrandId      string
	Specs        []Spec
	Skus         []Sku
}

// Spec 规格维度，如"颜色"。
type Spec struct {
	Name   string
	Values []SpecValue
}

// SpecValue 规格可选值。
type SpecValue struct {
	Name string
}

// Sku 库存量单位，一个可下单的具体规格组合。
type Sku struct {
	Id        string
	Price     string
	OldPrice  string
	Inventory int
	Specs     []SkuSpec
}

// SkuSpec 某个 SKU 上的一个规格取值。
type SkuSpec struct {
	Name      string
	ValueName string
}

// ImageSet 一套商品图，多个商品共用，避免重复存 URL。
type ImageSet struct {
	Id      int
	Cover   string
	Mains   []string
	Details []string
}

// GoodsItem 列表里的商品卡片。
type GoodsItem struct {
	Id       string
	Name     string
	Desc     string
	Price    string
	Picture  string
	OrderNum int
}

// HomePanel 首页楼层。
type HomePanel struct {
	Id       string
	Name     string
	Picture  string
	SaleInfo string
	Goods    []GoodsItem
}

// HotItem 人气推荐位。
type HotItem struct {
	Id      string
	Picture string
	Title   string
	Alt     string
}

// Banner 首页轮播。
type Banner struct {
	Id      string
	ImgUrl  string
	HrefUrl string
	Type    string
}

// Brand 品牌。
type Brand struct {
	Id     string
	Name   string
	NameEn string
	Logo   string
	Desc   string
	Place  string
}
