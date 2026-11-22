package dao

import (
	"fmt"
	"sync"
	"time"

	"vue-rabbit-server/internal/dao/entity"
	"vue-rabbit-server/internal/fakedb"
)

// AddressDao 收货地址表。
type AddressDao struct {
	mu   sync.Mutex
	list []entity.Address
	seq  int
}

func NewAddressDao() *AddressDao {
	items := append([]entity.Address(nil), fakedb.Addresses...)
	return &AddressDao{list: items, seq: len(items)}
}

func (d *AddressDao) List(userId string) []entity.Address {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []entity.Address
	for _, a := range d.list {
		if a.UserId == userId {
			out = append(out, a)
		}
	}
	return out
}

func (d *AddressDao) ById(userId, id string) (entity.Address, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, a := range d.list {
		if a.Id == id && a.UserId == userId {
			return a, true
		}
	}
	return entity.Address{}, false
}

func (d *AddressDao) Add(a entity.Address) entity.Address {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.seq++
	a.Id = fmt.Sprintf("A%d%04d", time.Now().Unix()%100000, d.seq)
	if a.IsDefault == 0 {
		for i := range d.list {
			if d.list[i].UserId == a.UserId {
				d.list[i].IsDefault = 1
			}
		}
	}
	d.list = append(d.list, a)
	d.ensureDefaultLocked(a.UserId, a.Id)
	return d.byIdLocked(a.Id)
}

func (d *AddressDao) Update(userId, id string, a entity.Address) (entity.Address, bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	for i := range d.list {
		if d.list[i].Id != id || d.list[i].UserId != userId {
			continue
		}
		a.Id, a.UserId = id, userId
		d.list[i] = a
		if a.IsDefault == 0 {
			for j := range d.list {
				if j != i && d.list[j].UserId == userId {
					d.list[j].IsDefault = 1
				}
			}
		}
		d.ensureDefaultLocked(userId, id)
		return d.list[i], true
	}
	return entity.Address{}, false
}

func (d *AddressDao) Delete(userId, id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	kept := make([]entity.Address, 0, len(d.list))
	found := false
	for _, a := range d.list {
		if a.Id == id && a.UserId == userId {
			found = true
			continue
		}
		kept = append(kept, a)
	}
	d.list = kept
	if found {
		d.ensureDefaultLocked(userId, "")
	}
	return found
}

func (d *AddressDao) byIdLocked(id string) entity.Address {
	for _, a := range d.list {
		if a.Id == id {
			return a
		}
	}
	return entity.Address{}
}

// ensureDefaultLocked 保证每个用户至少留一个默认地址（isDefault=0）。
// 前端结算页是用 isDefault===0 找默认地址的，一个都没有时它拿到 undefined，
// 后面 curAddress.id 直接报错，整页白掉。
func (d *AddressDao) ensureDefaultLocked(userId, preferId string) {
	for _, a := range d.list {
		if a.UserId == userId && a.IsDefault == 0 {
			return
		}
	}
	for i := range d.list {
		if d.list[i].UserId == userId && d.list[i].Id == preferId {
			d.list[i].IsDefault = 0
			return
		}
	}
	for i := range d.list {
		if d.list[i].UserId == userId {
			d.list[i].IsDefault = 0
			return
		}
	}
}
