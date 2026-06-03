package router

import (
	"ecommerce-app/configs"
	"ecommerce-app/internal/handler"
	"ecommerce-app/internal/middleware"

	"github.com/gin-gonic/gin"
)

func NewRouter(
	userHandler *handler.UserHandler,
	productHandler *handler.ProductHandler,
	cfg *configs.Config,
) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		user := api.Group("/user")
		{
			user.POST("/register", userHandler.Register)
			user.POST("/login", userHandler.Login)
			user.POST("/admin/register", middleware.AuthAdmin(cfg), userHandler.RegisterAdmin)
		}

		product := api.Group("/products")
		{
			product.POST("", middleware.AuthAdmin(cfg), productHandler.CreateProduct)
			product.GET("", productHandler.GetProducts)
			product.GET("/:id", productHandler.GetProductByID)
			product.PUT("/:id", middleware.AuthAdmin(cfg), productHandler.UpdateProduct)
		}
	}

	return r
}
