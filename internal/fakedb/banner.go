package fakedb

import "vue-rabbit-server/internal/dao/entity"

// Banners 首页轮播。原接口给 5 条，但 b1 与 b2 是同一张净饮机广告、
// b3 与 b4 是同一张「初秋来袭」广告，只是压缩率不同，轮播起来就是重复的。
// 这里只留 3 个不同的创意。
var Banners = []entity.Banner{
	{Id: "20", ImgUrl: "/images/banner/b1.jpg", HrefUrl: "/category/1005000", Type: "1"},
	{Id: "16", ImgUrl: "/images/banner/b3.jpg", HrefUrl: "/category/1005000", Type: "1"},
	{Id: "19", ImgUrl: "/images/banner/b5.jpg", HrefUrl: "/category/1013001", Type: "1"},
}
