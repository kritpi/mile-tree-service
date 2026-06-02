package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	_ "github.com/kritpi/mile-tree-service/api/docs"
	"github.com/kritpi/mile-tree-service/api/internal/handler"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

const serviceBaseURL = "/api"

func SetUpRouter(r *gin.Engine, h handler.Handler) {
	r.GET("/docs/api", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/docs/api/index.html")
	})
	r.GET("/docs/api/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	basePath := r.Group(serviceBaseURL)
	v1 := basePath.Group("/v1")

	test := v1.Group("test")
	{
		test.GET("/", h.Test)
	}
}
