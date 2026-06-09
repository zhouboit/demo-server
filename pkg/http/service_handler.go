package http

import (
	"net/http"

	"github.com/bozhou/dome-server/pkg/api"
	"github.com/bozhou/dome-server/pkg/service"
	"github.com/gin-gonic/gin"
)

type ServiceHandler struct {
	nodeSvc *service.NodeService
}

func NewServiceHandler(nodeSvc *service.NodeService) *ServiceHandler {
	return &ServiceHandler{nodeSvc: nodeSvc}
}

func (h *ServiceHandler) ListServices(c *gin.Context) {
	nodes, err := h.nodeSvc.ListNodes(c.Request.Context())
	if err != nil {
		api.ErrorResponse(c, http.StatusInternalServerError, "Failed to list services")
		return
	}
	api.SuccessResponse(c, http.StatusOK, nodes)
}

func (h *ServiceHandler) GetServiceStatus(c *gin.Context) {
	serviceID := c.Param("service_id")
	node, err := h.nodeSvc.GetNode(c.Request.Context(), serviceID)
	if err != nil {
		api.ErrorResponse(c, http.StatusNotFound, "Service not found")
		return
	}
	api.SuccessResponse(c, http.StatusOK, node)
}
