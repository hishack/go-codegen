package logic

import (
	"codegen-example/internal/model/gen/request"
	res "codegen-example/internal/model/gen/response"

	"github.com/gin-gonic/gin"
)

type ProductService struct{}

func NewProductService() *ProductService {
	return &ProductService{}
}

// ListProducts 商品列表查询
func (s *ProductService) ListProducts(c *gin.Context, req request.ListProductsReq) (res.ListProductsRes, error) {
	return res.ListProductsRes{}, nil
}

// GetProduct 商品详情
func (s *ProductService) GetProduct(c *gin.Context, id int64) (res.GetProductRes, error) {
	return res.GetProductRes{}, nil
}

// CreateProduct 创建商品
func (s *ProductService) CreateProduct(c *gin.Context, req request.CreateProductReq) (int64, error) {
	return 0, nil
}

// UpdateProduct 更新商品
func (s *ProductService) UpdateProduct(c *gin.Context, id int64, req request.UpdateProductReq) (bool, error) {
	return false, nil
}

// DeleteProduct 删除商品
func (s *ProductService) DeleteProduct(c *gin.Context, id int64) (bool, error) {
	return false, nil
}
