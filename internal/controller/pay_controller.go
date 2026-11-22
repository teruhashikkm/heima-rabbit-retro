package controller

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/service/order"
)

// cashierTemplate 收银台模板文件名，模板本体在 internal/assets/templates 下。
const cashierTemplate = "cashier.html"

// PayController 本地模拟收银台。真实项目这里应跳支付宝网关并由异步通知回写。
type PayController struct {
	order *order.Service
}

func NewPayController(o *order.Service) *PayController {
	return &PayController{order: o}
}

func (h *PayController) Register(g *gin.RouterGroup) {
	g.GET("/pay/aliPay", h.cashier)
	g.POST("/pay/aliPay/confirm", h.confirm)
}

// cashier 渲染收银台页面，点确认后 POST 回来。
func (h *PayController) cashier(c *gin.Context) {
	orderId := c.Query("orderId")
	redirect := c.Query("redirect")
	amount := "—"
	if o, ok := h.order.Cashier(orderId); ok {
		amount = fmt.Sprintf("%.2f", o.PayMoney)
	}
	c.HTML(http.StatusOK, cashierTemplate, gin.H{
		"OrderId":  orderId,
		"Redirect": redirect,
		"Amount":   amount,
	})
}

func (h *PayController) confirm(c *gin.Context) {
	orderId := c.PostForm("orderId")
	redirect := c.PostForm("redirect")
	h.order.PayByID(orderId)
	if redirect == "" {
		c.JSON(http.StatusOK, gin.H{"code": "1", "msg": "支付成功"})
		return
	}
	u, err := url.Parse(redirect)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": "10017", "message": "回调地址非法"})
		return
	}
	q := u.Query()
	q.Set("payResult", "true")
	q.Set("orderId", orderId)
	u.RawQuery = q.Encode()
	c.Redirect(http.StatusFound, u.String())
}
