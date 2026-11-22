package goods

import (
	"errors"
	"sort"
	"strconv"

	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/dao/entity"
)

// ErrNotFound 商品或 SKU 不存在。
var ErrNotFound = errors.New("商品不存在")

// Service 商品详情、热榜、猜你喜欢、库存。
type Service struct {
	goods    *dao.GoodsDao
	category *dao.CategoryDao
	home     *dao.HomeDao
}

func New(goods *dao.GoodsDao, category *dao.CategoryDao, home *dao.HomeDao) *Service {
	return &Service{goods: goods, category: category, home: home}
}

// Detail 组装商品详情：图片走图片集，分类给 [二级, 一级] 两段。
func (s *Service) Detail(id string) (Detail, error) {
	spu, ok := s.goods.ById(id)
	if !ok {
		return Detail{}, ErrNotFound
	}
	set, _ := s.goods.ImageSet(spu.ImageSet)

	out := Detail{
		Id: spu.Id, Name: spu.Name, SpuCode: "SPU" + spu.Id, Desc: spu.Desc,
		Price: spu.Price, OldPrice: spu.OldPrice, Inventory: spu.Inventory,
		SalesCount: spu.SalesCount, CommentCount: spu.CommentCount, CollectCount: spu.CollectCount,
		MainPictures: append([]string(nil), set.Mains...),
		Brand:        s.brand(spu.BrandId),
	}

	for i, sp := range spu.Specs {
		dsp := Spec{Id: "spec" + strconv.Itoa(i), Name: sp.Name}
		for _, v := range sp.Values {
			dsp.Values = append(dsp.Values, SpecValue{Name: v.Name})
		}
		out.Specs = append(out.Specs, dsp)
	}
	for _, sk := range spu.Skus {
		dsk := Sku{Id: sk.Id, SkuCode: "SKU" + sk.Id, Price: sk.Price, OldPrice: sk.OldPrice, Inventory: sk.Inventory}
		for _, x := range sk.Specs {
			dsk.Specs = append(dsk.Specs, SkuSpec{Name: x.Name, ValueName: x.ValueName})
		}
		out.Skus = append(out.Skus, dsk)
	}

	// 分类链：叶子在前，父级在后，前端按 categories[0]、[1] 取
	if leaf, ok := s.category.ById(spu.CategoryId); ok {
		node := Category{Id: leaf.Id, Name: leaf.Name, Layer: leaf.Layer}
		if parent, ok := s.category.ById(leaf.ParentId); ok {
			p := Category{Id: parent.Id, Name: parent.Name, Layer: parent.Layer}
			node.Parent = &p
			out.Categories = append(out.Categories, node, p)
		} else {
			out.Categories = append(out.Categories, node)
		}
	}

	// 详情长图 + 属性表（属性由规格首值拼出）
	out.Details.Pictures = append([]string(nil), set.Details...)
	for _, sp := range spu.Specs {
		val := ""
		if len(sp.Values) > 0 {
			val = sp.Values[0].Name
		}
		out.Details.Properties = append(out.Details.Properties, Property{Name: sp.Name, Value: val})
	}

	out.Similar = s.peers(spu, 4)
	out.HotByDay = s.hot(spu, 2, 3)
	return out, nil
}

// Hot 详情页热榜，type 1 按销量、2 按评论数。
func (s *Service) Hot(id string, typ, limit int) ([]Item, error) {
	spu, ok := s.goods.ById(id)
	if !ok {
		return nil, ErrNotFound
	}
	return s.hot(spu, typ, limit), nil
}

// Relevant 猜你喜欢。
func (s *Service) Relevant(limit int) []Item {
	src := s.home.Relevant()
	if limit > 0 && limit < len(src) {
		src = src[:limit]
	}
	out := make([]Item, 0, len(src))
	for _, g := range src {
		out = append(out, Item{Id: g.Id, Name: g.Name, Desc: g.Desc, Price: g.Price, Picture: g.Picture, OrderNum: g.OrderNum})
	}
	return out
}

// Stock 按 skuId 查库存与现价。
func (s *Service) Stock(skuId string) (Stock, error) {
	_, sku, ok := s.goods.SkuById(skuId)
	if !ok {
		return Stock{}, ErrNotFound
	}
	return Stock{
		NowPrice: sku.Price, OldPrice: sku.OldPrice, Stock: sku.Inventory,
		IsEffective: sku.Inventory > 0,
	}, nil
}

// hot 同一二级分类内的其他商品，按 typ 排序。
func (s *Service) hot(spu entity.Spu, typ, limit int) []Item {
	if limit <= 0 {
		limit = 3
	}
	peers := s.peers(spu, 100)
	sort.SliceStable(peers, func(i, j int) bool {
		if typ == 2 {
			return peers[i].OrderNum > peers[j].OrderNum
		}
		return peers[i].OrderNum > peers[j].OrderNum
	})
	if len(peers) > limit {
		peers = peers[:limit]
	}
	return peers
}

// peers 同分类的其他商品卡片。
func (s *Service) peers(spu entity.Spu, limit int) []Item {
	var out []Item
	for _, p := range s.goods.ByCategory(spu.CategoryId) {
		if p.Id == spu.Id {
			continue
		}
		out = append(out, s.item(p))
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

func (s *Service) item(spu entity.Spu) Item {
	cover := ""
	if set, ok := s.goods.ImageSet(spu.ImageSet); ok {
		cover = set.Cover
	}
	return Item{Id: spu.Id, Name: spu.Name, Desc: spu.Desc, Price: spu.Price, Picture: cover, OrderNum: spu.SalesCount}
}

func (s *Service) brand(id string) Brand {
	for _, b := range s.home.Brands() {
		if b.Id == id {
			return Brand{Id: b.Id, Name: b.Name, NameEn: b.NameEn, Logo: b.Logo}
		}
	}
	brands := s.home.Brands()
	if len(brands) > 0 {
		b := brands[0]
		return Brand{Id: b.Id, Name: b.Name, NameEn: b.NameEn, Logo: b.Logo}
	}
	return Brand{}
}
