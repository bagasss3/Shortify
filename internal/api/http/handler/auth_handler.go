package handler

import (
	"net/http"

	"github.com/bagasss3/Shortify/internal/middleware"
	"github.com/bagasss3/Shortify/internal/token"
	"github.com/bagasss3/Shortify/pkg/model"
	"github.com/bagasss3/Shortify/pkg/response"
	"github.com/labstack/echo/v4"
)

type authHandler struct {
	authUsecase model.AuthMethodService
	tokenMaker  token.Maker
}

func NewAuthHandler(authUsecase model.AuthMethodService, tokenMaker token.Maker) *authHandler {
	return &authHandler{
		authUsecase: authUsecase,
		tokenMaker:  tokenMaker,
	}
}

func (h *authHandler) RegisterRoutes(e *echo.Group) {
	auth := e.Group("/auth")
	auth.POST("/register", h.register)
	auth.POST("/login", h.login)
	auth.POST("/refresh", h.refreshToken)

	authProtected := auth.Group("")
	authProtected.Use(middleware.AuthMiddleware(h.tokenMaker))
	authProtected.GET("/me", h.getMe)
}

func (h *authHandler) register(c echo.Context) error {
	var req model.RegisterUserReq
	if err := c.Bind(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "validation failed")
	}

	user, err := h.authUsecase.Register(c.Request().Context(), &req)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusCreated, user, "User registered successfully")
}

func (h *authHandler) login(c echo.Context) error {
	var req model.LoginReq
	if err := c.Bind(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "validation failed")
	}

	loginResp, err := h.authUsecase.Login(c.Request().Context(), &req)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, loginResp, "Login successful")
}

func (h *authHandler) refreshToken(c echo.Context) error {
	var req model.RefreshTokenReq
	if err := c.Bind(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "invalid request body")
	}

	if err := c.Validate(&req); err != nil {
		return response.ResponseInterfaceError(c, http.StatusBadRequest, err.Error(), "validation failed")
	}

	loginResp, err := h.authUsecase.RefreshToken(c.Request().Context(), &req)
	if err != nil {
		return handleError(c, err)
	}

	return response.ResponseInterface(c, http.StatusOK, loginResp, "Token refreshed successfully")
}

func (h *authHandler) getMe(c echo.Context) error {
	payload := middleware.GetUserID(c)
	if payload == "" {
		return response.ResponseInterfaceError(c, http.StatusUnauthorized, "unauthorized", "invalid token payload")
	}

	return response.ResponseInterface(c, http.StatusOK, map[string]string{
		"user_id": payload,
	}, "User info retrieved successfully")
}
