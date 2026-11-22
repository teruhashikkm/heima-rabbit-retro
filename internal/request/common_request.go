package request

// BannerQuery 轮播图查询参数，distributionSite 1=首页 2=分类页。
type BannerQuery struct {
	DistributionSite string `form:"distributionSite"`
}

// LimitQuery 只带 limit 的列表查询。
type LimitQuery struct {
	Limit int `form:"limit"`
}

// Normalize 缺省与上限兜底，避免前端不传时返回空。
func (q LimitQuery) Normalize(def, max int) int {
	if q.Limit <= 0 {
		return def
	}
	if q.Limit > max {
		return max
	}
	return q.Limit
}
