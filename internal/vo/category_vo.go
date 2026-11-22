package vo

// SubCategoryVO 二级分类，挂商品列表。
type SubCategoryVO struct {
	Id             string        `json:"id"`
	Name           string        `json:"name"`
	Picture        string        `json:"picture"`
	ParentId       string        `json:"parentId"`
	ParentName     string        `json:"parentName"`
	Goods          []GoodsItemVO `json:"goods"`
	Categories     any           `json:"categories"`
	Brands         any           `json:"brands"`
	SaleProperties any           `json:"saleProperties"`
}

// CategoryTreeVO 一级分类页，children 是下属二级分类。
type CategoryTreeVO struct {
	Id       string          `json:"id"`
	Name     string          `json:"name"`
	Picture  string          `json:"picture"`
	Children []SubCategoryVO `json:"children"`
}

// SubFilterVO 二级分类页的面包屑与商品。
type SubFilterVO struct {
	Id         string        `json:"id"`
	Name       string        `json:"name"`
	Picture    string        `json:"picture"`
	ParentId   string        `json:"parentId"`
	ParentName string        `json:"parentName"`
	Goods      []GoodsItemVO `json:"goods"`
}

// GoodsPageVO 二级分类分页列表。
type GoodsPageVO struct {
	Counts   int           `json:"counts"`
	PageSize int           `json:"pageSize"`
	Pages    int           `json:"pages"`
	Page     int           `json:"page"`
	Items    []GoodsItemVO `json:"items"`
}
