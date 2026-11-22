package dao

import (
	"strconv"
	"sync"

	"vue-rabbit-server/internal/dao/entity"
	"vue-rabbit-server/internal/fakedb"
)

// GoodsDao 商品的"表"，同时维护 skuId → (spu, sku) 索引。
type GoodsDao struct {
	mu      sync.RWMutex
	spus    []entity.Spu
	setById map[int]entity.ImageSet
	byCat   map[string][]string
	skuIdx  map[string]skuRef
}

type skuRef struct {
	spuId string
	sku   entity.Sku
}

func NewGoodsDao() *GoodsDao {
	d := &GoodsDao{setById: map[int]entity.ImageSet{}, byCat: map[string][]string{}, skuIdx: map[string]skuRef{}}
	d.spus = append([]entity.Spu(nil), fakedb.Spus...)
	for _, s := range fakedb.ImageSets {
		d.setById[s.Id] = s
	}
	for _, s := range d.spus {
		d.byCat[s.CategoryId] = append(d.byCat[s.CategoryId], s.Id)
		for _, sk := range s.Skus {
			d.skuIdx[sk.Id] = skuRef{spuId: s.Id, sku: sk}
		}
	}
	return d
}

func (d *GoodsDao) ById(id string) (entity.Spu, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for _, s := range d.spus {
		if s.Id == id {
			return s, true
		}
	}
	return entity.Spu{}, false
}

// ByCategory 按二级分类取商品，保持稳定顺序。
func (d *GoodsDao) ByCategory(catId string) []entity.Spu {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var out []entity.Spu
	for _, id := range d.byCat[catId] {
		if s, ok := d.byId(id); ok {
			out = append(out, s)
		}
	}
	return out
}

func (d *GoodsDao) byId(id string) (entity.Spu, bool) {
	for _, s := range d.spus {
		if s.Id == id {
			return s, true
		}
	}
	return entity.Spu{}, false
}

// SkuById 按 skuId 反查商品与 SKU。
func (d *GoodsDao) SkuById(skuId string) (entity.Spu, entity.Sku, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	ref, ok := d.skuIdx[skuId]
	if !ok {
		return entity.Spu{}, entity.Sku{}, false
	}
	spu, ok := d.byId(ref.spuId)
	return spu, ref.sku, ok
}

func (d *GoodsDao) ImageSet(id int) (entity.ImageSet, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	s, ok := d.setById[id]
	return s, ok
}

// All 全部商品，供首页/搜索类接口抽样。
func (d *GoodsDao) All() []entity.Spu {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return append([]entity.Spu(nil), d.spus...)
}

// DeductStock 下单时扣减库存，库存不足返回 false。
func (d *GoodsDao) DeductStock(skuId string, count int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	ref, ok := d.skuIdx[skuId]
	if !ok {
		return false
	}
	for i := range d.spus {
		if d.spus[i].Id != ref.spuId {
			continue
		}
		for j := range d.spus[i].Skus {
			if d.spus[i].Skus[j].Id != skuId {
				continue
			}
			if d.spus[i].Skus[j].Inventory < count {
				return false
			}
			d.spus[i].Skus[j].Inventory -= count
			ref.sku.Inventory -= count
			d.skuIdx[skuId] = ref
			return true
		}
	}
	return false
}

// Money 把 "59.00" 这类字符串价格转成 float，解析失败按 0 处理。
func Money(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return v
}
