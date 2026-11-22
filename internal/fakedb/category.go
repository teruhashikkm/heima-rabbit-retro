package fakedb

import "vue-rabbit-server/internal/dao/entity"

// Categories 3 个一级 + 9 个二级。
var Categories = []entity.Category{
	{Id: "1005000", Name: "居家", ParentId: "0", Layer: 1, Picture: "/images/cat/1005000.png"},
	{Id: "1005999003", Name: "居家生活用品", ParentId: "1005000", Layer: 2, Picture: "/images/cat/1005999003.jpg"},
	{Id: "1008017", Name: "收纳", ParentId: "1005000", Layer: 2, Picture: "/images/cat/1008017.jpg"},
	{Id: "1017000", Name: "宠物食品", ParentId: "1005000", Layer: 2, Picture: "/images/cat/1017000.jpg"},
	{Id: "1005002", Name: "美食", ParentId: "0", Layer: 1, Picture: "/images/cat/1005002.png"},
	{Id: "1005012", Name: "南北干货", ParentId: "1005002", Layer: 2, Picture: "/images/cat/1005012.jpg"},
	{Id: "1036003", Name: "调味酱菜", ParentId: "1005002", Layer: 2, Picture: "/images/cat/1036003.jpg"},
	{Id: "109206007", Name: "米面粮油", ParentId: "1005002", Layer: 2, Picture: "/images/cat/109206007.jpg"},
	{Id: "1043000", Name: "数码", ParentId: "0", Layer: 1, Picture: "/images/cat/1043000.png"},
	{Id: "1008006", Name: "影音娱乐", ParentId: "1043000", Layer: 2, Picture: "/images/cat/1008006.jpg"},
	{Id: "1022000", Name: "3C数码", ParentId: "1043000", Layer: 2, Picture: "/images/cat/1022000.jpg"},
	{Id: "109243035", Name: "手机配件", ParentId: "1043000", Layer: 2, Picture: "/images/cat/109243035.jpg"},
}
