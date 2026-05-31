package database

import (
	"context"
	"ecommerce-app/configs"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func InitDB(cfg *configs.Config) *pgxpool.Pool {
	dataSource := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
	)

	pool, err := pgxpool.New(context.Background(), dataSource)
	if err != nil {
		log.Fatal("Could not connect to database: ", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatal("Could not ping database: ", err)
	}

	log.Println("Database connected successfully")
	return pool
}
