package home

// CategoryChild 二级分类。
type CategoryChild struct {
	Id      string
	Name    string
	Picture string
}

// CategoryHead 一级分类 + 二级列表 + 推荐商品。
type CategoryHead struct {
	Id       string
	Name     string
	Picture  string
	Children []CategoryChild
	Goods    []GoodsItem
}

// GoodsItem 商品卡片。
type GoodsItem struct {
	Id       string
	Name     string
	Desc     string
	Price    string
	Picture  string
	OrderNum int
}

// Banner 轮播图。
type Banner struct {
	Id      string
	ImgUrl  string
	HrefUrl string
	Type    string
}

// HotItem 人气推荐位。
type HotItem struct {
	Id      string
	Picture string
	Title   string
	Alt     string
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

// Panel 首页楼层。
type Panel struct {
	Id       string
	Name     string
	Picture  string
	SaleInfo string
	Goods    []GoodsItem
}
