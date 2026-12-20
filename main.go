// Package main 小兔鲜后端入口。go run . 即可启动，默认监听 9999。
//
// @title           小兔鲜商城 API
// @version         1.0
// @description     小兔鲜商城本地后端接口。所有响应统一包裹为 {code, msg, result}。
// @contact.name    heima-rabbit-retro
// @host            localhost:9999
// @BasePath        /api
// @schemes         http
package main

import (
	"flag"
	"log"

	"vue-rabbit-server/internal/assets"
	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/router"
)

func main() {
	addr := flag.String("addr", ":9999", "监听地址")
	webDir := flag.String("web", "./web", "前端构建产物目录")
	flag.Parse()

	// 图片不在 git 里，没下载就直接报错退出
	if err := assets.VerifyImages(); err != nil {
		log.Fatal(err)
	}

	// 内存"数据库"，启动时从 fakedb 拷入初始数据
	store := dao.NewStore()

	r := router.New(router.Deps{WebDir: *webDir, Store: store})

	log.Printf("小兔鲜服务已启动: http://localhost%s", *addr)
	if err := r.Run(*addr); err != nil {
		log.Fatal(err)
	}
}
