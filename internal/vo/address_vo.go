package vo

// AddressVO 收货地址。
type AddressVO struct {
	Id           string `json:"id"`
	Receiver     string `json:"receiver"`
	Contact      string `json:"contact"`
	ProvinceCode string `json:"provinceCode"`
	CityCode     string `json:"cityCode"`
	CountyCode   string `json:"countyCode"`
	Address      string `json:"address"`
	IsDefault    int    `json:"isDefault"`
	FullLocation string `json:"fullLocation"`
	PostalCode   string `json:"postalCode"`
	AddressTags  string `json:"addressTags"`
}
