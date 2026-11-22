package order

import (
	"errors"
	"math"
	"strconv"
	"time"

	"vue-rabbit-server/internal/dao"
	"vue-rabbit-server/internal/dao/entity"
)

// 下单相关错误。
var (
	ErrNoSelected = errors.New("购物车中没有选中的商品")
	ErrAddress    = errors.New("收货地址不存在")
	ErrStock      = errors.New("商品库存不足")
	ErrNotFound   = errors.New("订单不存在")
)

// 订单状态：1 待付款 2 待发货 3 待收货 4 待评价 5 已完成 6 已取消
const (
	StateUnpaid = 1
	StatePaid   = 2
)

// Service 订单：结算页、提交、列表、详情、支付回写。
type Service struct {
	order *dao.OrderDao
	cart  *dao.CartDao
	addr  *dao.AddressDao
	goods *dao.GoodsDao
}

func New(order *dao.OrderDao, cart *dao.CartDao, addr *dao.AddressDao, goods *dao.GoodsDao) *Service {
	return &Service{order: order, cart: cart, addr: addr, goods: goods}
}

// Pre 结算页：地址列表 + 已勾选商品 + 合计。
func (s *Service) Pre(userId string) (PreOrder, error) {
	items := s.cart.SelectedItems(userId)
	if len(items) == 0 {
		return PreOrder{}, ErrNoSelected
	}
	out := PreOrder{}
	for _, a := range s.addr.List(userId) {
		out.Addresses = append(out.Addresses, toAddress(a))
	}
	for _, it := range items {
		pay := dao.Money(it.NowPrice)
		total := pay * float64(it.Count)
		out.Goods = append(out.Goods, PreGoods{
			Id: it.Id, Name: it.Name, Picture: it.Picture, Count: it.Count, SkuId: it.SkuId,
			AttrsText: it.AttrsText, Price: it.Price, PayPrice: it.NowPrice,
			TotalPrice: money(pay * float64(it.Count)), TotalPayPrice: money(total),
		})
		out.Summary.GoodsCount += it.Count
		out.Summary.TotalPrice += total
		out.Summary.TotalPayPrice += total
	}
	out.Summary.TotalPrice = round2(out.Summary.TotalPrice)
	out.Summary.PostFee = 5
	out.Summary.TotalPayPrice = round2(out.Summary.TotalPayPrice + float64(out.Summary.PostFee))
	return out, nil
}

// Submit 提交订单：扣库存、清购物车、落单。
func (s *Service) Submit(userId string, addrId string, reqSkus []SkuInput, payType, payChannel, deliveryTimeType int, msg string) (Order, error) {
	addr, ok := s.addr.ById(userId, addrId)
	if !ok {
		return Order{}, ErrAddress
	}
	now := time.Now()
	o := entity.Order{
		UserId: userId, CreateTime: now.Format("2006-01-02 15:04:05"),
		PayLatestTime: now.Add(30 * time.Minute).Format("2006-01-02 15:04:05"),
		PayType:       payType, PayChannel: payChannel, DeliveryTimeType: deliveryTimeType,
		BuyerMessage: msg, OrderState: StateUnpaid,
		ReceiverContact: addr.Receiver, ReceiverMobile: addr.Contact,
		ProvinceCode: addr.ProvinceCode, CityCode: addr.CityCode, CountyCode: addr.CountyCode,
		ReceiverAddress: addr.FullLocation + addr.Address,
	}
	for _, item := range reqSkus {
		spu, sku, ok := s.goods.SkuById(item.SkuId)
		if !ok {
			return Order{}, ErrStock
		}
		if !s.goods.DeductStock(item.SkuId, item.Count) {
			return Order{}, ErrStock
		}
		cover := ""
		if set, ok := s.goods.ImageSet(spu.ImageSet); ok {
			cover = set.Cover
		}
		pay := dao.Money(sku.Price)
		var props []entity.OrderSkuProperty
		var attrs string
		for _, x := range sku.Specs {
			props = append(props, entity.OrderSkuProperty{PropertyMainName: x.Name, PropertyValueName: x.ValueName})
			if attrs != "" {
				attrs += " "
			}
			attrs += x.Name + ":" + x.ValueName
		}
		o.Skus = append(o.Skus, entity.OrderSku{
			Id: sku.Id + "-" + strconv.Itoa(len(o.Skus)+1), SpuId: spu.Id, Name: spu.Name,
			Quantity: item.Count, Image: cover, RealPay: pay, CurPrice: pay,
			AttrsText: attrs, Properties: props,
		})
		o.TotalNum += item.Count
		o.TotalMoney += pay * float64(item.Count)
	}
	o.TotalMoney = round2(o.TotalMoney)
	o.PostFee = 5
	o.PayMoney = round2(o.TotalMoney + float64(o.PostFee))
	saved := s.order.Add(o)
	s.cart.ClearSelected(userId)
	return toOrder(saved), nil
}

