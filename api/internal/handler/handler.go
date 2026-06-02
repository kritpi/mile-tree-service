package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/kritpi/mile-tree-service/api/internal/core/port"
)

type Handler interface {
	Test(c *gin.Context)
}

type handler struct {
	svc port.Service
}

func New(svc port.Service) Handler {
	return &handler{
		svc: svc,
	}
}
