package goods

// SpecValue 规格可选值。
type SpecValue struct {
	Name string
}

// Spec 规格维度。
type Spec struct {
	Id     string
	Name   string
	Values []SpecValue
}

// SkuSpec SKU 上的规格取值。
type SkuSpec struct {
	Name      string
	ValueName string
}

// Sku 可下单规格组合。
type Sku struct {
	Id        string
	SkuCode   string
	Price     string
	OldPrice  string
	Inventory int
	Specs     []SkuSpec
}

// Category 商品所属分类。
type Category struct {
	Id     string
	Name   string
	Layer  int
	Parent *Category
}

// Property 商品属性。
type Property struct {
	Name  string
	Value string
}

// Details 详情长图与属性。
type Details struct {
	Pictures   []string
	Properties []Property
}

// Brand 品牌。
type Brand struct {
	Id     string
	Name   string
	NameEn string
	Logo   string
}

// Item 列表卡片。
type Item struct {
	Id       string
	Name     string
	Desc     string
	Price    string
	Picture  string
	OrderNum int
}

// Detail 商品详情聚合。
type Detail struct {
	Id           string
	Name         string
	SpuCode      string
	Desc         string
	Price        string
	OldPrice     string
	Inventory    int
	Brand        Brand
	SalesCount   int
	CommentCount int
	CollectCount int
	MainPictures []string
	Specs        []Spec
	Skus         []Sku
	Categories   []Category
	Details      Details
	Similar      []Item
	HotByDay     []Item
}

// Stock 库存信息。
type Stock struct {
	NowPrice    string
	OldPrice    string
	Stock       int
	IsEffective bool
}
