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
	return a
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
		return a, true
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
	return found
}
