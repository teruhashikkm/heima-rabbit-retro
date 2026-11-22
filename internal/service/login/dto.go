package login

// User 登录返回的用户。
type User struct {
	Id           string
	Account      string
	Mobile       string
	Token        string
	Avatar       string
	Nickname     string
	Gender       string
	Birthday     string
	CityCode     string
	ProvinceCode string
	Profession   string
}
