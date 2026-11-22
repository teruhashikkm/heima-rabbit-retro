package request

// AddressRequest 新增/修改收货地址。
type AddressRequest struct {
	Receiver     string `json:"receiver" binding:"required"`
	Contact      string `json:"contact" binding:"required"`
	ProvinceCode string `json:"provinceCode"`
	CityCode     string `json:"cityCode"`
	CountyCode   string `json:"countyCode"`
	Address      string `json:"address"`
	PostalCode   string `json:"postalCode"`
	AddressTags  string `json:"addressTags"`
	IsDefault    int    `json:"isDefault"`
	FullLocation string `json:"fullLocation"`
}
