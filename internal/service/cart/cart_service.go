package cart

import (
	"errors"
	"strings"

	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/dao/entity"
)

// ErrSkuNotExist skuId 在商品表里找不到。
var ErrSkuNotExist = errors.New("商品不存在")

// Service 购物车：加入、列表、删除、改数量与选中、合并、结算取数。
type Service struct {
	cart  *dao.CartDao
	goods *dao.GoodsDao
}

func New(cart *dao.CartDao, goods *dao.GoodsDao) *Service {
	return &Service{cart: cart, goods: goods}
}

// Add 加入购物车，同 sku 累加数量。
func (s *Service) Add(userId, skuId string, count int) (Item, error) {
	if count <= 0 {
		count = 1
	}
	it, err := s.build(skuId, count)
	if err != nil {
		return Item{}, err
	}
	return toItem(s.cart.Add(userId, it)), nil
}

// List 当前用户购物车。
func (s *Service) List(userId string) []Item {
	list := s.cart.List(userId)
	out := make([]Item, 0, len(list))
	for _, it := range list {
		out = append(out, toItem(it))
	}
	return out
}

// Delete 批量删除，ids 为 skuId。
func (s *Service) Delete(userId string, ids []string) bool {
	return s.cart.Delete(userId, ids)
}

// Update 修改选中状态或数量。
func (s *Service) Update(userId, skuId string, selected *bool, count *int) (Item, bool) {
	it, ok := s.cart.Update(userId, skuId, selected, count)
	return toItem(it), ok
}

// UpdateSelected 全选/取消全选。
func (s *Service) UpdateSelected(userId string, ids []string, selected bool) {
	s.cart.UpdateSelected(userId, ids, selected)
}

// Merge 登录后把本地购物车并进来。
func (s *Service) Merge(userId string, items []MergeItem) {
	for _, m := range items {
		it, err := s.build(m.SkuId, m.Count)
		if err != nil {
			continue // 失效商品直接忽略，不影响其他条目合并
		}
		it.Selected = m.Selected
		s.cart.Add(userId, it)
	}
}

// MergeItem 合并入参。
type MergeItem struct {
	SkuId    string
	Count    int
	Selected bool
}

// build 用商品与 SKU 组装购物车条目。
func (s *Service) build(skuId string, count int) (entity.CartItem, error) {
	spu, sku, ok := s.goods.SkuById(skuId)
	if !ok {
		return entity.CartItem{}, ErrSkuNotExist
	}
	cover := ""
	if set, ok := s.goods.ImageSet(spu.ImageSet); ok {
		cover = set.Cover
	}
	var specs []string
	var attrs []string
	for _, x := range sku.Specs {
		specs = append(specs, x.ValueName)
		attrs = append(attrs, x.Name+":"+x.ValueName)
	}
	if count > sku.Inventory {
		count = sku.Inventory
	}
	return entity.CartItem{
		Id: skuId, SkuId: skuId, Name: spu.Name, AttrsText: strings.Join(attrs, " "),
		Specs: specs, Picture: cover, Price: spu.Price, NowPrice: sku.Price,
		NowOriginalPrice: sku.OldPrice, Selected: true, Stock: sku.Inventory, Count: count,
		IsEffective: sku.Inventory > 0, PostFee: 5,
	}, nil
}

func toItem(it entity.CartItem) Item {
	return Item{
		Id: it.Id, SkuId: it.SkuId, Name: it.Name, AttrsText: it.AttrsText, Specs: it.Specs,
		Picture: it.Picture, Price: it.Price, NowPrice: it.NowPrice, NowOriginalPrice: it.NowOriginalPrice,
		Selected: it.Selected, Stock: it.Stock, Count: it.Count, IsEffective: it.IsEffective,
		IsCollect: it.IsCollect, PostFee: it.PostFee,
	}
}
