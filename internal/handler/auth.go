package handler

import (
	"net/http"

	"study-api/internal/dto"
	"study-api/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	Svc *service.AuthService
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "email and password are required"})
		return
	}

	signed, user, err := h.Svc.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		respondError(c, err)
		return
	}

	c.JSON(http.StatusOK, dto.LoginResponse{Token: signed, Email: user.Email})
}
