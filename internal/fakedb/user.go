package fakedb

import "vue-rabbit-server/internal/dao/entity"

// Users 测试账号。密码统一 123456；手机号用于验证码登录。
var Users = []entity.User{
	{
		Id: "1369594954739859458", Account: "xiaotuxian001", Mobile: "13888888888",
		Password: "123456", Avatar: "/images/avatar.png", Nickname: "传智教育+1",
		Gender: "男", Birthday: "2021-11-11", CityCode: "110100", ProvinceCode: "110000",
		Profession: "国家机关、党群组织、企业、事业单位负责人",
	},
	{
		Id: "1369594954739859459", Account: "18610848230", Mobile: "18610848230",
		Password: "123456", Avatar: "/images/avatar.png", Nickname: "小兔鲜用户",
		Gender: "女", Birthday: "1998-06-01", CityCode: "310100", ProvinceCode: "310000",
		Profession: "专业技术人员",
	},
}

// Addresses 收货地址，IsDefault 为 0 表示默认。
var Addresses = []entity.Address{
	{
		Id: "A1000001", UserId: "1369594954739859458", Receiver: "张小兔", Contact: "13888888888",
		ProvinceCode: "110000", CityCode: "110100", CountyCode: "110101",
		Address: "中关村大街 1 号院 3 号楼 502", IsDefault: 0,
		FullLocation: "北京市 北京市 东城区", PostalCode: "100010", AddressTags: "家",
	},
	{
		Id: "A1000002", UserId: "1369594954739859458", Receiver: "李小白", Contact: "13900000000",
		ProvinceCode: "310000", CityCode: "310100", CountyCode: "310101",
		Address: "南京东路 88 号 12 层", IsDefault: 1,
		FullLocation: "上海市 上海市 黄浦区", PostalCode: "200001", AddressTags: "公司",
	},
}
