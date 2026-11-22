package dao

import (
	"sync"

	"vue-rabbit-server/internal/dao/entity"
	"vue-rabbit-server/internal/fakedb"
)

// CategoryDao 分类的"表"。
type CategoryDao struct {
	mu    sync.RWMutex
	items []entity.Category
}

func NewCategoryDao() *CategoryDao {
	// 从 fakedb 拷一份，运行期任何写入都不会污染常量
	return &CategoryDao{items: append([]entity.Category(nil), fakedb.Categories...)}
}

func (d *CategoryDao) All() []entity.Category {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return append([]entity.Category(nil), d.items...)
}

func (d *CategoryDao) ById(id string) (entity.Category, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for _, c := range d.items {
		if c.Id == id {
			return c, true
		}
	}
	return entity.Category{}, false
}

func (d *CategoryDao) Children(parentId string) []entity.Category {
	d.mu.RLock()
	defer d.mu.RUnlock()
	var out []entity.Category
	for _, c := range d.items {
		if c.ParentId == parentId {
			out = append(out, c)
		}
	}
	return out
}

func (d *CategoryDao) Top() []entity.Category {
	return d.Children("0")
}
