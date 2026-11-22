package controller

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/service/order"
)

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

// cashier 返回一个极简收银台页面，点确认后 POST 回来。
func (h *PayController) cashier(c *gin.Context) {
	orderId := c.Query("orderId")
	redirect := c.Query("redirect")
	amount := "—"
	if o, ok := h.order.Cashier(orderId); ok {
		amount = fmt.Sprintf("%.2f", o.PayMoney)
	}
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, cashierHTML(orderId, redirect, amount))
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

func cashierHTML(orderId, redirect, amount string) string {
	return `<!DOCTYPE html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>支付宝收银台（模拟）</title>
<style>
body{font-family:-apple-system,"Microsoft YaHei",sans-serif;background:#f5f5f5;margin:0;
display:flex;align-items:center;justify-content:center;height:100vh}
.card{background:#fff;padding:40px 56px;border-radius:8px;box-shadow:0 4px 24px rgba(0,0,0,.08);text-align:center}
h1{font-size:20px;margin:0 0 8px;color:#1677ff}
.tip{color:#999;font-size:13px;margin-bottom:24px}
.amount{font-size:32px;color:#333;margin-bottom:28px}
button{background:#1677ff;color:#fff;border:0;padding:12px 40px;border-radius:4px;font-size:16px;cursor:pointer}
button:hover{background:#0958d9}
.order{color:#bbb;font-size:12px;margin-top:18px}
</style></head>
<body><div class="card">
<h1>支付宝收银台（模拟）</h1>
<div class="tip">这是本地模拟支付，不会真的扣款</div>
<div class="amount">¥ ` + amount + `</div>
<form method="post" action="/api/pay/aliPay/confirm">
<input type="hidden" name="orderId" value="` + orderId + `">
<input type="hidden" name="redirect" value="` + redirect + `">
<button type="submit">确认支付</button>
</form>
<div class="order">订单号：` + orderId + `</div>
</div></body></html>`
}
