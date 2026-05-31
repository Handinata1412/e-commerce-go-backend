package middleware

import (
	"ecommerce-app/configs"
	"ecommerce-app/internal/constant"
	"ecommerce-app/internal/util"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

func validateToken(ctx *gin.Context, cfg *configs.Config) (*util.TokenClaims, error) {
	token := ctx.GetHeader("Authorization")

	if token == "" {
		return nil, errors.New("Not authorized")
	}

	tokenClaim, err := util.ValidateToken(token, cfg.SecretKey)
	if err != nil {
		return nil, errors.New("Invalid token")
	}

	return tokenClaim, nil
}

func Authenticate(cfg *configs.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenClaim, err := validateToken(ctx, cfg)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
			return
		}

		ctx.Set("claims", tokenClaim)
		ctx.Next()
	}
}

func AuthAdmin(cfg *configs.Config) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tokenClaim, err := validateToken(ctx, cfg)
		if err != nil {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
			return
		}

		if tokenClaim.Role != constant.RoleAdmin {
			ctx.AbortWithStatusJSON(http.StatusForbidden, gin.H{"message": "Forbidden"})
			return
		}

		ctx.Set("claims", tokenClaim)
		ctx.Next()
	}
}
