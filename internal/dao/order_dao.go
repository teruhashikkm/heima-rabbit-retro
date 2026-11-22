package dao

import (
	"fmt"
	"sort"
	"strconv"
	"sync"
	"time"

	"vue-rabbit-server/internal/dao/entity"
	"vue-rabbit-server/internal/fakedb"
)

// OrderDao 订单表。
type OrderDao struct {
	mu      sync.Mutex
	orders  []entity.Order
	seeded  map[string]bool // 已经拷贝过演示订单的用户
	seedSeq int
	seq     int
}

// NewOrderDao 订单表。演示订单不在这里一次性载入，而是等某个用户第一次
// 打开订单相关接口时再拷一份给他（见 seed），这样任何账号登录都能看到订单，
// 而不是只有 fakedb 里写死的那一个 userId 有数据。
func NewOrderDao() *OrderDao {
	return &OrderDao{seeded: map[string]bool{}}
}

// seed 把演示订单复制一份记到 userId 名下。调用方必须已持有 d.mu。
// 订单号形如 21795372872701，直接照搬会撞号（收银台按订单号取单），
// 所以第二份起在末尾追加序号，第一份保持原号方便对照文档。
func (d *OrderDao) seed(userId string) {
	if d.seeded[userId] {
		return
	}
	d.seeded[userId] = true
	d.seedSeq++
	suffix := ""
	if d.seedSeq > 1 {
		suffix = strconv.Itoa(d.seedSeq)
	}
	deadline := time.Now().Add(30 * time.Minute).Format("2006-01-02 15:04:05")
	for _, o := range fakedb.Orders {
		o.UserId = userId
		o.Id += suffix
		// 待付款单的截止时间按当前时间往后推，免得写死的日期过一天就变成负数倒计时。
		if o.OrderState == 1 && o.PayLatestTime == "" {
			o.PayLatestTime = deadline
		}
		d.orders = append(d.orders, o)
	}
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
	d.seed(userId)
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
	d.seed(userId)
	var hit []entity.Order
	for _, o := range d.orders {
		if o.UserId != userId {
			continue
		}
		if state != 0 && o.OrderState != state {
			continue
		}
		hit = append(hit, o)
	}
	// 按创建时间倒序，新订单在前。种子订单是写死在文件里的，
	// 不能依赖插入顺序，否则「全部订单」第一条会是半年前那张已取消的单。
	sort.SliceStable(hit, func(i, j int) bool { return hit[i].CreateTime > hit[j].CreateTime })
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
