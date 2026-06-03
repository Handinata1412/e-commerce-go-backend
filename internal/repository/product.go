package repository

import (
	"context"
	"ecommerce-app/internal/dto"
	"ecommerce-app/internal/model"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository interface {
	BeginTx(ctx context.Context) (pgx.Tx, error)
	Create(ctx context.Context, tx pgx.Tx, product *model.Product) error
	FindAll(ctx context.Context, filter *dto.ProductFilter) ([]model.Product, error)
	FindByID(ctx context.Context, id string) (*model.Product, error)
	Update(ctx context.Context, tx pgx.Tx, product *model.Product) error
}

type productRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) BeginTx(ctx context.Context) (pgx.Tx, error) {
	return r.db.Begin(ctx)
}

func (r *productRepository) Create(ctx context.Context, tx pgx.Tx, product *model.Product) error {
	query := `
		INSERT INTO products (name, description, price, category, sub_category, bestseller, stock)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at
	`

	return tx.QueryRow(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.Category,
		product.SubCategory,
		product.Bestseller,
		product.Stock,
	).Scan(
		&product.ID,
		&product.CreatedAt,
		&product.UpdatedAt,
	)
}

func (r *productRepository) FindAll(ctx context.Context, filter *dto.ProductFilter) ([]model.Product, error) {
	query := `
		SELECT
			id,
			name,
			description,
			price,
			category,
			sub_category,
			bestseller,
			stock,
			created_at,
			updated_at
		FROM products
		WHERE 1=1
	`

	args := []interface{}{}
	argsIndex := 1

	if filter.Name != "" {
		query += fmt.Sprintf(" AND name ILIKE '%%' || $%d || '%%'", argsIndex)
		args = append(args, filter.Name)
		argsIndex++
	}

	if filter.Category != "" {
		query += fmt.Sprintf(" AND category = $%d", argsIndex)
		args = append(args, filter.Category)
		argsIndex++
	}

	if filter.SubCategory != "" {
		query += fmt.Sprintf(" AND sub_category = $%d", argsIndex)
		args = append(args, filter.SubCategory)
		argsIndex++
	}

	if filter.Bestseller != nil {
		query += fmt.Sprintf(" AND bestseller = $%d", argsIndex)
		args = append(args, filter.Bestseller)
		argsIndex++
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	products := make([]model.Product, 0)

	for rows.Next() {
		var product model.Product

		err := rows.Scan(
			&product.ID,
			&product.Name,
			&product.Description,
			&product.Price,
			&product.Category,
			&product.SubCategory,
			&product.Bestseller,
			&product.Stock,
			&product.CreatedAt,
			&product.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}

		products = append(products, product)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return products, nil
}

func (r *productRepository) FindByID(ctx context.Context, id string) (*model.Product, error) {
	query := `
		SELECT
			id,
			name,
			description,
			price,
			category,
			sub_category,
			bestseller,
			stock,
			created_at,
			updated_at
		FROM products
		WHERE id = $1
	`

	var product model.Product
	err := r.db.QueryRow(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Description,
		&product.Price,
		&product.Category,
		&product.SubCategory,
		&product.Bestseller,
		&product.Stock,
		&product.CreatedAt,
		&product.UpdatedAt,
	)

	if err == pgx.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &product, nil
}

func (r *productRepository) Update(ctx context.Context, tx pgx.Tx, product *model.Product) error {
	query := `
		UPDATE products 
		SET 
			name = $1,
			description = $2,
			price = $3,
			category = $4,
			sub_category = $5,
			bestseller = $6,
			stock = $7,
			updated_at = NOW()
		WHERE id = $8
	`

	_, err := tx.Exec(ctx, query,
		product.Name,
		product.Description,
		product.Price,
		product.Category,
		product.SubCategory,
		product.Bestseller,
		product.Stock,
		product.ID,
	)

	return err
}
