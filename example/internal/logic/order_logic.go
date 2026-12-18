package logic

import (
	"codegen-example/internal/model/gen/request"
	res "codegen-example/internal/model/gen/response"

	"github.com/gin-gonic/gin"
)

type OrderService struct{}

func NewOrderService() *OrderService {
	return &OrderService{}
}

// CreateOrder 创建订单
func (s *OrderService) CreateOrder(c *gin.Context, req request.CreateOrderReq) (res.CreateOrderRes, error) {
	return res.CreateOrderRes{}, nil
}

// ListOrders 订单列表
func (s *OrderService) ListOrders(c *gin.Context, req request.ListOrdersReq) (res.ListOrdersRes, error) {
	return res.ListOrdersRes{}, nil
}

// GetOrderInfo 订单详情
func (s *OrderService) GetOrderInfo(c *gin.Context, orderId int64) (res.GetOrderInfoRes, error) {
	return res.GetOrderInfoRes{}, nil
}

// CancelOrder 取消订单
func (s *OrderService) CancelOrder(c *gin.Context, orderId int64) (bool, error) {
	return false, nil
}
