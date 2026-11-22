package fakedb

import "vue-rabbit-server/internal/dao/entity"

// Banners 首页轮播（5 条，真实图片已本地化）。
var Banners = []entity.Banner{
	{Id: "20", ImgUrl: "/images/banner/b1.jpg", HrefUrl: "/category/1005000", Type: "1"},
	{Id: "17", ImgUrl: "/images/banner/b2.jpg", HrefUrl: "/category/1019000", Type: "1"},
	{Id: "16", ImgUrl: "/images/banner/b3.jpg", HrefUrl: "/category/1005000", Type: "1"},
	{Id: "18", ImgUrl: "/images/banner/b4.jpg", HrefUrl: "/category/1013001", Type: "1"},
	{Id: "19", ImgUrl: "/images/banner/b5.jpg", HrefUrl: "/category/1013001", Type: "1"},
}
