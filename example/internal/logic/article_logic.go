package logic

import (
	"codegen-example/internal/model/gen/request"
	res "codegen-example/internal/model/gen/response"

	"github.com/gin-gonic/gin"
)

type ArticleService struct{}

func NewArticleService() *ArticleService {
	return &ArticleService{}
}

// ListArticles 文章列表
func (s *ArticleService) ListArticles(c *gin.Context, req request.ListArticlesReq) (res.ListArticlesRes, error) {
	return res.ListArticlesRes{}, nil
}

// GetArticleById 文章详情。路径用 /cms-articles 以避开主测试集已占用的 /articles
func (s *ArticleService) GetArticleById(c *gin.Context, id int64) (res.GetArticleByIdRes, error) {
	return res.GetArticleByIdRes{}, nil
}

// PublishArticle 发布文章
func (s *ArticleService) PublishArticle(c *gin.Context, req request.PublishArticleReq) (int64, error) {
	return 0, nil
}

// GetArticleStats 统计文章数据
func (s *ArticleService) GetArticleStats(c *gin.Context) (res.GetArticleStatsRes, error) {
	return res.GetArticleStatsRes{}, nil
}

// GetArticleStats1 统计文章数据1
func (s *ArticleService) GetArticleStats1(c *gin.Context) (res.GetArticleStats1Res, error) {
	return res.GetArticleStats1Res{}, nil
}

// GetArticleStats2 统计文章数据2
func (s *ArticleService) GetArticleStats2(c *gin.Context) (res.GetArticleStats2Res, error) {
	return res.GetArticleStats2Res{}, nil
}
