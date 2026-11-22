package dao

import (
	"sync"

	"vue-rabbit-server/internal/dao/entity"
	"vue-rabbit-server/internal/fakedb"
)

// UserDao 用户表 + 登录态（token → userId）+ 短信验证码状态。
type UserDao struct {
	mu     sync.RWMutex
	users  []entity.User
	tokens map[string]string
	codes  map[string]string
}

func NewUserDao() *UserDao {
	return &UserDao{
		users:  append([]entity.User(nil), fakedb.Users...),
		tokens: map[string]string{},
		codes:  map[string]string{},
	}
}

func (d *UserDao) ByAccount(account string) (entity.User, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for _, u := range d.users {
		if u.Account == account || u.Mobile == account {
			return u, true
		}
	}
	return entity.User{}, false
}

func (d *UserDao) ByMobile(mobile string) (entity.User, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for _, u := range d.users {
		if u.Mobile == mobile {
			return u, true
		}
	}
	return entity.User{}, false
}

func (d *UserDao) ById(id string) (entity.User, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	for _, u := range d.users {
		if u.Id == id {
			return u, true
		}
	}
	return entity.User{}, false
}

// Add 手机验证码登录时自动注册。
func (d *UserDao) Add(u entity.User) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.users = append(d.users, u)
}

func (d *UserDao) SaveToken(token, userId string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.tokens[token] = userId
}

func (d *UserDao) UserIdByToken(token string) (string, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	id, ok := d.tokens[token]
	return id, ok
}

// SendCode 记录"该手机号已发过验证码"，验证码固定 123456。
func (d *UserDao) SendCode(mobile, code string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.codes[mobile] = code
}

// VerifyCode 校验一次即失效。
func (d *UserDao) VerifyCode(mobile, code string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	want, ok := d.codes[mobile]
	if !ok || want != code {
		return false
	}
	delete(d.codes, mobile)
	return true
}
