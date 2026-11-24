package category

import (
	"errors"
	"sort"

	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/dao/entity"
)

// ErrNotFound 分类不存在。
var ErrNotFound = errors.New("分类不存在")

// TreeGoodsLimit 一级分类页每个二级分类只预览 5 个商品。
// 原接口就是这么给的（2~5 个），分类页一行最多摆 5 张卡片，
// 不截的话「收纳」那种 60 个商品会把一行撑爆。
const TreeGoodsLimit = 5

// rootCategoryId 一级分类的 parentId，二级分类的 parentId 是一级分类 id。
const rootCategoryId = "0"

// Service 分类页：一级分类树、二级分类筛选、二级分类分页。
type Service struct {
	category *dao.CategoryDao
	goods    *dao.GoodsDao
}

func New(category *dao.CategoryDao, goods *dao.GoodsDao) *Service {
	return &Service{category: category, goods: goods}
}

// Tree 一级分类 + 每个二级分类下的商品。
func (s *Service) Tree(topId string) (Tree, error) {
	top, ok := s.category.ById(topId)
	if !ok {
		return Tree{}, ErrNotFound
	}
	out := Tree{Id: top.Id, Name: top.Name, Picture: top.Picture}
	for _, child := range s.category.Children(top.Id) {
		out.Children = append(out.Children, SubCategory{
			Id: child.Id, Name: child.Name, Picture: child.Picture,
			ParentId: top.Id, ParentName: top.Name,
			Goods: s.items(child.Id, "", TreeGoodsLimit),
		})
	}
	return out, nil
}

// SubFilter 二级分类的面包屑与商品列表。
//
// 只认二级分类 id：传一级分类 id 时按「二级分类里没有这个 id」处理，
// 与原接口一致地返回参数错误（HTTP 400 + 业务码 10017）。
// 原接口不会降级成「整个一级分类下所有商品」，那样面包屑的 parentId
// 会指回它自己，前端 SubCategory 页也拿不到可用的筛选条件。
func (s *Service) SubFilter(subId string) (SubCategory, error) {
	sub, ok := s.category.ById(subId)
	if !ok || sub.ParentId == rootCategoryId {
		return SubCategory{}, ErrNotFound
	}
	parent, _ := s.category.ById(sub.ParentId)
	return SubCategory{
		Id: sub.Id, Name: sub.Name, Picture: sub.Picture,
		ParentId: sub.ParentId, ParentName: parent.Name,
		Goods: s.items(sub.Id, "", 0),
	}, nil
}

// Page 二级分类商品分页，sortField 支持 publishTime / orderNum / evaluateNum。
func (s *Service) Page(catId string, page, size int, sortField string) (Page, error) {
	if _, ok := s.category.ById(catId); !ok {
		return Page{}, ErrNotFound
	}
	all := s.items(catId, sortField, 0)
	total := len(all)
	pages := 0
	if size > 0 {
		pages = (total + size - 1) / size
	}
	start := (page - 1) * size
	if start > total {
		start = total
	}
	end := start + size
	if end > total {
		end = total
	}
	return Page{Counts: total, PageSize: size, Pages: pages, Page: page, Items: all[start:end]}, nil
}

// items 取某二级分类下的商品并排序。
func (s *Service) items(catId, sortField string, limit int) []GoodsItem {
	spus := s.goods.ByCategory(catId)
	switch sortField {
	case "orderNum":
		sort.SliceStable(spus, func(i, j int) bool { return spus[i].SalesCount > spus[j].SalesCount })
	case "evaluateNum":
		sort.SliceStable(spus, func(i, j int) bool { return spus[i].CommentCount > spus[j].CommentCount })
	default: // publishTime：没有上架时间字段，用 id 倒序近似
		sort.SliceStable(spus, func(i, j int) bool { return spus[i].Id > spus[j].Id })
	}
	if limit > 0 && limit < len(spus) {
		spus = spus[:limit]
	}
	out := make([]GoodsItem, 0, len(spus))
	for _, spu := range spus {
		out = append(out, GoodsItem{
			Id: spu.Id, Name: spu.Name, Desc: spu.Desc, Price: spu.Price,
			Picture: s.cover(spu), OrderNum: spu.SalesCount,
		})
	}
	return out
}

func (s *Service) cover(spu entity.Spu) string {
	if set, ok := s.goods.ImageSet(spu.ImageSet); ok {
		return set.Cover
	}
	return ""
}
