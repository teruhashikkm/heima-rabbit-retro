package fakedb

import "vue-rabbit-server/internal/dao/entity"

// NewGoods 新鲜好物。
var NewGoods = []entity.GoodsItem{
	{Id: "1369155859933827074", Name: "钻石陶瓷涂层多用锅18cm 小奶锅", Desc: "安全耐用，易于清洗", Price: "128.00", Picture: "/images/set1/cover.jpg", OrderNum: 37},
	{Id: "1379052170040578049", Name: "极光限定 珠光蓝珐琅锅", Desc: "", Price: "166.00", Picture: "/images/set6/cover.jpg", OrderNum: 222},
	{Id: "102800301", Name: "全能收纳王，棉麻涤·收纳盒", Desc: "结实棉麻，大容量收纳", Price: "29.00", Picture: "/images/set5/cover.jpg", OrderNum: 185},
	{Id: "102800401", Name: "衣柜省空间神器，棉麻涤·收纳挂袋", Desc: "实用棉麻，悬挂牢固", Price: "55.55", Picture: "/images/set7/cover.jpg", OrderNum: 259},
}

// RelevantGoods 猜你喜欢。这 4 个是真实商品，图也从原站取的各自实拍主图，
// 不走 9 套公用图，否则耳机会配上猫粮图。
var RelevantGoods = []entity.GoodsItem{
	{Id: "1434006", Name: "平台智造零感蓝牙耳机", Desc: "超轻超小无感佩戴", Price: "59.00", Picture: "/images/relevant/r1.png", OrderNum: 74},
	{Id: "1649012", Name: "平台云音乐氧气有线入耳式耳机", Desc: "【11g轻盈佩戴】自然干净音质；三键线控，高清通话；简约设计，氧气美学，新增Type-C版本", Price: "99.00", Picture: "/images/relevant/r2.jpg", OrderNum: 222},
	{Id: "3806013", Name: "平台云音乐氧气立体声蓝牙头戴式触控耳机", Desc: "智能红心键，一键交互云音乐app；高通蓝牙5.0强信号，aptX无损音质体验；26小时长续航；Hi-res专业高解析认证；极简滑触设计，柔软亲肤蛋白皮耳罩，佩戴舒适", Price: "459.00", Picture: "/images/relevant/r3.png", OrderNum: 222},
	{Id: "3815023", Name: "久坐办公易肥胖，电动站立升降桌，带APP", Desc: "手机APP匹配最适高度，一键操作升降\n", Price: "999.00", Picture: "/images/relevant/r4.png", OrderNum: 185},
}

// HotItems 人气推荐（4 个入口图）。
var HotItems = []entity.HotItem{
	{Id: "1001", Picture: "/images/hots/h1.jpg", Title: "特惠推荐", Alt: "它们最实惠"},
	{Id: "1002", Picture: "/images/hots/h2.jpg", Title: "爆款推荐", Alt: "它们最受欢迎"},
	{Id: "1003", Picture: "/images/hots/h3.jpg", Title: "一站买全", Alt: "使用场景下精心优选"},
	{Id: "1004", Picture: "/images/hots/h4.jpg", Title: "领券中心", Alt: "更多超值优惠券"},
}
