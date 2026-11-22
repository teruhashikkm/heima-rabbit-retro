package fakedb

import "vue-rabbit-server/internal/dao/entity"

// Orders 测试账号的历史订单，6 种状态各一条，让「我的订单」各 tab 都有内容。
// PayLatestTime 留空，由 DAO 在启动时按当前时间往后推，避免写死的截止时间过期。
var Orders = []entity.Order{
	{
		Id: "21795372872401", UserId: "1369594954739859458", CreateTime: "2026-11-23 02:30:00",
		PayType: 1, OrderState: 1, PostFee: 5, TotalMoney: 99, PayMoney: 104, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "39907401-1", SpuId: "3990740", Name: "发现隐藏角落的摄像头，多功能红外探测仪",
				Quantity: 1, Image: "/images/set7/m1.jpg", RealPay: 99, CurPrice: 99,
				AttrsText: "颜色:黑色",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "颜色", PropertyValueName: "黑色"},
				},
			},
		},
	},
	{
		Id: "21795372872402", UserId: "1369594954739859458", CreateTime: "2026-11-21 13:22:00",
		PayType: 1, OrderState: 2, PayTime: "2026-11-21 13:25:12",
		PostFee: 5, TotalMoney: 799, PayMoney: 804, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "麻烦工作日送",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "38440321-1", SpuId: "3844032", Name: "平台有道翻译王青春版",
				Quantity: 1, Image: "/images/set9/m1.jpg", RealPay: 799, CurPrice: 799,
				AttrsText: "规格:白色",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "规格", PropertyValueName: "白色"},
				},
			},
		},
	},
	{
		Id: "21795372872403", UserId: "1369594954739859458", CreateTime: "2026-11-18 20:31:00",
		PayType: 1, OrderState: 3, PayTime: "2026-11-18 20:33:40",
		PostFee: 5, TotalMoney: 561.51, PayMoney: 566.51, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "3990582011-1", SpuId: "399058201", Name: "airline真无线耳机，空气感佩戴，全新升级",
				Quantity: 1, Image: "/images/set9/m1.jpg", RealPay: 432.81, CurPrice: 432.81,
				AttrsText: "颜色:白色",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "颜色", PropertyValueName: "白色"},
				},
			},
			{
				Id: "1293000011-1", SpuId: "129300001", Name: "北海道风味大虾面61克*6杯",
				Quantity: 2, Image: "/images/set1/m1.jpg", RealPay: 128.70, CurPrice: 64.35,
				AttrsText: "规格:61克*6杯",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "规格", PropertyValueName: "61克*6杯"},
				},
			},
		},
	},
	{
		Id: "21795372872404", UserId: "1369594954739859458", CreateTime: "2026-11-15 11:05:00",
		PayType: 1, OrderState: 4, PayTime: "2026-11-15 11:06:22",
		PostFee: 5, TotalMoney: 49.02, PayMoney: 54.02, TotalNum: 3,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "李小白", ReceiverMobile: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		ReceiverAddress: "上海市 上海市 黄浦区南京东路 88 号 12 层",
		Skus: []entity.OrderSku{
			{
				Id: "3407081011-1", SpuId: "340708101", Name: "全面助力发育，全价幼猫粮（阶段）1.8千克",
				Quantity: 3, Image: "/images/set4/m1.jpg", RealPay: 49.02, CurPrice: 16.34,
				AttrsText: "规格:1.8千克/袋",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "规格", PropertyValueName: "1.8千克/袋"},
				},
			},
		},
	},
	{
		Id: "21795372872405", UserId: "1369594954739859458", CreateTime: "2026-11-05 16:40:00",
		PayType: 1, OrderState: 5, PayTime: "2026-11-05 16:41:08",
		PostFee: 5, TotalMoney: 32, PayMoney: 37, TotalNum: 2,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "34190491-1", SpuId: "3419049", Name: "下饭神器酸豆角50克*10袋",
				Quantity: 2, Image: "/images/set1/m1.jpg", RealPay: 32, CurPrice: 16,
				AttrsText: "规格:50克*10袋",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "规格", PropertyValueName: "50克*10袋"},
				},
			},
		},
	},
	{
		Id: "21795372872406", UserId: "1369594954739859458", CreateTime: "2026-10-28 09:12:00",
		PayType: 1, OrderState: 6, PostFee: 5, TotalMoney: 144.55, PayMoney: 149.55, TotalNum: 1,
		PayChannel: 1, DeliveryTimeType: 1, BuyerMessage: "",
		ReceiverContact: "张小兔", ReceiverMobile: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		ReceiverAddress: "北京市 北京市 东城区中关村大街 1 号院 3 号楼 502",
		Skus: []entity.OrderSku{
			{
				Id: "3993481021-1", SpuId: "399348102", Name: "带提手可站立炫彩硅胶热水袋 · 家庭装",
				Quantity: 1, Image: "/images/set2/m1.jpg", RealPay: 144.55, CurPrice: 144.55,
				AttrsText: "颜色:粉色 规格:大号",
				Properties: []entity.OrderSkuProperty{
					{PropertyMainName: "颜色", PropertyValueName: "粉色"},
					{PropertyMainName: "规格", PropertyValueName: "大号"},
				},
			},
		},
	},
}
