package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"vue-rabbit-server/internal/middleware"
	"vue-rabbit-server/internal/request"
	"vue-rabbit-server/internal/service/address"
	"vue-rabbit-server/internal/vo"
	"vue-rabbit-server/internal/vo/result"
)

// AddressController 收货地址，全部需要登录。
type AddressController struct {
	svc *address.Service
}

func NewAddressController(svc *address.Service) *AddressController {
	return &AddressController{svc: svc}
}

func (h *AddressController) Register(g *gin.RouterGroup) {
	g.GET("/address", h.list)
	g.POST("/address", h.add)
	g.PUT("/address/:id", h.update)
	g.DELETE("/address/:id", h.del)
}

func (h *AddressController) list(c *gin.Context) {
	list := h.svc.List(middleware.UserId(c))
	out := make([]vo.AddressVO, 0, len(list))
	for _, a := range list {
		out = append(out, toAddressVO(a))
	}
	c.JSON(http.StatusOK, result.OK(out))
}

func (h *AddressController) add(c *gin.Context) {
	var req request.AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	a := h.svc.Add(middleware.UserId(c), toAddressDTO(req))
	c.JSON(http.StatusOK, result.OK(map[string]string{"id": a.Id}))
}

func (h *AddressController) update(c *gin.Context) {
	var req request.AddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "参数错误", nil))
		return
	}
	a, err := h.svc.Update(middleware.UserId(c), c.Param("id"), toAddressDTO(req))
	if err != nil {
		c.JSON(http.StatusBadRequest, result.Of("10017", "地址不存在", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(map[string]string{"id": a.Id}))
}

func (h *AddressController) del(c *gin.Context) {
	if !h.svc.Delete(middleware.UserId(c), c.Param("id")) {
		c.JSON(http.StatusBadRequest, result.Of("10017", "地址不存在", nil))
		return
	}
	c.JSON(http.StatusOK, result.OK(map[string]string{"id": c.Param("id")}))
}

func toAddressDTO(r request.AddressRequest) address.Address {
	return address.Address{
		Receiver: r.Receiver, Contact: r.Contact, ProvinceCode: r.ProvinceCode,
		CityCode: r.CityCode, CountyCode: r.CountyCode, Address: r.Address,
		IsDefault: r.IsDefault, FullLocation: r.FullLocation,
		PostalCode: r.PostalCode, AddressTags: r.AddressTags,
	}
}

func toAddressVO(a address.Address) vo.AddressVO {
	return vo.AddressVO{
		Id: a.Id, Receiver: a.Receiver, Contact: a.Contact, ProvinceCode: a.ProvinceCode,
		CityCode: a.CityCode, CountyCode: a.CountyCode, Address: a.Address,
		IsDefault: a.IsDefault, FullLocation: a.FullLocation, PostalCode: a.PostalCode,
		AddressTags: a.AddressTags,
	}
}
