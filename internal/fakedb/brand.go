package fakedb

import "vue-rabbit-server/internal/dao/entity"

// Brands 热门品牌（10 个）。
var Brands = []entity.Brand{
	{Id: "8", Name: "硕华品质", NameEn: "SH", Logo: "/images/brand/8.jpg", Desc: "good", Place: "中国江苏传智"},
	{Id: "6", Name: "CZ永在", NameEn: "yongzai", Logo: "/images/brand/6.jpg", Desc: "连接你我", Place: "中国江苏传智"},
	{Id: "1", Name: "咏汉定制", NameEn: "yh", Logo: "/images/brand/1.jpg", Desc: "优秀的品牌，优秀的传扬", Place: "中国江苏传智"},
	{Id: "2", Name: "ICCUG", NameEn: "iccu", Logo: "/images/brand/2.jpg", Desc: "知识就是力量", Place: "中国北京顺义"},
	{Id: "3", Name: "釉色美颜", NameEn: "ysmy", Logo: "/images/brand/3.jpg", Desc: "学霸的魅力", Place: "中国北京顺义"},
	{Id: "4", Name: "绿荫", NameEn: "ly", Logo: "/images/brand/4.jpg", Desc: "一寸光阴一寸金", Place: "中国北京顺义"},
	{Id: "5", Name: "永久", NameEn: "yongjiu", Logo: "/images/brand/5.jpg", Desc: "我的心，你的永", Place: "中国北京顺义"},
	{Id: "spider99999999999", Name: "传智自有品牌", NameEn: "chuanzhi", Logo: "/images/brand/spider99999999999.jpg", Desc: "小兔鲜-传智教育最棒", Place: "中国江苏传智"},
	{Id: "7", Name: "DDAO", NameEn: "DA", Logo: "/images/brand/7.jpg", Desc: "用心传承", Place: "中国江苏传智"},
	{Id: "9", Name: "黛儿", NameEn: "DR", Logo: "/images/brand/9.jpg", Desc: "优美赞", Place: "中国江苏传智"},
}
