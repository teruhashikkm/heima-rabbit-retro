package address

import (
	"errors"

	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/dao/entity"
)

// ErrNotFound 地址不存在。
var ErrNotFound = errors.New("地址不存在")

// Service 收货地址增删改查。
type Service struct {
	addr *dao.AddressDao
}

func New(addr *dao.AddressDao) *Service {
	return &Service{addr: addr}
}

// Address 地址实体视图。
type Address struct {
	Id           string
	Receiver     string
	Contact      string
	ProvinceCode string
	CityCode     string
	CountyCode   string
	Address      string
	IsDefault    int
	FullLocation string
	PostalCode   string
	AddressTags  string
}

func (s *Service) List(userId string) []Address {
	out := make([]Address, 0)
	for _, a := range s.addr.List(userId) {
		out = append(out, toAddress(a))
	}
	return out
}

func (s *Service) Add(userId string, a Address) Address {
	return toAddress(s.addr.Add(toEntity(userId, a)))
}

func (s *Service) Update(userId, id string, a Address) (Address, error) {
	updated, ok := s.addr.Update(userId, id, toEntity(userId, a))
	if !ok {
		return Address{}, ErrNotFound
	}
	return toAddress(updated), nil
}

func (s *Service) Delete(userId, id string) bool {
	return s.addr.Delete(userId, id)
}

func toEntity(userId string, a Address) entity.Address {
	return entity.Address{
		UserId: userId, Receiver: a.Receiver, Contact: a.Contact,
		ProvinceCode: a.ProvinceCode, CityCode: a.CityCode, CountyCode: a.CountyCode,
		Address: a.Address, IsDefault: a.IsDefault, FullLocation: a.FullLocation,
		PostalCode: a.PostalCode, AddressTags: a.AddressTags,
	}
}

func toAddress(a entity.Address) Address {
	return Address{
		Id: a.Id, Receiver: a.Receiver, Contact: a.Contact, ProvinceCode: a.ProvinceCode,
		CityCode: a.CityCode, CountyCode: a.CountyCode, Address: a.Address,
		IsDefault: a.IsDefault, FullLocation: a.FullLocation, PostalCode: a.PostalCode,
		AddressTags: a.AddressTags,
	}
}
