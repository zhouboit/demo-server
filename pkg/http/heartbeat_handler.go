package http

import (
	"net/http"
	"strconv"
	"time"

	"github.com/bozhou/dome-server/pkg/api"
	"github.com/bozhou/dome-server/pkg/domain"
	"github.com/bozhou/dome-server/pkg/service"
	"github.com/gin-gonic/gin"
)

type HeartbeatHandler struct {
	heartbeatSvc *service.HeartbeatService
	nodeSvc      *service.NodeService
}

func NewHeartbeatHandler(heartbeatSvc *service.HeartbeatService, nodeSvc *service.NodeService) *HeartbeatHandler {
	return &HeartbeatHandler{heartbeatSvc: heartbeatSvc, nodeSvc: nodeSvc}
}

type heartbeatRequest struct {
	ServiceID string      `json:"service_id" binding:"required"`
	NodeID    string      `json:"node_id" binding:"required"`
	Status    string      `json:"status"`
	Message   string      `json:"message"`
	Metadata  domain.JSON `json:"metadata"`
}

func (h *HeartbeatHandler) ReportHeartbeat(c *gin.Context) {
	var req heartbeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		api.ErrorResponse(c, http.StatusBadRequest, err.Error())
		return
	}

	if req.Status == "" {
		req.Status = "healthy"
	}

	record := &domain.HeartbeatRecord{
		ServiceID: req.ServiceID,
		NodeID:    req.NodeID,
		Status:    req.Status,
		Message:   req.Message,
		Timestamp: time.Now(),
		Metadata:  req.Metadata,
	}

	node := &domain.ServiceNode{
		ID:   req.ServiceID,
		Name: req.ServiceID,
	}
	if err := h.nodeSvc.RegisterOrUpdateNode(c.Request.Context(), node); err != nil {
		api.ErrorResponse(c, http.StatusInternalServerError, "Failed to register service node")
		return
	}

	if err := h.heartbeatSvc.ProcessHeartbeat(c.Request.Context(), record); err != nil {
		api.ErrorResponse(c, http.StatusInternalServerError, "Failed to process heartbeat")
		return
	}

	api.SuccessResponse(c, http.StatusOK, map[string]interface{}{
		"message":     "Heartbeat received",
		"service_id":  req.ServiceID,
		"timestamp":   time.Now(),
	})
}

func (h *HeartbeatHandler) GetLatestHeartbeat(c *gin.Context) {
	serviceID := c.Param("service_id")
	record, err := h.heartbeatSvc.GetLatest(c.Request.Context(), serviceID)
	if err != nil {
		api.ErrorResponse(c, http.StatusNotFound, "No heartbeat found for service")
		return
	}
	api.SuccessResponse(c, http.StatusOK, record)
}

func (h *HeartbeatHandler) GetHeartbeatHistory(c *gin.Context) {
	serviceID := c.Param("service_id")
	limitStr := c.DefaultQuery("limit", "100")
	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit <= 0 {
		limit = 100
	}

	records, err := h.heartbeatSvc.GetHistory(c.Request.Context(), serviceID, limit)
	if err != nil {
		api.ErrorResponse(c, http.StatusInternalServerError, "Failed to get heartbeat history")
		return
	}
	api.SuccessResponse(c, http.StatusOK, records)
}
