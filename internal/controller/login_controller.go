package controller

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/request"
	"vue-rabbit-server/internal/service/login"
	"vue-rabbit-server/internal/vo"
	"vue-rabbit-server/internal/vo/result"
)

// LoginController 登录相关接口。
type LoginController struct {
	svc *login.Service
}

func NewLoginController(svc *login.Service) *LoginController {
	return &LoginController{svc: svc}
}

func (h *LoginController) Register(g *gin.RouterGroup) {
	g.POST("/login", h.byPassword)
	g.GET("/login/code", h.sendCode)
	g.POST("/login/code", h.byCode)
}

// @Summary      账号密码登录
// @Tags         登录
// @Accept       json
// @Produce      json
// @Param        body  body  request.LoginRequest  true  "账号密码"
// @Success      200  {object}  result.Body{result=vo.LoginVO}
// @Router       /login [post]
func (h *LoginController) byPassword(c *gin.Context) {
	var req request.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	u, err := h.svc.ByPassword(req.Account, req.Password)
	if err != nil {
		status := http.StatusBadRequest
		code := "17001"
		if errors.Is(err, login.ErrPassword) {
			code = "17002"
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error(), "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result.OK(toLoginVO(u)))
}

// @Summary      发送短信验证码
// @Tags         登录
// @Produce      json
// @Param        mobile  query  string  true  "手机号"
// @Success      200  {object}  result.Body
// @Router       /login/code [get]
func (h *LoginController) sendCode(c *gin.Context) {
	var q request.CodeSendQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "手机号不能为空", nil))
		return
	}
	h.svc.SendCode(q.Mobile)
	c.JSON(http.StatusOK, result.OK(nil))
}

// @Summary      验证码登录
// @Tags         登录
// @Accept       json
// @Produce      json
// @Param        body  body  request.CodeLoginRequest  true  "手机号与验证码"
// @Success      200  {object}  result.Body{result=vo.LoginVO}
// @Router       /login/code [post]
func (h *LoginController) byCode(c *gin.Context) {
	var req request.CodeLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	u, err := h.svc.ByCode(req.Mobile, req.Code)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "17003", "message": err.Error(), "msg": err.Error()})
		return
	}
	c.JSON(http.StatusOK, result.OK(toLoginVO(u)))
}

func toLoginVO(u login.User) vo.LoginVO {
	return vo.LoginVO{
		Id: u.Id, Account: u.Account, Mobile: u.Mobile, Token: u.Token, Avatar: u.Avatar,
		Nickname: u.Nickname, Gender: u.Gender, Birthday: u.Birthday,
		CityCode: u.CityCode, ProvinceCode: u.ProvinceCode, Profession: u.Profession,
	}
}
