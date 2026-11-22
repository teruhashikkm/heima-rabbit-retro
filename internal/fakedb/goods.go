package fakedb

import "vue-rabbit-server/internal/dao/entity"

// Spus 商品。真实数据优先，不足部分由同大品类商品轮转生成变体。
var Spus = []entity.Spu{
	{
		Id: "1369155859933827074", Name: "钻石陶瓷涂层多用锅18cm 小奶锅", Desc: "安全耐用，易于清洗",
		Price: "128.00", OldPrice: "128.00", CategoryId: "1005999003", ImageSet: 1,
		Inventory: 300, SalesCount: 0, CommentCount: 0, CollectCount: 1,
		BrandId: "1",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "蓝色"}}},
			{Name: "尺寸", Values: []entity.SpecValue{{Name: "30cm"}, {Name: "20cm"}, {Name: "10cm"}}},
		},
		Skus: []entity.Sku{
			{Id: "13691558599338270741", Price: "128.00", OldPrice: "128.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "尺寸", ValueName: "20cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "13691558599338270742", Price: "128.00", OldPrice: "128.00", Inventory: 99654, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "20cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "13691558599338270743", Price: "128.00", OldPrice: "128.00", Inventory: 99706, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "尺寸", ValueName: "10cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "13691558599338270744", Price: "128.00", OldPrice: "128.00", Inventory: 99926, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "10cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "13691558599338270745", Price: "128.00", OldPrice: "128.00", Inventory: 99797, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "尺寸", ValueName: "30cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "13691558599338270746", Price: "128.00", OldPrice: "128.00", Inventory: 99843, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "30cm"}, {Name: "产地", ValueName: "中国"}}},
		},
	},
	{
		Id: "1379052170040578049", Name: "极光限定 珠光蓝珐琅锅", Desc: "",
		Price: "166.00", OldPrice: "200.00", CategoryId: "1005999003", ImageSet: 6,
		Inventory: 300, SalesCount: 0, CommentCount: 4, CollectCount: 2,
		BrandId: "1",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "蓝色"}}},
			{Name: "尺寸", Values: []entity.SpecValue{{Name: "30cm"}, {Name: "10cm"}, {Name: "20cm"}}},
		},
		Skus: []entity.Sku{
			{Id: "13790521700405780491", Price: "166.00", OldPrice: "200.00", Inventory: 999965, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "30cm"}, {Name: "产地", ValueName: "日本"}}},
			{Id: "13790521700405780492", Price: "166.00", OldPrice: "200.00", Inventory: 999993, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "10cm"}, {Name: "产地", ValueName: "日本"}}},
			{Id: "13790521700405780493", Price: "166.00", OldPrice: "200.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "20cm"}, {Name: "产地", ValueName: "日本"}}},
			{Id: "13790521700405780494", Price: "166.00", OldPrice: "200.00", Inventory: 999985, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "30cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "13790521700405780495", Price: "166.00", OldPrice: "200.00", Inventory: 999972, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "10cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "13790521700405780496", Price: "166.00", OldPrice: "200.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "20cm"}, {Name: "产地", ValueName: "中国"}}},
		},
	},
	{
		Id: "102800301", Name: "全能收纳王，棉麻涤·收纳盒", Desc: "结实棉麻，大容量收纳",
		Price: "29.00", OldPrice: "29.90", CategoryId: "1005999003", ImageSet: 5,
		Inventory: 46240835, SalesCount: 2443, CommentCount: 2, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "类型", Values: []entity.SpecValue{{Name: "无盖（29*29*19cm）"}, {Name: "带盖（39*27*25.7cm）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1028003011", Price: "29.00", OldPrice: "29.90", Inventory: 109, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "带盖（39*27*25.7cm）"}}},
			{Id: "1028003012", Price: "29.00", OldPrice: "29.90", Inventory: 4016, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "无盖（29*29*19cm）"}}},
		},
	},
	{
		Id: "102800401", Name: "衣柜省空间神器，棉麻涤·收纳挂袋", Desc: "实用棉麻，悬挂牢固",
		Price: "55.55", OldPrice: "55.00", CategoryId: "1005999003", ImageSet: 7,
		Inventory: 4794169, SalesCount: 1031, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "类型", Values: []entity.SpecValue{{Name: "六层（15.5*31.5*79cm）"}, {Name: "四层（31*31.5*84cm）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1028004011", Price: "55.55", OldPrice: "55.00", Inventory: 351, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "四层（31*31.5*84cm）"}}},
			{Id: "1028004012", Price: "55.55", OldPrice: "55.00", Inventory: 263, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "六层（15.5*31.5*79cm）"}}},
		},
	},
	{
		Id: "107501101", Name: "拉开抽屉不凌乱，磨砂抽屉整理盒套装", Desc: "灵活组合，多场景适用",
		Price: "51.45", OldPrice: "49.00", CategoryId: "1005999003", ImageSet: 7,
		Inventory: 14339509, SalesCount: 632, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "数量", Values: []entity.SpecValue{{Name: "六件组合"}}},
		},
		Skus: []entity.Sku{
			{Id: "1075011011", Price: "51.45", OldPrice: "49.00", Inventory: 2055, Specs: []entity.SkuSpec{{Name: "数量", ValueName: "六件组合"}}},
		},
	},
	{
		Id: "110800801", Name: "爆款明星好物，抽屉式透明储物柜", Desc: "抽屉随意拉，东西随意拿，7款尺寸，随意叠加搭配",
		Price: "140.61", OldPrice: "129.00", CategoryId: "1005999003", ImageSet: 9,
		Inventory: 186727790, SalesCount: 46, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "M400*500*235mm47L两只装"}, {Name: "S400*500*180mm36L四只装"}, {Name: "D400*500*295mm59L两只装"}, {Name: "夹缝加深版200*500*295mm30L两只装"}, {Name: "夹缝标准版200*500*235mm24L两只装"}, {Name: "T350*450*235mm37L两只装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1108008011", Price: "140.61", OldPrice: "129.00", Inventory: 1357, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "M400*500*235mm47L两只装"}}},
			{Id: "1108008012", Price: "140.61", OldPrice: "129.00", Inventory: 3643, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "S400*500*180mm36L四只装"}}},
			{Id: "1108008013", Price: "140.61", OldPrice: "129.00", Inventory: 4478, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "D400*500*295mm59L两只装"}}},
			{Id: "1108008014", Price: "140.61", OldPrice: "129.00", Inventory: 563, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "TS350*450*18028L3只装"}}},
			{Id: "1108008015", Price: "140.61", OldPrice: "129.00", Inventory: 3064, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "TD350*450*29546L2只装"}}},
			{Id: "1108008016", Price: "140.61", OldPrice: "129.00", Inventory: 4714, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "暖茶色S400*500*180mm36L两只装"}}},
		},
	},
	{
		Id: "113102501", Name: "开发员自留款，带滚轮双层脏衣篓", Desc: "滚轮设计，双层收纳",
		Price: "141.25", OldPrice: "125.00", CategoryId: "1005999003", ImageSet: 9,
		Inventory: 3659710, SalesCount: 501, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "1131025011", Price: "141.25", OldPrice: "125.00", Inventory: 6937, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "白色"}}},
		},
	},
	{
		Id: "118301001", Name: "给衣柜减减肥，真空防潮压缩袋", Desc: "手动压缩，节省空间",
		Price: "92.43", OldPrice: "79.00", CategoryId: "1005999003", ImageSet: 5,
		Inventory: 816002, SalesCount: 1788, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "套装：大号3个+中号4个+小号5个+手动充气泵1个"}}},
		},
		Skus: []entity.Sku{
			{Id: "1183010011", Price: "92.43", OldPrice: "79.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "套装：大号3个+中号4个+小号5个+手动充气泵1个"}}},
		},
	},
	{
		Id: "122501801", Name: "可水洗的布艺收纳盒", Desc: "三种规格，收纳杂物",
		Price: "36.18", OldPrice: "29.90", CategoryId: "1005999003", ImageSet: 6,
		Inventory: 98583640, SalesCount: 2712, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "大号单个装"}, {Name: "小号单个装"}, {Name: "中号单个装"}, {Name: "大号2个装"}, {Name: "小号2个装"}, {Name: "中号2个装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1225018011", Price: "36.18", OldPrice: "29.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小号单个装"}}},
			{Id: "1225018012", Price: "36.18", OldPrice: "29.90", Inventory: 1064, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号单个装"}}},
			{Id: "1225018013", Price: "36.18", OldPrice: "29.90", Inventory: 4992, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号单个装"}}},
			{Id: "1225018014", Price: "36.18", OldPrice: "29.90", Inventory: 3641, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号2个装"}}},
			{Id: "1225018015", Price: "36.18", OldPrice: "29.90", Inventory: 465, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小号2个装"}}},
			{Id: "1225018016", Price: "36.18", OldPrice: "29.90", Inventory: 2296, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号2个装"}}},
		},
	},
	{
		Id: "125203101", Name: "换季好帮手，大容量防尘衣物收纳袋", Desc: "棉被收纳，干净防尘",
		Price: "86.25", OldPrice: "69.00", CategoryId: "1005999003", ImageSet: 5,
		Inventory: 96598837, SalesCount: 2765, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "中号56*42*24cm"}, {Name: "大号60*42*28cm"}, {Name: "大号2个装"}, {Name: "中号2个装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1252031011", Price: "86.25", OldPrice: "69.00", Inventory: 4386, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号56*42*24cm"}}},
			{Id: "1252031012", Price: "86.25", OldPrice: "69.00", Inventory: 2725, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号60*42*28cm"}}},
			{Id: "1252031013", Price: "86.25", OldPrice: "69.00", Inventory: 8144, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号2个装"}}},
			{Id: "1252031014", Price: "86.25", OldPrice: "69.00", Inventory: 7586, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号2个装"}}},
		},
	},
	{
		Id: "131800201", Name: "每一口都有七种肉，全价猫粮", Desc: "多肉零谷物，升级低便臭配方",
		Price: "12.77", OldPrice: "9.90", CategoryId: "1005999003", ImageSet: 1,
		Inventory: 37990733, SalesCount: 47362, CommentCount: 3, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2.0配方1.8千克/袋*4袋"}, {Name: "2.0配方1.8千克/袋"}, {Name: "2.0配方120克/袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "1318002011", Price: "12.77", OldPrice: "9.90", Inventory: 1125, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方1.8千克/袋"}}},
			{Id: "1318002012", Price: "12.77", OldPrice: "9.90", Inventory: 1802, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方1.8千克/袋*4袋"}}},
			{Id: "1318002013", Price: "12.77", OldPrice: "9.90", Inventory: 207, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方120克/袋"}}},
		},
	},
	{
		Id: "135600701", Name: "可抓可钻可躺的多功能猫抓板", Desc: "高密瓦楞，精湛无毛边工艺",
		Price: "118.37", OldPrice: "89.00", CategoryId: "1005999003", ImageSet: 2,
		Inventory: 21457320, SalesCount: 444, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "圆洞"}}},
		},
		Skus: []entity.Sku{
			{Id: "1356007011", Price: "118.37", OldPrice: "89.00", Inventory: 6925, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "圆洞"}}},
		},
	},
	{
		Id: "143502401", Name: "快速吸水，2毫米豆腐猫砂绿茶味2.6千克", Desc: "抑菌除味，冲厕清理，高性价比",
		Price: "43.84", OldPrice: "32.00", CategoryId: "1005999003", ImageSet: 2,
		Inventory: 201381068, SalesCount: 6842, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "绿茶味2.6千克*4袋"}, {Name: "绿茶味2.6千克"}, {Name: "原味2.6千克*4袋"}, {Name: "原味2.6千克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1435024011", Price: "43.84", OldPrice: "32.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "绿茶味2.6千克"}}},
			{Id: "1435024012", Price: "43.84", OldPrice: "32.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "原味2.6千克"}}},
			{Id: "1435024013", Price: "43.84", OldPrice: "32.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "绿茶味2.6千克*4袋"}}},
			{Id: "1435024014", Price: "43.84", OldPrice: "32.00", Inventory: 2944, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "原味2.6千克*4袋"}}},
		},
	},
	{
		Id: "143502501", Name: "还原猫咪排泄天性，进口膨润土砂6千克", Desc: "进口矿砂，强力除臭凝结",
		Price: "83.19", OldPrice: "59.00", CategoryId: "1005999003", ImageSet: 5,
		Inventory: 15354165, SalesCount: 4459, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "6千克*4袋"}, {Name: "6千克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1435025011", Price: "83.19", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "6千克"}}},
			{Id: "1435025012", Price: "83.19", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "6千克*4袋"}}},
		},
	},
	{
		Id: "146802001", Name: "防磨脚防水泡神器，水胶体创口贴10片装", Desc: "水胶湿性愈合，防止留疤",
		Price: "28.85", OldPrice: "19.90", CategoryId: "1005999003", ImageSet: 7,
		Inventory: 29301030, SalesCount: 770, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "37*55mm10片装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1468020011", Price: "28.85", OldPrice: "19.90", Inventory: 727, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "37*55mm10片装"}}},
		},
	},
	{
		Id: "146901901", Name: "伤口也炫酷，AQR防水创口贴100片/300片装", Desc: "防水阻菌，黏贴透气舒适",
		Price: "14.75", OldPrice: "9.90", CategoryId: "1005999003", ImageSet: 7,
		Inventory: 90013614, SalesCount: 3635, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "100片装"}, {Name: "300片装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1469019011", Price: "14.75", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "100片装"}}},
			{Id: "1469019012", Price: "14.75", OldPrice: "9.90", Inventory: 4288, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "300片装"}}},
		},
	},
	{
		Id: "147701701", Name: "居家旅行常备家用医疗包（含医疗用品）", Desc: "装备齐全，我的随行医护师",
		Price: "90.27", OldPrice: "59.00", CategoryId: "1005999003", ImageSet: 6,
		Inventory: 29005604, SalesCount: 189, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "加冰袋款"}, {Name: "新版白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "1477017011", Price: "90.27", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "新版白色"}}},
			{Id: "1477017012", Price: "90.27", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "加冰袋款"}}},
		},
	},
	{
		Id: "340501601", Name: "无谷慕斯罐头（猫）170克*12罐", Desc: "三文鱼研磨，添加时令鱼籽",
		Price: "18.84", OldPrice: "12.00", CategoryId: "1005999003", ImageSet: 7,
		Inventory: 29512945, SalesCount: 4661, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "170克"}, {Name: "170克*12罐"}, {Name: "170克*24罐"}}},
		},
		Skus: []entity.Sku{
			{Id: "3405016011", Price: "18.84", OldPrice: "12.00", Inventory: 8986, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克*24罐"}}},
			{Id: "3405016012", Price: "18.84", OldPrice: "12.00", Inventory: 8496, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克"}}},
			{Id: "3405016013", Price: "18.84", OldPrice: "12.00", Inventory: 7270, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克*12罐"}}},
		},
	},
	{
		Id: "340602501", Name: "多重口味，原肉蒸煮，清煮肉罐（猫）85克", Desc: "原肉盛宴，大粒可见",
		Price: "15.94", OldPrice: "9.90", CategoryId: "1005999003", ImageSet: 4,
		Inventory: 18180719, SalesCount: 64689, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "印度洋金枪鱼+完整虾仁85克*24罐"}, {Name: "加拿大三文鱼+完整扇贝柱85克*24罐"}, {Name: "斗笠鸡胸肉+完整鸡肝85克*24罐"}, {Name: "斗笠鸡胸肉+完整鸡肝85克"}, {Name: "印度洋金枪鱼+完整虾仁85克"}, {Name: "加拿大三文鱼+完整扇贝柱85克"}}},
		},
		Skus: []entity.Sku{
			{Id: "3406025011", Price: "15.94", OldPrice: "9.90", Inventory: 4964, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "斗笠鸡胸肉+完整鸡肝85克*24罐"}}},
			{Id: "3406025012", Price: "15.94", OldPrice: "9.90", Inventory: 6250, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "印度洋金枪鱼+完整虾仁85克*24罐"}}},
			{Id: "3406025013", Price: "15.94", OldPrice: "9.90", Inventory: 7251, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "加拿大三文鱼+完整扇贝柱85克*24罐"}}},
			{Id: "3406025014", Price: "15.94", OldPrice: "9.90", Inventory: 4545, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "斗笠鸡胸肉+完整鸡肝85克"}}},
			{Id: "3406025015", Price: "15.94", OldPrice: "9.90", Inventory: 5308, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "印度洋金枪鱼+完整虾仁85克"}}},
			{Id: "3406025016", Price: "15.94", OldPrice: "9.90", Inventory: 4909, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "加拿大三文鱼+完整扇贝柱85克"}}},
		},
	},
	{
		Id: "340708101", Name: "全面助力发育，全价幼猫粮（阶段）1.8千克", Desc: "营养易吸收，严苛选料，健康成长",
		Price: "16.34", OldPrice: "9.90", CategoryId: "1005999003", ImageSet: 4,
		Inventory: 41282542, SalesCount: 9851, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "5.4千克/袋"}, {Name: "1.8千克/袋"}, {Name: "120克"}}},
		},
		Skus: []entity.Sku{
			{Id: "3407081011", Price: "16.34", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "1.8千克/袋"}}},
			{Id: "3407081012", Price: "16.34", OldPrice: "9.90", Inventory: 7853, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "5.4千克/袋"}}},
			{Id: "3407081013", Price: "16.34", OldPrice: "9.90", Inventory: 1976, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "1028003", Name: "全能收纳王，棉麻涤·收纳盒", Desc: "结实棉麻，大容量收纳",
		Price: "29.90", OldPrice: "29.90", CategoryId: "1008017", ImageSet: 3,
		Inventory: 46240835, SalesCount: 2443, CommentCount: 2, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "类型", Values: []entity.SpecValue{{Name: "无盖（29*29*19cm）"}, {Name: "带盖（39*27*25.7cm）"}}},
		},
		Skus: []entity.Sku{
			{Id: "10280031", Price: "29.90", OldPrice: "29.90", Inventory: 109, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "带盖（39*27*25.7cm）"}}},
			{Id: "10280032", Price: "29.90", OldPrice: "29.90", Inventory: 4016, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "无盖（29*29*19cm）"}}},
		},
	},
	{
		Id: "1028004", Name: "衣柜省空间神器，棉麻涤·收纳挂袋", Desc: "实用棉麻，悬挂牢固",
		Price: "55.00", OldPrice: "55.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 4794169, SalesCount: 1031, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "类型", Values: []entity.SpecValue{{Name: "六层（15.5*31.5*79cm）"}, {Name: "四层（31*31.5*84cm）"}}},
		},
		Skus: []entity.Sku{
			{Id: "10280041", Price: "55.00", OldPrice: "55.00", Inventory: 351, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "四层（31*31.5*84cm）"}}},
			{Id: "10280042", Price: "55.00", OldPrice: "55.00", Inventory: 263, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "六层（15.5*31.5*79cm）"}}},
		},
	},
	{
		Id: "1075011", Name: "拉开抽屉不凌乱，磨砂抽屉整理盒套装", Desc: "灵活组合，多场景适用",
		Price: "49.00", OldPrice: "49.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 14339509, SalesCount: 632, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "数量", Values: []entity.SpecValue{{Name: "六件组合"}}},
		},
		Skus: []entity.Sku{
			{Id: "10750111", Price: "49.00", OldPrice: "49.00", Inventory: 2055, Specs: []entity.SkuSpec{{Name: "数量", ValueName: "六件组合"}}},
		},
	},
	{
		Id: "1108008", Name: "爆款明星好物，抽屉式透明储物柜", Desc: "抽屉随意拉，东西随意拿，7款尺寸，随意叠加搭配",
		Price: "129.00", OldPrice: "129.00", CategoryId: "1008017", ImageSet: 2,
		Inventory: 186727790, SalesCount: 46, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "M400*500*235mm47L两只装"}, {Name: "S400*500*180mm36L四只装"}, {Name: "D400*500*295mm59L两只装"}, {Name: "夹缝加深版200*500*295mm30L两只装"}, {Name: "夹缝标准版200*500*235mm24L两只装"}, {Name: "T350*450*235mm37L两只装"}}},
		},
		Skus: []entity.Sku{
			{Id: "11080081", Price: "129.00", OldPrice: "129.00", Inventory: 1357, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "M400*500*235mm47L两只装"}}},
			{Id: "11080082", Price: "129.00", OldPrice: "129.00", Inventory: 3643, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "S400*500*180mm36L四只装"}}},
			{Id: "11080083", Price: "129.00", OldPrice: "129.00", Inventory: 4478, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "D400*500*295mm59L两只装"}}},
			{Id: "11080084", Price: "129.00", OldPrice: "129.00", Inventory: 563, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "TS350*450*18028L3只装"}}},
			{Id: "11080085", Price: "129.00", OldPrice: "129.00", Inventory: 3064, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "TD350*450*29546L2只装"}}},
			{Id: "11080086", Price: "129.00", OldPrice: "129.00", Inventory: 4714, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "暖茶色S400*500*180mm36L两只装"}}},
		},
	},
	{
		Id: "1131025", Name: "开发员自留款，带滚轮双层脏衣篓", Desc: "滚轮设计，双层收纳",
		Price: "125.00", OldPrice: "125.00", CategoryId: "1008017", ImageSet: 4,
		Inventory: 3659710, SalesCount: 501, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "11310251", Price: "125.00", OldPrice: "125.00", Inventory: 6937, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "白色"}}},
		},
	},
	{
		Id: "1183010", Name: "给衣柜减减肥，真空防潮压缩袋", Desc: "手动压缩，节省空间",
		Price: "79.00", OldPrice: "79.00", CategoryId: "1008017", ImageSet: 4,
		Inventory: 816002, SalesCount: 1788, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "套装：大号3个+中号4个+小号5个+手动充气泵1个"}}},
		},
		Skus: []entity.Sku{
			{Id: "11830101", Price: "79.00", OldPrice: "79.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "套装：大号3个+中号4个+小号5个+手动充气泵1个"}}},
		},
	},
	{
		Id: "1225018", Name: "可水洗的布艺收纳盒", Desc: "三种规格，收纳杂物",
		Price: "29.90", OldPrice: "29.90", CategoryId: "1008017", ImageSet: 7,
		Inventory: 98583640, SalesCount: 2712, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "大号单个装"}, {Name: "小号单个装"}, {Name: "中号单个装"}, {Name: "大号2个装"}, {Name: "小号2个装"}, {Name: "中号2个装"}}},
		},
		Skus: []entity.Sku{
			{Id: "12250181", Price: "29.90", OldPrice: "29.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小号单个装"}}},
			{Id: "12250182", Price: "29.90", OldPrice: "29.90", Inventory: 1064, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号单个装"}}},
			{Id: "12250183", Price: "29.90", OldPrice: "29.90", Inventory: 4992, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号单个装"}}},
			{Id: "12250184", Price: "29.90", OldPrice: "29.90", Inventory: 3641, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号2个装"}}},
			{Id: "12250185", Price: "29.90", OldPrice: "29.90", Inventory: 465, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小号2个装"}}},
			{Id: "12250186", Price: "29.90", OldPrice: "29.90", Inventory: 2296, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号2个装"}}},
		},
	},
	{
		Id: "1252031", Name: "换季好帮手，大容量防尘衣物收纳袋", Desc: "棉被收纳，干净防尘",
		Price: "69.00", OldPrice: "69.00", CategoryId: "1008017", ImageSet: 6,
		Inventory: 96598837, SalesCount: 2765, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "中号56*42*24cm"}, {Name: "大号60*42*28cm"}, {Name: "大号2个装"}, {Name: "中号2个装"}}},
		},
		Skus: []entity.Sku{
			{Id: "12520311", Price: "69.00", OldPrice: "69.00", Inventory: 4386, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号56*42*24cm"}}},
			{Id: "12520312", Price: "69.00", OldPrice: "69.00", Inventory: 2725, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号60*42*28cm"}}},
			{Id: "12520313", Price: "69.00", OldPrice: "69.00", Inventory: 8144, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号2个装"}}},
			{Id: "12520314", Price: "69.00", OldPrice: "69.00", Inventory: 7586, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号2个装"}}},
		},
	},
	{
		Id: "340807401", Name: "可爱健康不要胖，全价成猫粮（阶段）", Desc: "维持体态，促排毛球",
		Price: "15.94", OldPrice: "9.90", CategoryId: "1008017", ImageSet: 2,
		Inventory: 3439670, SalesCount: 22546, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "5.4千克/袋"}, {Name: "1.8千克/袋"}, {Name: "120克"}}},
		},
		Skus: []entity.Sku{
			{Id: "3408074011", Price: "15.94", OldPrice: "9.90", Inventory: 1678, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "1.8千克/袋"}}},
			{Id: "3408074012", Price: "15.94", OldPrice: "9.90", Inventory: 8272, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "5.4千克/袋"}}},
			{Id: "3408074013", Price: "15.94", OldPrice: "9.90", Inventory: 3151, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "342501601", Name: "定制专属配方，全价中大型犬犬粮2千克", Desc: "呵护关节，稳健成长健骨骼",
		Price: "113.85", OldPrice: "69.00", CategoryId: "1008017", ImageSet: 8,
		Inventory: 65011464, SalesCount: 2468, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "7千克/袋"}, {Name: "2千克/袋"}, {Name: "7千克/袋*2袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "3425016011", Price: "113.85", OldPrice: "69.00", Inventory: 6800, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋"}}},
			{Id: "3425016012", Price: "113.85", OldPrice: "69.00", Inventory: 2409, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "7千克/袋"}}},
			{Id: "3425016013", Price: "113.85", OldPrice: "69.00", Inventory: 7781, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "7千克/袋*2袋"}}},
		},
	},
	{
		Id: "342501801", Name: "定制配方，专属营养，全价小型犬犬粮", Desc: "呵护肠胃，美毛亮毛补营养",
		Price: "16.73", OldPrice: "9.90", CategoryId: "1008017", ImageSet: 2,
		Inventory: 2632430, SalesCount: 9677, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2千克/袋*4袋"}, {Name: "120克"}, {Name: "2千克/袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "3425018011", Price: "16.73", OldPrice: "9.90", Inventory: 943, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋"}}},
			{Id: "3425018012", Price: "16.73", OldPrice: "9.90", Inventory: 6896, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋*4袋"}}},
			{Id: "3425018013", Price: "16.73", OldPrice: "9.90", Inventory: 1851, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "343400801", Name: "木天蓼逗猫棍", Desc: "零食玩具，互动磨牙",
		Price: "27.68", OldPrice: "16.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 1943440, SalesCount: 8263, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "商品", Values: []entity.SpecValue{{Name: "猫咪逗猫棍"}}},
		},
		Skus: []entity.Sku{
			{Id: "3434008011", Price: "27.68", OldPrice: "16.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "商品", ValueName: "猫咪逗猫棍"}}},
		},
	},
	{
		Id: "384700501", Name: "浓缩的精华，宠物化毛营养膏120克/支", Desc: "温和化毛，补充营养，二合一",
		Price: "69.03", OldPrice: "39.00", CategoryId: "1008017", ImageSet: 6,
		Inventory: 29519942, SalesCount: 7462, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "120克/支"}, {Name: "120克*3支"}}},
		},
		Skus: []entity.Sku{
			{Id: "3847005011", Price: "69.03", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克/支"}}},
			{Id: "3847005012", Price: "69.03", OldPrice: "39.00", Inventory: 1436, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克*3支"}}},
		},
	},
	{
		Id: "398612101", Name: "艾灸理疗随时随地，灸疗装置8头/12头", Desc: "哪里不适灸哪里，全身都可灸",
		Price: "179.19", OldPrice: "99.00", CategoryId: "1008017", ImageSet: 9,
		Inventory: 15504095, SalesCount: 12, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "12头"}}},
		},
		Skus: []entity.Sku{
			{Id: "3986121011", Price: "179.19", OldPrice: "99.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "12头"}}},
		},
	},
	{
		Id: "398665801", Name: "快速吸水防回渗，宠物训导垫S码80片/袋", Desc: "漏斗般吸水，一垫多用更省心",
		Price: "66.23", OldPrice: "39.00", CategoryId: "1008017", ImageSet: 1,
		Inventory: 1216019, SalesCount: 1600, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "尺码", Values: []entity.SpecValue{{Name: "S80片/袋"}, {Name: "M40片/袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "3986658011", Price: "66.23", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "尺码", ValueName: "S80片/袋"}}},
			{Id: "3986658012", Price: "66.23", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "尺码", ValueName: "M40片/袋"}}},
		},
	},
	{
		Id: "398720401", Name: "真空拔罐器", Desc: "居家养生必备超简便拔罐套装",
		Price: "92.61", OldPrice: "49.00", CategoryId: "1008017", ImageSet: 5,
		Inventory: 47956437, SalesCount: 143, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "礼盒装"}, {Name: "12罐拔罐"}}},
		},
		Skus: []entity.Sku{
			{Id: "3987204011", Price: "92.61", OldPrice: "49.00", Inventory: 1667, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "礼盒装"}}},
			{Id: "3987204012", Price: "92.61", OldPrice: "49.00", Inventory: 8096, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "12罐拔罐"}}},
		},
	},
	{
		Id: "398763501", Name: "语音播报，臂式测量血压计", Desc: "臂式测量更准确，给爸妈的礼物",
		Price: "422.67", OldPrice: "219.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 26205179, SalesCount: 206, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "660"}}},
		},
		Skus: []entity.Sku{
			{Id: "3987635011", Price: "422.67", OldPrice: "219.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "660"}}},
		},
	},
	{
		Id: "398898501", Name: "医用级缓鼻塞，可调式鼻腔清洗器", Desc: "医用级洗鼻器，深度清洁疏通鼻腔",
		Price: "76.83", OldPrice: "39.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 375877156, SalesCount: 970, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "等渗儿童款单喷头"}, {Name: "高渗成人款单喷头"}, {Name: "高渗儿童款单喷头"}, {Name: "等渗成人款双喷头"}, {Name: "等渗成人款单喷头"}, {Name: "高渗成人款双喷头"}}},
		},
		Skus: []entity.Sku{
			{Id: "3988985011", Price: "76.83", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "等渗成人款双喷头"}}},
			{Id: "3988985012", Price: "76.83", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "等渗成人款单喷头"}}},
			{Id: "3988985013", Price: "76.83", OldPrice: "39.00", Inventory: 1677, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "高渗成人款双喷头"}}},
			{Id: "3988985014", Price: "76.83", OldPrice: "39.00", Inventory: 1897, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "等渗儿童款单喷头"}}},
			{Id: "3988985015", Price: "76.83", OldPrice: "39.00", Inventory: 3544, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "高渗成人款单喷头"}}},
			{Id: "3988985016", Price: "76.83", OldPrice: "39.00", Inventory: 1078, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "高渗儿童款单喷头"}}},
		},
	},
	{
		Id: "399031901", Name: "智能饮水机滤芯三片装", Desc: "生物感应，紫外除菌，健康活泉",
		Price: "84.42", OldPrice: "48.00", CategoryId: "1008017", ImageSet: 6,
		Inventory: 66930560, SalesCount: 989, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "滤芯三片装"}, {Name: "饮水机套装"}}},
		},
		Skus: []entity.Sku{
			{Id: "3990319011", Price: "84.42", OldPrice: "48.00", Inventory: 2251, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "饮水机套装"}}},
			{Id: "3990319012", Price: "84.42", OldPrice: "48.00", Inventory: 5002, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "滤芯三片装"}}},
		},
	},
	{
		Id: "399069801", Name: "三重除臭，高效结团，混合猫砂2.5千克", Desc: "科学配比，四效合一",
		Price: "59.45", OldPrice: "29.00", CategoryId: "1008017", ImageSet: 3,
		Inventory: 27268220, SalesCount: 8, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2.5千克*4袋"}, {Name: "2.5千克"}}},
		},
		Skus: []entity.Sku{
			{Id: "3990698011", Price: "59.45", OldPrice: "29.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.5千克"}}},
			{Id: "3990698012", Price: "59.45", OldPrice: "29.00", Inventory: 1845, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.5千克*4袋"}}},
		},
	},
	{
		Id: "399184001", Name: "消炎镇痛一贴灵医用冷敷贴60贴/盒", Desc: "mini型尺寸设计性价比更高",
		Price: "165.11", OldPrice: "79.00", CategoryId: "1008017", ImageSet: 5,
		Inventory: 37162749, SalesCount: 148, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "小关节消炎镇痛贴60贴/盒"}}},
		},
		Skus: []entity.Sku{
			{Id: "3991840011", Price: "165.11", OldPrice: "79.00", Inventory: 3943, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小关节消炎镇痛贴60贴/盒"}}},
		},
	},
	{
		Id: "399236701", Name: "七夕礼物·挺拔身姿，隐形内穿矫姿带", Desc: "众筹爆品回归，专注矫姿20年，轻松矫正身姿",
		Price: "317.37", OldPrice: "149.00", CategoryId: "1008017", ImageSet: 1,
		Inventory: 59691964, SalesCount: 345, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "S"}, {Name: "L"}, {Name: "M"}}},
		},
		Skus: []entity.Sku{
			{Id: "3992367011", Price: "317.37", OldPrice: "149.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "S"}}},
			{Id: "3992367012", Price: "317.37", OldPrice: "149.00", Inventory: 1953, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "M"}}},
			{Id: "3992367013", Price: "317.37", OldPrice: "149.00", Inventory: 3761, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "L"}}},
		},
	},
	{
		Id: "399348101", Name: "带提手可站立炫彩硅胶热水袋", Desc: "杯型式设计，轻松注水防烫伤",
		Price: "75.95", OldPrice: "35.00", CategoryId: "1008017", ImageSet: 9,
		Inventory: 52336635, SalesCount: 2416, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "粉色"}, {Name: "蓝色"}, {Name: "绿色"}}},
			{Name: "规格", Values: []entity.SpecValue{{Name: "小号"}, {Name: "大号"}}},
		},
		Skus: []entity.Sku{
			{Id: "3993481011", Price: "75.95", OldPrice: "35.00", Inventory: 2948, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "粉色"}, {Name: "规格", ValueName: "大号"}}},
			{Id: "3993481012", Price: "75.95", OldPrice: "35.00", Inventory: 12, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "粉色"}, {Name: "规格", ValueName: "小号"}}},
			{Id: "3993481013", Price: "75.95", OldPrice: "35.00", Inventory: 9073, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "规格", ValueName: "大号"}}},
			{Id: "3993481014", Price: "75.95", OldPrice: "35.00", Inventory: 8483, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "规格", ValueName: "小号"}}},
			{Id: "3993481015", Price: "75.95", OldPrice: "35.00", Inventory: 2040, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "绿色"}, {Name: "规格", ValueName: "大号"}}},
			{Id: "3993481016", Price: "75.95", OldPrice: "35.00", Inventory: 4560, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "绿色"}, {Name: "规格", ValueName: "小号"}}},
		},
	},
	{
		Id: "399382801", Name: "七夕礼物·姐姐同款，穿出自信体态矫姿带", Desc: "背薄一寸，年轻十岁，时尚百搭，约会职场小心机",
		Price: "351.39", OldPrice: "159.00", CategoryId: "1008017", ImageSet: 1,
		Inventory: 16741004, SalesCount: 630, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "曜夜黑"}, {Name: "魅力粉"}, {Name: "薄荷绿"}}},
			{Name: "尺寸", Values: []entity.SpecValue{{Name: "S码"}, {Name: "L码"}, {Name: "M码"}}},
		},
		Skus: []entity.Sku{
			{Id: "3993828011", Price: "351.39", OldPrice: "159.00", Inventory: 5120, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "薄荷绿"}, {Name: "尺寸", ValueName: "L码"}}},
			{Id: "3993828012", Price: "351.39", OldPrice: "159.00", Inventory: 9445, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "魅力粉"}, {Name: "尺寸", ValueName: "S码"}}},
			{Id: "3993828013", Price: "351.39", OldPrice: "159.00", Inventory: 7078, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "魅力粉"}, {Name: "尺寸", ValueName: "M码"}}},
			{Id: "3993828014", Price: "351.39", OldPrice: "159.00", Inventory: 9108, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "魅力粉"}, {Name: "尺寸", ValueName: "L码"}}},
			{Id: "3993828015", Price: "351.39", OldPrice: "159.00", Inventory: 5066, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜夜黑"}, {Name: "尺寸", ValueName: "S码"}}},
			{Id: "3993828016", Price: "351.39", OldPrice: "159.00", Inventory: 3597, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜夜黑"}, {Name: "尺寸", ValueName: "M码"}}},
		},
	},
	{
		Id: "399386001", Name: "国大师匠造落款宫廷聚宝缸摆件", Desc: "生财聚宝,藏风聚气,",
		Price: "1143.00", OldPrice: "508.00", CategoryId: "1008017", ImageSet: 5,
		Inventory: 13913986, SalesCount: 61, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "材质/尺寸", Values: []entity.SpecValue{{Name: "烧古铜聚宝缸小号"}, {Name: "烧古铜聚宝缸大号"}}},
		},
		Skus: []entity.Sku{
			{Id: "3993860011", Price: "1143.00", OldPrice: "508.00", Inventory: 1027, Specs: []entity.SkuSpec{{Name: "材质/尺寸", ValueName: "烧古铜聚宝缸小号"}}},
			{Id: "3993860012", Price: "1143.00", OldPrice: "508.00", Inventory: 4884, Specs: []entity.SkuSpec{{Name: "材质/尺寸", ValueName: "烧古铜聚宝缸大号"}}},
		},
	},
	{
		Id: "399528401", Name: "新年佳礼，家用SPA多功能按摩床垫", Desc: "坐卧两用，随时随地做spa，多个场合随你心意",
		Price: "1371.71", OldPrice: "599.00", CategoryId: "1008017", ImageSet: 6,
		Inventory: 23963659, SalesCount: 376, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "第3代豪华全身按摩床垫"}, {Name: "升级款揉捏按摩款"}}},
		},
		Skus: []entity.Sku{
			{Id: "3995284011", Price: "1371.71", OldPrice: "599.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "升级款揉捏按摩款"}}},
			{Id: "3995284012", Price: "1371.71", OldPrice: "599.00", Inventory: 4508, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "第3代豪华全身按摩床垫"}}},
		},
	},
	{
		Id: "399591301", Name: "家庭常备红外线耳温式体温计", Desc: "耳温式体温计测量更准确",
		Price: "323.87", OldPrice: "139.00", CategoryId: "1008017", ImageSet: 9,
		Inventory: 21145585, SalesCount: 190, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "型号", Values: []entity.SpecValue{{Name: "YHT101"}}},
		},
		Skus: []entity.Sku{
			{Id: "3995913011", Price: "323.87", OldPrice: "139.00", Inventory: 553, Specs: []entity.SkuSpec{{Name: "型号", ValueName: "YHT101"}}},
		},
	},
	{
		Id: "399740601", Name: "支撑颈椎无负担，颈椎固定器", Desc: "0.23KG轻量化设计，支撑颈椎，低头族救星",
		Price: "708.63", OldPrice: "379.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 22550145, SalesCount: 134, CommentCount: 0, CollectCount: 2,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "充气发热款"}}},
		},
		Skus: []entity.Sku{
			{Id: "3997406011", Price: "708.63", OldPrice: "379.00", Inventory: 5078, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "充气发热款"}}},
		},
	},
	{
		Id: "399760201", Name: "暖腰暖腹暖胃，蕲艾暖宫腰带", Desc: "暖宫暖腰暖胃，大面积热敷≈3片暖宝宝",
		Price: "118.09", OldPrice: "49.00", CategoryId: "1008017", ImageSet: 8,
		Inventory: 42674966, SalesCount: 769, CommentCount: 0, CollectCount: 2,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "暖宫腰带3片/盒"}}},
		},
		Skus: []entity.Sku{
			{Id: "3997602011", Price: "118.09", OldPrice: "49.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "暖宫腰带3片/盒"}}},
		},
	},
	{
		Id: "399797401", Name: "入门首选，语音播报电子血压计", Desc: "全程语音指导，一键测量，监测心率，贴心守护爸妈健康",
		Price: "267.05", OldPrice: "109.00", CategoryId: "1008017", ImageSet: 3,
		Inventory: 21983096, SalesCount: 49, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "白色KD-5901"}}},
		},
		Skus: []entity.Sku{
			{Id: "3997974011", Price: "267.05", OldPrice: "109.00", Inventory: 4896, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "白色KD-5901"}}},
		},
	},
	{
		Id: "400027801", Name: "不易带出，3毫米原味豆腐猫砂2.6千克", Desc: "经典3mm颗粒，强吸水，强包裹",
		Price: "72.21", OldPrice: "29.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 66100860, SalesCount: 8858, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2.6千克*4袋"}, {Name: "2.6千克"}}},
		},
		Skus: []entity.Sku{
			{Id: "4000278011", Price: "72.21", OldPrice: "29.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.6千克"}}},
			{Id: "4000278012", Price: "72.21", OldPrice: "29.00", Inventory: 7422, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.6千克*4袋"}}},
		},
	},
	{
		Id: "400029501", Name: "星云吉彩系列花器新年创意花瓶摆件朱炳仁", Desc: "星云吉彩，一路繁花。花瓶造型挺秀、俏丽，更为丰满圆润；五彩斑斓色彩，莹润光泽的质感，又显娇嫩。置于台前感受花与花器的和谐之美，获得精神的美感和愉悦。采用国家非遗百年传统工艺及国艺釉彩铜独创工艺，简约时尚的设计，雅致意趣。",
		Price: "1118.26", OldPrice: "478.00", CategoryId: "1008017", ImageSet: 3,
		Inventory: 106067489, SalesCount: 301, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "系列一：新年红"}, {Name: "系列三：陶朱青"}, {Name: "系列二：星云蓝"}, {Name: "组合装：满堂彩"}, {Name: "系列四：珐琅褐"}}},
		},
		Skus: []entity.Sku{
			{Id: "4000295011", Price: "1118.26", OldPrice: "478.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "系列一：新年红"}}},
			{Id: "4000295012", Price: "1118.26", OldPrice: "478.00", Inventory: 46, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "系列二：星云蓝"}}},
			{Id: "4000295013", Price: "1118.26", OldPrice: "478.00", Inventory: 2787, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "系列三：陶朱青"}}},
			{Id: "4000295014", Price: "1118.26", OldPrice: "478.00", Inventory: 4810, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "系列四：珐琅褐"}}},
			{Id: "4000295015", Price: "1118.26", OldPrice: "478.00", Inventory: 7655, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "组合装：满堂彩"}}},
		},
	},
	{
		Id: "400179801", Name: "海洋之歌·艺术雕塑摆件", Desc: "白夜通话番外系列《海洋之歌》，温暖治愈",
		Price: "172.19", OldPrice: "79.00", CategoryId: "1008017", ImageSet: 1,
		Inventory: 368770477, SalesCount: 4613, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "晨星海豚-冰月蓝-mini"}, {Name: "飞鱼天使-mini"}, {Name: "晨星海豚-明雪白-mini"}, {Name: "雪球海豹-冰月蓝-Lite"}, {Name: "骑鲸少女-mini"}, {Name: "海底梦游-Lite"}}},
		},
		Skus: []entity.Sku{
			{Id: "4001798011", Price: "172.19", OldPrice: "79.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "骑鲸少女-Lite"}}},
			{Id: "4001798012", Price: "172.19", OldPrice: "79.00", Inventory: 3468, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "飞鱼天使-Lite"}}},
			{Id: "4001798013", Price: "172.19", OldPrice: "79.00", Inventory: 3931, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "豆花海马-Lite"}}},
			{Id: "4001798014", Price: "172.19", OldPrice: "79.00", Inventory: 8740, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "海底梦游-Lite"}}},
			{Id: "4001798015", Price: "172.19", OldPrice: "79.00", Inventory: 7495, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "雪球海豹-明雪白-Lite"}}},
			{Id: "4001798016", Price: "172.19", OldPrice: "79.00", Inventory: 6995, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "雪球海豹-冰月蓝-Lite"}}},
		},
	},
	{
		Id: "400187701", Name: "朱炳仁·铜忠义千秋关公风水摆件", Desc: "众今礼敬关二爷，祈愿慈恩常荫庇",
		Price: "11170.80", OldPrice: "5800.00", CategoryId: "1008017", ImageSet: 5,
		Inventory: 60262518, SalesCount: 35, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "忠义千秋（大）"}, {Name: "忠义千秋（小）"}}},
		},
		Skus: []entity.Sku{
			{Id: "4001877011", Price: "11170.80", OldPrice: "5800.00", Inventory: 1260, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "忠义千秋（小）"}}},
			{Id: "4001877012", Price: "11170.80", OldPrice: "5800.00", Inventory: 5560, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "忠义千秋（大）"}}},
		},
	},
	{
		Id: "400188001", Name: "朱炳仁·铜彩色生肖铜雕摆件", Desc: "十二生肖萌宝系列吉祥物，吉祥又好运",
		Price: "1802.00", OldPrice: "780.00", CategoryId: "1008017", ImageSet: 4,
		Inventory: 795634658, SalesCount: 128, CommentCount: 1, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "鼠宝"}, {Name: "牛轰轰"}, {Name: "猪宝"}, {Name: "蛇宝"}, {Name: "马宝"}, {Name: "旺宝"}}},
		},
		Skus: []entity.Sku{
			{Id: "4001880011", Price: "1802.00", OldPrice: "780.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "旺宝"}}},
			{Id: "4001880012", Price: "1802.00", OldPrice: "780.00", Inventory: 986, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "蛇宝"}}},
			{Id: "4001880013", Price: "1802.00", OldPrice: "780.00", Inventory: 9309, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "马宝"}}},
			{Id: "4001880014", Price: "1802.00", OldPrice: "780.00", Inventory: 1749, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "猪宝"}}},
			{Id: "4001880015", Price: "1802.00", OldPrice: "780.00", Inventory: 8453, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "鼠宝"}}},
			{Id: "4001880016", Price: "1802.00", OldPrice: "780.00", Inventory: 5596, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "牛轰轰"}}},
		},
	},
	{
		Id: "400192001", Name: "朱炳仁铜·猫型吉祥物装饰工艺摆件", Desc: "灵性十足的黑色招财猫，周而复始，财源不断",
		Price: "5078.72", OldPrice: "2580.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 12850929, SalesCount: 23, CommentCount: 0, CollectCount: 2,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "招财猫（大）"}, {Name: "招财猫（小）"}}},
		},
		Skus: []entity.Sku{
			{Id: "4001920011", Price: "5078.72", OldPrice: "2580.00", Inventory: 1657, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "招财猫（大）"}}},
			{Id: "4001920012", Price: "5078.72", OldPrice: "2580.00", Inventory: 1601, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "招财猫（小）"}}},
		},
	},
	{
		Id: "400850601", Name: "平步青云财神家居摆件", Desc: "艺术家瞿广慈作品，手绘上色，礼盒包装",
		Price: "1763.58", OldPrice: "680.00", CategoryId: "1008017", ImageSet: 8,
		Inventory: 44282239, SalesCount: 81, CommentCount: 0, CollectCount: 2,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "太阳神ido"}, {Name: "小桃仙"}, {Name: "平步青云"}}},
		},
		Skus: []entity.Sku{
			{Id: "4008506011", Price: "1763.58", OldPrice: "680.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "平步青云"}}},
			{Id: "4008506012", Price: "1763.58", OldPrice: "680.00", Inventory: 4423, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小桃仙"}}},
			{Id: "4008506013", Price: "1763.58", OldPrice: "680.00", Inventory: 4851, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "太阳神ido"}}},
		},
	},
	{
		Id: "136915585993382707401", Name: "钻石陶瓷涂层多用锅18cm 小奶锅", Desc: "安全耐用，易于清洗",
		Price: "354.56", OldPrice: "128.00", CategoryId: "1008017", ImageSet: 2,
		Inventory: 300, SalesCount: 0, CommentCount: 0, CollectCount: 1,
		BrandId: "1",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "蓝色"}}},
			{Name: "尺寸", Values: []entity.SpecValue{{Name: "30cm"}, {Name: "20cm"}, {Name: "10cm"}}},
		},
		Skus: []entity.Sku{
			{Id: "1369155859933827074011", Price: "354.56", OldPrice: "128.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "尺寸", ValueName: "20cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "1369155859933827074012", Price: "354.56", OldPrice: "128.00", Inventory: 99654, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "20cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "1369155859933827074013", Price: "354.56", OldPrice: "128.00", Inventory: 99706, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "尺寸", ValueName: "10cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "1369155859933827074014", Price: "354.56", OldPrice: "128.00", Inventory: 99926, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "10cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "1369155859933827074015", Price: "354.56", OldPrice: "128.00", Inventory: 99797, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "尺寸", ValueName: "30cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "1369155859933827074016", Price: "354.56", OldPrice: "128.00", Inventory: 99843, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "30cm"}, {Name: "产地", ValueName: "中国"}}},
		},
	},
	{
		Id: "137905217004057804902", Name: "极光限定 珠光蓝珐琅锅 · 家庭装", Desc: " · 家庭装",
		Price: "466.46", OldPrice: "200.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 300, SalesCount: 0, CommentCount: 4, CollectCount: 2,
		BrandId: "1",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "蓝色"}}},
			{Name: "尺寸", Values: []entity.SpecValue{{Name: "30cm"}, {Name: "10cm"}, {Name: "20cm"}}},
		},
		Skus: []entity.Sku{
			{Id: "1379052170040578049021", Price: "466.46", OldPrice: "200.00", Inventory: 999965, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "30cm"}, {Name: "产地", ValueName: "日本"}}},
			{Id: "1379052170040578049022", Price: "466.46", OldPrice: "200.00", Inventory: 999993, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "10cm"}, {Name: "产地", ValueName: "日本"}}},
			{Id: "1379052170040578049023", Price: "466.46", OldPrice: "200.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "20cm"}, {Name: "产地", ValueName: "日本"}}},
			{Id: "1379052170040578049024", Price: "466.46", OldPrice: "200.00", Inventory: 999985, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "30cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "1379052170040578049025", Price: "466.46", OldPrice: "200.00", Inventory: 999972, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "10cm"}, {Name: "产地", ValueName: "中国"}}},
			{Id: "1379052170040578049026", Price: "466.46", OldPrice: "200.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}, {Name: "尺寸", ValueName: "20cm"}, {Name: "产地", ValueName: "中国"}}},
		},
	},
	{
		Id: "131800202", Name: "每一口都有七种肉，全价猫粮 · 家庭装", Desc: "多肉零谷物，升级低便臭配方 · 家庭装",
		Price: "31.38", OldPrice: "9.90", CategoryId: "1008017", ImageSet: 4,
		Inventory: 37990733, SalesCount: 47362, CommentCount: 3, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2.0配方1.8千克/袋*4袋"}, {Name: "2.0配方1.8千克/袋"}, {Name: "2.0配方120克/袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "1318002021", Price: "31.38", OldPrice: "9.90", Inventory: 1125, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方1.8千克/袋"}}},
			{Id: "1318002022", Price: "31.38", OldPrice: "9.90", Inventory: 1802, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方1.8千克/袋*4袋"}}},
			{Id: "1318002023", Price: "31.38", OldPrice: "9.90", Inventory: 207, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方120克/袋"}}},
		},
	},
	{
		Id: "135600702", Name: "可抓可钻可躺的多功能猫抓板 · 家庭装", Desc: "高密瓦楞，精湛无毛边工艺 · 家庭装",
		Price: "285.69", OldPrice: "89.00", CategoryId: "1008017", ImageSet: 1,
		Inventory: 21457320, SalesCount: 444, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "圆洞"}}},
		},
		Skus: []entity.Sku{
			{Id: "1356007021", Price: "285.69", OldPrice: "89.00", Inventory: 6925, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "圆洞"}}},
		},
	},
	{
		Id: "143502402", Name: "快速吸水，2毫米豆腐猫砂绿茶味2.6千克 · 家庭装", Desc: "抑菌除味，冲厕清理，高性价比 · 家庭装",
		Price: "104.00", OldPrice: "32.00", CategoryId: "1008017", ImageSet: 3,
		Inventory: 201381068, SalesCount: 6842, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "绿茶味2.6千克*4袋"}, {Name: "绿茶味2.6千克"}, {Name: "原味2.6千克*4袋"}, {Name: "原味2.6千克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1435024021", Price: "104.00", OldPrice: "32.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "绿茶味2.6千克"}}},
			{Id: "1435024022", Price: "104.00", OldPrice: "32.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "原味2.6千克"}}},
			{Id: "1435024023", Price: "104.00", OldPrice: "32.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "绿茶味2.6千克*4袋"}}},
			{Id: "1435024024", Price: "104.00", OldPrice: "32.00", Inventory: 2944, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "原味2.6千克*4袋"}}},
		},
	},
	{
		Id: "143502502", Name: "还原猫咪排泄天性，进口膨润土砂6千克 · 家庭装", Desc: "进口矿砂，强力除臭凝结 · 家庭装",
		Price: "194.11", OldPrice: "59.00", CategoryId: "1008017", ImageSet: 6,
		Inventory: 15354165, SalesCount: 4459, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "6千克*4袋"}, {Name: "6千克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1435025021", Price: "194.11", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "6千克"}}},
			{Id: "1435025022", Price: "194.11", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "6千克*4袋"}}},
		},
	},
	{
		Id: "146802002", Name: "防磨脚防水泡神器，水胶体创口贴10片装 · 家庭装", Desc: "水胶湿性愈合，防止留疤 · 家庭装",
		Price: "66.27", OldPrice: "19.90", CategoryId: "1008017", ImageSet: 2,
		Inventory: 29301030, SalesCount: 770, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "37*55mm10片装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1468020021", Price: "66.27", OldPrice: "19.90", Inventory: 727, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "37*55mm10片装"}}},
		},
	},
	{
		Id: "146901902", Name: "伤口也炫酷，AQR防水创口贴100片/300片装 · 家庭装", Desc: "防水阻菌，黏贴透气舒适 · 家庭装",
		Price: "33.36", OldPrice: "9.90", CategoryId: "1008017", ImageSet: 7,
		Inventory: 90013614, SalesCount: 3635, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "100片装"}, {Name: "300片装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1469019021", Price: "33.36", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "100片装"}}},
			{Id: "1469019022", Price: "33.36", OldPrice: "9.90", Inventory: 4288, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "300片装"}}},
		},
	},
	{
		Id: "147701702", Name: "居家旅行常备家用医疗包（含医疗用品） · 家庭装", Desc: "装备齐全，我的随行医护师 · 家庭装",
		Price: "201.19", OldPrice: "59.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 29005604, SalesCount: 189, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "加冰袋款"}, {Name: "新版白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "1477017021", Price: "201.19", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "新版白色"}}},
			{Id: "1477017022", Price: "201.19", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "加冰袋款"}}},
		},
	},
	{
		Id: "340501602", Name: "无谷慕斯罐头（猫）170克*12罐 · 家庭装", Desc: "三文鱼研磨，添加时令鱼籽 · 家庭装",
		Price: "41.40", OldPrice: "12.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 29512945, SalesCount: 4661, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "170克"}, {Name: "170克*12罐"}, {Name: "170克*24罐"}}},
		},
		Skus: []entity.Sku{
			{Id: "3405016021", Price: "41.40", OldPrice: "12.00", Inventory: 8986, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克*24罐"}}},
			{Id: "3405016022", Price: "41.40", OldPrice: "12.00", Inventory: 8496, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克"}}},
			{Id: "3405016023", Price: "41.40", OldPrice: "12.00", Inventory: 7270, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克*12罐"}}},
		},
	},
	{
		Id: "340602502", Name: "多重口味，原肉蒸煮，清煮肉罐（猫）85克 · 家庭装", Desc: "原肉盛宴，大粒可见 · 家庭装",
		Price: "34.55", OldPrice: "9.90", CategoryId: "1008017", ImageSet: 4,
		Inventory: 18180719, SalesCount: 64689, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "印度洋金枪鱼+完整虾仁85克*24罐"}, {Name: "加拿大三文鱼+完整扇贝柱85克*24罐"}, {Name: "斗笠鸡胸肉+完整鸡肝85克*24罐"}, {Name: "斗笠鸡胸肉+完整鸡肝85克"}, {Name: "印度洋金枪鱼+完整虾仁85克"}, {Name: "加拿大三文鱼+完整扇贝柱85克"}}},
		},
		Skus: []entity.Sku{
			{Id: "3406025021", Price: "34.55", OldPrice: "9.90", Inventory: 4964, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "斗笠鸡胸肉+完整鸡肝85克*24罐"}}},
			{Id: "3406025022", Price: "34.55", OldPrice: "9.90", Inventory: 6250, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "印度洋金枪鱼+完整虾仁85克*24罐"}}},
			{Id: "3406025023", Price: "34.55", OldPrice: "9.90", Inventory: 7251, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "加拿大三文鱼+完整扇贝柱85克*24罐"}}},
			{Id: "3406025024", Price: "34.55", OldPrice: "9.90", Inventory: 4545, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "斗笠鸡胸肉+完整鸡肝85克"}}},
			{Id: "3406025025", Price: "34.55", OldPrice: "9.90", Inventory: 5308, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "印度洋金枪鱼+完整虾仁85克"}}},
			{Id: "3406025026", Price: "34.55", OldPrice: "9.90", Inventory: 4909, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "加拿大三文鱼+完整扇贝柱85克"}}},
		},
	},
	{
		Id: "340708102", Name: "全面助力发育，全价幼猫粮（阶段）1.8千克 · 家庭装", Desc: "营养易吸收，严苛选料，健康成长 · 家庭装",
		Price: "34.95", OldPrice: "9.90", CategoryId: "1008017", ImageSet: 8,
		Inventory: 41282542, SalesCount: 9851, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "5.4千克/袋"}, {Name: "1.8千克/袋"}, {Name: "120克"}}},
		},
		Skus: []entity.Sku{
			{Id: "3407081021", Price: "34.95", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "1.8千克/袋"}}},
			{Id: "3407081022", Price: "34.95", OldPrice: "9.90", Inventory: 7853, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "5.4千克/袋"}}},
			{Id: "3407081023", Price: "34.95", OldPrice: "9.90", Inventory: 1976, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "340807402", Name: "可爱健康不要胖，全价成猫粮（阶段） · 家庭装", Desc: "维持体态，促排毛球 · 家庭装",
		Price: "35.34", OldPrice: "9.90", CategoryId: "1008017", ImageSet: 8,
		Inventory: 3439670, SalesCount: 22546, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "5.4千克/袋"}, {Name: "1.8千克/袋"}, {Name: "120克"}}},
		},
		Skus: []entity.Sku{
			{Id: "3408074021", Price: "35.34", OldPrice: "9.90", Inventory: 1678, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "1.8千克/袋"}}},
			{Id: "3408074022", Price: "35.34", OldPrice: "9.90", Inventory: 8272, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "5.4千克/袋"}}},
			{Id: "3408074023", Price: "35.34", OldPrice: "9.90", Inventory: 3151, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "342501602", Name: "定制专属配方，全价中大型犬犬粮2千克 · 家庭装", Desc: "呵护关节，稳健成长健骨骼 · 家庭装",
		Price: "249.09", OldPrice: "69.00", CategoryId: "1008017", ImageSet: 5,
		Inventory: 65011464, SalesCount: 2468, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "7千克/袋"}, {Name: "2千克/袋"}, {Name: "7千克/袋*2袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "3425016021", Price: "249.09", OldPrice: "69.00", Inventory: 6800, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋"}}},
			{Id: "3425016022", Price: "249.09", OldPrice: "69.00", Inventory: 2409, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "7千克/袋"}}},
			{Id: "3425016023", Price: "249.09", OldPrice: "69.00", Inventory: 7781, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "7千克/袋*2袋"}}},
		},
	},
	{
		Id: "342501802", Name: "定制配方，专属营养，全价小型犬犬粮 · 家庭装", Desc: "呵护肠胃，美毛亮毛补营养 · 家庭装",
		Price: "36.14", OldPrice: "9.90", CategoryId: "1008017", ImageSet: 7,
		Inventory: 2632430, SalesCount: 9677, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2千克/袋*4袋"}, {Name: "120克"}, {Name: "2千克/袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "3425018021", Price: "36.14", OldPrice: "9.90", Inventory: 943, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋"}}},
			{Id: "3425018022", Price: "36.14", OldPrice: "9.90", Inventory: 6896, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋*4袋"}}},
			{Id: "3425018023", Price: "36.14", OldPrice: "9.90", Inventory: 1851, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "343400802", Name: "木天蓼逗猫棍 · 家庭装", Desc: "零食玩具，互动磨牙 · 家庭装",
		Price: "59.04", OldPrice: "16.00", CategoryId: "1008017", ImageSet: 6,
		Inventory: 1943440, SalesCount: 8263, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "商品", Values: []entity.SpecValue{{Name: "猫咪逗猫棍"}}},
		},
		Skus: []entity.Sku{
			{Id: "3434008021", Price: "59.04", OldPrice: "16.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "商品", ValueName: "猫咪逗猫棍"}}},
		},
	},
	{
		Id: "384700502", Name: "浓缩的精华，宠物化毛营养膏120克/支 · 家庭装", Desc: "温和化毛，补充营养，二合一 · 家庭装",
		Price: "145.47", OldPrice: "39.00", CategoryId: "1008017", ImageSet: 4,
		Inventory: 29519942, SalesCount: 7462, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "120克/支"}, {Name: "120克*3支"}}},
		},
		Skus: []entity.Sku{
			{Id: "3847005021", Price: "145.47", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克/支"}}},
			{Id: "3847005022", Price: "145.47", OldPrice: "39.00", Inventory: 1436, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克*3支"}}},
		},
	},
	{
		Id: "398612102", Name: "艾灸理疗随时随地，灸疗装置8头/12头 · 家庭装", Desc: "哪里不适灸哪里，全身都可灸 · 家庭装",
		Price: "373.23", OldPrice: "99.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 15504095, SalesCount: 12, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "12头"}}},
		},
		Skus: []entity.Sku{
			{Id: "3986121021", Price: "373.23", OldPrice: "99.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "12头"}}},
		},
	},
	{
		Id: "398665802", Name: "快速吸水防回渗，宠物训导垫S码80片/袋 · 家庭装", Desc: "漏斗般吸水，一垫多用更省心 · 家庭装",
		Price: "136.40", OldPrice: "39.00", CategoryId: "1008017", ImageSet: 5,
		Inventory: 1216019, SalesCount: 1600, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "尺码", Values: []entity.SpecValue{{Name: "S80片/袋"}, {Name: "M40片/袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "3986658021", Price: "136.40", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "尺码", ValueName: "S80片/袋"}}},
			{Id: "3986658022", Price: "136.40", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "尺码", ValueName: "M40片/袋"}}},
		},
	},
	{
		Id: "398720402", Name: "真空拔罐器 · 家庭装", Desc: "居家养生必备超简便拔罐套装 · 家庭装",
		Price: "188.65", OldPrice: "49.00", CategoryId: "1008017", ImageSet: 2,
		Inventory: 47956437, SalesCount: 143, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "礼盒装"}, {Name: "12罐拔罐"}}},
		},
		Skus: []entity.Sku{
			{Id: "3987204021", Price: "188.65", OldPrice: "49.00", Inventory: 1667, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "礼盒装"}}},
			{Id: "3987204022", Price: "188.65", OldPrice: "49.00", Inventory: 8096, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "12罐拔罐"}}},
		},
	},
	{
		Id: "398763502", Name: "语音播报，臂式测量血压计 · 家庭装", Desc: "臂式测量更准确，给爸妈的礼物 · 家庭装",
		Price: "851.91", OldPrice: "219.00", CategoryId: "1008017", ImageSet: 8,
		Inventory: 26205179, SalesCount: 206, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "660"}}},
		},
		Skus: []entity.Sku{
			{Id: "3987635021", Price: "851.91", OldPrice: "219.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "660"}}},
		},
	},
	{
		Id: "398898502", Name: "医用级缓鼻塞，可调式鼻腔清洗器 · 家庭装", Desc: "医用级洗鼻器，深度清洁疏通鼻腔 · 家庭装",
		Price: "153.27", OldPrice: "39.00", CategoryId: "1008017", ImageSet: 8,
		Inventory: 375877156, SalesCount: 970, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "等渗儿童款单喷头"}, {Name: "高渗成人款单喷头"}, {Name: "高渗儿童款单喷头"}, {Name: "等渗成人款双喷头"}, {Name: "等渗成人款单喷头"}, {Name: "高渗成人款双喷头"}}},
		},
		Skus: []entity.Sku{
			{Id: "3988985021", Price: "153.27", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "等渗成人款双喷头"}}},
			{Id: "3988985022", Price: "153.27", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "等渗成人款单喷头"}}},
			{Id: "3988985023", Price: "153.27", OldPrice: "39.00", Inventory: 1677, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "高渗成人款双喷头"}}},
			{Id: "3988985024", Price: "153.27", OldPrice: "39.00", Inventory: 1897, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "等渗儿童款单喷头"}}},
			{Id: "3988985025", Price: "153.27", OldPrice: "39.00", Inventory: 3544, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "高渗成人款单喷头"}}},
			{Id: "3988985026", Price: "153.27", OldPrice: "39.00", Inventory: 1078, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "高渗儿童款单喷头"}}},
		},
	},
	{
		Id: "399031902", Name: "智能饮水机滤芯三片装 · 家庭装", Desc: "生物感应，紫外除菌，健康活泉 · 家庭装",
		Price: "166.74", OldPrice: "48.00", CategoryId: "1008017", ImageSet: 7,
		Inventory: 66930560, SalesCount: 989, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "滤芯三片装"}, {Name: "饮水机套装"}}},
		},
		Skus: []entity.Sku{
			{Id: "3990319021", Price: "166.74", OldPrice: "48.00", Inventory: 2251, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "饮水机套装"}}},
			{Id: "3990319022", Price: "166.74", OldPrice: "48.00", Inventory: 5002, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "滤芯三片装"}}},
		},
	},
	{
		Id: "1318002", Name: "每一口都有七种肉，全价猫粮", Desc: "多肉零谷物，升级低便臭配方",
		Price: "9.90", OldPrice: "9.90", CategoryId: "1017000", ImageSet: 4,
		Inventory: 37990733, SalesCount: 47362, CommentCount: 3, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2.0配方1.8千克/袋*4袋"}, {Name: "2.0配方1.8千克/袋"}, {Name: "2.0配方120克/袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "13180021", Price: "9.90", OldPrice: "9.90", Inventory: 1125, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方1.8千克/袋"}}},
			{Id: "13180022", Price: "9.90", OldPrice: "9.90", Inventory: 1802, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方1.8千克/袋*4袋"}}},
			{Id: "13180023", Price: "9.90", OldPrice: "9.90", Inventory: 207, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.0配方120克/袋"}}},
		},
	},
	{
		Id: "3405016", Name: "无谷慕斯罐头（猫）170克*12罐", Desc: "三文鱼研磨，添加时令鱼籽",
		Price: "12.00", OldPrice: "12.00", CategoryId: "1017000", ImageSet: 2,
		Inventory: 29512945, SalesCount: 4661, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "170克"}, {Name: "170克*12罐"}, {Name: "170克*24罐"}}},
		},
		Skus: []entity.Sku{
			{Id: "34050161", Price: "12.00", OldPrice: "12.00", Inventory: 8986, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克*24罐"}}},
			{Id: "34050162", Price: "12.00", OldPrice: "12.00", Inventory: 8496, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克"}}},
			{Id: "34050163", Price: "12.00", OldPrice: "12.00", Inventory: 7270, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "170克*12罐"}}},
		},
	},
	{
		Id: "3406025", Name: "多重口味，原肉蒸煮，清煮肉罐（猫）85克", Desc: "原肉盛宴，大粒可见",
		Price: "9.90", OldPrice: "9.90", CategoryId: "1017000", ImageSet: 5,
		Inventory: 18180719, SalesCount: 64689, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "印度洋金枪鱼+完整虾仁85克*24罐"}, {Name: "加拿大三文鱼+完整扇贝柱85克*24罐"}, {Name: "斗笠鸡胸肉+完整鸡肝85克*24罐"}, {Name: "斗笠鸡胸肉+完整鸡肝85克"}, {Name: "印度洋金枪鱼+完整虾仁85克"}, {Name: "加拿大三文鱼+完整扇贝柱85克"}}},
		},
		Skus: []entity.Sku{
			{Id: "34060251", Price: "9.90", OldPrice: "9.90", Inventory: 4964, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "斗笠鸡胸肉+完整鸡肝85克*24罐"}}},
			{Id: "34060252", Price: "9.90", OldPrice: "9.90", Inventory: 6250, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "印度洋金枪鱼+完整虾仁85克*24罐"}}},
			{Id: "34060253", Price: "9.90", OldPrice: "9.90", Inventory: 7251, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "加拿大三文鱼+完整扇贝柱85克*24罐"}}},
			{Id: "34060254", Price: "9.90", OldPrice: "9.90", Inventory: 4545, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "斗笠鸡胸肉+完整鸡肝85克"}}},
			{Id: "34060255", Price: "9.90", OldPrice: "9.90", Inventory: 5308, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "印度洋金枪鱼+完整虾仁85克"}}},
			{Id: "34060256", Price: "9.90", OldPrice: "9.90", Inventory: 4909, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "加拿大三文鱼+完整扇贝柱85克"}}},
		},
	},
	{
		Id: "3407081", Name: "全面助力发育，全价幼猫粮（阶段）1.8千克", Desc: "营养易吸收，严苛选料，健康成长",
		Price: "9.90", OldPrice: "9.90", CategoryId: "1017000", ImageSet: 8,
		Inventory: 41282542, SalesCount: 9851, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "5.4千克/袋"}, {Name: "1.8千克/袋"}, {Name: "120克"}}},
		},
		Skus: []entity.Sku{
			{Id: "34070811", Price: "9.90", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "1.8千克/袋"}}},
			{Id: "34070812", Price: "9.90", OldPrice: "9.90", Inventory: 7853, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "5.4千克/袋"}}},
			{Id: "34070813", Price: "9.90", OldPrice: "9.90", Inventory: 1976, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "3408074", Name: "可爱健康不要胖，全价成猫粮（阶段）", Desc: "维持体态，促排毛球",
		Price: "9.90", OldPrice: "9.90", CategoryId: "1017000", ImageSet: 1,
		Inventory: 3439670, SalesCount: 22546, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "5.4千克/袋"}, {Name: "1.8千克/袋"}, {Name: "120克"}}},
		},
		Skus: []entity.Sku{
			{Id: "34080741", Price: "9.90", OldPrice: "9.90", Inventory: 1678, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "1.8千克/袋"}}},
			{Id: "34080742", Price: "9.90", OldPrice: "9.90", Inventory: 8272, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "5.4千克/袋"}}},
			{Id: "34080743", Price: "9.90", OldPrice: "9.90", Inventory: 3151, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "3425016", Name: "定制专属配方，全价中大型犬犬粮2千克", Desc: "呵护关节，稳健成长健骨骼",
		Price: "69.00", OldPrice: "69.00", CategoryId: "1017000", ImageSet: 5,
		Inventory: 65011464, SalesCount: 2468, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "7千克/袋"}, {Name: "2千克/袋"}, {Name: "7千克/袋*2袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "34250161", Price: "69.00", OldPrice: "69.00", Inventory: 6800, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋"}}},
			{Id: "34250162", Price: "69.00", OldPrice: "69.00", Inventory: 2409, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "7千克/袋"}}},
			{Id: "34250163", Price: "69.00", OldPrice: "69.00", Inventory: 7781, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "7千克/袋*2袋"}}},
		},
	},
	{
		Id: "3425018", Name: "定制配方，专属营养，全价小型犬犬粮", Desc: "呵护肠胃，美毛亮毛补营养",
		Price: "9.90", OldPrice: "9.90", CategoryId: "1017000", ImageSet: 8,
		Inventory: 2632430, SalesCount: 9677, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2千克/袋*4袋"}, {Name: "120克"}, {Name: "2千克/袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "34250181", Price: "9.90", OldPrice: "9.90", Inventory: 943, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋"}}},
			{Id: "34250182", Price: "9.90", OldPrice: "9.90", Inventory: 6896, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2千克/袋*4袋"}}},
			{Id: "34250183", Price: "9.90", OldPrice: "9.90", Inventory: 1851, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克"}}},
		},
	},
	{
		Id: "3847005", Name: "浓缩的精华，宠物化毛营养膏120克/支", Desc: "温和化毛，补充营养，二合一",
		Price: "39.00", OldPrice: "39.00", CategoryId: "1017000", ImageSet: 4,
		Inventory: 29519942, SalesCount: 7462, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "120克/支"}, {Name: "120克*3支"}}},
		},
		Skus: []entity.Sku{
			{Id: "38470051", Price: "39.00", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克/支"}}},
			{Id: "38470052", Price: "39.00", OldPrice: "39.00", Inventory: 1436, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "120克*3支"}}},
		},
	},
	{
		Id: "102800302", Name: "全能收纳王，棉麻涤·收纳盒 · 家庭装", Desc: "结实棉麻，大容量收纳 · 家庭装",
		Price: "94.78", OldPrice: "29.90", CategoryId: "1017000", ImageSet: 5,
		Inventory: 46240835, SalesCount: 2443, CommentCount: 2, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "类型", Values: []entity.SpecValue{{Name: "无盖（29*29*19cm）"}, {Name: "带盖（39*27*25.7cm）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1028003021", Price: "94.78", OldPrice: "29.90", Inventory: 109, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "带盖（39*27*25.7cm）"}}},
			{Id: "1028003022", Price: "94.78", OldPrice: "29.90", Inventory: 4016, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "无盖（29*29*19cm）"}}},
		},
	},
	{
		Id: "102800402", Name: "衣柜省空间神器，棉麻涤·收纳挂袋 · 家庭装", Desc: "实用棉麻，悬挂牢固 · 家庭装",
		Price: "176.55", OldPrice: "55.00", CategoryId: "1017000", ImageSet: 7,
		Inventory: 4794169, SalesCount: 1031, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "类型", Values: []entity.SpecValue{{Name: "六层（15.5*31.5*79cm）"}, {Name: "四层（31*31.5*84cm）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1028004021", Price: "176.55", OldPrice: "55.00", Inventory: 351, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "四层（31*31.5*84cm）"}}},
			{Id: "1028004022", Price: "176.55", OldPrice: "55.00", Inventory: 263, Specs: []entity.SkuSpec{{Name: "类型", ValueName: "六层（15.5*31.5*79cm）"}}},
		},
	},
	{
		Id: "107501102", Name: "拉开抽屉不凌乱，磨砂抽屉整理盒套装 · 家庭装", Desc: "灵活组合，多场景适用 · 家庭装",
		Price: "159.25", OldPrice: "49.00", CategoryId: "1017000", ImageSet: 4,
		Inventory: 14339509, SalesCount: 632, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "数量", Values: []entity.SpecValue{{Name: "六件组合"}}},
		},
		Skus: []entity.Sku{
			{Id: "1075011021", Price: "159.25", OldPrice: "49.00", Inventory: 2055, Specs: []entity.SkuSpec{{Name: "数量", ValueName: "六件组合"}}},
		},
	},
	{
		Id: "110800802", Name: "爆款明星好物，抽屉式透明储物柜 · 家庭装", Desc: "抽屉随意拉，东西随意拿，7款尺寸，随意叠加搭配 · 家庭装",
		Price: "424.41", OldPrice: "129.00", CategoryId: "1017000", ImageSet: 2,
		Inventory: 186727790, SalesCount: 46, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "M400*500*235mm47L两只装"}, {Name: "S400*500*180mm36L四只装"}, {Name: "D400*500*295mm59L两只装"}, {Name: "夹缝加深版200*500*295mm30L两只装"}, {Name: "夹缝标准版200*500*235mm24L两只装"}, {Name: "T350*450*235mm37L两只装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1108008021", Price: "424.41", OldPrice: "129.00", Inventory: 1357, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "M400*500*235mm47L两只装"}}},
			{Id: "1108008022", Price: "424.41", OldPrice: "129.00", Inventory: 3643, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "S400*500*180mm36L四只装"}}},
			{Id: "1108008023", Price: "424.41", OldPrice: "129.00", Inventory: 4478, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "D400*500*295mm59L两只装"}}},
			{Id: "1108008024", Price: "424.41", OldPrice: "129.00", Inventory: 563, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "TS350*450*18028L3只装"}}},
			{Id: "1108008025", Price: "424.41", OldPrice: "129.00", Inventory: 3064, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "TD350*450*29546L2只装"}}},
			{Id: "1108008026", Price: "424.41", OldPrice: "129.00", Inventory: 4714, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "暖茶色S400*500*180mm36L两只装"}}},
		},
	},
	{
		Id: "113102502", Name: "开发员自留款，带滚轮双层脏衣篓 · 家庭装", Desc: "滚轮设计，双层收纳 · 家庭装",
		Price: "416.25", OldPrice: "125.00", CategoryId: "1017000", ImageSet: 6,
		Inventory: 3659710, SalesCount: 501, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "1131025021", Price: "416.25", OldPrice: "125.00", Inventory: 6937, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "白色"}}},
		},
	},
	{
		Id: "118301002", Name: "给衣柜减减肥，真空防潮压缩袋 · 家庭装", Desc: "手动压缩，节省空间 · 家庭装",
		Price: "266.23", OldPrice: "79.00", CategoryId: "1017000", ImageSet: 3,
		Inventory: 816002, SalesCount: 1788, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "套装：大号3个+中号4个+小号5个+手动充气泵1个"}}},
		},
		Skus: []entity.Sku{
			{Id: "1183010021", Price: "266.23", OldPrice: "79.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "套装：大号3个+中号4个+小号5个+手动充气泵1个"}}},
		},
	},
	{
		Id: "122501802", Name: "可水洗的布艺收纳盒 · 家庭装", Desc: "三种规格，收纳杂物 · 家庭装",
		Price: "101.96", OldPrice: "29.90", CategoryId: "1017000", ImageSet: 9,
		Inventory: 98583640, SalesCount: 2712, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "大号单个装"}, {Name: "小号单个装"}, {Name: "中号单个装"}, {Name: "大号2个装"}, {Name: "小号2个装"}, {Name: "中号2个装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1225018021", Price: "101.96", OldPrice: "29.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小号单个装"}}},
			{Id: "1225018022", Price: "101.96", OldPrice: "29.90", Inventory: 1064, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号单个装"}}},
			{Id: "1225018023", Price: "101.96", OldPrice: "29.90", Inventory: 4992, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号单个装"}}},
			{Id: "1225018024", Price: "101.96", OldPrice: "29.90", Inventory: 3641, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号2个装"}}},
			{Id: "1225018025", Price: "101.96", OldPrice: "29.90", Inventory: 465, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小号2个装"}}},
			{Id: "1225018026", Price: "101.96", OldPrice: "29.90", Inventory: 2296, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号2个装"}}},
		},
	},
	{
		Id: "125203102", Name: "换季好帮手，大容量防尘衣物收纳袋 · 家庭装", Desc: "棉被收纳，干净防尘 · 家庭装",
		Price: "238.05", OldPrice: "69.00", CategoryId: "1017000", ImageSet: 9,
		Inventory: 96598837, SalesCount: 2765, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "中号56*42*24cm"}, {Name: "大号60*42*28cm"}, {Name: "大号2个装"}, {Name: "中号2个装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1252031021", Price: "238.05", OldPrice: "69.00", Inventory: 4386, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号56*42*24cm"}}},
			{Id: "1252031022", Price: "238.05", OldPrice: "69.00", Inventory: 2725, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号60*42*28cm"}}},
			{Id: "1252031023", Price: "238.05", OldPrice: "69.00", Inventory: 8144, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "中号2个装"}}},
			{Id: "1252031024", Price: "238.05", OldPrice: "69.00", Inventory: 7586, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "大号2个装"}}},
		},
	},
	{
		Id: "399069802", Name: "三重除臭，高效结团，混合猫砂2.5千克 · 家庭装", Desc: "科学配比，四效合一 · 家庭装",
		Price: "116.29", OldPrice: "29.00", CategoryId: "1017000", ImageSet: 7,
		Inventory: 27268220, SalesCount: 8, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2.5千克*4袋"}, {Name: "2.5千克"}}},
		},
		Skus: []entity.Sku{
			{Id: "3990698021", Price: "116.29", OldPrice: "29.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.5千克"}}},
			{Id: "3990698022", Price: "116.29", OldPrice: "29.00", Inventory: 1845, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2.5千克*4袋"}}},
		},
	},
	{
		Id: "399184002", Name: "消炎镇痛一贴灵医用冷敷贴60贴/盒 · 家庭装", Desc: "mini型尺寸设计性价比更高 · 家庭装",
		Price: "319.95", OldPrice: "79.00", CategoryId: "1017000", ImageSet: 9,
		Inventory: 37162749, SalesCount: 148, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "小关节消炎镇痛贴60贴/盒"}}},
		},
		Skus: []entity.Sku{
			{Id: "3991840021", Price: "319.95", OldPrice: "79.00", Inventory: 3943, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "小关节消炎镇痛贴60贴/盒"}}},
		},
	},
	{
		Id: "399236702", Name: "七夕礼物·挺拔身姿，隐形内穿矫姿带 · 家庭装", Desc: "众筹爆品回归，专注矫姿20年，轻松矫正身姿 · 家庭装",
		Price: "609.41", OldPrice: "149.00", CategoryId: "1017000", ImageSet: 7,
		Inventory: 59691964, SalesCount: 345, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "S"}, {Name: "L"}, {Name: "M"}}},
		},
		Skus: []entity.Sku{
			{Id: "3992367021", Price: "609.41", OldPrice: "149.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "S"}}},
			{Id: "3992367022", Price: "609.41", OldPrice: "149.00", Inventory: 1953, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "M"}}},
			{Id: "3992367023", Price: "609.41", OldPrice: "149.00", Inventory: 3761, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "L"}}},
		},
	},
	{
		Id: "399348102", Name: "带提手可站立炫彩硅胶热水袋 · 家庭装", Desc: "杯型式设计，轻松注水防烫伤 · 家庭装",
		Price: "144.55", OldPrice: "35.00", CategoryId: "1017000", ImageSet: 2,
		Inventory: 52336635, SalesCount: 2416, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "粉色"}, {Name: "蓝色"}, {Name: "绿色"}}},
			{Name: "规格", Values: []entity.SpecValue{{Name: "小号"}, {Name: "大号"}}},
		},
		Skus: []entity.Sku{
			{Id: "3993481021", Price: "144.55", OldPrice: "35.00", Inventory: 2948, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "粉色"}, {Name: "规格", ValueName: "大号"}}},
			{Id: "3993481022", Price: "144.55", OldPrice: "35.00", Inventory: 12, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "粉色"}, {Name: "规格", ValueName: "小号"}}},
			{Id: "3993481023", Price: "144.55", OldPrice: "35.00", Inventory: 9073, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "规格", ValueName: "大号"}}},
			{Id: "3993481024", Price: "144.55", OldPrice: "35.00", Inventory: 8483, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "蓝色"}, {Name: "规格", ValueName: "小号"}}},
			{Id: "3993481025", Price: "144.55", OldPrice: "35.00", Inventory: 2040, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "绿色"}, {Name: "规格", ValueName: "大号"}}},
			{Id: "3993481026", Price: "144.55", OldPrice: "35.00", Inventory: 4560, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "绿色"}, {Name: "规格", ValueName: "小号"}}},
		},
	},
	{
		Id: "1188005", Name: "莆田桂圆肉368克", Desc: "香甜滑软，弹嫩甘糯",
		Price: "52.00", OldPrice: "52.00", CategoryId: "1005012", ImageSet: 9,
		Inventory: 21719287, SalesCount: 2853, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "368克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11880051", Price: "52.00", OldPrice: "52.00", Inventory: 4621, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "368克"}}},
		},
	},
	{
		Id: "1188006", Name: "原产兰州，气清味美，甜百合干168克", Desc: "干嚼清甜，一煮即糯",
		Price: "42.80", OldPrice: "46.00", CategoryId: "1005012", ImageSet: 5,
		Inventory: 6703290, SalesCount: 3301, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "168克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11880061", Price: "42.80", OldPrice: "46.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "168克"}}},
		},
	},
	{
		Id: "1188007", Name: "若羌红枣脆片138克", Desc: "片片枣干，口口甘香",
		Price: "18.00", OldPrice: "18.00", CategoryId: "1005012", ImageSet: 7,
		Inventory: 12368244, SalesCount: 7140, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "138克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11880071", Price: "18.00", OldPrice: "18.00", Inventory: 6185, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "138克"}}},
		},
	},
	{
		Id: "1189003", Name: "古田糯耳150克", Desc: "加热易糯，一煮即稠",
		Price: "26.00", OldPrice: "26.00", CategoryId: "1005012", ImageSet: 2,
		Inventory: 19804236, SalesCount: 5004, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "150克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11890031", Price: "26.00", OldPrice: "26.00", Inventory: 2260, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "150克"}}},
		},
	},
	{
		Id: "1189004", Name: "竹荪25克", Desc: "菌中皇后，汤品添鲜",
		Price: "28.00", OldPrice: "22.00", CategoryId: "1005012", ImageSet: 6,
		Inventory: 62834, SalesCount: 4930, CommentCount: 1, CollectCount: 2,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "25克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11890041", Price: "28.00", OldPrice: "22.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "25克"}}},
		},
	},
	{
		Id: "1189005", Name: "楼兰灰枣328克", Desc: "肉实质脆，枣香浓郁",
		Price: "26.00", OldPrice: "26.00", CategoryId: "1005012", ImageSet: 1,
		Inventory: 20856961, SalesCount: 5647, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "328克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11890051", Price: "26.00", OldPrice: "26.00", Inventory: 2016, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "328克"}}},
		},
	},
	{
		Id: "1189006", Name: "产自核心产区宁夏中宁，枸杞258克", Desc: "粒大色红，甘醇甜糯",
		Price: "36.00", OldPrice: "36.00", CategoryId: "1005012", ImageSet: 3,
		Inventory: 605549, SalesCount: 8238, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "258克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11890061", Price: "36.00", OldPrice: "36.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "258克"}}},
		},
	},
	{
		Id: "1189007", Name: "无芯软糯的萌妹子，建宁莲子228克", Desc: "建莲佳品，稍炖即糯",
		Price: "45.00", OldPrice: "45.00", CategoryId: "1005012", ImageSet: 7,
		Inventory: 18828331, SalesCount: 4292, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "228克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11890071", Price: "45.00", OldPrice: "45.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "228克"}}},
		},
	},
	{
		Id: "108200101", Name: "香菇肉燥酱375克（75克*5袋）", Desc: "台湾风味廿年秘制配方",
		Price: "32.67", OldPrice: "27.00", CategoryId: "1005012", ImageSet: 1,
		Inventory: 93131059, SalesCount: 1896, CommentCount: 2, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "香菇肉燥酱375克（75克*5袋）"}, {Name: "微辣香菇酱375克（75克*5袋）"}, {Name: "原味香菇酱375克（75克*5袋）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1082001011", Price: "32.67", OldPrice: "27.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "香菇肉燥酱375克（75克*5袋）"}}},
			{Id: "1082001012", Price: "32.67", OldPrice: "27.00", Inventory: 9284, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "原味香菇酱375克（75克*5袋）"}}},
			{Id: "1082001013", Price: "32.67", OldPrice: "27.00", Inventory: 3764, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "微辣香菇酱375克（75克*5袋）"}}},
		},
	},
	{
		Id: "113505901", Name: "手工八年老陈醋500毫升", Desc: "地道醇香，醋酸浓郁",
		Price: "37.50", OldPrice: "30.00", CategoryId: "1005012", ImageSet: 4,
		Inventory: 443210, SalesCount: 1979, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "500毫升"}}},
		},
		Skus: []entity.Sku{
			{Id: "1135059011", Price: "37.50", OldPrice: "30.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "500毫升"}}},
		},
	},
	{
		Id: "113507501", Name: "来自东北的“黑珍珠”，黑米470克*3袋", Desc: "米汁香稠，Q弹醇香",
		Price: "24.51", OldPrice: "19.00", CategoryId: "1005012", ImageSet: 8,
		Inventory: 209305647, SalesCount: 2873, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "470克*3袋"}, {Name: "470克*6袋"}, {Name: "470克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1135075011", Price: "24.51", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "470克"}}},
			{Id: "1135075012", Price: "24.51", OldPrice: "19.00", Inventory: 6429, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "470克*3袋"}}},
			{Id: "1135075013", Price: "24.51", OldPrice: "19.00", Inventory: 3653, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "470克*6袋"}}},
		},
	},
	{
		Id: "113507601", Name: "红小豆450克*3袋", Desc: "皮薄易煮，粒粒香甜",
		Price: "25.27", OldPrice: "19.00", CategoryId: "1005012", ImageSet: 6,
		Inventory: 17425737, SalesCount: 2177, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "450克*6袋"}, {Name: "450克*3袋"}, {Name: "450克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1135076011", Price: "25.27", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "450克"}}},
			{Id: "1135076012", Price: "25.27", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "450克*3袋"}}},
			{Id: "1135076013", Price: "25.27", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "450克*6袋"}}},
		},
	},
	{
		Id: "113507701", Name: "加量45%不加价，内蒙古赤峰黄小米700克", Desc: "赤峰好谷，米香浓郁",
		Price: "26.03", OldPrice: "19.00", CategoryId: "1005012", ImageSet: 3,
		Inventory: 11104391, SalesCount: 6364, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "700克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1135077011", Price: "26.03", OldPrice: "19.00", Inventory: 5636, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "700克"}}},
		},
	},
	{
		Id: "113507901", Name: "免浸泡，12种谷物一次同享，五谷米400克", Desc: "无需浸泡，同煮同熟",
		Price: "13.96", OldPrice: "9.90", CategoryId: "1005012", ImageSet: 6,
		Inventory: 36376235, SalesCount: 2023, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "400克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1135079011", Price: "13.96", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "400克"}}},
		},
	},
	{
		Id: "113508001", Name: "加量50%不加价，贵州兴仁薏仁米600克", Desc: "粒粒饱满，颗颗香糯",
		Price: "27.55", OldPrice: "19.00", CategoryId: "1005012", ImageSet: 2,
		Inventory: 6985923, SalesCount: 2003, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "600克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1135080011", Price: "27.55", OldPrice: "19.00", Inventory: 3916, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "600克"}}},
		},
	},
	{
		Id: "113508101", Name: "紫米410克", Desc: "一年一熟的御田胭脂米",
		Price: "28.31", OldPrice: "19.00", CategoryId: "1005012", ImageSet: 2,
		Inventory: 6207538, SalesCount: 2183, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "410克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1135081011", Price: "28.31", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "410克"}}},
		},
	},
	{
		Id: "126901001", Name: "什锦素食粥米500克", Desc: "谷香米糯，营养美味",
		Price: "15.15", OldPrice: "9.90", CategoryId: "1005012", ImageSet: 4,
		Inventory: 10444189, SalesCount: 1681, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "500克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1269010011", Price: "15.15", OldPrice: "9.90", Inventory: 1483, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "500克"}}},
		},
	},
	{
		Id: "127000801", Name: "黄金玉粟粥米500克", Desc: "谷物缤纷，香甜软糯",
		Price: "15.54", OldPrice: "9.90", CategoryId: "1005012", ImageSet: 9,
		Inventory: 28891525, SalesCount: 1546, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "500克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1270008011", Price: "15.54", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "500克"}}},
		},
	},
	{
		Id: "129200301", Name: "大丈夫方便面轻巧款私房牛肉味64克*6杯", Desc: "非油炸，好吃不上火",
		Price: "45.88", OldPrice: "28.50", CategoryId: "1005012", ImageSet: 3,
		Inventory: 26907180, SalesCount: 6386, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "口味", Values: []entity.SpecValue{{Name: "大丈夫款私房牛肉味101克*6杯"}, {Name: "轻巧款私房牛肉味64克*6杯"}}},
		},
		Skus: []entity.Sku{
			{Id: "1292003011", Price: "45.88", OldPrice: "28.50", Inventory: 300, Specs: []entity.SkuSpec{{Name: "口味", ValueName: "轻巧款私房牛肉味64克*6杯"}}},
			{Id: "1292003012", Price: "45.88", OldPrice: "28.50", Inventory: 6373, Specs: []entity.SkuSpec{{Name: "口味", ValueName: "大丈夫款私房牛肉味101克*6杯"}}},
		},
	},
	{
		Id: "129300001", Name: "北海道风味大虾面61克*6杯", Desc: "看得见的大只虾仁，吃得到的日式风味",
		Price: "64.35", OldPrice: "39.00", CategoryId: "1005012", ImageSet: 1,
		Inventory: 6427904, SalesCount: 972, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "61克*6杯"}}},
		},
		Skus: []entity.Sku{
			{Id: "1293000011", Price: "64.35", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "61克*6杯"}}},
		},
	},
	{
		Id: "1082001", Name: "香菇肉燥酱375克（75克*5袋）", Desc: "台湾风味廿年秘制配方",
		Price: "27.00", OldPrice: "27.00", CategoryId: "1036003", ImageSet: 9,
		Inventory: 93131059, SalesCount: 1896, CommentCount: 2, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "香菇肉燥酱375克（75克*5袋）"}, {Name: "微辣香菇酱375克（75克*5袋）"}, {Name: "原味香菇酱375克（75克*5袋）"}}},
		},
		Skus: []entity.Sku{
			{Id: "10820011", Price: "27.00", OldPrice: "27.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "香菇肉燥酱375克（75克*5袋）"}}},
			{Id: "10820012", Price: "27.00", OldPrice: "27.00", Inventory: 9284, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "原味香菇酱375克（75克*5袋）"}}},
			{Id: "10820013", Price: "27.00", OldPrice: "27.00", Inventory: 3764, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "微辣香菇酱375克（75克*5袋）"}}},
		},
	},
	{
		Id: "1135059", Name: "手工八年老陈醋500毫升", Desc: "地道醇香，醋酸浓郁",
		Price: "30.00", OldPrice: "30.00", CategoryId: "1036003", ImageSet: 3,
		Inventory: 443210, SalesCount: 1979, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "500毫升"}}},
		},
		Skus: []entity.Sku{
			{Id: "11350591", Price: "30.00", OldPrice: "30.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "500毫升"}}},
		},
	},
	{
		Id: "1503004", Name: "三腌三榨地道江南小菜，榨菜丝60克*10袋", Desc: "脆嫩鲜香，江南风味",
		Price: "16.00", OldPrice: "16.00", CategoryId: "1036003", ImageSet: 6,
		Inventory: 19321569, SalesCount: 13245, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "10袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "15030041", Price: "16.00", OldPrice: "16.00", Inventory: 3410, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "10袋"}}},
		},
	},
	{
		Id: "1545002", Name: "三分钟即享简餐，日式即食咖喱150克", Desc: "日式风味，甘香醇厚",
		Price: "15.00", OldPrice: "15.00", CategoryId: "1036003", ImageSet: 6,
		Inventory: 4643627, SalesCount: 7269, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "口味", Values: []entity.SpecValue{{Name: "草菇鸡肉味"}, {Name: "蔬菜牛肉味"}}},
		},
		Skus: []entity.Sku{
			{Id: "15450021", Price: "15.00", OldPrice: "15.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "口味", ValueName: "草菇鸡肉味"}}},
			{Id: "15450022", Price: "15.00", OldPrice: "15.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "口味", ValueName: "蔬菜牛肉味"}}},
		},
	},
	{
		Id: "1548007", Name: "川味牛肉辣椒酱190克", Desc: "辣香麻爽，地道川渝风味",
		Price: "26.00", OldPrice: "26.00", CategoryId: "1036003", ImageSet: 3,
		Inventory: 730234, SalesCount: 1455, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "川味果蔬辣椒酱190克"}, {Name: "川味牛肉辣椒酱190克"}}},
		},
		Skus: []entity.Sku{
			{Id: "15480071", Price: "26.00", OldPrice: "26.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "川味牛肉辣椒酱190克"}}},
			{Id: "15480072", Price: "26.00", OldPrice: "26.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "川味果蔬辣椒酱190克"}}},
		},
	},
	{
		Id: "3388018", Name: "组合装牛油300克+清油110克*2+番茄110克*2", Desc: "川渝火锅魂，地道重庆味",
		Price: "12.00", OldPrice: "12.00", CategoryId: "1036003", ImageSet: 6,
		Inventory: 14282775, SalesCount: 7877, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "番茄110克*2（每110克约2人份）"}, {Name: "清油110克*2（每110克约2人份）"}, {Name: "牛油300克(约2人份）"}, {Name: "清油110克*2+牛油300克+番茄110克*2组套装"}}},
		},
		Skus: []entity.Sku{
			{Id: "33880181", Price: "12.00", OldPrice: "12.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "清油110克*2+牛油300克+番茄110克*2组套装"}}},
			{Id: "33880182", Price: "12.00", OldPrice: "12.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "牛油300克(约2人份）"}}},
			{Id: "33880183", Price: "12.00", OldPrice: "12.00", Inventory: 418, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "清油110克*2（每110克约2人份）"}}},
			{Id: "33880184", Price: "12.00", OldPrice: "12.00", Inventory: 3856, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "番茄110克*2（每110克约2人份）"}}},
		},
	},
	{
		Id: "3409008", Name: "从江香猪油辣椒218克", Desc: "油润爽辣，苗家手作",
		Price: "28.00", OldPrice: "22.00", CategoryId: "1036003", ImageSet: 7,
		Inventory: 13747145, SalesCount: 1918, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "218克"}}},
		},
		Skus: []entity.Sku{
			{Id: "34090081", Price: "28.00", OldPrice: "22.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "218克"}}},
		},
	},
	{
		Id: "3419049", Name: "下饭神器酸豆角50克*10袋", Desc: "180天土窖腌制，酸爽脆嫩",
		Price: "16.00", OldPrice: "16.00", CategoryId: "1036003", ImageSet: 1,
		Inventory: 28915018, SalesCount: 9283, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "50克*10袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "34190491", Price: "16.00", OldPrice: "16.00", Inventory: 1967, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "50克*10袋"}}},
		},
	},
	{
		Id: "118800501", Name: "莆田桂圆肉368克", Desc: "香甜滑软，弹嫩甘糯",
		Price: "75.40", OldPrice: "52.00", CategoryId: "1036003", ImageSet: 3,
		Inventory: 21719287, SalesCount: 2853, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "368克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1188005011", Price: "75.40", OldPrice: "52.00", Inventory: 4621, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "368克"}}},
		},
	},
	{
		Id: "118800601", Name: "原产兰州，气清味美，甜百合干168克", Desc: "干嚼清甜，一煮即糯",
		Price: "63.77", OldPrice: "46.00", CategoryId: "1036003", ImageSet: 9,
		Inventory: 6703290, SalesCount: 3301, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "168克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1188006011", Price: "63.77", OldPrice: "46.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "168克"}}},
		},
	},
	{
		Id: "118800701", Name: "若羌红枣脆片138克", Desc: "片片枣干，口口甘香",
		Price: "27.54", OldPrice: "18.00", CategoryId: "1036003", ImageSet: 5,
		Inventory: 12368244, SalesCount: 7140, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "138克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1188007011", Price: "27.54", OldPrice: "18.00", Inventory: 6185, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "138克"}}},
		},
	},
	{
		Id: "118900301", Name: "古田糯耳150克", Desc: "加热易糯，一煮即稠",
		Price: "40.82", OldPrice: "26.00", CategoryId: "1036003", ImageSet: 5,
		Inventory: 19804236, SalesCount: 5004, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "150克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1189003011", Price: "40.82", OldPrice: "26.00", Inventory: 2260, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "150克"}}},
		},
	},
	{
		Id: "118900401", Name: "竹荪25克", Desc: "菌中皇后，汤品添鲜",
		Price: "45.08", OldPrice: "22.00", CategoryId: "1036003", ImageSet: 8,
		Inventory: 62834, SalesCount: 4930, CommentCount: 1, CollectCount: 2,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "25克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1189004011", Price: "45.08", OldPrice: "22.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "25克"}}},
		},
	},
	{
		Id: "118900501", Name: "楼兰灰枣328克", Desc: "肉实质脆，枣香浓郁",
		Price: "42.90", OldPrice: "26.00", CategoryId: "1036003", ImageSet: 6,
		Inventory: 20856961, SalesCount: 5647, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "328克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1189005011", Price: "42.90", OldPrice: "26.00", Inventory: 2016, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "328克"}}},
		},
	},
	{
		Id: "118900601", Name: "产自核心产区宁夏中宁，枸杞258克", Desc: "粒大色红，甘醇甜糯",
		Price: "60.84", OldPrice: "36.00", CategoryId: "1036003", ImageSet: 6,
		Inventory: 605549, SalesCount: 8238, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "258克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1189006011", Price: "60.84", OldPrice: "36.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "258克"}}},
		},
	},
	{
		Id: "118900701", Name: "无芯软糯的萌妹子，建宁莲子228克", Desc: "建莲佳品，稍炖即糯",
		Price: "77.85", OldPrice: "45.00", CategoryId: "1036003", ImageSet: 6,
		Inventory: 18828331, SalesCount: 4292, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "228克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1189007011", Price: "77.85", OldPrice: "45.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "228克"}}},
		},
	},
	{
		Id: "139801101", Name: "富到流油的高邮咸鸭蛋75克*10枚", Desc: "蛋黄起沙，鲜美油亮",
		Price: "63.69", OldPrice: "33.00", CategoryId: "1036003", ImageSet: 8,
		Inventory: 6249928, SalesCount: 1162, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "75克*10枚"}}},
		},
		Skus: []entity.Sku{
			{Id: "1398011011", Price: "63.69", OldPrice: "33.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "75克*10枚"}}},
		},
	},
	{
		Id: "142500601", Name: "西班牙里奥哈名庄之作，丹魄干红750毫升", Desc: "产区名庄，国际高分",
		Price: "9.65", OldPrice: "4.90", CategoryId: "1036003", ImageSet: 9,
		Inventory: 19784820, SalesCount: 4817, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "礼袋（单支/双支均适用）"}, {Name: "750毫升（2019年）"}, {Name: "750毫升*6瓶（2019年）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1425006011", Price: "9.65", OldPrice: "4.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "750毫升（2019年）"}}},
			{Id: "1425006012", Price: "9.65", OldPrice: "4.90", Inventory: 182, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "750毫升*6瓶（2019年）"}}},
			{Id: "1425006013", Price: "9.65", OldPrice: "4.90", Inventory: 5189, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "礼袋（单支/双支均适用）"}}},
		},
	},
	{
		Id: "142500701", Name: "名庄金奖加身，西班牙珍藏干红750毫升", Desc: "产区名庄，囊获大奖",
		Price: "9.85", OldPrice: "4.90", CategoryId: "1036003", ImageSet: 7,
		Inventory: 60674887, SalesCount: 13283, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "750毫升*2瓶（2015年）"}, {Name: "礼袋（单支/双支均适用）"}, {Name: "750毫升/瓶（2015年）"}, {Name: "双支礼盒装（含礼盒）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1425007011", Price: "9.85", OldPrice: "4.90", Inventory: 360, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "750毫升/瓶（2015年）"}}},
			{Id: "1425007012", Price: "9.85", OldPrice: "4.90", Inventory: 9072, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "礼袋（单支/双支均适用）"}}},
			{Id: "1425007013", Price: "9.85", OldPrice: "4.90", Inventory: 8541, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "双支礼盒装（含礼盒）"}}},
			{Id: "1425007014", Price: "9.85", OldPrice: "4.90", Inventory: 1711, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "750毫升*2瓶（2015年）"}}},
		},
	},
	{
		Id: "142501101", Name: "经典品种交响曲，智利混酿干白750毫升", Desc: "智利名庄，香气迷人",
		Price: "10.04", OldPrice: "4.90", CategoryId: "1036003", ImageSet: 2,
		Inventory: 101632042, SalesCount: 4613, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "礼袋（单支/双支均适用）"}, {Name: "智利混酿干白2020750mL"}, {Name: "智利混酿干白2020750mL*6"}, {Name: "智利混酿干白2020750mL*2"}}},
		},
		Skus: []entity.Sku{
			{Id: "1425011011", Price: "10.04", OldPrice: "4.90", Inventory: 3213, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "智利混酿干白2020750mL"}}},
			{Id: "1425011012", Price: "10.04", OldPrice: "4.90", Inventory: 7282, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "智利混酿干白2020750mL*2"}}},
			{Id: "1425011013", Price: "10.04", OldPrice: "4.90", Inventory: 3965, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "礼袋（单支/双支均适用）"}}},
			{Id: "1425011014", Price: "10.04", OldPrice: "4.90", Inventory: 8451, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "智利混酿干白2020750mL*6"}}},
		},
	},
	{
		Id: "1135075", Name: "来自东北的“黑珍珠”，黑米470克*3袋", Desc: "米汁香稠，Q弹醇香",
		Price: "19.00", OldPrice: "19.00", CategoryId: "109206007", ImageSet: 4,
		Inventory: 209305647, SalesCount: 2873, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "470克*3袋"}, {Name: "470克*6袋"}, {Name: "470克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11350751", Price: "19.00", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "470克"}}},
			{Id: "11350752", Price: "19.00", OldPrice: "19.00", Inventory: 6429, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "470克*3袋"}}},
			{Id: "11350753", Price: "19.00", OldPrice: "19.00", Inventory: 3653, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "470克*6袋"}}},
		},
	},
	{
		Id: "1135076", Name: "红小豆450克*3袋", Desc: "皮薄易煮，粒粒香甜",
		Price: "19.00", OldPrice: "19.00", CategoryId: "109206007", ImageSet: 2,
		Inventory: 17425737, SalesCount: 2177, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "450克*6袋"}, {Name: "450克*3袋"}, {Name: "450克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11350761", Price: "19.00", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "450克"}}},
			{Id: "11350762", Price: "19.00", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "450克*3袋"}}},
			{Id: "11350763", Price: "19.00", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "450克*6袋"}}},
		},
	},
	{
		Id: "1135077", Name: "加量45%不加价，内蒙古赤峰黄小米700克", Desc: "赤峰好谷，米香浓郁",
		Price: "19.00", OldPrice: "19.00", CategoryId: "109206007", ImageSet: 6,
		Inventory: 11104391, SalesCount: 6364, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "700克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11350771", Price: "19.00", OldPrice: "19.00", Inventory: 5636, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "700克"}}},
		},
	},
	{
		Id: "1135079", Name: "免浸泡，12种谷物一次同享，五谷米400克", Desc: "无需浸泡，同煮同熟",
		Price: "9.90", OldPrice: "9.90", CategoryId: "109206007", ImageSet: 5,
		Inventory: 36376235, SalesCount: 2023, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "400克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11350791", Price: "9.90", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "400克"}}},
		},
	},
	{
		Id: "1135080", Name: "加量50%不加价，贵州兴仁薏仁米600克", Desc: "粒粒饱满，颗颗香糯",
		Price: "19.00", OldPrice: "19.00", CategoryId: "109206007", ImageSet: 9,
		Inventory: 6985923, SalesCount: 2003, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "600克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11350801", Price: "19.00", OldPrice: "19.00", Inventory: 3916, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "600克"}}},
		},
	},
	{
		Id: "1135081", Name: "紫米410克", Desc: "一年一熟的御田胭脂米",
		Price: "19.00", OldPrice: "19.00", CategoryId: "109206007", ImageSet: 9,
		Inventory: 6207538, SalesCount: 2183, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "410克"}}},
		},
		Skus: []entity.Sku{
			{Id: "11350811", Price: "19.00", OldPrice: "19.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "410克"}}},
		},
	},
	{
		Id: "1269010", Name: "什锦素食粥米500克", Desc: "谷香米糯，营养美味",
		Price: "9.90", OldPrice: "9.90", CategoryId: "109206007", ImageSet: 5,
		Inventory: 10444189, SalesCount: 1681, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "500克"}}},
		},
		Skus: []entity.Sku{
			{Id: "12690101", Price: "9.90", OldPrice: "9.90", Inventory: 1483, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "500克"}}},
		},
	},
	{
		Id: "1270008", Name: "黄金玉粟粥米500克", Desc: "谷物缤纷，香甜软糯",
		Price: "9.90", OldPrice: "9.90", CategoryId: "109206007", ImageSet: 4,
		Inventory: 28891525, SalesCount: 1546, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "500克"}}},
		},
		Skus: []entity.Sku{
			{Id: "12700081", Price: "9.90", OldPrice: "9.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "500克"}}},
		},
	},
	{
		Id: "146201901", Name: "智利老牌名庄，梅洛干红750毫升", Desc: "智利名庄伊拉苏，经典品种甜美柔顺",
		Price: "9.07", OldPrice: "4.90", CategoryId: "109206007", ImageSet: 4,
		Inventory: 48966800, SalesCount: 7126, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "智利梅洛干红2020750mL"}, {Name: "礼袋（单支/双支均适用）"}, {Name: "智利梅洛干红2020750mL*2"}, {Name: "智利梅洛干红2020750mL*6"}}},
		},
		Skus: []entity.Sku{
			{Id: "1462019011", Price: "9.07", OldPrice: "4.90", Inventory: 4417, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "智利梅洛干红2020750mL"}}},
			{Id: "1462019012", Price: "9.07", OldPrice: "4.90", Inventory: 6966, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "智利梅洛干红2020750mL*6"}}},
			{Id: "1462019013", Price: "9.07", OldPrice: "4.90", Inventory: 9442, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "智利梅洛干红2020750mL*2"}}},
			{Id: "1462019014", Price: "9.07", OldPrice: "4.90", Inventory: 4069, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "礼袋（单支/双支均适用）"}}},
		},
	},
	{
		Id: "147100201", Name: "列级名庄出品，法国普罗旺斯桃红750毫升", Desc: "普罗旺斯列级酒庄，优雅精致",
		Price: "9.26", OldPrice: "4.90", CategoryId: "109206007", ImageSet: 5,
		Inventory: 76922234, SalesCount: 311, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "礼袋（单支/双支均适用）"}, {Name: "普罗旺斯桃红2019750mL*2"}, {Name: "普罗旺斯桃红2019750mL*6"}, {Name: "普罗旺斯桃红2019750mL"}}},
		},
		Skus: []entity.Sku{
			{Id: "1471002011", Price: "9.26", OldPrice: "4.90", Inventory: 2210, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "普罗旺斯桃红2019750mL"}}},
			{Id: "1471002012", Price: "9.26", OldPrice: "4.90", Inventory: 3820, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "普罗旺斯桃红2019750mL*2"}}},
			{Id: "1471002013", Price: "9.26", OldPrice: "4.90", Inventory: 3135, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "礼袋（单支/双支均适用）"}}},
			{Id: "1471002014", Price: "9.26", OldPrice: "4.90", Inventory: 5417, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "普罗旺斯桃红2019750mL*6"}}},
		},
	},
	{
		Id: "150300101", Name: "全新升级，四川酸辣粉195克*6杯", Desc: "秘制酱包，配料丰富，爽弹滑口更巴适",
		Price: "133.17", OldPrice: "69.00", CategoryId: "109206007", ImageSet: 5,
		Inventory: 940505, SalesCount: 591, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "195克*6杯"}}},
		},
		Skus: []entity.Sku{
			{Id: "1503001011", Price: "133.17", OldPrice: "69.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "195克*6杯"}}},
		},
	},
	{
		Id: "150300401", Name: "三腌三榨地道江南小菜，榨菜丝60克*10袋", Desc: "脆嫩鲜香，江南风味",
		Price: "31.52", OldPrice: "16.00", CategoryId: "109206007", ImageSet: 7,
		Inventory: 19321569, SalesCount: 13245, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "10袋"}}},
		},
		Skus: []entity.Sku{
			{Id: "1503004011", Price: "31.52", OldPrice: "16.00", Inventory: 3410, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "10袋"}}},
		},
	},
	{
		Id: "150505201", Name: "百年名庄出品，法国南部干红750毫升", Desc: "法国原产，原瓶进口",
		Price: "9.85", OldPrice: "4.90", CategoryId: "109206007", ImageSet: 3,
		Inventory: 21590985, SalesCount: 2543, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "礼袋（单支/双支均适用）"}, {Name: "南法混酿干红2019750mL"}, {Name: "南法混酿干红2019750mL*6"}}},
		},
		Skus: []entity.Sku{
			{Id: "1505052011", Price: "9.85", OldPrice: "4.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "南法混酿干红2019750mL"}}},
			{Id: "1505052012", Price: "9.85", OldPrice: "4.90", Inventory: 301, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "南法混酿干红2019750mL*6"}}},
			{Id: "1505052013", Price: "9.85", OldPrice: "4.90", Inventory: 1010, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "礼袋（单支/双支均适用）"}}},
		},
	},
	{
		Id: "154500201", Name: "三分钟即享简餐，日式即食咖喱150克", Desc: "日式风味，甘香醇厚",
		Price: "30.75", OldPrice: "15.00", CategoryId: "109206007", ImageSet: 7,
		Inventory: 4643627, SalesCount: 7269, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "口味", Values: []entity.SpecValue{{Name: "草菇鸡肉味"}, {Name: "蔬菜牛肉味"}}},
		},
		Skus: []entity.Sku{
			{Id: "1545002011", Price: "30.75", OldPrice: "15.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "口味", ValueName: "草菇鸡肉味"}}},
			{Id: "1545002012", Price: "30.75", OldPrice: "15.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "口味", ValueName: "蔬菜牛肉味"}}},
		},
	},
	{
		Id: "154800701", Name: "川味牛肉辣椒酱190克", Desc: "辣香麻爽，地道川渝风味",
		Price: "54.34", OldPrice: "26.00", CategoryId: "109206007", ImageSet: 4,
		Inventory: 730234, SalesCount: 1455, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "川味果蔬辣椒酱190克"}, {Name: "川味牛肉辣椒酱190克"}}},
		},
		Skus: []entity.Sku{
			{Id: "1548007011", Price: "54.34", OldPrice: "26.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "川味牛肉辣椒酱190克"}}},
			{Id: "1548007012", Price: "54.34", OldPrice: "26.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "川味果蔬辣椒酱190克"}}},
		},
	},
	{
		Id: "166600901", Name: "多米尼加陈年朗姆酒700毫升", Desc: "陈年朗姆，香味芬芳",
		Price: "506.94", OldPrice: "298.00", CategoryId: "109206007", ImageSet: 2,
		Inventory: 10095770, SalesCount: 423, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "多米尼加陈年朗姆酒40度700mL"}}},
		},
		Skus: []entity.Sku{
			{Id: "1666009011", Price: "506.94", OldPrice: "298.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "多米尼加陈年朗姆酒40度700mL"}}},
		},
	},
	{
		Id: "169002201", Name: "现泡免煮，螺蛳粉370克*6盒", Desc: "柳州味道，酸爽香臭",
		Price: "169.26", OldPrice: "78.00", CategoryId: "109206007", ImageSet: 3,
		Inventory: 19165809, SalesCount: 3963, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "370克*6盒"}}},
		},
		Skus: []entity.Sku{
			{Id: "1690022011", Price: "169.26", OldPrice: "78.00", Inventory: 340, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "370克*6盒"}}},
		},
	},
	{
		Id: "169102401", Name: "地道卤香好味道，桂林鲜米粉245克*6盒", Desc: "无人工添加防腐剂，鲜嫩爽滑",
		Price: "152.49", OldPrice: "69.00", CategoryId: "109206007", ImageSet: 1,
		Inventory: 4818959, SalesCount: 2227, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "香菇牛肉味245克*6盒"}}},
		},
		Skus: []entity.Sku{
			{Id: "1691024011", Price: "152.49", OldPrice: "69.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "香菇牛肉味245克*6盒"}}},
		},
	},
	{
		Id: "338801801", Name: "组合装牛油300克+清油110克*2+番茄110克*2", Desc: "川渝火锅魂，地道重庆味",
		Price: "27.00", OldPrice: "12.00", CategoryId: "109206007", ImageSet: 4,
		Inventory: 14282775, SalesCount: 7877, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "番茄110克*2（每110克约2人份）"}, {Name: "清油110克*2（每110克约2人份）"}, {Name: "牛油300克(约2人份）"}, {Name: "清油110克*2+牛油300克+番茄110克*2组套装"}}},
		},
		Skus: []entity.Sku{
			{Id: "3388018011", Price: "27.00", OldPrice: "12.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "清油110克*2+牛油300克+番茄110克*2组套装"}}},
			{Id: "3388018012", Price: "27.00", OldPrice: "12.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "牛油300克(约2人份）"}}},
			{Id: "3388018013", Price: "27.00", OldPrice: "12.00", Inventory: 418, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "清油110克*2（每110克约2人份）"}}},
			{Id: "3388018014", Price: "27.00", OldPrice: "12.00", Inventory: 3856, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "番茄110克*2（每110克约2人份）"}}},
		},
	},
	{
		Id: "339802801", Name: "木桐正牌干红葡萄酒750毫升2016年", Desc: "波尔多五大名庄木桐正牌",
		Price: "17859.71", OldPrice: "7980.00", CategoryId: "109206007", ImageSet: 1,
		Inventory: 25199, SalesCount: 5, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "2016年JS100分"}}},
		},
		Skus: []entity.Sku{
			{Id: "3398028011", Price: "17859.71", OldPrice: "7980.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "2016年JS100分"}}},
		},
	},
	{
		Id: "1434006", Name: "平台智造零感蓝牙耳机", Desc: "超轻超小无感佩戴",
		Price: "59.00", OldPrice: "59.00", CategoryId: "1008006", ImageSet: 2,
		Inventory: 790579, SalesCount: 2468, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "幻夜灰"}}},
		},
		Skus: []entity.Sku{
			{Id: "14340061", Price: "59.00", OldPrice: "59.00", Inventory: 4652, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "幻夜灰"}}},
		},
	},
	{
		Id: "1649012", Name: "平台云音乐氧气有线入耳式耳机", Desc: "【11g轻盈佩戴】自然干净音质；三键线控，高清通话；简约设计，氧气美学，新增Type-C版本",
		Price: "99.00", OldPrice: "99.00", CategoryId: "1008006", ImageSet: 6,
		Inventory: 7771482, SalesCount: 23744, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "黑色Type-C版"}, {Name: "红色"}, {Name: "黑色"}, {Name: "绿色"}, {Name: "蓝色"}, {Name: "灰色Type-C版"}}},
		},
		Skus: []entity.Sku{
			{Id: "16490121", Price: "99.00", OldPrice: "99.00", Inventory: 6474, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "黑色"}}},
			{Id: "16490122", Price: "99.00", OldPrice: "99.00", Inventory: 8799, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "红色"}}},
			{Id: "16490123", Price: "99.00", OldPrice: "99.00", Inventory: 9448, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "蓝色"}}},
			{Id: "16490124", Price: "99.00", OldPrice: "99.00", Inventory: 3653, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "绿色"}}},
			{Id: "16490125", Price: "99.00", OldPrice: "99.00", Inventory: 5804, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "黑色Type-C版"}}},
			{Id: "16490126", Price: "99.00", OldPrice: "99.00", Inventory: 3817, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "灰色Type-C版"}}},
		},
	},
	{
		Id: "3806013", Name: "平台云音乐氧气立体声蓝牙头戴式触控耳机", Desc: "智能红心键，一键交互云音乐app；高通蓝牙5.0强信号，aptX无损音质体验；26小时长续航；Hi-res专业高解析认证；极简滑触设计，柔软亲肤蛋白皮耳罩，佩戴舒适",
		Price: "459.00", OldPrice: "459.00", CategoryId: "1008006", ImageSet: 6,
		Inventory: 1537349, SalesCount: 157, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "曜岩灰"}}},
		},
		Skus: []entity.Sku{
			{Id: "38060131", Price: "459.00", OldPrice: "459.00", Inventory: 6512, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜岩灰"}}},
		},
	},
	{
		Id: "3815023", Name: "久坐办公易肥胖，电动站立升降桌，带APP", Desc: "手机APP匹配最适高度，一键操作升降\n",
		Price: "999.00", OldPrice: "999.00", CategoryId: "1008006", ImageSet: 5,
		Inventory: 4488816, SalesCount: 3, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "38150231", Price: "999.00", OldPrice: "999.00", Inventory: 7981, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "白色"}}},
		},
	},
	{
		Id: "3842020", Name: "平台云音乐真无线蓝牙耳机Lite版", Desc: "蓝牙5.0低功耗20小时续航；三频均衡，干净音质；IPX5防水设计，纳米涂层；陶瓷天线，信号更强大",
		Price: "159.00", OldPrice: "159.00", CategoryId: "1008006", ImageSet: 5,
		Inventory: 7117241, SalesCount: 13214, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "银盐白升级版plus"}, {Name: "浆果红升级版plus"}, {Name: "曜岩灰升级版plus"}, {Name: "曜岩灰"}, {Name: "银盐白"}, {Name: "浆果红"}}},
		},
		Skus: []entity.Sku{
			{Id: "38420201", Price: "159.00", OldPrice: "159.00", Inventory: 2992, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜岩灰"}}},
			{Id: "38420202", Price: "159.00", OldPrice: "159.00", Inventory: 8360, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "银盐白"}}},
			{Id: "38420203", Price: "159.00", OldPrice: "159.00", Inventory: 4749, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "浆果红"}}},
			{Id: "38420204", Price: "159.00", OldPrice: "159.00", Inventory: 2063, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜岩灰升级版"}}},
			{Id: "38420205", Price: "159.00", OldPrice: "159.00", Inventory: 5801, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "银盐白升级版"}}},
			{Id: "38420206", Price: "159.00", OldPrice: "159.00", Inventory: 1309, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "浆果红升级版"}}},
		},
	},
	{
		Id: "3989748", Name: "善谋者得天下，三国杀桌游", Desc: "宅家娱乐神器，竞技社交合一",
		Price: "128.00", OldPrice: "128.00", CategoryId: "1008006", ImageSet: 4,
		Inventory: 2482631, SalesCount: 97, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "三国杀国战典藏2019版"}, {Name: "三国杀2020珍藏版"}}},
		},
		Skus: []entity.Sku{
			{Id: "39897481", Price: "128.00", OldPrice: "128.00", Inventory: 5699, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "三国杀国战典藏2019版"}}},
			{Id: "39897482", Price: "128.00", OldPrice: "128.00", Inventory: 3328, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "三国杀2020珍藏版"}}},
		},
	},
	{
		Id: "3990582", Name: "airline真无线耳机，空气感佩戴，全新升级", Desc: "音乐工匠打造，高保真音质",
		Price: "189.00", OldPrice: "189.00", CategoryId: "1008006", ImageSet: 7,
		Inventory: 1776566, SalesCount: 706, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "39905821", Price: "189.00", OldPrice: "189.00", Inventory: 5305, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "白色"}}},
			{Id: "39905822", Price: "189.00", OldPrice: "189.00", Inventory: 1592, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}}},
		},
	},
	{
		Id: "3990740", Name: "发现隐藏角落的摄像头，多功能红外探测仪", Desc: "红外探测声光报警小巧便携",
		Price: "99.00", OldPrice: "99.00", CategoryId: "1008006", ImageSet: 7,
		Inventory: 56062314, SalesCount: 62, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "39907401", Price: "99.00", OldPrice: "99.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}}},
			{Id: "39907402", Price: "99.00", OldPrice: "99.00", Inventory: 2025, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "白色"}}},
		},
	},
	{
		Id: "111100201", Name: "剪出精致感，金致圆柄复古剪刀", Desc: "轻薄设计，简约大方",
		Price: "11.98", OldPrice: "9.90", CategoryId: "1008006", ImageSet: 8,
		Inventory: 4830210, SalesCount: 6315, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "磨砂黑2件装"}, {Name: "金色2件装"}, {Name: "磨砂黑"}, {Name: "金色"}}},
		},
		Skus: []entity.Sku{
			{Id: "1111002011", Price: "11.98", OldPrice: "9.90", Inventory: 7745, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "磨砂黑"}}},
			{Id: "1111002012", Price: "11.98", OldPrice: "9.90", Inventory: 8987, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "金色"}}},
			{Id: "1111002013", Price: "11.98", OldPrice: "9.90", Inventory: 8821, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "磨砂黑2件装"}}},
			{Id: "1111002014", Price: "11.98", OldPrice: "9.90", Inventory: 185, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "金色2件装"}}},
		},
	},
	{
		Id: "111502401", Name: "MFi认证苹果快充数据线（1.2米/2米）", Desc: "MFi苹果官方认证极速充电",
		Price: "62.38", OldPrice: "49.90", CategoryId: "1008006", ImageSet: 7,
		Inventory: 6681840, SalesCount: 4135, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "线长", Values: []entity.SpecValue{{Name: "2米（3件装）USB接口"}, {Name: "2米（USB接口）"}, {Name: "1.2米（USB接口）"}, {Name: "1.2米（2件装）USB接口"}, {Name: "2米+12W双口充电器"}, {Name: "1.2米+12W双口充电器"}}},
		},
		Skus: []entity.Sku{
			{Id: "1115024011", Price: "62.38", OldPrice: "49.90", Inventory: 8444, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "2米（USB接口）"}}},
			{Id: "1115024012", Price: "62.38", OldPrice: "49.90", Inventory: 7118, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "1.2米+12W双口充电器"}}},
			{Id: "1115024013", Price: "62.38", OldPrice: "49.90", Inventory: 5183, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "2米+12W双口充电器"}}},
			{Id: "1115024014", Price: "62.38", OldPrice: "49.90", Inventory: 7723, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "1.2米（USB接口）"}}},
			{Id: "1115024015", Price: "62.38", OldPrice: "49.90", Inventory: 5519, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "2米（3件装）USB接口"}}},
			{Id: "1115024016", Price: "62.38", OldPrice: "49.90", Inventory: 7696, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "1.2米（2件装）USB接口"}}},
		},
	},
	{
		Id: "114302101", Name: "新增iPhone13型号，超薄空气感手机壳", Desc: "0.4mm纸一样薄磨砂手感",
		Price: "15.35", OldPrice: "13.90", CategoryId: "1008006", ImageSet: 1,
		Inventory: 23747504, SalesCount: 9058, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "iPhone13系列清透黑+手机玻璃膜"}, {Name: "iPhone13系列纯净白+手机玻璃膜"}, {Name: "清透黑"}, {Name: "纯净白"}, {Name: "清透黑+手机玻璃膜"}, {Name: "纯净白+手机玻璃膜"}}},
			{Name: "型号", Values: []entity.SpecValue{{Name: "iPhone13Pro"}, {Name: "iPhone13ProMax"}, {Name: "iPhone13Mini"}, {Name: "iPhone13"}, {Name: "iPhone12/Pro通用"}, {Name: "iPhoneXSMax"}}},
		},
		Skus: []entity.Sku{
			{Id: "1143021011", Price: "15.35", OldPrice: "13.90", Inventory: 2803, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "清透黑"}, {Name: "型号", ValueName: "iPhone11Pro"}}},
			{Id: "1143021012", Price: "15.35", OldPrice: "13.90", Inventory: 8015, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "纯净白"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "1143021013", Price: "15.35", OldPrice: "13.90", Inventory: 4032, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "清透黑"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "1143021014", Price: "15.35", OldPrice: "13.90", Inventory: 2246, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "纯净白+手机玻璃膜"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "1143021015", Price: "15.35", OldPrice: "13.90", Inventory: 5550, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "清透黑+手机玻璃膜"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "1143021016", Price: "15.35", OldPrice: "13.90", Inventory: 6360, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "纯净白"}, {Name: "型号", ValueName: "iPhone13Mini"}}},
		},
	},
	{
		Id: "119302701", Name: "MFI认证苹果快充数据线", Desc: "网易智造苹果快充数据线（1米升级加固版）",
		Price: "65.17", OldPrice: "49.00", CategoryId: "1008006", ImageSet: 8,
		Inventory: 7724055, SalesCount: 10200, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "线长", Values: []entity.SpecValue{{Name: "1米（升级加固版）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1193027011", Price: "65.17", OldPrice: "49.00", Inventory: 4895, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "1米（升级加固版）"}}},
		},
	},
	{
		Id: "122300201", Name: "MFi认证苹果快充编织数据线（1.2米）", Desc: "MFi认证原装芯片强韧编织",
		Price: "68.36", OldPrice: "49.90", CategoryId: "1008006", ImageSet: 5,
		Inventory: 226865610, SalesCount: 2691, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "夜黑+银白（两件装）"}, {Name: "夜黑"}, {Name: "银白"}}},
			{Name: "长度", Values: []entity.SpecValue{{Name: "升级加固加长版（1.2米）+12W双口充电器"}, {Name: "升级加固加长版（1.2米）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1223002011", Price: "68.36", OldPrice: "49.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "银白"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）+12W双口充电器"}}},
			{Id: "1223002012", Price: "68.36", OldPrice: "49.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "夜黑"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）+12W双口充电器"}}},
			{Id: "1223002013", Price: "68.36", OldPrice: "49.90", Inventory: 8772, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "夜黑+银白（两件装）"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）+12W双口充电器"}}},
			{Id: "1223002014", Price: "68.36", OldPrice: "49.90", Inventory: 4436, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "银白"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）"}}},
			{Id: "1223002015", Price: "68.36", OldPrice: "49.90", Inventory: 7942, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "夜黑"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）"}}},
		},
	},
	{
		Id: "136901201", Name: "拼单神器，平台智造双子超性能电池", Desc: "时尚双子，全新A5电池技术，超长持久耐用",
		Price: "11.14", OldPrice: "9.00", CategoryId: "1008006", ImageSet: 3,
		Inventory: 217390503, SalesCount: 14350, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑白"}}},
			{Name: "电池类型", Values: []entity.SpecValue{{Name: "5号电池5套装（共40粒）"}, {Name: "7号电池5套装（共40粒）"}, {Name: "5号电池（8粒装）"}, {Name: "7号电池（8粒装）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1369012011", Price: "11.14", OldPrice: "9.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑白"}, {Name: "电池类型", ValueName: "5号电池（8粒装）"}}},
			{Id: "1369012012", Price: "11.14", OldPrice: "9.00", Inventory: 2860, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑白"}, {Name: "电池类型", ValueName: "7号电池（8粒装）"}}},
			{Id: "1369012013", Price: "11.14", OldPrice: "9.00", Inventory: 8872, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑白"}, {Name: "电池类型", ValueName: "5号电池5套装（共40粒）"}}},
			{Id: "1369012014", Price: "11.14", OldPrice: "9.00", Inventory: 6688, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑白"}, {Name: "电池类型", ValueName: "7号电池5套装（共40粒）"}}},
		},
	},
	{
		Id: "140600801", Name: "平台智造小方盒智能插线板-Pro版", Desc: "内外兼修的充电利器，以一抵五，差旅标配",
		Price: "114.55", OldPrice: "79.00", CategoryId: "1008006", ImageSet: 3,
		Inventory: 1732685, SalesCount: 191, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "1406008011", Price: "114.55", OldPrice: "79.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "白色"}}},
		},
	},
	{
		Id: "145801101", Name: "谱写爱的篇章，莫扎特钢笔墨水礼盒", Desc: "谱写爱的乐章",
		Price: "131.12", OldPrice: "88.00", CategoryId: "1008006", ImageSet: 2,
		Inventory: 425130, SalesCount: 981, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "莫扎特红色礼盒"}}},
		},
		Skus: []entity.Sku{
			{Id: "1458011011", Price: "131.12", OldPrice: "88.00", Inventory: 2800, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "莫扎特红色礼盒"}}},
		},
	},
	{
		Id: "148001501", Name: "双Type-C接口手机笔记本充电线（1米/2米）", Desc: "2米加长，远程充电，差旅必备",
		Price: "35.04", OldPrice: "22.90", CategoryId: "1008006", ImageSet: 4,
		Inventory: 86144457, SalesCount: 3096, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "（新款）5A/2M"}, {Name: "（新款）5A/1M"}, {Name: "5A/1米"}}},
		},
		Skus: []entity.Sku{
			{Id: "1480015011", Price: "35.04", OldPrice: "22.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "5A/1米"}}},
			{Id: "1480015012", Price: "35.04", OldPrice: "22.90", Inventory: 1702, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "（新款）5A/1M"}}},
			{Id: "1480015013", Price: "35.04", OldPrice: "22.90", Inventory: 2568, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "（新款）5A/2M"}}},
		},
	},
	{
		Id: "148401601", Name: "新增iPhone13型号，编织纹手机壳", Desc: "会呼吸的手机壳,iPhone13系列惊艳亮相",
		Price: "18.68", OldPrice: "13.90", CategoryId: "1008006", ImageSet: 5,
		Inventory: 29280375, SalesCount: 2352, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "深海蓝"}, {Name: "曜石黑"}, {Name: "iPhone13系列深海蓝+手机玻璃膜"}, {Name: "iPhone13系列曜石黑+手机玻璃膜"}, {Name: "深海蓝+手机玻璃膜"}, {Name: "曜石黑+手机玻璃膜"}}},
			{Name: "型号", Values: []entity.SpecValue{{Name: "iPhone13ProMax"}, {Name: "iPhone13Pro"}, {Name: "iPhone13"}, {Name: "iPhone12ProMax"}, {Name: "iPhone12/Pro通用"}, {Name: "iPhone12Mini"}}},
		},
		Skus: []entity.Sku{
			{Id: "1484016011", Price: "18.68", OldPrice: "13.90", Inventory: 2961, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜石黑"}, {Name: "型号", ValueName: "iPhone11"}}},
			{Id: "1484016012", Price: "18.68", OldPrice: "13.90", Inventory: 2731, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜石黑"}, {Name: "型号", ValueName: "iPhone11Pro"}}},
			{Id: "1484016013", Price: "18.68", OldPrice: "13.90", Inventory: 7436, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜石黑"}, {Name: "型号", ValueName: "iPhone12Mini"}}},
			{Id: "1484016014", Price: "18.68", OldPrice: "13.90", Inventory: 7800, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "深海蓝"}, {Name: "型号", ValueName: "iPhone12Mini"}}},
			{Id: "1484016015", Price: "18.68", OldPrice: "13.90", Inventory: 1421, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜石黑"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "1484016016", Price: "18.68", OldPrice: "13.90", Inventory: 1529, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "深海蓝"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
		},
	},
	{
		Id: "151200001", Name: "用心记录每一句诗，飞鸟集钢笔本册文具礼盒", Desc: "谱写情谊之歌",
		Price: "143.29", OldPrice: "89.00", CategoryId: "1008006", ImageSet: 8,
		Inventory: 3461631, SalesCount: 260, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "飞鸟集"}}},
		},
		Skus: []entity.Sku{
			{Id: "1512000011", Price: "143.29", OldPrice: "89.00", Inventory: 6836, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "飞鸟集"}}},
		},
	},
	{
		Id: "155304001", Name: "平台智造三合一磁吸车载支架", Desc: "带有隐形安全锤和割刀的手机支架！新增香薰版本！",
		Price: "16.34", OldPrice: "9.90", CategoryId: "1008006", ImageSet: 2,
		Inventory: 735057, SalesCount: 1584, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色-普通版"}, {Name: "引磁片（黑色5片装）"}}},
		},
		Skus: []entity.Sku{
			{Id: "1553040011", Price: "16.34", OldPrice: "9.90", Inventory: 3283, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色-普通版"}}},
			{Id: "1553040012", Price: "16.34", OldPrice: "9.90", Inventory: 1976, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "引磁片（黑色5片装）"}}},
		},
	},
	{
		Id: "1369012", Name: "拼单神器，平台智造双子超性能电池", Desc: "时尚双子，全新A5电池技术，超长持久耐用",
		Price: "7.90", OldPrice: "9.00", CategoryId: "1022000", ImageSet: 2,
		Inventory: 217390503, SalesCount: 14350, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑白"}}},
			{Name: "电池类型", Values: []entity.SpecValue{{Name: "5号电池5套装（共40粒）"}, {Name: "7号电池5套装（共40粒）"}, {Name: "5号电池（8粒装）"}, {Name: "7号电池（8粒装）"}}},
		},
		Skus: []entity.Sku{
			{Id: "13690121", Price: "7.90", OldPrice: "9.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑白"}, {Name: "电池类型", ValueName: "5号电池（8粒装）"}}},
			{Id: "13690122", Price: "7.90", OldPrice: "9.00", Inventory: 2860, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑白"}, {Name: "电池类型", ValueName: "7号电池（8粒装）"}}},
			{Id: "13690123", Price: "7.90", OldPrice: "9.00", Inventory: 8872, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑白"}, {Name: "电池类型", ValueName: "5号电池5套装（共40粒）"}}},
			{Id: "13690124", Price: "7.90", OldPrice: "9.00", Inventory: 6688, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑白"}, {Name: "电池类型", ValueName: "7号电池5套装（共40粒）"}}},
		},
	},
	{
		Id: "1406008", Name: "平台智造小方盒智能插线板-Pro版", Desc: "内外兼修的充电利器，以一抵五，差旅标配",
		Price: "79.00", OldPrice: "79.00", CategoryId: "1022000", ImageSet: 5,
		Inventory: 1732685, SalesCount: 191, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "14060081", Price: "79.00", OldPrice: "79.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "白色"}}},
		},
	},
	{
		Id: "1569014", Name: "出差旅行必备神器，多国通用转换插头", Desc: "新增PD45W电脑快充款，电脑、手机、ipad快充1个搞定。",
		Price: "115.00", OldPrice: "115.00", CategoryId: "1022000", ImageSet: 3,
		Inventory: 26682852, SalesCount: 53, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "PD45W快充款"}}},
		},
		Skus: []entity.Sku{
			{Id: "15690141", Price: "115.00", OldPrice: "115.00", Inventory: 4975, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "PD45W快充款"}}},
		},
	},
	{
		Id: "3394027", Name: "平台有道翻译王2.0pro", Desc: "差旅学习必备，离线翻译神器",
		Price: "998.00", OldPrice: "1388.00", CategoryId: "1022000", ImageSet: 6,
		Inventory: 664127, SalesCount: 99, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "火焰红"}}},
		},
		Skus: []entity.Sku{
			{Id: "33940271", Price: "998.00", OldPrice: "1388.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "火焰红"}}},
		},
	},
	{
		Id: "3464062", Name: "办公居家必备，3A3U智能插线板", Desc: "高颜值插线板，办公居家必备",
		Price: "59.00", OldPrice: "59.00", CategoryId: "1022000", ImageSet: 5,
		Inventory: 10267245, SalesCount: 2609, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "34640621", Price: "59.00", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "白色"}}},
		},
	},
	{
		Id: "3486000", Name: "平台有道口袋打印机GT1", Desc: "便携打印，配热敏纸一卷",
		Price: "16.90", OldPrice: "16.90", CategoryId: "1022000", ImageSet: 7,
		Inventory: 137930235, SalesCount: 319, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "官方不干胶热敏纸3卷装"}, {Name: "官方热敏纸3卷装"}, {Name: "官方彩色热敏纸3卷装"}, {Name: "口袋打印机"}}},
		},
		Skus: []entity.Sku{
			{Id: "34860001", Price: "16.90", OldPrice: "16.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "口袋打印机"}}},
			{Id: "34860002", Price: "16.90", OldPrice: "16.90", Inventory: 4896, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "官方不干胶热敏纸3卷装"}}},
			{Id: "34860003", Price: "16.90", OldPrice: "16.90", Inventory: 3826, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "官方热敏纸3卷装"}}},
			{Id: "34860004", Price: "16.90", OldPrice: "16.90", Inventory: 1083, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "官方彩色热敏纸3卷装"}}},
		},
	},
	{
		Id: "3487028", Name: "罗永浩推荐款！平台智造轻薄无线充电器", Desc: "苹果7.5W快充三星快充",
		Price: "59.00", OldPrice: "59.00", CategoryId: "1022000", ImageSet: 5,
		Inventory: 61436205, SalesCount: 3410, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "10W*深空黑"}, {Name: "15W*深空黑"}}},
		},
		Skus: []entity.Sku{
			{Id: "34870281", Price: "59.00", OldPrice: "59.00", Inventory: 4987, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "10W*深空黑"}}},
			{Id: "34870282", Price: "59.00", OldPrice: "59.00", Inventory: 8831, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "15W*深空黑"}}},
		},
	},
	{
		Id: "3844032", Name: "平台有道翻译王青春版", Desc: "沟通无障碍，学习更轻松",
		Price: "799.00", OldPrice: "999.00", CategoryId: "1022000", ImageSet: 9,
		Inventory: 886445, SalesCount: 63, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "38440321", Price: "799.00", OldPrice: "999.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "白色"}}},
		},
	},
	{
		Id: "143400601", Name: "平台智造零感蓝牙耳机", Desc: "超轻超小无感佩戴",
		Price: "83.19", OldPrice: "59.00", CategoryId: "1022000", ImageSet: 6,
		Inventory: 790579, SalesCount: 2468, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "幻夜灰"}}},
		},
		Skus: []entity.Sku{
			{Id: "1434006011", Price: "83.19", OldPrice: "59.00", Inventory: 4652, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "幻夜灰"}}},
		},
	},
	{
		Id: "155405201", Name: "3D全屏高清iPhone手机钢化玻璃膜", Desc: "进口材料，偏执工艺，玻璃潮流！",
		Price: "64.35", OldPrice: "39.00", CategoryId: "1022000", ImageSet: 7,
		Inventory: 91511479, SalesCount: 346, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑"}}},
			{Name: "型号", Values: []entity.SpecValue{{Name: "iPhoneXsMax/11ProMax通用一片装"}, {Name: "iPhoneX/Xs/11Pro通用两片装"}, {Name: "iPhoneXr/11通用两片装"}, {Name: "iPhoneXsMax/11ProMax通用两片装"}}},
		},
		Skus: []entity.Sku{
			{Id: "1554052011", Price: "64.35", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑"}, {Name: "型号", ValueName: "iPhoneXsMax/11ProMax通用一片装"}}},
			{Id: "1554052012", Price: "64.35", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑"}, {Name: "型号", ValueName: "iPhoneX/Xs/11Pro通用两片装"}}},
			{Id: "1554052013", Price: "64.35", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑"}, {Name: "型号", ValueName: "iPhoneXr/11通用两片装"}}},
			{Id: "1554052014", Price: "64.35", OldPrice: "39.00", Inventory: 5725, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑"}, {Name: "型号", ValueName: "iPhoneXsMax/11ProMax通用两片装"}}},
		},
	},
	{
		Id: "164901201", Name: "平台云音乐氧气有线入耳式耳机", Desc: "【11g轻盈佩戴】自然干净音质；三键线控，高清通话；简约设计，氧气美学，新增Type-C版本",
		Price: "167.31", OldPrice: "99.00", CategoryId: "1022000", ImageSet: 2,
		Inventory: 7771482, SalesCount: 23744, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "黑色Type-C版"}, {Name: "红色"}, {Name: "黑色"}, {Name: "绿色"}, {Name: "蓝色"}, {Name: "灰色Type-C版"}}},
		},
		Skus: []entity.Sku{
			{Id: "1649012011", Price: "167.31", OldPrice: "99.00", Inventory: 6474, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "黑色"}}},
			{Id: "1649012012", Price: "167.31", OldPrice: "99.00", Inventory: 8799, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "红色"}}},
			{Id: "1649012013", Price: "167.31", OldPrice: "99.00", Inventory: 9448, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "蓝色"}}},
			{Id: "1649012014", Price: "167.31", OldPrice: "99.00", Inventory: 3653, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "绿色"}}},
			{Id: "1649012015", Price: "167.31", OldPrice: "99.00", Inventory: 5804, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "黑色Type-C版"}}},
			{Id: "1649012016", Price: "167.31", OldPrice: "99.00", Inventory: 3817, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "灰色Type-C版"}}},
		},
	},
	{
		Id: "167401701", Name: "汽车全包围双层定制脚垫", Desc: "专属定制，版型精准",
		Price: "949.77", OldPrice: "599.00", CategoryId: "1022000", ImageSet: 4,
		Inventory: 672078, SalesCount: 199, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "深棕色"}}},
		},
		Skus: []entity.Sku{
			{Id: "1674017011", Price: "949.77", OldPrice: "599.00", Inventory: 4327, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}}},
			{Id: "1674017012", Price: "949.77", OldPrice: "599.00", Inventory: 700, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "深棕色"}}},
		},
	},
	{
		Id: "344004201", Name: "超细纤维擦车厨房多用清洁抹布", Desc: "超细纤维，清洁加倍不伤车身",
		Price: "38.76", OldPrice: "21.90", CategoryId: "1022000", ImageSet: 9,
		Inventory: 2031601, SalesCount: 3449, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "3包装（6条*3）"}, {Name: "6条装"}}},
		},
		Skus: []entity.Sku{
			{Id: "3440042011", Price: "38.76", OldPrice: "21.90", Inventory: 6975, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "3包装（6条*3）"}}},
			{Id: "3440042012", Price: "38.76", OldPrice: "21.90", Inventory: 7162, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "6条装"}}},
		},
	},
	{
		Id: "346802401", Name: "意外设计便携钢笔花信礼盒", Desc: "生活的美，诗人的心\n4.16-4.19号停止发货",
		Price: "720.38", OldPrice: "398.00", CategoryId: "1022000", ImageSet: 9,
		Inventory: 1959049, SalesCount: 126, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "红色礼盒黑檀木"}, {Name: "红色礼盒红花梨木"}}},
		},
		Skus: []entity.Sku{
			{Id: "3468024011", Price: "720.38", OldPrice: "398.00", Inventory: 8391, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "红色礼盒黑檀木"}}},
			{Id: "3468024012", Price: "720.38", OldPrice: "398.00", Inventory: 3329, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "红色礼盒红花梨木"}}},
		},
	},
	{
		Id: "347400201", Name: "平台云音乐车载蓝牙播放器快充版", Desc: "【经典升级】双口USB输出；充电安全保护；支持MIC；蓝牙免提，一键通话；多功能旋转按钮，简便操作",
		Price: "183.15", OldPrice: "99.00", CategoryId: "1022000", ImageSet: 2,
		Inventory: 1395730, SalesCount: 2797, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "红色"}}},
		},
		Skus: []entity.Sku{
			{Id: "3474002011", Price: "183.15", OldPrice: "99.00", Inventory: 5414, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}}},
			{Id: "3474002012", Price: "183.15", OldPrice: "99.00", Inventory: 4487, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "红色"}}},
		},
	},
	{
		Id: "349902401", Name: "创意金属立体拼酷模型", Desc: "凤舞龙翔呈现华丽视觉",
		Price: "298.62", OldPrice: "158.00", CategoryId: "1022000", ImageSet: 8,
		Inventory: 2430364, SalesCount: 184, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "花轿"}, {Name: "凤冠"}, {Name: "花轿（配专业工具）"}, {Name: "凤冠（配专业工具）"}}},
		},
		Skus: []entity.Sku{
			{Id: "3499024011", Price: "298.62", OldPrice: "158.00", Inventory: 9851, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "花轿"}}},
			{Id: "3499024012", Price: "298.62", OldPrice: "158.00", Inventory: 1867, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "凤冠"}}},
			{Id: "3499024013", Price: "298.62", OldPrice: "158.00", Inventory: 349, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "花轿（配专业工具）"}}},
			{Id: "3499024014", Price: "298.62", OldPrice: "158.00", Inventory: 1051, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "凤冠（配专业工具）"}}},
		},
	},
	{
		Id: "350600501", Name: "意外设计小时光便携钢笔", Desc: "精致与优雅随身藏\n4.16-4.19号停止发货",
		Price: "633.04", OldPrice: "328.00", CategoryId: "1022000", ImageSet: 1,
		Inventory: 776985, SalesCount: 51, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑檀木F尖"}}},
		},
		Skus: []entity.Sku{
			{Id: "3506005011", Price: "633.04", OldPrice: "328.00", Inventory: 4628, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑檀木F尖"}}},
		},
	},
	{
		Id: "352902201", Name: "书源彩色按动中性笔", Desc: "化繁为简，书写本源",
		Price: "27.38", OldPrice: "13.90", CategoryId: "1022000", ImageSet: 4,
		Inventory: 4950315, SalesCount: 5267, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "莫兰迪2代"}, {Name: "国风贰5色装"}, {Name: "彩色替芯10支装"}, {Name: "黑色替芯10支装"}, {Name: "莫兰迪"}, {Name: "国风壹5色装"}}},
		},
		Skus: []entity.Sku{
			{Id: "3529022011", Price: "27.38", OldPrice: "13.90", Inventory: 9261, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "国风贰5色装"}}},
			{Id: "3529022012", Price: "27.38", OldPrice: "13.90", Inventory: 4662, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "莫兰迪"}}},
			{Id: "3529022013", Price: "27.38", OldPrice: "13.90", Inventory: 719, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "莫兰迪2代"}}},
			{Id: "3529022014", Price: "27.38", OldPrice: "13.90", Inventory: 1968, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色替芯10支装"}}},
			{Id: "3529022015", Price: "27.38", OldPrice: "13.90", Inventory: 7908, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "彩色替芯10支装"}}},
			{Id: "3529022016", Price: "27.38", OldPrice: "13.90", Inventory: 1935, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "国风壹5色装"}}},
		},
	},
	{
		Id: "353302001", Name: "iPhone13/12系列PD20W高速快充数据线", Desc: "MFI官方认证，PD闪电快充",
		Price: "98.49", OldPrice: "49.00", CategoryId: "1022000", ImageSet: 3,
		Inventory: 9791114, SalesCount: 2531, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "标线白色"}, {Name: "弯头编织线蓝色"}, {Name: "弯头编织线黑色"}}},
			{Name: "长度", Values: []entity.SpecValue{{Name: "2米（接口请2次确认，不是USB口！）"}, {Name: "1.2米（接口请2次确认，不是USB口！）"}}},
		},
		Skus: []entity.Sku{
			{Id: "3533020011", Price: "98.49", OldPrice: "49.00", Inventory: 336, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "标线白色"}, {Name: "长度", ValueName: "1.2米（接口请2次确认，不是USB口！）"}}},
			{Id: "3533020012", Price: "98.49", OldPrice: "49.00", Inventory: 7913, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "弯头编织线黑色"}, {Name: "长度", ValueName: "1.2米（接口请2次确认，不是USB口！）"}}},
			{Id: "3533020013", Price: "98.49", OldPrice: "49.00", Inventory: 7666, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "标线白色"}, {Name: "长度", ValueName: "2米（接口请2次确认，不是USB口！）"}}},
			{Id: "3533020014", Price: "98.49", OldPrice: "49.00", Inventory: 4331, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "弯头编织线蓝色"}, {Name: "长度", ValueName: "1.2米（接口请2次确认，不是USB口！）"}}},
		},
	},
	{
		Id: "380601301", Name: "平台云音乐氧气立体声蓝牙头戴式触控耳机", Desc: "智能红心键，一键交互云音乐app；高通蓝牙5.0强信号，aptX无损音质体验；26小时长续航；Hi-res专业高解析认证；极简滑触设计，柔软亲肤蛋白皮耳罩，佩戴舒适",
		Price: "940.95", OldPrice: "459.00", CategoryId: "1022000", ImageSet: 3,
		Inventory: 1537349, SalesCount: 157, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "曜岩灰"}}},
		},
		Skus: []entity.Sku{
			{Id: "3806013011", Price: "940.95", OldPrice: "459.00", Inventory: 6512, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜岩灰"}}},
		},
	},
	{
		Id: "1115024", Name: "MFi认证苹果快充数据线（1.2米/2米）", Desc: "MFi苹果官方认证极速充电",
		Price: "49.90", OldPrice: "49.90", CategoryId: "109243035", ImageSet: 8,
		Inventory: 6681840, SalesCount: 4135, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "线长", Values: []entity.SpecValue{{Name: "2米（3件装）USB接口"}, {Name: "2米（USB接口）"}, {Name: "1.2米（USB接口）"}, {Name: "1.2米（2件装）USB接口"}, {Name: "2米+12W双口充电器"}, {Name: "1.2米+12W双口充电器"}}},
		},
		Skus: []entity.Sku{
			{Id: "11150241", Price: "49.90", OldPrice: "49.90", Inventory: 8444, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "2米（USB接口）"}}},
			{Id: "11150242", Price: "49.90", OldPrice: "49.90", Inventory: 7118, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "1.2米+12W双口充电器"}}},
			{Id: "11150243", Price: "49.90", OldPrice: "49.90", Inventory: 5183, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "2米+12W双口充电器"}}},
			{Id: "11150244", Price: "49.90", OldPrice: "49.90", Inventory: 7723, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "1.2米（USB接口）"}}},
			{Id: "11150245", Price: "49.90", OldPrice: "49.90", Inventory: 5519, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "2米（3件装）USB接口"}}},
			{Id: "11150246", Price: "49.90", OldPrice: "49.90", Inventory: 7696, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "1.2米（2件装）USB接口"}}},
		},
	},
	{
		Id: "1143021", Name: "新增iPhone13型号，超薄空气感手机壳", Desc: "0.4mm纸一样薄磨砂手感",
		Price: "11.90", OldPrice: "13.90", CategoryId: "109243035", ImageSet: 9,
		Inventory: 23747504, SalesCount: 9058, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "iPhone13系列清透黑+手机玻璃膜"}, {Name: "iPhone13系列纯净白+手机玻璃膜"}, {Name: "清透黑"}, {Name: "纯净白"}, {Name: "清透黑+手机玻璃膜"}, {Name: "纯净白+手机玻璃膜"}}},
			{Name: "型号", Values: []entity.SpecValue{{Name: "iPhone13Pro"}, {Name: "iPhone13ProMax"}, {Name: "iPhone13Mini"}, {Name: "iPhone13"}, {Name: "iPhone12/Pro通用"}, {Name: "iPhoneXSMax"}}},
		},
		Skus: []entity.Sku{
			{Id: "11430211", Price: "11.90", OldPrice: "13.90", Inventory: 2803, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "清透黑"}, {Name: "型号", ValueName: "iPhone11Pro"}}},
			{Id: "11430212", Price: "11.90", OldPrice: "13.90", Inventory: 8015, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "纯净白"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "11430213", Price: "11.90", OldPrice: "13.90", Inventory: 4032, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "清透黑"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "11430214", Price: "11.90", OldPrice: "13.90", Inventory: 2246, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "纯净白+手机玻璃膜"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "11430215", Price: "11.90", OldPrice: "13.90", Inventory: 5550, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "清透黑+手机玻璃膜"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "11430216", Price: "11.90", OldPrice: "13.90", Inventory: 6360, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "纯净白"}, {Name: "型号", ValueName: "iPhone13Mini"}}},
		},
	},
	{
		Id: "1193027", Name: "MFI认证苹果快充数据线", Desc: "网易智造苹果快充数据线（1米升级加固版）",
		Price: "49.00", OldPrice: "49.00", CategoryId: "109243035", ImageSet: 4,
		Inventory: 7724055, SalesCount: 10200, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "线长", Values: []entity.SpecValue{{Name: "1米（升级加固版）"}}},
		},
		Skus: []entity.Sku{
			{Id: "11930271", Price: "49.00", OldPrice: "49.00", Inventory: 4895, Specs: []entity.SkuSpec{{Name: "线长", ValueName: "1米（升级加固版）"}}},
		},
	},
	{
		Id: "1223002", Name: "MFi认证苹果快充编织数据线（1.2米）", Desc: "MFi认证原装芯片强韧编织",
		Price: "49.90", OldPrice: "49.90", CategoryId: "109243035", ImageSet: 1,
		Inventory: 226865610, SalesCount: 2691, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "夜黑+银白（两件装）"}, {Name: "夜黑"}, {Name: "银白"}}},
			{Name: "长度", Values: []entity.SpecValue{{Name: "升级加固加长版（1.2米）+12W双口充电器"}, {Name: "升级加固加长版（1.2米）"}}},
		},
		Skus: []entity.Sku{
			{Id: "12230021", Price: "49.90", OldPrice: "49.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "银白"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）+12W双口充电器"}}},
			{Id: "12230022", Price: "49.90", OldPrice: "49.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "夜黑"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）+12W双口充电器"}}},
			{Id: "12230023", Price: "49.90", OldPrice: "49.90", Inventory: 8772, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "夜黑+银白（两件装）"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）+12W双口充电器"}}},
			{Id: "12230024", Price: "49.90", OldPrice: "49.90", Inventory: 4436, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "银白"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）"}}},
			{Id: "12230025", Price: "49.90", OldPrice: "49.90", Inventory: 7942, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "夜黑"}, {Name: "长度", ValueName: "升级加固加长版（1.2米）"}}},
		},
	},
	{
		Id: "1480015", Name: "双Type-C接口手机笔记本充电线（1米/2米）", Desc: "2米加长，远程充电，差旅必备",
		Price: "22.90", OldPrice: "22.90", CategoryId: "109243035", ImageSet: 1,
		Inventory: 86144457, SalesCount: 3096, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "（新款）5A/2M"}, {Name: "（新款）5A/1M"}, {Name: "5A/1米"}}},
		},
		Skus: []entity.Sku{
			{Id: "14800151", Price: "22.90", OldPrice: "22.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "5A/1米"}}},
			{Id: "14800152", Price: "22.90", OldPrice: "22.90", Inventory: 1702, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "（新款）5A/1M"}}},
			{Id: "14800153", Price: "22.90", OldPrice: "22.90", Inventory: 2568, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "（新款）5A/2M"}}},
		},
	},
	{
		Id: "1484016", Name: "新增iPhone13型号，编织纹手机壳", Desc: "会呼吸的手机壳,iPhone13系列惊艳亮相",
		Price: "11.90", OldPrice: "13.90", CategoryId: "109243035", ImageSet: 2,
		Inventory: 29280375, SalesCount: 2352, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "深海蓝"}, {Name: "曜石黑"}, {Name: "iPhone13系列深海蓝+手机玻璃膜"}, {Name: "iPhone13系列曜石黑+手机玻璃膜"}, {Name: "深海蓝+手机玻璃膜"}, {Name: "曜石黑+手机玻璃膜"}}},
			{Name: "型号", Values: []entity.SpecValue{{Name: "iPhone13ProMax"}, {Name: "iPhone13Pro"}, {Name: "iPhone13"}, {Name: "iPhone12ProMax"}, {Name: "iPhone12/Pro通用"}, {Name: "iPhone12Mini"}}},
		},
		Skus: []entity.Sku{
			{Id: "14840161", Price: "11.90", OldPrice: "13.90", Inventory: 2961, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜石黑"}, {Name: "型号", ValueName: "iPhone11"}}},
			{Id: "14840162", Price: "11.90", OldPrice: "13.90", Inventory: 2731, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜石黑"}, {Name: "型号", ValueName: "iPhone11Pro"}}},
			{Id: "14840163", Price: "11.90", OldPrice: "13.90", Inventory: 7436, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜石黑"}, {Name: "型号", ValueName: "iPhone12Mini"}}},
			{Id: "14840164", Price: "11.90", OldPrice: "13.90", Inventory: 7800, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "深海蓝"}, {Name: "型号", ValueName: "iPhone12Mini"}}},
			{Id: "14840165", Price: "11.90", OldPrice: "13.90", Inventory: 1421, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜石黑"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
			{Id: "14840166", Price: "11.90", OldPrice: "13.90", Inventory: 1529, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "深海蓝"}, {Name: "型号", ValueName: "iPhone12/Pro通用"}}},
		},
	},
	{
		Id: "1554052", Name: "3D全屏高清iPhone手机钢化玻璃膜", Desc: "进口材料，偏执工艺，玻璃潮流！",
		Price: "39.00", OldPrice: "39.00", CategoryId: "109243035", ImageSet: 7,
		Inventory: 91511479, SalesCount: 346, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑"}}},
			{Name: "型号", Values: []entity.SpecValue{{Name: "iPhoneXsMax/11ProMax通用一片装"}, {Name: "iPhoneX/Xs/11Pro通用两片装"}, {Name: "iPhoneXr/11通用两片装"}, {Name: "iPhoneXsMax/11ProMax通用两片装"}}},
		},
		Skus: []entity.Sku{
			{Id: "15540521", Price: "39.00", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑"}, {Name: "型号", ValueName: "iPhoneXsMax/11ProMax通用一片装"}}},
			{Id: "15540522", Price: "39.00", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑"}, {Name: "型号", ValueName: "iPhoneX/Xs/11Pro通用两片装"}}},
			{Id: "15540523", Price: "39.00", OldPrice: "39.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑"}, {Name: "型号", ValueName: "iPhoneXr/11通用两片装"}}},
			{Id: "15540524", Price: "39.00", OldPrice: "39.00", Inventory: 5725, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑"}, {Name: "型号", ValueName: "iPhoneXsMax/11ProMax通用两片装"}}},
		},
	},
	{
		Id: "3533020", Name: "iPhone13/12系列PD20W高速快充数据线", Desc: "MFI官方认证，PD闪电快充",
		Price: "49.00", OldPrice: "49.00", CategoryId: "109243035", ImageSet: 8,
		Inventory: 9791114, SalesCount: 2531, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "标线白色"}, {Name: "弯头编织线蓝色"}, {Name: "弯头编织线黑色"}}},
			{Name: "长度", Values: []entity.SpecValue{{Name: "2米（接口请2次确认，不是USB口！）"}, {Name: "1.2米（接口请2次确认，不是USB口！）"}}},
		},
		Skus: []entity.Sku{
			{Id: "35330201", Price: "49.00", OldPrice: "49.00", Inventory: 336, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "标线白色"}, {Name: "长度", ValueName: "1.2米（接口请2次确认，不是USB口！）"}}},
			{Id: "35330202", Price: "49.00", OldPrice: "49.00", Inventory: 7913, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "弯头编织线黑色"}, {Name: "长度", ValueName: "1.2米（接口请2次确认，不是USB口！）"}}},
			{Id: "35330203", Price: "49.00", OldPrice: "49.00", Inventory: 7666, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "标线白色"}, {Name: "长度", ValueName: "2米（接口请2次确认，不是USB口！）"}}},
			{Id: "35330204", Price: "49.00", OldPrice: "49.00", Inventory: 4331, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "弯头编织线蓝色"}, {Name: "长度", ValueName: "1.2米（接口请2次确认，不是USB口！）"}}},
		},
	},
	{
		Id: "156901401", Name: "出差旅行必备神器，多国通用转换插头", Desc: "新增PD45W电脑快充款，电脑、手机、ipad快充1个搞定。",
		Price: "171.35", OldPrice: "115.00", CategoryId: "109243035", ImageSet: 8,
		Inventory: 26682852, SalesCount: 53, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "PD45W快充款"}}},
		},
		Skus: []entity.Sku{
			{Id: "1569014011", Price: "171.35", OldPrice: "115.00", Inventory: 4975, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "PD45W快充款"}}},
		},
	},
	{
		Id: "339402701", Name: "平台有道翻译王2.0pro", Desc: "差旅学习必备，离线翻译神器",
		Price: "1606.78", OldPrice: "1388.00", CategoryId: "109243035", ImageSet: 3,
		Inventory: 664127, SalesCount: 99, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "火焰红"}}},
		},
		Skus: []entity.Sku{
			{Id: "3394027011", Price: "1606.78", OldPrice: "1388.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "火焰红"}}},
		},
	},
	{
		Id: "346406201", Name: "办公居家必备，3A3U智能插线板", Desc: "高颜值插线板，办公居家必备",
		Price: "99.71", OldPrice: "59.00", CategoryId: "109243035", ImageSet: 9,
		Inventory: 10267245, SalesCount: 2609, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "3464062011", Price: "99.71", OldPrice: "59.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "白色"}}},
		},
	},
	{
		Id: "348600001", Name: "平台有道口袋打印机GT1", Desc: "便携打印，配热敏纸一卷",
		Price: "30.59", OldPrice: "16.90", CategoryId: "109243035", ImageSet: 3,
		Inventory: 137930235, SalesCount: 319, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "官方不干胶热敏纸3卷装"}, {Name: "官方热敏纸3卷装"}, {Name: "官方彩色热敏纸3卷装"}, {Name: "口袋打印机"}}},
		},
		Skus: []entity.Sku{
			{Id: "3486000011", Price: "30.59", OldPrice: "16.90", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "口袋打印机"}}},
			{Id: "3486000012", Price: "30.59", OldPrice: "16.90", Inventory: 4896, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "官方不干胶热敏纸3卷装"}}},
			{Id: "3486000013", Price: "30.59", OldPrice: "16.90", Inventory: 3826, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "官方热敏纸3卷装"}}},
			{Id: "3486000014", Price: "30.59", OldPrice: "16.90", Inventory: 1083, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "官方彩色热敏纸3卷装"}}},
		},
	},
	{
		Id: "348702801", Name: "罗永浩推荐款！平台智造轻薄无线充电器", Desc: "苹果7.5W快充三星快充",
		Price: "109.15", OldPrice: "59.00", CategoryId: "109243035", ImageSet: 7,
		Inventory: 61436205, SalesCount: 3410, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "10W*深空黑"}, {Name: "15W*深空黑"}}},
		},
		Skus: []entity.Sku{
			{Id: "3487028011", Price: "109.15", OldPrice: "59.00", Inventory: 4987, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "10W*深空黑"}}},
			{Id: "3487028012", Price: "109.15", OldPrice: "59.00", Inventory: 8831, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "15W*深空黑"}}},
		},
	},
	{
		Id: "381502301", Name: "久坐办公易肥胖，电动站立升降桌，带APP", Desc: "手机APP匹配最适高度，一键操作升降\n",
		Price: "2047.95", OldPrice: "999.00", CategoryId: "109243035", ImageSet: 8,
		Inventory: 4488816, SalesCount: 3, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "3815023011", Price: "2047.95", OldPrice: "999.00", Inventory: 7981, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "白色"}}},
		},
	},
	{
		Id: "382702701", Name: "吸尘除菌除味黑科技英国摩飞无线吸尘器", Desc: "强劲吸尘，臭氧杀菌除味，立体空间净化",
		Price: "81.51", OldPrice: "39.00", CategoryId: "109243035", ImageSet: 2,
		Inventory: 2275485, SalesCount: 707, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "滤网（2个装）"}, {Name: "铁灰色"}, {Name: "椰奶白"}}},
		},
		Skus: []entity.Sku{
			{Id: "3827027011", Price: "81.51", OldPrice: "39.00", Inventory: 1406, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "铁灰色"}}},
			{Id: "3827027012", Price: "81.51", OldPrice: "39.00", Inventory: 3243, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "椰奶白"}}},
			{Id: "3827027013", Price: "81.51", OldPrice: "39.00", Inventory: 8343, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "滤网（2个装）"}}},
		},
	},
	{
		Id: "384202001", Name: "平台云音乐真无线蓝牙耳机Lite版", Desc: "蓝牙5.0低功耗20小时续航；三频均衡，干净音质；IPX5防水设计，纳米涂层；陶瓷天线，信号更强大",
		Price: "338.67", OldPrice: "159.00", CategoryId: "109243035", ImageSet: 1,
		Inventory: 7117241, SalesCount: 13214, CommentCount: 1, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "银盐白升级版plus"}, {Name: "浆果红升级版plus"}, {Name: "曜岩灰升级版plus"}, {Name: "曜岩灰"}, {Name: "银盐白"}, {Name: "浆果红"}}},
		},
		Skus: []entity.Sku{
			{Id: "3842020011", Price: "338.67", OldPrice: "159.00", Inventory: 2992, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜岩灰"}}},
			{Id: "3842020012", Price: "338.67", OldPrice: "159.00", Inventory: 8360, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "银盐白"}}},
			{Id: "3842020013", Price: "338.67", OldPrice: "159.00", Inventory: 4749, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "浆果红"}}},
			{Id: "3842020014", Price: "338.67", OldPrice: "159.00", Inventory: 2063, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "曜岩灰升级版"}}},
			{Id: "3842020015", Price: "338.67", OldPrice: "159.00", Inventory: 5801, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "银盐白升级版"}}},
			{Id: "3842020016", Price: "338.67", OldPrice: "159.00", Inventory: 1309, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "浆果红升级版"}}},
		},
	},
	{
		Id: "384403201", Name: "平台有道翻译王青春版", Desc: "沟通无障碍，学习更轻松",
		Price: "1733.83", OldPrice: "999.00", CategoryId: "109243035", ImageSet: 6,
		Inventory: 886445, SalesCount: 63, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "3844032011", Price: "1733.83", OldPrice: "999.00", Inventory: 300, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "白色"}}},
		},
	},
	{
		Id: "384404101", Name: "一吸即净，车家多用，车载无线吸尘器", Desc: "5分钟搞定车内清洁",
		Price: "439.79", OldPrice: "199.00", CategoryId: "109243035", ImageSet: 3,
		Inventory: 874515, SalesCount: 35, CommentCount: 0, CollectCount: 1,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "黑色"}}},
		},
		Skus: []entity.Sku{
			{Id: "3844041011", Price: "439.79", OldPrice: "199.00", Inventory: 4970, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "黑色"}}},
		},
	},
	{
		Id: "398974801", Name: "善谋者得天下，三国杀桌游", Desc: "宅家娱乐神器，竞技社交合一",
		Price: "288.00", OldPrice: "128.00", CategoryId: "109243035", ImageSet: 1,
		Inventory: 2482631, SalesCount: 97, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "规格", Values: []entity.SpecValue{{Name: "三国杀国战典藏2019版"}, {Name: "三国杀2020珍藏版"}}},
		},
		Skus: []entity.Sku{
			{Id: "3989748011", Price: "288.00", OldPrice: "128.00", Inventory: 5699, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "三国杀国战典藏2019版"}}},
			{Id: "3989748012", Price: "288.00", OldPrice: "128.00", Inventory: 3328, Specs: []entity.SkuSpec{{Name: "规格", ValueName: "三国杀2020珍藏版"}}},
		},
	},
	{
		Id: "399058201", Name: "airline真无线耳机，空气感佩戴，全新升级", Desc: "音乐工匠打造，高保真音质",
		Price: "432.81", OldPrice: "189.00", CategoryId: "109243035", ImageSet: 9,
		Inventory: 1776566, SalesCount: 706, CommentCount: 0, CollectCount: 0,
		BrandId: "spider99999999999",
		Specs: []entity.Spec{
			{Name: "颜色", Values: []entity.SpecValue{{Name: "黑色"}, {Name: "白色"}}},
		},
		Skus: []entity.Sku{
			{Id: "3990582011", Price: "432.81", OldPrice: "189.00", Inventory: 5305, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "白色"}}},
			{Id: "3990582012", Price: "432.81", OldPrice: "189.00", Inventory: 1592, Specs: []entity.SkuSpec{{Name: "颜色", ValueName: "黑色"}}},
		},
	},
}
