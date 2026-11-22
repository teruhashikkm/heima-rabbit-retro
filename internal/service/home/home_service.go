package home

import (
	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/dao/entity"
)

// Service 首页聚合：分类导航、轮播、新品、人气、品牌、楼层。
type Service struct {
	category *dao.CategoryDao
	goods    *dao.GoodsDao
	home     *dao.HomeDao
}

func New(category *dao.CategoryDao, goods *dao.GoodsDao, home *dao.HomeDao) *Service {
	return &Service{category: category, goods: goods, home: home}
}

// CategoryHead 一级分类挂二级列表，并给每个一级分类配 4 个推荐商品。
func (s *Service) CategoryHead() []CategoryHead {
	tops := s.category.Top()
	out := make([]CategoryHead, 0, len(tops))
	for _, t := range tops {
		node := CategoryHead{Id: t.Id, Name: t.Name, Picture: t.Picture}
		for _, child := range s.category.Children(t.Id) {
			node.Children = append(node.Children, CategoryChild{Id: child.Id, Name: child.Name, Picture: child.Picture})
		}
		for _, child := range node.Children { // 弹层推荐：该分类下前 4 个商品
			for _, spu := range s.goods.ByCategory(child.Id) {
				if len(node.Goods) >= 4 {
					break
				}
				node.Goods = append(node.Goods, s.toItem(spu))
			}
		}
		out = append(out, node)
	}
	return out
}

// Banners 轮播图。distributionSite=2 是分类页广告位，前端不带分类 id，
// 由 controller 从 Referer 里取，这里按一级分类错开起始图，
// 否则三个一级分类页的轮播永远长得一样。
func (s *Service) Banners(site, categoryId string) []Banner {
	all := s.home.Banners()
	if len(all) == 0 {
		return nil
	}
	offset := 0
	if site == "2" && categoryId != "" {
		topId := categoryId
		if cat, ok := s.category.ById(topId); ok && cat.Layer == 2 {
			topId = cat.ParentId
		}
		tops := s.category.Top()
		for i, t := range tops {
			if t.Id == topId {
				if step := len(all) / len(tops); step > 0 {
					offset = i * step
				}
				break
			}
		}
	}
	out := make([]Banner, 0, len(all))
	for i := range all {
		b := all[(i+offset)%len(all)]
		out = append(out, Banner{Id: b.Id, ImgUrl: b.ImgUrl, HrefUrl: b.HrefUrl, Type: b.Type})
	}
	return out
}

// NewGoods 新鲜好物。
func (s *Service) NewGoods(limit int) []GoodsItem {
	return s.items(s.home.NewGoods(), limit)
}

// Hot 人气推荐。
func (s *Service) Hot() []HotItem {
	all := s.home.HotItems()
	out := make([]HotItem, 0, len(all))
	for _, h := range all {
		out = append(out, HotItem{Id: h.Id, Picture: h.Picture, Title: h.Title, Alt: h.Alt})
	}
	return out
}

// Brands 热门品牌。
func (s *Service) Brands(limit int) []Brand {
	all := s.home.Brands()
	if limit > 0 && limit < len(all) {
		all = all[:limit]
	}
	out := make([]Brand, 0, len(all))
	for _, b := range all {
		out = append(out, Brand{Id: b.Id, Name: b.Name, NameEn: b.NameEn, Logo: b.Logo, Desc: b.Desc, Place: b.Place})
	}
	return out
}

// Panels 首页楼层。
func (s *Service) Panels() []Panel {
	all := s.home.Panels()
	out := make([]Panel, 0, len(all))
	for _, p := range all {
		pv := Panel{Id: p.Id, Name: p.Name, Picture: p.Picture, SaleInfo: p.SaleInfo}
		pv.Goods = s.items(p.Goods, 0)
		out = append(out, pv)
	}
	return out
}

func (s *Service) items(src []entity.GoodsItem, limit int) []GoodsItem {
	if limit > 0 && limit < len(src) {
		src = src[:limit]
	}
	out := make([]GoodsItem, 0, len(src))
	for _, g := range src {
		out = append(out, GoodsItem{
			Id: g.Id, Name: g.Name, Desc: g.Desc, Price: g.Price,
			Picture: g.Picture, OrderNum: g.OrderNum,
		})
	}
	return out
}

// toItem 商品转列表卡片，封面由图片集给出。
func (s *Service) toItem(spu entity.Spu) GoodsItem {
	cover := ""
	if set, ok := s.goods.ImageSet(spu.ImageSet); ok {
		cover = set.Cover
	}
	return GoodsItem{
		Id: spu.Id, Name: spu.Name, Desc: spu.Desc, Price: spu.Price,
		Picture: cover, OrderNum: spu.SalesCount,
	}
}
