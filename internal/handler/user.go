package handler

import (
	"ecommerce-app/internal/constant"
	"ecommerce-app/internal/dto"
	"ecommerce-app/internal/service"
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	service service.UserService
}

func NewUserHandler(service service.UserService) *UserHandler {
	return &UserHandler{service: service}
}

func (h *UserHandler) register(context *gin.Context, role string, successMsg string) {
	var req dto.RegisterRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Request"})
		return
	}

	if err := h.service.Register(context.Request.Context(), &req, role); err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to register user: " + err.Error()})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": successMsg})
}

func (h *UserHandler) Register(ctx *gin.Context) {
	h.register(ctx, constant.RoleUser, "User registereed successfully")
}

func (h *UserHandler) RegisterAdmin(ctx *gin.Context) {
	h.register(ctx, constant.RoleAdmin, "Admin registered successfully")
}

func (h *UserHandler) Login(context *gin.Context) {
	var req dto.LoginRequest
	if err := context.ShouldBindJSON(&req); err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Invalid Request"})
		return
	}

	token, err := h.service.Login(context.Request.Context(), &req)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	context.JSON(http.StatusOK, dto.LoginResponse{Token: token})
}
