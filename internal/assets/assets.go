package assets

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
)

// ImagesDir 图片资源目录。图片不打进二进制也不进 git，由 scripts/fetchassets 按清单下载。
const ImagesDir = "internal/assets/images"

// templates 服务端渲染的 HTML 模板（如模拟收银台），打进二进制。
//
//go:embed templates
var templates embed.FS

// TemplateFS 返回以 templates 为根的只读文件系统，供 HTML 渲染使用。
func TemplateFS() fs.FS {
	s, err := fs.Sub(templates, "templates")
	if err != nil {
		panic(err)
	}
	return s
}

// VerifyImages 启动前检查图片是否已经下载，目录不存在或为空直接报错。
func VerifyImages() error {
	entries, err := os.ReadDir(ImagesDir)
	if err != nil || len(entries) == 0 {
		return fmt.Errorf("图片资源缺失（%s），请先执行: go run ./scripts/fetchassets", ImagesDir)
	}
	return nil
}
