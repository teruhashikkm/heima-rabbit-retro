package assets

import (
	"embed"
	"io/fs"
)

// Images 图片资源全部打进二进制，运行时不依赖外部目录与外网。
//
//go:embed images
var Images embed.FS

// FS 返回以 images 为根的只读文件系统，供 /images/ 路由使用。
func FS() fs.FS {
	sub, err := fs.Sub(Images, "images")
	if err != nil {
		panic(err)
	}
	return sub
}
