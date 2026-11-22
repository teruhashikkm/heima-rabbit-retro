package dao

import (
	"fmt"
	"sync"
	"time"

	"vue-rabbit-server/internal/dao/entity"
)

// OrderDao 订单表。
type OrderDao struct {
	mu     sync.Mutex
	orders []entity.Order
	seq    int
}

func NewOrderDao() *OrderDao {
	return &OrderDao{}
}

func (d *OrderDao) nextId(prefix string) string {
	d.seq++
	return fmt.Sprintf("%s%013d", prefix, time.Now().UnixNano()/1e6%1e13+int64(d.seq))
}

func (d *OrderDao) Add(o entity.Order) entity.Order {
	d.mu.Lock()
	defer d.mu.Unlock()
	o.Id = d.nextId("2")
	d.orders = append(d.orders, o)
	return o
}

func (d *OrderDao) ById(userId, id string) (entity.Order, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, o := range d.orders {
		if o.Id == id && o.UserId == userId {
			return o, true
		}
	}
	return entity.Order{}, false
}

// List 按状态筛选并分页，orderState 为 0 表示全部。
func (d *OrderDao) List(userId string, state int, page, size int) ([]entity.Order, int) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var hit []entity.Order
	for i := len(d.orders) - 1; i >= 0; i-- { // 新订单在前
		o := d.orders[i]
		if o.UserId != userId {
			continue
		}
		if state != 0 && o.OrderState != state {
			continue
		}
		hit = append(hit, o)
	}
	total := len(hit)
	start := (page - 1) * size
	if start >= total {
		return nil, total
	}
	end := start + size
	if end > total {
		end = total
	}
	return hit[start:end], total
}

// ByAnyUser 不校验归属，仅供本地模拟收银台展示金额。
func (d *OrderDao) ByAnyUser(id string) (entity.Order, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, o := range d.orders {
		if o.Id == id {
			return o, true
		}
	}
	return entity.Order{}, false
}

// PayAnyUser 不校验归属地改状态，仅供本地模拟收银台使用。
func (d *OrderDao) PayAnyUser(id string, state int) (entity.Order, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.orders {
		if d.orders[i].Id == id {
			d.orders[i].OrderState = state
			d.orders[i].PayTime = time.Now().Format("2006-01-02 15:04:05")
			return d.orders[i], true
		}
	}
	return entity.Order{}, false
}

func (d *OrderDao) UpdateState(userId, id string, state int) (entity.Order, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.orders {
		if d.orders[i].Id == id && d.orders[i].UserId == userId {
			d.orders[i].OrderState = state
			d.orders[i].PayTime = time.Now().Format("2006-01-02 15:04:05")
			return d.orders[i], true
		}
	}
	return entity.Order{}, false
}

var _ = time.Now
