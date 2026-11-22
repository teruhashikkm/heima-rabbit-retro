package login

import (
	"errors"
	"fmt"

	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/dao/entity"
	"vue-rabbit-server/internal/pkg/jwt"
)

// 登录相关错误，controller 据此给出业务码。
var (
	ErrUserNotExist = errors.New("用户不存在")
	ErrPassword     = errors.New("密码错误")
	ErrCode         = errors.New("验证码错误")
)

// 演示用固定验证码。
const demoCode = "123456"

// Service 登录：账号密码、短信验证码。
type Service struct {
	user *dao.UserDao
}

func New(user *dao.UserDao) *Service {
	return &Service{user: user}
}

// ByPassword 账号或手机号 + 密码登录。
func (s *Service) ByPassword(account, password string) (User, error) {
	u, ok := s.user.ByAccount(account)
	if !ok {
		return User{}, ErrUserNotExist
	}
	if u.Password != password {
		return User{}, ErrPassword
	}
	return s.issue(u)
}

// SendCode 生成验证码状态，不真的发短信。
func (s *Service) SendCode(mobile string) {
	s.user.SendCode(mobile, demoCode)
}

// ByCode 验证码登录，手机号不存在时自动注册。
func (s *Service) ByCode(mobile, code string) (User, error) {
	if !s.user.VerifyCode(mobile, code) {
		return User{}, ErrCode
	}
	u, ok := s.user.ByMobile(mobile)
	if !ok {
		u = entity.User{
			Id:       fmt.Sprintf("U%s", mobile),
			Account:  "用户" + mobile,
			Mobile:   mobile,
			Password: demoCode,
			Avatar:   "/images/avatar.png",
		}
		s.user.Add(u)
	}
	return s.issue(u)
}

// issue 签发 token 并登记，随后清掉密码等敏感字段。
func (s *Service) issue(u entity.User) (User, error) {
	token, err := jwt.Sign(u.Id)
	if err != nil {
		return User{}, err
	}
	s.user.SaveToken(token, u.Id)
	return User{
		Id: u.Id, Account: u.Account, Mobile: u.Mobile, Token: token, Avatar: u.Avatar,
		Nickname: u.Nickname, Gender: u.Gender, Birthday: u.Birthday,
		CityCode: u.CityCode, ProvinceCode: u.ProvinceCode, Profession: u.Profession,
	}, nil
}
