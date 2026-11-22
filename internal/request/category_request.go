package request

// CategoryQuery 分类详情，id 为一级分类 id。
type CategoryQuery struct {
	Id string `form:"id" binding:"required"`
}

// SubFilterQuery 二级分类筛选，id 为二级分类 id。
type SubFilterQuery struct {
	Id string `form:"id" binding:"required"`
}

// GoodsPageRequest 二级分类商品分页。
type GoodsPageRequest struct {
	CategoryId string `json:"categoryId"`
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
	SortField  string `json:"sortField"`
}

// Normalize 分页兜底：page 从 1 开始，pageSize 默认 20、上限 100。
func (r *GoodsPageRequest) Normalize() {
	if r.Page <= 0 {
		r.Page = 1
	}
	if r.PageSize <= 0 {
		r.PageSize = 20
	}
	if r.PageSize > 100 {
		r.PageSize = 100
	}
}
