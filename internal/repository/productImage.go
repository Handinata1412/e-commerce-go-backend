package repository

import (
	"context"
	"ecommerce-app/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductImageRepository interface {
	Create(ctx context.Context, tx pgx.Tx, productImage *model.ProductImage) error
	FindByProductID(ctx context.Context, productID string) ([]model.ProductImage, error)
	DeleteByProductID(ctx context.Context, tx pgx.Tx, productID string) error
}

type productImageRepository struct {
	db *pgxpool.Pool
}

func NewProductImageRepository(db *pgxpool.Pool) ProductImageRepository {
	return &productImageRepository{db: db}
}

func (r *productImageRepository) Create(ctx context.Context, tx pgx.Tx, productImage *model.ProductImage) error {
	query := `
		INSERT INTO product_images (product_id, image_url, position)
		VALUES ($1, $2, $3)
	`

	_, err := tx.Exec(ctx, query, productImage.ProductID, productImage.ImageURL, productImage.Position)
	return err
}

func (r *productImageRepository) FindByProductID(ctx context.Context, productID string) ([]model.ProductImage, error) {
	query := `
		SELECT id, image_url, position 
		FROM product_images 
		WHERE product_id = $1
	`

	rows, err := r.db.Query(ctx, query, productID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	images := make([]model.ProductImage, 0)

	for rows.Next() {
		var image model.ProductImage

		err := rows.Scan(&image.ID, &image.ImageURL, &image.Position)
		if err != nil {
			return nil, err
		}

		images = append(images, image)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return images, nil
}

func (r *productImageRepository) DeleteByProductID(ctx context.Context, tx pgx.Tx, productID string) error {
	query := `
		DELETE FROM product_images
		WHERE product_id = $1
	`

	_, err := tx.Exec(ctx, query, productID)
	return err
}
