package admin

import (
	"errors"
	"net/http"

	"xiaociwei/internal/pkg/response"
	"xiaociwei/internal/server/middleware"
	"xiaociwei/internal/service"
	"github.com/gin-gonic/gin"
)

type OpsAutomationHandler struct{ svc *service.OpsAutomationService }

func NewOpsAutomationHandler(svc *service.OpsAutomationService) *OpsAutomationHandler {
	return &OpsAutomationHandler{svc: svc}
}

func (h *OpsAutomationHandler) Stop() {
	if h != nil && h.svc != nil {
		h.svc.Stop()
	}
}

func (h *OpsAutomationHandler) Engine() *service.OpsAutomationService {
	if h == nil {
		return nil
	}
	return h.svc
}
func (h *OpsAutomationHandler) allow(c *gin.Context) bool {
	if !middleware.IsPrimaryAdmin(c) {
		response.Forbidden(c, "Primary administrator access required")
		return false
	}
	return true
}
func (h *OpsAutomationHandler) Get(c *gin.Context) {
	if !h.allow(c) {
		return
	}
	v, err := h.svc.GetConfig(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusServiceUnavailable, "Automation settings unavailable")
		return
	}
	response.Success(c, v)
}
func (h *OpsAutomationHandler) Save(c *gin.Context) {
	if !h.allow(c) {
		return
	}
	var v service.OpsAutomationConfig
	if c.ShouldBindJSON(&v) != nil {
		response.BadRequest(c, "Invalid automation settings")
		return
	}
	out, err := h.svc.SaveConfig(c.Request.Context(), v)
	if err != nil {
		if errors.Is(err, service.ErrChannelOperationsConflict) {
			response.ErrorFrom(c, err)
		} else {
			response.BadRequest(c, "Invalid or unavailable automation configuration")
		}
		return
	}
	response.Success(c, out)
}
