package category

// GoodsItem 商品卡片。
type GoodsItem struct {
	Id       string
	Name     string
	Desc     string
	Price    string
	Picture  string
	OrderNum int
}

// SubCategory 二级分类。
type SubCategory struct {
	Id         string
	Name       string
	Picture    string
	ParentId   string
	ParentName string
	Goods      []GoodsItem
}

// Tree 一级分类及其子分类。
type Tree struct {
	Id       string
	Name     string
	Picture  string
	Children []SubCategory
}

// Page 分页结果。
type Page struct {
	Counts   int
	PageSize int
	Pages    int
	Page     int
	Items    []GoodsItem
}
