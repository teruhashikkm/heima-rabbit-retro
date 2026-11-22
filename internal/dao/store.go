package dao

// Store 把所有 DAO 聚在一起，供启动时依赖注入。
type Store struct {
	Category *CategoryDao
	Goods    *GoodsDao
	Home     *HomeDao
	User     *UserDao
	Cart     *CartDao
	Order    *OrderDao
	Address  *AddressDao
}

func NewStore() *Store {
	return &Store{
		Category: NewCategoryDao(),
		Goods:    NewGoodsDao(),
		Home:     NewHomeDao(),
		User:     NewUserDao(),
		Cart:     NewCartDao(),
		Order:    NewOrderDao(),
		Address:  NewAddressDao(),
	}
}