// SkuInput 下单商品入参。
type SkuInput struct {
	SkuId string
	Count int
}

// List 订单列表。
func (s *Service) List(userId string, state, page, size int) Page {
	orders, total := s.order.List(userId, state, page, size)
	pages := 0
	if size > 0 {
		pages = (total + size - 1) / size
	}
	out := Page{Counts: total, PageSize: size, Pages: pages, Page: page}
	for _, o := range orders {
		out.Items = append(out.Items, toOrder(o))
	}
	return out
}

// Detail 订单详情。
func (s *Service) Detail(userId, id string) (Order, error) {
	o, ok := s.order.ById(userId, id)
	if !ok {
		return Order{}, ErrNotFound
	}
	return toOrder(o), nil
}

// Pay 支付回写：置为待发货。
func (s *Service) Pay(userId, id string) (Order, bool) {
	o, ok := s.order.UpdateState(userId, id, StatePaid)
	if !ok {
		return Order{}, false
	}
	return toOrder(o), true
}

// Cashier 收银台展示用，按订单号取订单。
func (s *Service) Cashier(id string) (Order, bool) {
	o, ok := s.order.ByAnyUser(id)
	if !ok {
		return Order{}, false
	}
	return toOrder(o), true
}

// PayByID 收银台回调。收银台是浏览器直接打开的，拿不到 Authorization，
// 只能按订单号回写，这是本地模拟支付，真实场景应由支付网关异步通知。
func (s *Service) PayByID(id string) bool {
	_, ok := s.order.PayAnyUser(id, StatePaid)
	return ok
}

func toAddress(a entity.Address) Address {
	return Address{
		Id: a.Id, Receiver: a.Receiver, Contact: a.Contact, ProvinceCode: a.ProvinceCode,
		CityCode: a.CityCode, CountyCode: a.CountyCode, Address: a.Address,
		IsDefault: a.IsDefault, FullLocation: a.FullLocation, PostalCode: a.PostalCode,
		AddressTags: a.AddressTags,
	}
}

func toOrder(o entity.Order) Order {
	out := Order{
		Id: o.Id, CreateTime: o.CreateTime, PayType: o.PayType, OrderState: o.OrderState,
		PayLatestTime: o.PayLatestTime, PostFee: o.PostFee, PayMoney: o.PayMoney,
		PayChannel: o.PayChannel, TotalMoney: o.TotalMoney, TotalNum: o.TotalNum,
		DeliveryTimeType: o.DeliveryTimeType, ReceiverContact: o.ReceiverContact,
		ReceiverMobile: o.ReceiverMobile, ProvinceCode: o.ProvinceCode, CityCode: o.CityCode,
		CountyCode: o.CountyCode, ReceiverAddress: o.ReceiverAddress, BuyerMessage: o.BuyerMessage,
		PayTime: o.PayTime,
	}
	for _, sk := range o.Skus {
		item := Sku{
			Id: sk.Id, SpuId: sk.SpuId, Name: sk.Name, Quantity: sk.Quantity, Image: sk.Image,
			RealPay: sk.RealPay, CurPrice: sk.CurPrice, AttrsText: sk.AttrsText,
		}
		for _, p := range sk.Properties {
			item.Properties = append(item.Properties, SkuProperty{Name: p.PropertyMainName, ValueName: p.PropertyValueName})
		}
		out.Skus = append(out.Skus, item)
	}
	out.Countdown = countdown(o.PayLatestTime, o.OrderState)
	return out
}

// countdown 未付款时返回剩余秒数，其余状态返回 -1。
func countdown(latest string, state int) int {
	if state != StateUnpaid {
		return -1
	}
	t, err := time.ParseInLocation("2006-01-02 15:04:05", latest, time.Local)
	if err != nil {
		return -1
	}
	left := int(time.Until(t).Seconds())
	if left < 0 {
		return -1
	}
	return left
}

func money(v float64) string {
	return strconv.FormatFloat(v, 'f', 2, 64)
}

// round2 保留两位小数，避免浮点累加出现 49.019999999999996 这种串。
func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
