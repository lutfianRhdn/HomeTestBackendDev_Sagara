package controllers

import (
	"fmt"
	"net/http"

	"HomeTestBackendDev_Sagara/pkg/utils"
	"HomeTestBackendDev_Sagara/src/services"

	"github.com/gin-gonic/gin"
)

// RoleController handles HTTP requests for roles
type RoleController struct {
	service services.RoleService
}

// NewRoleController creates a new role controller
func NewRoleController(service services.RoleService) *RoleController {
	return &RoleController{service: service}
}

// GetAllRoles godoc
// @Summary Get all roles
// @Description Get a list of all roles
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=[]models.Role}
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /roles [get]
func (ctrl *RoleController) GetAllRoles(c *gin.Context) {
	roles, err := ctrl.service.GetAllRoles()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve roles", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Roles retrieved successfully", roles)
}

// GetRoleByID godoc
// @Summary Get role by ID
// @Description Get a role by ID
// @Tags Roles
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Role ID"
// @Success 200 {object} utils.Response{data=models.Role}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /roles/{id} [get]
func (ctrl *RoleController) GetRoleByID(c *gin.Context) {
	id := c.Param("id")
	var roleID uint
	if _, err := fmt.Sscanf(id, "%d", &roleID); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid role ID", err)
		return
	}

	role, err := ctrl.service.GetRoleByID(roleID)
	if err != nil {
		utils.NotFoundResponse(c, "Role not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Role retrieved successfully", role)
}
