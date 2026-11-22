package assets

import (
	"embed"
	"io/fs"
)

// Files 静态资源全部打进二进制，运行时不依赖外部目录与外网。
//   - images/     商品图、分类图、轮播图等
//   - templates/  服务端渲染的 HTML 模板（如模拟收银台）
//
//go:embed images templates
var Files embed.FS

// FS 返回以 images 为根的只读文件系统，供 /images/ 路由使用。
func FS() fs.FS {
	return sub("images")
}

// TemplateFS 返回以 templates 为根的只读文件系统，供 HTML 渲染使用。
func TemplateFS() fs.FS {
	return sub("templates")
}

func sub(dir string) fs.FS {
	s, err := fs.Sub(Files, dir)
	if err != nil {
		panic(err)
	}
	return s
}
