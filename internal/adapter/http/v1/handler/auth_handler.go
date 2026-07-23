package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/XoDeR/digital-wallet-go/internal/adapter/http/v1/dto"
	"github.com/XoDeR/digital-wallet-go/internal/domain/entity"
	"github.com/XoDeR/digital-wallet-go/internal/usecase"
	"github.com/XoDeR/digital-wallet-go/pkg/response"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth   *usecase.AuthUseCase
	limits *usecase.RateLimitUseCase
}

func NewAuthHandler(auth *usecase.AuthUseCase, limits *usecase.RateLimitUseCase) *AuthHandler {
	return &AuthHandler{auth: auth, limits: limits}
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	result, err := h.auth.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		h.mapError(c, err)
		return
	}
	response.Success(c, http.StatusCreated, toAuthResponse(result))
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	result, err := h.auth.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		if h.limits != nil && errors.Is(err, usecase.ErrInvalidCredentials) {
			if rlErr := h.limits.CheckLogin(c.Request.Context(), req.Email, c.ClientIP()); errors.Is(rlErr, usecase.ErrRateLimited) {
				response.Error(c, http.StatusTooManyRequests, "rate limited", rlErr)
				return
			}
		}
		h.mapError(c, err)
		return
	}
	response.Success(c, http.StatusOK, toAuthResponse(result))
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req dto.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	result, err := h.auth.Refresh(c.Request.Context(), req.RefreshToken)
	if err != nil {
		h.mapError(c, err)
		return
	}
	response.Success(c, http.StatusOK, toAuthResponse(result))
}

func (h *AuthHandler) Logout(c *gin.Context) {
	var req dto.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "invalid request", err)
		return
	}
	if err := h.auth.Logout(c.Request.Context(), req.RefreshToken); err != nil {
		h.mapError(c, err)
		return
	}
	response.SuccessMessage(c, http.StatusOK, "logged out", nil)
}

func (h *AuthHandler) mapError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, usecase.ErrEmailTaken), errors.Is(err, entity.ErrConflict):
		response.Error(c, http.StatusConflict, "email already registered", err)
	case errors.Is(err, usecase.ErrInvalidCredentials), errors.Is(err, usecase.ErrInvalidRefresh), errors.Is(err, entity.ErrUnauthorized):
		response.Error(c, http.StatusUnauthorized, "unauthorized", err)
	case errors.Is(err, entity.ErrUserDisabled), errors.Is(err, entity.ErrForbidden):
		response.Error(c, http.StatusForbidden, "forbidden", err)
	case errors.Is(err, entity.ErrInvalidEmail), errors.Is(err, entity.ErrInvalidPassword), errors.Is(err, entity.ErrInvalidRole):
		response.Error(c, http.StatusBadRequest, "invalid input", err)
	default:
		response.Error(c, http.StatusInternalServerError, "internal error", err)
	}
}

func toAuthResponse(result *usecase.AuthResult) dto.AuthResponse {
	return dto.AuthResponse{
		User: dto.UserResponse{
			ID:        result.User.ID.String(),
			Email:     result.User.Email,
			Role:      string(result.User.Role),
			Status:    string(result.User.Status),
			CreatedAt: result.User.CreatedAt.UTC().Format(time.RFC3339),
		},
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		ExpiresAt:    result.ExpiresAt.UTC().Format(time.RFC3339),
	}
}
