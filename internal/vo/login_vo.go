package vo

// LoginVO 登录成功后返回的用户信息与 token。
type LoginVO struct {
	Id           string `json:"id"`
	Account      string `json:"account"`
	Mobile       string `json:"mobile"`
	Token        string `json:"token"`
	Avatar       string `json:"avatar"`
	Nickname     string `json:"nickname"`
	Gender       string `json:"gender"`
	Birthday     string `json:"birthday"`
	CityCode     string `json:"cityCode"`
	ProvinceCode string `json:"provinceCode"`
	Profession   string `json:"profession"`
}
