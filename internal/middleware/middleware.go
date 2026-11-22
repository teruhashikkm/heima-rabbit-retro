package middleware

import (
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/pkg/jwt"
	"vue-rabbit-server/internal/pkg/resp"
)

// UserId 取当前登录用户 id。
func UserId(c *gin.Context) string {
	return c.GetString("userId")
}

// AccessLog 访问日志，只记 /api。
func AccessLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		if strings.HasPrefix(c.Request.URL.Path, "/api/") {
			log.Printf("%s %s %d %s", c.Request.Method, c.Request.URL.RequestURI(), c.Writer.Status(), time.Since(start).Round(time.Millisecond))
		}
	}
}

// CORS 跨域，开发态前端跑在 5173 时需要。
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		h.Set("Access-Control-Allow-Headers", "Content-Type,Authorization")
		h.Set("Access-Control-Max-Age", "86400")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// Auth 拦截器，校验 Bearer token 并把 userId 放进上下文。
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := c.GetHeader("Authorization")
		token := strings.TrimSpace(strings.TrimPrefix(raw, "Bearer"))
		if token == "" {
			resp.Abort(c, http.StatusUnauthorized, resp.CodeNoLogin, "token校验失败")
			return
		}
		sub, err := jwt.Parse(token)
		if err != nil || sub == "" {
			resp.Abort(c, http.StatusUnauthorized, resp.CodeNoLogin, "token校验失败")
			return
		}
		c.Set("userId", sub)
		c.Next()
	}
}
