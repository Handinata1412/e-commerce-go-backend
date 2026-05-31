package main

import (
	"ecommerce-app/configs"
	"ecommerce-app/internal/database"
	"ecommerce-app/internal/handler"
	"ecommerce-app/internal/repository"
	"ecommerce-app/internal/router"
	"ecommerce-app/internal/service"
)

func main() {
	cfg := configs.Load()

	pool := database.InitDB(cfg)
	defer pool.Close()

	userRepo := repository.NewUserRepository(pool)
	productRepo := repository.NewProductRepository(pool)
	sizeRepos := repository.NewProductSizeRepository(pool)
	imageRepos := repository.NewProductImageRepository(pool)

	userService := service.NewUserService(userRepo, cfg)
	productService := service.NewProductService(productRepo, sizeRepos, imageRepos)

	userHandler := handler.NewUserHandler(userService)
	productHandler := handler.NewProductHandler(productService)

	server := router.NewRouter(userHandler, productHandler, cfg)
	server.SetTrustedProxies(nil)
	server.Run(":" + cfg.Port)
}
