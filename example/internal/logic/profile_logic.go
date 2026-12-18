package logic

import (
	"codegen-example/internal/model/gen/request"
	res "codegen-example/internal/model/gen/response"

	"github.com/gin-gonic/gin"
)

type ProfileService struct{}

func NewProfileService() *ProfileService {
	return &ProfileService{}
}

// GetUserProfile 用户详情
func (s *ProfileService) GetUserProfile(c *gin.Context) (res.GetUserProfileRes, error) {
	return res.GetUserProfileRes{}, nil
}

// UpdateUserProfile 更新用户资料
func (s *ProfileService) UpdateUserProfile(c *gin.Context, req request.UpdateUserProfileReq) (bool, error) {
	return false, nil
}
