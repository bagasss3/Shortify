package handler

import (
	"net/http"
	"strconv"

	"github.com/bagasss3/Shortify/internal/middleware"
	"github.com/bagasss3/Shortify/internal/token"
	"github.com/bagasss3/Shortify/pkg/model"
	"github.com/bagasss3/Shortify/pkg/response"
	"github.com/labstack/echo/v4"
)

type urlHandler struct {
	urlService model.UrlMethodService
	tokenMaker token.Maker
}

// NewUrlHandler creates a new URL handler
func NewUrlHandler(urlService model.UrlMethodService, tokenMaker token.Maker) *urlHandler {
	return &urlHandler{
		urlService: urlService,
		tokenMaker: tokenMaker,
	}
}

// RegisterRoutes registers all URL routes
func (h *urlHandler) RegisterRoutes(e *echo.Group) {
	// Public redirect route (no auth required)
	e.GET("/r/:short_code", h.redirect)

	// Protected URL routes
	urls := e.Group("/urls")
	urls.Use(middleware.AuthMiddleware(h.tokenMaker))
	
	urls.GET("", h.findAll)
	urls.POST("", h.create)
	urls.GET("/:id", h.findByID)
	urls.PUT("/:id", h.update)
	urls.DELETE("/:id", h.delete)
}

func (h *urlHandler) findAll(c echo.Context) error {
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

	urls, total, err := h.urlService.FindAll(c.Request().Context(), pagination)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterfaceTotal(c, http.StatusOK, urls, "URLs retrieved successfully", int(total))
}

func (h *urlHandler) findByID(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "id is required", "validation failed")
	}

	url, err := h.urlService.FindByID(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, url, "URL retrieved successfully")
}

func (h *urlHandler) create(c echo.Context) error {
	var req model.CreateUrl
	if err := c.Bind(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "validation failed")
	}

	// Get user ID from token
	userID := middleware.GetUserID(c)
	if userID == "" {
		return response.ResponseInterfaceError(c, http.StatusUnauthorized, "unauthorized", "invalid token payload")
	}

	url, err := h.urlService.Create(c.Request().Context(), &req, userID)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusCreated, url, "URL created successfully")
}

func (h *urlHandler) update(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "id is required", "validation failed")
	}

	var req model.UpdateUrlReq
	if err := c.Bind(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "validation failed")
	}

	// Get user ID from token for updated_by
	userID := middleware.GetUserID(c)
	if userID == "" {
		return response.ResponseInterfaceError(c, http.StatusUnauthorized, "unauthorized", "invalid token payload")
	}

	url, err := h.urlService.Update(c.Request().Context(), id, &req, userID)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, url, "URL updated successfully")
}

func (h *urlHandler) delete(c echo.Context) error {
	id := c.Param("id")
	if id == "" {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "id is required", "validation failed")
	}

	err := h.urlService.Delete(c.Request().Context(), id)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, nil, "URL deleted successfully")
}

// redirect is a public endpoint (no auth required)
func (h *urlHandler) redirect(c echo.Context) error {
	shortCode := c.Param("short_code")
	if shortCode == "" {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, "short code is required", "validation failed")
	}

	url, err := h.urlService.Redirect(c.Request().Context(), shortCode)
	if err != nil {
		return handleError(c, err)
	}

	// Redirect to original URL
	return c.Redirect(http.StatusFound, url.OriginalUrl)
}
