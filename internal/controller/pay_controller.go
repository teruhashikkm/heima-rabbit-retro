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
// @Summary      收银台页面
// @Description  返回 HTML 页面，不是 JSON
// @Tags         支付
// @Produce      html
// @Param        orderId   query  string  true  "订单 id"
// @Param        redirect  query  string  false  "支付完成后跳转地址"
// @Success      200  {string}  string
// @Router       /pay/aliPay [get]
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

// @Summary      支付确认
// @Description  有 redirect 时 302 跳转，否则返回 JSON
// @Tags         支付
// @Accept       x-www-form-urlencoded
// @Produce      json
// @Param        orderId   formData  string  true  "订单 id"
// @Param        redirect  formData  string  false  "回调地址"
// @Success      200  {object}  map[string]string
// @Router       /pay/aliPay/confirm [post]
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
