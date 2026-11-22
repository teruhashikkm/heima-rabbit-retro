package dao

import (
	"sync"

	"vue-rabbit-server/internal/dao/entity"
	"vue-rabbit-server/internal/fakedb"
)

// HomeDao 首页聚合数据，只读。
type HomeDao struct {
	banners  []entity.Banner
	brands   []entity.Brand
	panels   []entity.HomePanel
	news     []entity.GoodsItem
	hots     []entity.HotItem
	relevant []entity.GoodsItem
}

func NewHomeDao() *HomeDao {
	return &HomeDao{
		banners:  append([]entity.Banner(nil), fakedb.Banners...),
		brands:   append([]entity.Brand(nil), fakedb.Brands...),
		panels:   append([]entity.HomePanel(nil), fakedb.HomePanels...),
		news:     append([]entity.GoodsItem(nil), fakedb.NewGoods...),
		hots:     append([]entity.HotItem(nil), fakedb.HotItems...),
		relevant: append([]entity.GoodsItem(nil), fakedb.RelevantGoods...),
	}
}

func (d *HomeDao) Banners() []entity.Banner {
	// distributionSite=2 时取偶数位，模拟"分类页广告位"与原站行为一致
	return append([]entity.Banner(nil), d.banners...)
}

func (d *HomeDao) Brands() []entity.Brand {
	return append([]entity.Brand(nil), d.brands...)
}

func (d *HomeDao) Panels() []entity.HomePanel {
	return append([]entity.HomePanel(nil), d.panels...)
}

func (d *HomeDao) NewGoods() []entity.GoodsItem {
	return append([]entity.GoodsItem(nil), d.news...)
}

func (d *HomeDao) HotItems() []entity.HotItem {
	return append([]entity.HotItem(nil), d.hots...)
}

func (d *HomeDao) Relevant() []entity.GoodsItem {
	return append([]entity.GoodsItem(nil), d.relevant...)
}

var _ = sync.Mutex{}
