package dao

import (
	"strconv"
	"sync"

	"vue-rabbit-server/internal/dao/entity"
)

// CartDao 购物车，按 userId 分桶。
type CartDao struct {
	mu   sync.Mutex
	data map[string][]entity.CartItem
}

func NewCartDao() *CartDao {
	return &CartDao{data: map[string][]entity.CartItem{}}
}

func (d *CartDao) List(userId string) []entity.CartItem {
	d.mu.Lock()
	defer d.mu.Unlock()
	return append([]entity.CartItem(nil), d.data[userId]...)
}

// Add 已存在同 skuId 则累加数量。
func (d *CartDao) Add(userId string, item entity.CartItem) entity.CartItem {
	d.mu.Lock()
	defer d.mu.Unlock()
	list := d.data[userId]
	for i := range list {
		if list[i].SkuId == item.SkuId {
			list[i].Count += item.Count
			if list[i].Count > list[i].Stock {
				list[i].Count = list[i].Stock
			}
			d.data[userId] = list
			return list[i]
		}
	}
	item.UserId = userId
	list = append(list, item)
	d.data[userId] = list
	return item
}

func (d *CartDao) Delete(userId string, ids []string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	drop := map[string]bool{}
	for _, id := range ids {
		drop[id] = true
	}
	old := d.data[userId]
	kept := make([]entity.CartItem, 0, len(old))
	for _, it := range old {
		if !drop[it.SkuId] && !drop[it.Id] {
			kept = append(kept, it)
		}
	}
	d.data[userId] = kept
	return len(kept) != len(old)
}

// Update 只改传进来的字段，count 为 0 视为不修改。
func (d *CartDao) Update(userId, skuId string, selected *bool, count *int) (entity.CartItem, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	list := d.data[userId]
	for i := range list {
		if list[i].SkuId != skuId {
			continue
		}
		if selected != nil {
			list[i].Selected = *selected
		}
		if count != nil && *count > 0 {
			c := *count
			if c > list[i].Stock {
				c = list[i].Stock
			}
			list[i].Count = c
		}
		d.data[userId] = list
		return list[i], true
	}
	return entity.CartItem{}, false
}

func (d *CartDao) UpdateSelected(userId string, ids []string, selected bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	hit := map[string]bool{}
	for _, id := range ids {
		hit[id] = true
	}
	list := d.data[userId]
	for i := range list {
		if hit[list[i].SkuId] || hit[list[i].Id] {
			list[i].Selected = selected
		}
	}
	d.data[userId] = list
}

// Merge 登录后把本地购物车并入服务端。
func (d *CartDao) Merge(userId string, items []entity.CartItem) {
	for _, it := range items {
		if it.Count <= 0 {
			it.Count = 1
		}
		d.Add(userId, it)
	}
}

// SelectedItems 结算用：取购物车中已勾选的条目。
func (d *CartDao) SelectedItems(userId string) []entity.CartItem {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []entity.CartItem
	for _, it := range d.data[userId] {
		if it.Selected && it.IsEffective {
			out = append(out, it)
		}
	}
	return out
}

// ClearSelected 下单成功后移除已结算条目。
func (d *CartDao) ClearSelected(userId string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var kept []entity.CartItem
	for _, it := range d.data[userId] {
		if !it.Selected {
			kept = append(kept, it)
		}
	}
	d.data[userId] = kept
}

var _ = strconv.Itoa
