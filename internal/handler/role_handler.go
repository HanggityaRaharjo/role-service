package handler

import (
	"net/http"
	"role-service/internal/service"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	svc service.RoleService
}

func NewRoleHandler(svc service.RoleService) *RoleHandler {
	return &RoleHandler{svc: svc}
}

func (h *RoleHandler) GetRoles(c *gin.Context) {
	activeOnly := c.Query("active_only") == "true"

	roles, err := h.svc.GetAllRoles(activeOnly)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": roles})
}

func (h *RoleHandler) GetRoleByID(c *gin.Context) {
	id := c.Param("id")
	role, err := h.svc.GetRoleByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Role tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": role})
}

func (h *RoleHandler) GetRoleByCode(c *gin.Context) {
	code := c.Param("code")
	role, err := h.svc.GetRoleByCode(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Role tidak ditemukan"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": role})
}

func (h *RoleHandler) CreateRole(c *gin.Context) {
	var input service.CreateRoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	role, err := h.svc.CreateRole(input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{"status": "success", "data": role})
}

func (h *RoleHandler) UpdateRole(c *gin.Context) {
	id := c.Param("id")
	var input service.UpdateRoleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	role, err := h.svc.UpdateRole(id, input)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "data": role})
}

func (h *RoleHandler) DeleteRole(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.DeleteRole(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Role berhasil dihapus"})
}