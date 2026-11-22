package fakedb

import "vue-rabbit-server/internal/dao/entity"

// Orders 测试账号的历史订单：6 种状态各 6 条，共 36 条。
// 前端「我的订单」每页 2 条，所以每个 tab 正好 3 页，翻页和第几页都能看。
// 待付款订单的 PayLatestTime 故意留空，由 DAO 启动时按当前时间往后推，
// 否则写死的截止时间过一天倒计时就变成负数。
var Orders = []entity.Order{
	{
		Id: "21795372872701", UserId: "1369594954739859458", CreateTime: "2026-11-23 02:30:00",
		PayType: 1, OrderState: 1, PostFee: 5, TotalMoney: 86.34, PayMoney: 91.34, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "34190491-1", SpuId: "3419049", Name: "下饭神器酸豆角50克*10袋",
				Quantity: 2, Image: "/images/set1/m1.jpg", RealPay: 32.00, CurPrice: 16.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "1548007011-2", SpuId: "154800701", Name: "川味牛肉辣椒酱190克",
				Quantity: 1, Image: "/images/set4/m1.jpg", RealPay: 54.34, CurPrice: 54.34,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872702", UserId: "1369594954739859458", CreateTime: "2026-11-22 21:49:00",
		PayType: 1, OrderState: 3, PayTime: "2026-11-22 21:51:37", PostFee: 5, TotalMoney: 16.34, PayMoney: 21.34, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "3407081011-1", SpuId: "340708101", Name: "全面助力发育，全价幼猫粮（阶段）1.8千克",
				Quantity: 1, Image: "/images/set4/m1.jpg", RealPay: 16.34, CurPrice: 16.34,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872703", UserId: "1369594954739859458", CreateTime: "2026-11-22 17:08:00",
		PayType: 1, OrderState: 6, PayLatestTime: "2026-11-22 17:38:00", PostFee: 5, TotalMoney: 167.31, PayMoney: 172.31, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "1649012011-1", SpuId: "164901201", Name: "平台云音乐氧气有线入耳式耳机",
				Quantity: 1, Image: "/images/set2/m1.jpg", RealPay: 167.31, CurPrice: 167.31,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872704", UserId: "1369594954739859458", CreateTime: "2026-11-22 12:27:00",
		PayType: 1, OrderState: 1, PostFee: 5, TotalMoney: 150.00, PayMoney: 155.00, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "麻烦工作日送",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "34250161-1", SpuId: "3425016", Name: "定制专属配方，全价中大型犬犬粮2千克",
				Quantity: 2, Image: "/images/set5/m1.jpg", RealPay: 138.00, CurPrice: 69.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "34050161-2", SpuId: "3405016", Name: "无谷慕斯罐头（猫）170克*12罐",
				Quantity: 1, Image: "/images/set2/m1.jpg", RealPay: 12.00, CurPrice: 12.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872705", UserId: "1369594954739859458", CreateTime: "2026-11-22 07:46:00",
		PayType: 1, OrderState: 2, PayTime: "2026-11-22 07:48:37", PostFee: 5, TotalMoney: 34.95, PayMoney: 39.95, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "3407081021-1", SpuId: "340708102", Name: "全面助力发育，全价幼猫粮（阶段）1.8千克 · 家庭装",
				Quantity: 1, Image: "/images/set8/m1.jpg", RealPay: 34.95, CurPrice: 34.95,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872706", UserId: "1369594954739859458", CreateTime: "2026-11-22 03:05:00",
		PayType: 1, OrderState: 6, PayLatestTime: "2026-11-22 03:35:00", PostFee: 5, TotalMoney: 49.90, PayMoney: 54.90, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "放门口就行",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "12230021-1", SpuId: "1223002", Name: "MFi认证苹果快充编织数据线（1.2米）",
				Quantity: 1, Image: "/images/set1/m1.jpg", RealPay: 49.90, CurPrice: 49.90,
				AttrsText: "颜色:银白",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "颜色", PropertyValueName: "银白"},
				},
			},
		},
	},
	{
		Id: "21795372872707", UserId: "1369594954739859458", CreateTime: "2026-11-21 22:24:00",
		PayType: 1, OrderState: 3, PayTime: "2026-11-21 22:26:37", PostFee: 5, TotalMoney: 80.90, PayMoney: 85.90, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "11350761-1", SpuId: "1135076", Name: "红小豆450克*3袋",
				Quantity: 2, Image: "/images/set2/m1.jpg", RealPay: 38.00, CurPrice: 19.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "1189005011-2", SpuId: "118900501", Name: "楼兰灰枣328克",
				Quantity: 1, Image: "/images/set6/m1.jpg", RealPay: 42.90, CurPrice: 42.90,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872708", UserId: "1369594954739859458", CreateTime: "2026-11-21 17:43:00",
		PayType: 1, OrderState: 4, PayTime: "2026-11-21 17:45:37", PostFee: 5, TotalMoney: 15.35, PayMoney: 20.35, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "1143021011-1", SpuId: "114302101", Name: "新增iPhone13型号，超薄空气感手机壳",
				Quantity: 1, Image: "/images/set1/m1.jpg", RealPay: 15.35, CurPrice: 15.35,
				AttrsText: "颜色:清透黑",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "颜色", PropertyValueName: "清透黑"},
				},
			},
		},
	},
	{
		Id: "21795372872709", UserId: "1369594954739859458", CreateTime: "2026-11-21 13:02:00",
		PayType: 1, OrderState: 2, PayTime: "2026-11-21 13:04:37", PostFee: 5, TotalMoney: 18.00, PayMoney: 23.00, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "请用环保包装",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "11880071-1", SpuId: "1188007", Name: "若羌红枣脆片138克",
				Quantity: 1, Image: "/images/set7/m1.jpg", RealPay: 18.00, CurPrice: 18.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872710", UserId: "1369594954739859458", CreateTime: "2026-11-21 08:21:00",
		PayType: 1, OrderState: 3, PayTime: "2026-11-21 08:23:37", PostFee: 5, TotalMoney: 46.00, PayMoney: 51.00, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "15450021-1", SpuId: "1545002", Name: "三分钟即享简餐，日式即食咖喱150克",
				Quantity: 2, Image: "/images/set6/m1.jpg", RealPay: 30.00, CurPrice: 15.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "15030041-2", SpuId: "1503004", Name: "三腌三榨地道江南小菜，榨菜丝60克*10袋",
				Quantity: 1, Image: "/images/set6/m1.jpg", RealPay: 16.00, CurPrice: 16.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872711", UserId: "1369594954739859458", CreateTime: "2026-11-21 03:40:00",
		PayType: 1, OrderState: 3, PayTime: "2026-11-21 03:42:37", PostFee: 5, TotalMoney: 69.00, PayMoney: 74.00, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "12520311-1", SpuId: "1252031", Name: "换季好帮手，大容量防尘衣物收纳袋",
				Quantity: 1, Image: "/images/set6/m1.jpg", RealPay: 69.00, CurPrice: 69.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872712", UserId: "1369594954739859458", CreateTime: "2026-11-20 22:59:00",
		PayType: 1, OrderState: 6, PayLatestTime: "2026-11-20 23:29:00", PostFee: 5, TotalMoney: 54.34, PayMoney: 59.34, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "1548007011-1", SpuId: "154800701", Name: "川味牛肉辣椒酱190克",
				Quantity: 1, Image: "/images/set4/m1.jpg", RealPay: 54.34, CurPrice: 54.34,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872713", UserId: "1369594954739859458", CreateTime: "2026-11-20 18:18:00",
		PayType: 1, OrderState: 1, PostFee: 5, TotalMoney: 658.47, PayMoney: 663.47, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "1690022011-1", SpuId: "169002201", Name: "现泡免煮，螺蛳粉370克*6盒",
				Quantity: 2, Image: "/images/set3/m1.jpg", RealPay: 338.52, CurPrice: 169.26,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "3991840021-2", SpuId: "399184002", Name: "消炎镇痛一贴灵医用冷敷贴60贴/盒 · 家庭装",
				Quantity: 1, Image: "/images/set9/m1.jpg", RealPay: 319.95, CurPrice: 319.95,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872714", UserId: "1369594954739859458", CreateTime: "2026-11-20 13:37:00",
		PayType: 1, OrderState: 4, PayTime: "2026-11-20 13:39:37", PostFee: 5, TotalMoney: 63.77, PayMoney: 68.77, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "麻烦工作日送",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "1188006011-1", SpuId: "118800601", Name: "原产兰州，气清味美，甜百合干168克",
				Quantity: 1, Image: "/images/set9/m1.jpg", RealPay: 63.77, CurPrice: 63.77,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872715", UserId: "1369594954739859458", CreateTime: "2026-11-20 08:56:00",
		PayType: 1, OrderState: 5, PayTime: "2026-11-20 08:58:37", PostFee: 5, TotalMoney: 12.00, PayMoney: 17.00, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "34050161-1", SpuId: "3405016", Name: "无谷慕斯罐头（猫）170克*12罐",
				Quantity: 1, Image: "/images/set2/m1.jpg", RealPay: 12.00, CurPrice: 12.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872716", UserId: "1369594954739859458", CreateTime: "2026-11-20 04:15:00",
		PayType: 1, OrderState: 2, PayTime: "2026-11-20 04:17:37", PostFee: 5, TotalMoney: 239.59, PayMoney: 244.59, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "放门口就行",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "3425018021-1", SpuId: "342501802", Name: "定制配方，专属营养，全价小型犬犬粮 · 家庭装",
				Quantity: 2, Image: "/images/set7/m1.jpg", RealPay: 72.28, CurPrice: 36.14,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "1649012011-2", SpuId: "164901201", Name: "平台云音乐氧气有线入耳式耳机",
				Quantity: 1, Image: "/images/set2/m1.jpg", RealPay: 167.31, CurPrice: 167.31,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872717", UserId: "1369594954739859458", CreateTime: "2026-11-19 23:34:00",
		PayType: 1, OrderState: 2, PayTime: "2026-11-19 23:36:37", PostFee: 5, TotalMoney: 26.00, PayMoney: 31.00, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "15480071-1", SpuId: "1548007", Name: "川味牛肉辣椒酱190克",
				Quantity: 1, Image: "/images/set3/m1.jpg", RealPay: 26.00, CurPrice: 26.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872718", UserId: "1369594954739859458", CreateTime: "2026-11-19 18:53:00",
		PayType: 1, OrderState: 4, PayTime: "2026-11-19 18:55:37", PostFee: 5, TotalMoney: 42.90, PayMoney: 47.90, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "1189005011-1", SpuId: "118900501", Name: "楼兰灰枣328克",
				Quantity: 1, Image: "/images/set6/m1.jpg", RealPay: 42.90, CurPrice: 42.90,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872719", UserId: "1369594954739859458", CreateTime: "2026-11-19 14:12:00",
		PayType: 1, OrderState: 2, PayTime: "2026-11-19 14:14:37", PostFee: 5, TotalMoney: 212.92, PayMoney: 217.92, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "请用环保包装",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "3827027011-1", SpuId: "382702701", Name: "吸尘除菌除味黑科技英国摩飞无线吸尘器",
				Quantity: 2, Image: "/images/set2/m1.jpg", RealPay: 163.02, CurPrice: 81.51,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "12230021-2", SpuId: "1223002", Name: "MFi认证苹果快充编织数据线（1.2米）",
				Quantity: 1, Image: "/images/set1/m1.jpg", RealPay: 49.90, CurPrice: 49.90,
				AttrsText: "颜色:银白",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "颜色", PropertyValueName: "银白"},
				},
			},
		},
	},
	{
		Id: "21795372872720", UserId: "1369594954739859458", CreateTime: "2026-11-19 09:31:00",
		PayType: 1, OrderState: 1, PostFee: 5, TotalMoney: 66.23, PayMoney: 71.23, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "3986658011-1", SpuId: "398665801", Name: "快速吸水防回渗，宠物训导垫S码80片/袋",
				Quantity: 1, Image: "/images/set1/m1.jpg", RealPay: 66.23, CurPrice: 66.23,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872721", UserId: "1369594954739859458", CreateTime: "2026-11-19 04:50:00",
		PayType: 1, OrderState: 3, PayTime: "2026-11-19 04:52:37", PostFee: 5, TotalMoney: 16.00, PayMoney: 21.00, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "15030041-1", SpuId: "1503004", Name: "三腌三榨地道江南小菜，榨菜丝60克*10袋",
				Quantity: 1, Image: "/images/set6/m1.jpg", RealPay: 16.00, CurPrice: 16.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872722", UserId: "1369594954739859458", CreateTime: "2026-11-19 00:09:00",
		PayType: 1, OrderState: 6, PayLatestTime: "2026-11-19 00:39:00", PostFee: 5, TotalMoney: 50.68, PayMoney: 55.68, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "1553040011-1", SpuId: "155304001", Name: "平台智造三合一磁吸车载支架",
				Quantity: 2, Image: "/images/set2/m1.jpg", RealPay: 32.68, CurPrice: 16.34,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "11880071-2", SpuId: "1188007", Name: "若羌红枣脆片138克",
				Quantity: 1, Image: "/images/set7/m1.jpg", RealPay: 18.00, CurPrice: 18.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872723", UserId: "1369594954739859458", CreateTime: "2026-11-18 19:28:00",
		PayType: 1, OrderState: 1, PostFee: 5, TotalMoney: 59.00, PayMoney: 64.00, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "14340061-1", SpuId: "1434006", Name: "平台智造零感蓝牙耳机",
				Quantity: 1, Image: "/images/set2/m1.jpg", RealPay: 59.00, CurPrice: 59.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872724", UserId: "1369594954739859458", CreateTime: "2026-11-18 14:47:00",
		PayType: 1, OrderState: 4, PayTime: "2026-11-18 14:49:37", PostFee: 5, TotalMoney: 319.95, PayMoney: 324.95, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "麻烦工作日送",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "3991840021-1", SpuId: "399184002", Name: "消炎镇痛一贴灵医用冷敷贴60贴/盒 · 家庭装",
				Quantity: 1, Image: "/images/set9/m1.jpg", RealPay: 319.95, CurPrice: 319.95,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872725", UserId: "1369594954739859458", CreateTime: "2026-11-18 10:06:00",
		PayType: 1, OrderState: 6, PayLatestTime: "2026-11-18 10:36:00", PostFee: 5, TotalMoney: 86.34, PayMoney: 91.34, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "34190491-1", SpuId: "3419049", Name: "下饭神器酸豆角50克*10袋",
				Quantity: 2, Image: "/images/set1/m1.jpg", RealPay: 32.00, CurPrice: 16.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "1548007011-2", SpuId: "154800701", Name: "川味牛肉辣椒酱190克",
				Quantity: 1, Image: "/images/set4/m1.jpg", RealPay: 54.34, CurPrice: 54.34,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872726", UserId: "1369594954739859458", CreateTime: "2026-11-18 05:25:00",
		PayType: 1, OrderState: 3, PayTime: "2026-11-18 05:27:37", PostFee: 5, TotalMoney: 16.34, PayMoney: 21.34, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "放门口就行",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "3407081011-1", SpuId: "340708101", Name: "全面助力发育，全价幼猫粮（阶段）1.8千克",
				Quantity: 1, Image: "/images/set4/m1.jpg", RealPay: 16.34, CurPrice: 16.34,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872727", UserId: "1369594954739859458", CreateTime: "2026-11-18 00:44:00",
		PayType: 1, OrderState: 4, PayTime: "2026-11-18 00:46:37", PostFee: 5, TotalMoney: 167.31, PayMoney: 172.31, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "1649012011-1", SpuId: "164901201", Name: "平台云音乐氧气有线入耳式耳机",
				Quantity: 1, Image: "/images/set2/m1.jpg", RealPay: 167.31, CurPrice: 167.31,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872728", UserId: "1369594954739859458", CreateTime: "2026-11-17 20:03:00",
		PayType: 1, OrderState: 6, PayLatestTime: "2026-11-17 20:33:00", PostFee: 5, TotalMoney: 150.00, PayMoney: 155.00, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "34250161-1", SpuId: "3425016", Name: "定制专属配方，全价中大型犬犬粮2千克",
				Quantity: 2, Image: "/images/set5/m1.jpg", RealPay: 138.00, CurPrice: 69.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "34050161-2", SpuId: "3405016", Name: "无谷慕斯罐头（猫）170克*12罐",
				Quantity: 1, Image: "/images/set2/m1.jpg", RealPay: 12.00, CurPrice: 12.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872729", UserId: "1369594954739859458", CreateTime: "2026-11-17 15:22:00",
		PayType: 1, OrderState: 2, PayTime: "2026-11-17 15:24:37", PostFee: 5, TotalMoney: 34.95, PayMoney: 39.95, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "请用环保包装",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "3407081021-1", SpuId: "340708102", Name: "全面助力发育，全价幼猫粮（阶段）1.8千克 · 家庭装",
				Quantity: 1, Image: "/images/set8/m1.jpg", RealPay: 34.95, CurPrice: 34.95,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872730", UserId: "1369594954739859458", CreateTime: "2026-11-17 10:41:00",
		PayType: 1, OrderState: 1, PostFee: 5, TotalMoney: 49.90, PayMoney: 54.90, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "12230021-1", SpuId: "1223002", Name: "MFi认证苹果快充编织数据线（1.2米）",
				Quantity: 1, Image: "/images/set1/m1.jpg", RealPay: 49.90, CurPrice: 49.90,
				AttrsText: "颜色:银白",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "颜色", PropertyValueName: "银白"},
				},
			},
		},
	},
	{
		Id: "21795372872731", UserId: "1369594954739859458", CreateTime: "2026-11-17 06:00:00",
		PayType: 1, OrderState: 5, PayTime: "2026-11-17 06:02:37", PostFee: 5, TotalMoney: 80.90, PayMoney: 85.90, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "11350761-1", SpuId: "1135076", Name: "红小豆450克*3袋",
				Quantity: 2, Image: "/images/set2/m1.jpg", RealPay: 38.00, CurPrice: 19.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "1189005011-2", SpuId: "118900501", Name: "楼兰灰枣328克",
				Quantity: 1, Image: "/images/set6/m1.jpg", RealPay: 42.90, CurPrice: 42.90,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872732", UserId: "1369594954739859458", CreateTime: "2026-11-17 01:19:00",
		PayType: 1, OrderState: 5, PayTime: "2026-11-17 01:21:37", PostFee: 5, TotalMoney: 15.35, PayMoney: 20.35, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "1143021011-1", SpuId: "114302101", Name: "新增iPhone13型号，超薄空气感手机壳",
				Quantity: 1, Image: "/images/set1/m1.jpg", RealPay: 15.35, CurPrice: 15.35,
				AttrsText: "颜色:清透黑",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "颜色", PropertyValueName: "清透黑"},
				},
			},
		},
	},
	{
		Id: "21795372872733", UserId: "1369594954739859458", CreateTime: "2026-11-16 20:38:00",
		PayType: 1, OrderState: 5, PayTime: "2026-11-16 20:40:37", PostFee: 5, TotalMoney: 18.00, PayMoney: 23.00, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "11880071-1", SpuId: "1188007", Name: "若羌红枣脆片138克",
				Quantity: 1, Image: "/images/set7/m1.jpg", RealPay: 18.00, CurPrice: 18.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872734", UserId: "1369594954739859458", CreateTime: "2026-11-16 15:57:00",
		PayType: 1, OrderState: 4, PayTime: "2026-11-16 15:59:37", PostFee: 5, TotalMoney: 46.00, PayMoney: 51.00, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "麻烦工作日送",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "15450021-1", SpuId: "1545002", Name: "三分钟即享简餐，日式即食咖喱150克",
				Quantity: 2, Image: "/images/set6/m1.jpg", RealPay: 30.00, CurPrice: 15.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
			{
				Id: "15030041-2", SpuId: "1503004", Name: "三腌三榨地道江南小菜，榨菜丝60克*10袋",
				Quantity: 1, Image: "/images/set6/m1.jpg", RealPay: 16.00, CurPrice: 16.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872735", UserId: "1369594954739859458", CreateTime: "2026-11-16 11:16:00",
		PayType: 1, OrderState: 5, PayTime: "2026-11-16 11:18:37", PostFee: 5, TotalMoney: 69.00, PayMoney: 74.00, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "12520311-1", SpuId: "1252031", Name: "换季好帮手，大容量防尘衣物收纳袋",
				Quantity: 1, Image: "/images/set6/m1.jpg", RealPay: 69.00, CurPrice: 69.00,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
	{
		Id: "21795372872736", UserId: "1369594954739859458", CreateTime: "2026-11-16 06:35:00",
		PayType: 1, OrderState: 5, PayTime: "2026-11-16 06:37:37", PostFee: 5, TotalMoney: 54.34, PayMoney: 59.34, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "放门口就行",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "1548007011-1", SpuId: "154800701", Name: "川味牛肉辣椒酱190克",
				Quantity: 1, Image: "/images/set4/m1.jpg", RealPay: 54.34, CurPrice: 54.34,
				AttrsText:  "",
				Properties: []entity.OrderSkuProperty{},
			},
		},
	},
}
