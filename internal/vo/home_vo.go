package vo

// GoodsItemVO 列表里的商品卡片，首页、分类页、猜你喜欢共用。
type GoodsItemVO struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Desc     string `json:"desc"`
	Price    string `json:"price"`
	Picture  string `json:"picture"`
	Discount any    `json:"discount"`
	OrderNum int    `json:"orderNum"`
}

// CategoryChildVO 二级分类，children/goods 原接口返回 null。
type CategoryChildVO struct {
	Id       string `json:"id"`
	Name     string `json:"name"`
	Picture  string `json:"picture"`
	Children any    `json:"children"`
	Goods    any    `json:"goods"`
}

// CategoryHeadVO 首页分类导航，goods 用于右侧弹层推荐。
type CategoryHeadVO struct {
	Id       string            `json:"id"`
	Name     string            `json:"name"`
	Picture  string            `json:"picture"`
	Children []CategoryChildVO `json:"children"`
	Goods    []GoodsItemVO     `json:"goods"`
}

// BannerVO 轮播图。
type BannerVO struct {
	Id      string `json:"id"`
	ImgUrl  string `json:"imgUrl"`
	HrefUrl string `json:"hrefUrl"`
	Type    string `json:"type"`
}

// HotItemVO 人气推荐位。
type HotItemVO struct {
	Id      string `json:"id"`
	Picture string `json:"picture"`
	Title   string `json:"title"`
	Alt     string `json:"alt"`
}

// BrandVO 品牌。
type BrandVO struct {
	Id      string `json:"id"`
	Name    string `json:"name"`
	NameEn  string `json:"nameEn"`
	Logo    string `json:"logo"`
	Picture string `json:"picture"`
	Type    any    `json:"type"`
	Desc    string `json:"desc"`
	Place   string `json:"place"`
}

// HomePanelVO 首页楼层。
type HomePanelVO struct {
	Id       string        `json:"id"`
	Name     string        `json:"name"`
	Picture  string        `json:"picture"`
	SaleInfo string        `json:"saleInfo"`
	Goods    []GoodsItemVO `json:"goods"`
}
