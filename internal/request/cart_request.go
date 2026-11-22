package request

// AddCartRequest 加入购物车。
type AddCartRequest struct {
	SkuId string `json:"skuId" binding:"required"`
	Count int    `json:"count"`
}

// DeleteCartRequest 删除购物车，ids 是 skuId 集合。
type DeleteCartRequest struct {
	Ids []string `json:"ids" binding:"required"`
}

// UpdateCartRequest 修改购物车，只改传了的字段。
type UpdateCartRequest struct {
	Selected *bool `json:"selected"`
	Count    *int  `json:"count"`
}

// SelectedRequest 全选/取消全选。
type SelectedRequest struct {
	Selected bool     `json:"selected"`
	Ids      []string `json:"ids" binding:"required"`
}

// MergeItem 本地购物车合并项。
type MergeItem struct {
	SkuId    string `json:"skuId"`
	Selected bool   `json:"selected"`
	Count    int    `json:"count"`
}
