package handler

import (
	"net/http"
	"strconv"

	"github.com/bagasss3/Shortify/internal/middleware"
	"github.com/bagasss3/Shortify/internal/service"
	"github.com/bagasss3/Shortify/internal/token"
	"github.com/bagasss3/Shortify/pkg/model"
	"github.com/bagasss3/Shortify/pkg/response"
	"github.com/labstack/echo/v4"
)

type userHandler struct {
	userService service.UserMethodService
	tokenMaker  token.Maker
}

// NewUserHandler creates a new user handler
func NewUserHandler(userService service.UserMethodService, tokenMaker token.Maker) *userHandler {
	return &userHandler{
		userService: userService,
		tokenMaker:  tokenMaker,
	}
}

// RegisterRoutes registers all user routes
func (h *userHandler) RegisterRoutes(e *echo.Group) {
	users := e.Group("/users")
	users.Use(middleware.AuthMiddleware(h.tokenMaker))
	
	users.GET("", h.findAll)
	users.POST("", h.create)
	users.GET("/me", h.getCurrentUser)
	users.PUT("/me", h.updateCurrentUser)
	users.GET("/:id", h.findByID)
	users.PUT("/:id", h.update)
	users.DELETE("/:id", h.delete)
}

func (h *userHandler) findAll(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page == 0 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	if limit == 0 {
		limit = 10
	}
	order := c.QueryParam("order")
	if order == "" {
		order = "DESC"
	}

	pagination := model.Pagination{
		Page:  page,
		Limit: limit,
		Order: order,
	}

	users, total, err := h.userService.FindAll(c.Request().Context(), pagination)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterfaceTotal(c, http.StatusOK, users, "Users retrieved successfully", int(total))
}

func (h *userHandler) findByID(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "id is required", "validation failed")
	}

	user, err := h.userService.FindByID(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, user, "User retrieved successfully")
}

func (h *userHandler) create(c echo.Context) error {
	var req model.RegisterUserReq
	if err := c.Bind(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "validation failed")
	}

	user, err := h.userService.Create(c.Request().Context(), &req)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusCreated, user, "User created successfully")
}

func (h *userHandler) update(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "id is required", "validation failed")
	}

	// Prevent users from deleting themselves
	userID := middleware.GetUserID(c)
	if userID == id {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "cannot update yourself via this endpoint", "validation failed")
	}

	var req model.UpdateUserReq
	if err := c.Bind(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "validation failed")
	}

	user, err := h.userService.Update(c.Request().Context(), id, &req)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, user, "User updated successfully")
}

func (h *userHandler) delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "id is required", "validation failed")
	}

	// Prevent users from deleting themselves
	userID := middleware.GetUserID(c)
	if userID == id {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "cannot delete yourself", "validation failed")
	}

	err := h.userService.Delete(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, nil, "User deleted successfully")
}

func (h *userHandler) getCurrentUser(c echo.Context) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return response.ResponseInterfaceError(c, http.StatusUnauthorized, "unauthorized", "invalid token payload")
	}

	user, err := h.userService.FindByID(c.Request().Context(), userID)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, user, "Current user retrieved successfully")
}

func (h *userHandler) updateCurrentUser(c echo.Context) error {
	userID := middleware.GetUserID(c)
	if userID == "" {
		return response.ResponseInterfaceError(c, http.StatusUnauthorized, "unauthorized", "invalid token payload")
	}

	var req model.UpdateUserReq
	if err := c.Bind(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "validation failed")
	}

	user, err := h.userService.Update(c.Request().Context(), userID, &req)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, user, "User updated successfully")
}
