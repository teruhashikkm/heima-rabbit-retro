package router

import (
	"html/template"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/assets"
	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/middleware"
	"vue-rabbit-server/internal/pkg/resp"
)

// Deps 路由依赖。
type Deps struct {
	WebDir string
	Store  *dao.Store
}

// New 组装路由：/api 走业务，其余走前端产物 + SPA fallback。
func New(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.AccessLog(), middleware.CORS())

	// 服务端渲染用的 HTML 模板（模拟收银台等），同样打进二进制
	r.SetHTMLTemplate(template.Must(template.New("").ParseFS(assets.TemplateFS(), "*.html")))

	// 图片走本地磁盘目录，由 scripts/fetchassets 下载到 assets.ImagesDir
	images := http.StripPrefix("/images/", http.FileServer(http.Dir(assets.ImagesDir)))
	r.GET("/images/*filepath", gin.WrapH(images))

	api := r.Group("/api")
	api.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"code": "1", "msg": "ok"})
	})
	registerRoutes(api, d)

	r.NoRoute(spa(d.WebDir))
	return r
}

// spa 托管前端产物，未命中的路径回落到 index.html（history 路由）。
func spa(dir string) gin.HandlerFunc {
	index := filepath.Join(dir, "index.html")
	return func(c *gin.Context) {
		clean := path.Clean("/" + c.Request.URL.Path)
		full := filepath.Join(dir, filepath.FromSlash(clean))
		if st, err := os.Stat(full); err == nil && !st.IsDir() {
			c.File(full)
			return
		}
		if strings.HasPrefix(clean, "/api/") {
			resp.Fail(c, http.StatusNotFound, resp.CodeNotExist, "接口不存在")
			return
		}
		if _, err := os.Stat(index); err != nil {
			c.String(http.StatusNotFound, "前端产物不存在，请先构建 vue-rabbit 并把 dist 内容放到 web/ 目录")
			return
		}
		c.File(index)
	}
}
