package controllers

import (
	"net/http"
	"strconv"

	"HomeTestBackendDev_Sagara/pkg/utils"
	"HomeTestBackendDev_Sagara/src/models"
	"HomeTestBackendDev_Sagara/src/services"

	"github.com/gin-gonic/gin"
)

// FieldController handles HTTP requests for fields
type FieldController struct {
	service services.FieldService
}

// NewFieldController creates a new field controller
func NewFieldController(service services.FieldService) *FieldController {
	return &FieldController{service: service}
}

// CreateField godoc
// @Summary Create a new field
// @Description Create a new field (admin only)
// @Tags Fields
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body models.FieldRequest true "Field Request"
// @Success 201 {object} utils.Response{data=models.Field}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Router /fields [post]
func (ctrl *FieldController) CreateField(c *gin.Context) {
	var req models.FieldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	field, err := ctrl.service.CreateField(&req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to create field", err)
		return
	}

	utils.SuccessResponse(c, http.StatusCreated, "Field created successfully", field)
}

// GetAllFields godoc
// @Summary Get all fields
// @Description Get a list of all fields
// @Tags Fields
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} utils.Response{data=[]models.Field}
// @Failure 401 {object} utils.Response
// @Failure 500 {object} utils.Response
// @Router /fields [get]
func (ctrl *FieldController) GetAllFields(c *gin.Context) {
	fields, err := ctrl.service.GetAllFields()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to retrieve fields", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Fields retrieved successfully", fields)
}

// GetFieldByID godoc
// @Summary Get field by ID
// @Description Get a field by ID
// @Tags Fields
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Field ID"
// @Success 200 {object} utils.Response{data=models.Field}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /fields/{id} [get]
func (ctrl *FieldController) GetFieldByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid field ID", err)
		return
	}

	field, err := ctrl.service.GetFieldByID(uint(id))
	if err != nil {
		utils.NotFoundResponse(c, "Field not found")
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Field retrieved successfully", field)
}

// UpdateField godoc
// @Summary Update a field
// @Description Update a field (admin only)
// @Tags Fields
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Field ID"
// @Param request body models.FieldRequest true "Field Request"
// @Success 200 {object} utils.Response{data=models.Field}
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /fields/{id} [put]
func (ctrl *FieldController) UpdateField(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid field ID", err)
		return
	}

	var req models.FieldRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err)
		return
	}

	field, err := ctrl.service.UpdateField(uint(id), &req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to update field", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Field updated successfully", field)
}

// DeleteField godoc
// @Summary Delete a field
// @Description Delete a field (admin only)
// @Tags Fields
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Field ID"
// @Success 200 {object} utils.Response
// @Failure 400 {object} utils.Response
// @Failure 401 {object} utils.Response
// @Failure 403 {object} utils.Response
// @Failure 404 {object} utils.Response
// @Router /fields/{id} [delete]
func (ctrl *FieldController) DeleteField(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid field ID", err)
		return
	}

	if err := ctrl.service.DeleteField(uint(id)); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Failed to delete field", err)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, "Field deleted successfully", nil)
}
