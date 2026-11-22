package request

// GoodsQuery 商品详情，id 为 spuId。
type GoodsQuery struct {
	Id string `form:"id" binding:"required"`
}

// HotGoodsQuery 详情页热榜，type 1=24小时 2=周榜。
type HotGoodsQuery struct {
	Id    string `form:"id" binding:"required"`
	Type  int    `form:"type"`
	Limit int    `form:"limit"`
}
