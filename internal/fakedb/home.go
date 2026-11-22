package fakedb

import "vue-rabbit-server/internal/dao/entity"

// HomePanels 首页楼层（4 个，每层 8 个商品）。
var HomePanels = []entity.HomePanel{
	{
		Id: "1005000", Name: "居家馆", Picture: "/images/panel/p1.jpg", SaleInfo: "品质生活",
		Goods: []entity.GoodsItem{
			{Id: "1369155859933827074", Name: "钻石陶瓷涂层多用锅18cm 小奶锅", Desc: "安全耐用，易于清洗", Price: "128.00", Picture: "/images/set1/cover.jpg", OrderNum: 37},
			{Id: "1379052170040578049", Name: "极光限定 珠光蓝珐琅锅", Desc: "", Price: "166.00", Picture: "/images/set6/cover.jpg", OrderNum: 222},
			{Id: "102800301", Name: "全能收纳王，棉麻涤·收纳盒", Desc: "结实棉麻，大容量收纳", Price: "29.00", Picture: "/images/set5/cover.jpg", OrderNum: 185},
			{Id: "102800401", Name: "衣柜省空间神器，棉麻涤·收纳挂袋", Desc: "实用棉麻，悬挂牢固", Price: "55.55", Picture: "/images/set7/cover.jpg", OrderNum: 259},
			{Id: "107501101", Name: "拉开抽屉不凌乱，磨砂抽屉整理盒套装", Desc: "灵活组合，多场景适用", Price: "51.45", Picture: "/images/set7/cover.jpg", OrderNum: 259},
			{Id: "110800801", Name: "爆款明星好物，抽屉式透明储物柜", Desc: "抽屉随意拉，东西随意拿，7款尺寸，随意叠加搭配", Price: "140.61", Picture: "/images/set9/cover.jpg", OrderNum: 333},
			{Id: "113102501", Name: "开发员自留款，带滚轮双层脏衣篓", Desc: "滚轮设计，双层收纳", Price: "141.25", Picture: "/images/set9/cover.jpg", OrderNum: 333},
			{Id: "118301001", Name: "给衣柜减减肥，真空防潮压缩袋", Desc: "手动压缩，节省空间", Price: "92.43", Picture: "/images/set5/cover.jpg", OrderNum: 185},
		},
	},
	{
		Id: "1005002", Name: "美食馆", Picture: "/images/panel/p2.jpg", SaleInfo: "三餐四季",
		Goods: []entity.GoodsItem{
			{Id: "1188005", Name: "莆田桂圆肉368克", Desc: "香甜滑软，弹嫩甘糯", Price: "52.00", Picture: "/images/set9/cover.jpg", OrderNum: 333},
			{Id: "1188006", Name: "原产兰州，气清味美，甜百合干168克", Desc: "干嚼清甜，一煮即糯", Price: "42.80", Picture: "/images/set5/cover.jpg", OrderNum: 185},
			{Id: "1188007", Name: "若羌红枣脆片138克", Desc: "片片枣干，口口甘香", Price: "18.00", Picture: "/images/set7/cover.jpg", OrderNum: 259},
			{Id: "1189003", Name: "古田糯耳150克", Desc: "加热易糯，一煮即稠", Price: "26.00", Picture: "/images/set2/cover.jpg", OrderNum: 74},
			{Id: "1189004", Name: "竹荪25克", Desc: "菌中皇后，汤品添鲜", Price: "28.00", Picture: "/images/set6/cover.jpg", OrderNum: 222},
			{Id: "1189005", Name: "楼兰灰枣328克", Desc: "肉实质脆，枣香浓郁", Price: "26.00", Picture: "/images/set1/cover.jpg", OrderNum: 37},
			{Id: "1189006", Name: "产自核心产区宁夏中宁，枸杞258克", Desc: "粒大色红，甘醇甜糯", Price: "36.00", Picture: "/images/set3/cover.jpg", OrderNum: 111},
			{Id: "1189007", Name: "无芯软糯的萌妹子，建宁莲子228克", Desc: "建莲佳品，稍炖即糯", Price: "45.00", Picture: "/images/set7/cover.jpg", OrderNum: 259},
		},
	},
	{
		Id: "1043000", Name: "数码馆", Picture: "/images/panel/p3.jpg", SaleInfo: "科技好物",
		Goods: []entity.GoodsItem{
			{Id: "1434006", Name: "平台智造零感蓝牙耳机", Desc: "超轻超小无感佩戴", Price: "59.00", Picture: "/images/set2/cover.jpg", OrderNum: 74},
			{Id: "1649012", Name: "平台云音乐氧气有线入耳式耳机", Desc: "【11g轻盈佩戴】自然干净音质；三键线控，高清通话；简约设计，氧气美学，新增Type-C版本", Price: "99.00", Picture: "/images/set6/cover.jpg", OrderNum: 222},
			{Id: "3806013", Name: "平台云音乐氧气立体声蓝牙头戴式触控耳机", Desc: "智能红心键，一键交互云音乐app；高通蓝牙5.0强信号，aptX无损音质体验；26小时长续航；Hi-res专业高解析认证；极简滑触设计，柔软亲肤蛋白皮耳罩，佩戴舒适", Price: "459.00", Picture: "/images/set6/cover.jpg", OrderNum: 222},
			{Id: "3815023", Name: "久坐办公易肥胖，电动站立升降桌，带APP", Desc: "手机APP匹配最适高度，一键操作升降\n", Price: "999.00", Picture: "/images/set5/cover.jpg", OrderNum: 185},
			{Id: "3842020", Name: "平台云音乐真无线蓝牙耳机Lite版", Desc: "蓝牙5.0低功耗20小时续航；三频均衡，干净音质；IPX5防水设计，纳米涂层；陶瓷天线，信号更强大", Price: "159.00", Picture: "/images/set5/cover.jpg", OrderNum: 185},
			{Id: "3989748", Name: "善谋者得天下，三国杀桌游", Desc: "宅家娱乐神器，竞技社交合一", Price: "128.00", Picture: "/images/set4/cover.jpg", OrderNum: 148},
			{Id: "3990582", Name: "airline真无线耳机，空气感佩戴，全新升级", Desc: "音乐工匠打造，高保真音质", Price: "189.00", Picture: "/images/set7/cover.jpg", OrderNum: 259},
			{Id: "3990740", Name: "发现隐藏角落的摄像头，多功能红外探测仪", Desc: "红外探测声光报警小巧便携", Price: "99.00", Picture: "/images/set7/cover.jpg", OrderNum: 259},
		},
	},
	{
		Id: "1005000", Name: "精选馆", Picture: "/images/panel/p4.jpg", SaleInfo: "每日优选",
		Goods: []entity.GoodsItem{
			{Id: "1369155859933827074", Name: "钻石陶瓷涂层多用锅18cm 小奶锅", Desc: "安全耐用，易于清洗", Price: "128.00", Picture: "/images/set1/cover.jpg", OrderNum: 37},
			{Id: "1379052170040578049", Name: "极光限定 珠光蓝珐琅锅", Desc: "", Price: "166.00", Picture: "/images/set6/cover.jpg", OrderNum: 222},
			{Id: "102800301", Name: "全能收纳王，棉麻涤·收纳盒", Desc: "结实棉麻，大容量收纳", Price: "29.00", Picture: "/images/set5/cover.jpg", OrderNum: 185},
			{Id: "102800401", Name: "衣柜省空间神器，棉麻涤·收纳挂袋", Desc: "实用棉麻，悬挂牢固", Price: "55.55", Picture: "/images/set7/cover.jpg", OrderNum: 259},
			{Id: "107501101", Name: "拉开抽屉不凌乱，磨砂抽屉整理盒套装", Desc: "灵活组合，多场景适用", Price: "51.45", Picture: "/images/set7/cover.jpg", OrderNum: 259},
			{Id: "110800801", Name: "爆款明星好物，抽屉式透明储物柜", Desc: "抽屉随意拉，东西随意拿，7款尺寸，随意叠加搭配", Price: "140.61", Picture: "/images/set9/cover.jpg", OrderNum: 333},
			{Id: "113102501", Name: "开发员自留款，带滚轮双层脏衣篓", Desc: "滚轮设计，双层收纳", Price: "141.25", Picture: "/images/set9/cover.jpg", OrderNum: 333},
			{Id: "118301001", Name: "给衣柜减减肥，真空防潮压缩袋", Desc: "手动压缩，节省空间", Price: "92.43", Picture: "/images/set5/cover.jpg", OrderNum: 185},
		},
	},
}
