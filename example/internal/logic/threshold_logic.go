package logic

import (
	"codegen-example/internal/model/gen/request"

	"github.com/gin-gonic/gin"
)

type ThresholdService struct{}

func NewThresholdService() *ThresholdService {
	return &ThresholdService{}
}

// CreateThreshold 新增阈值
func (s *ThresholdService) CreateThreshold(c *gin.Context, req request.CreateThresholdReq) (int64, error) {
	return 0, nil
}

// UpdateThreshold 更新阈值
func (s *ThresholdService) UpdateThreshold(c *gin.Context, id int64, req request.UpdateThresholdReq) (bool, error) {
	return false, nil
}
