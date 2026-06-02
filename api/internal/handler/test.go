package handler

import (
	"github.com/gin-gonic/gin"
)

// Test godoc
// @Summary Test service health response
// @Tags test
// @Produce json
// @Success 200 {object} map[string]string
// @Router /test/ [get]
func (h *handler) Test(c *gin.Context) {
	ctx := c.Request.Context()
	h.svc.Test(ctx)
	c.JSON(200, gin.H{
		"message": "success",
	})
}
