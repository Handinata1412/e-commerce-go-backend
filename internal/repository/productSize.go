package repository

import (
	"context"
	"ecommerce-app/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductSizeRepository interface {
	Create(ctx context.Context, tx pgx.Tx, productSize *model.ProductSize) error
	FindByProductID(ctx context.Context, productID string) ([]model.ProductSize, error)
	DeleteByProductID(ctx context.Context, tx pgx.Tx, productID string) error
}

type productSizeRepository struct {
	db *pgxpool.Pool
}

func NewProductSizeRepository(db *pgxpool.Pool) ProductSizeRepository {
	return &productSizeRepository{db: db}
}

func (r *productSizeRepository) Create(ctx context.Context, tx pgx.Tx, productSize *model.ProductSize) error {
	query := `
		INSERT INTO product_sizes (product_id, size)
		VALUES ($1, $2)
	`

	_, err := tx.Exec(ctx, query, productSize.ProductID, productSize.Size)
	return err
}

func (r *productSizeRepository) FindByProductID(ctx context.Context, productID string) ([]model.ProductSize, error) {
	query := `
		SELECT id, size
		FROM product_sizes
		WHERE product_id = $1
	`

	rows, err := r.db.Query(ctx, query, productID)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	sizes := make([]model.ProductSize, 0)

	for rows.Next() {
		var size model.ProductSize

		err := rows.Scan(&size.ID, &size.Size)
		if err != nil {
			return nil, err
		}

		sizes = append(sizes, size)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return sizes, nil
}

func (r *productSizeRepository) DeleteByProductID(ctx context.Context, tx pgx.Tx, productID string) error {
	query := `
		DELETE FROM product_sizes
		WHERE product_id = $1
	`

	_, err := tx.Exec(ctx, query, productID)
	return err
}
