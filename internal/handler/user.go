package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/Tencent/WeKnora/internal/errors"
	"github.com/Tencent/WeKnora/internal/logger"
	"github.com/Tencent/WeKnora/internal/types"
	"github.com/Tencent/WeKnora/internal/types/interfaces"
)

// UserHandler handles user management HTTP requests
type UserHandler struct {
	userService interfaces.UserService
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService interfaces.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

// ListUsers lists all users in the current tenant
// GET /api/v1/users
func (h *UserHandler) ListUsers(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID, ok := types.TenantIDFromContext(ctx)
	if !ok {
		logger.Errorf(ctx, "Failed to get tenant ID from context")
		c.Error(errors.NewUnauthorizedError("Failed to get tenant information"))
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 50
	}

	users, total, err := h.userService.ListUsersByTenant(ctx, tenantID, page, pageSize)
	if err != nil {
		logger.Errorf(ctx, "Failed to list users: %v", err)
		c.Error(errors.NewInternalServerError("Failed to list users").WithDetails(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success":   true,
		"data":      users,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// CreateUser creates a new user in the current tenant
// POST /api/v1/users
func (h *UserHandler) CreateUser(c *gin.Context) {
	ctx := c.Request.Context()
	tenantID, ok := types.TenantIDFromContext(ctx)
	if !ok {
		logger.Errorf(ctx, "Failed to get tenant ID from context")
		c.Error(errors.NewUnauthorizedError("Failed to get tenant information"))
		return
	}

	var req types.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "Failed to parse create user request", err)
		c.Error(errors.NewValidationError("Invalid request parameters").WithDetails(err.Error()))
		return
	}

	user, err := h.userService.CreateUserInTenant(ctx, tenantID, &req)
	if err != nil {
		logger.Errorf(ctx, "Failed to create user: %v", err)
		c.Error(errors.NewInternalServerError("Failed to create user").WithDetails(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"success": true,
		"data":    user,
		"message": "User created successfully",
	})
}

// UpdateUser updates a user's fields
// PUT /api/v1/users/:id
func (h *UserHandler) UpdateUser(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("id")

	var req types.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		logger.Error(ctx, "Failed to parse update user request", err)
		c.Error(errors.NewValidationError("Invalid request parameters").WithDetails(err.Error()))
		return
	}

	if err := h.userService.UpdateUserInTenant(ctx, userID, &req); err != nil {
		logger.Errorf(ctx, "Failed to update user: %v", err)
		c.Error(errors.NewInternalServerError("Failed to update user").WithDetails(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "User updated successfully",
	})
}

// ToggleUserStatus toggles a user's active status
// POST /api/v1/users/:id/toggle-status
func (h *UserHandler) ToggleUserStatus(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("id")

	user, err := h.userService.GetUserByID(ctx, userID)
	if err != nil {
		logger.Errorf(ctx, "Failed to get user: %v", err)
		c.Error(errors.NewNotFoundError("User not found").WithDetails(err.Error()))
		return
	}

	user.IsActive = !user.IsActive
	user.UpdatedAt = user.UpdatedAt // time will be set by UpdateUser
	if err := h.userService.UpdateUser(ctx, user); err != nil {
		logger.Errorf(ctx, "Failed to toggle user status: %v", err)
		c.Error(errors.NewInternalServerError("Failed to toggle user status").WithDetails(err.Error()))
		return
	}

	status := "enabled"
	if !user.IsActive {
		status = "disabled"
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data":    user,
		"message": "User " + status + " successfully",
	})
}

// DeleteUser soft-deletes a user
// DELETE /api/v1/users/:id
func (h *UserHandler) DeleteUser(c *gin.Context) {
	ctx := c.Request.Context()
	userID := c.Param("id")

	if err := h.userService.DeleteUser(ctx, userID); err != nil {
		logger.Errorf(ctx, "Failed to delete user: %v", err)
		c.Error(errors.NewInternalServerError("Failed to delete user").WithDetails(err.Error()))
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "User deleted successfully",
	})
}
