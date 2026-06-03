package service

import (
	"context"
	"ecommerce-app/internal/dto"
	"ecommerce-app/internal/model"
	"ecommerce-app/internal/repository"
	"errors"

	"github.com/jackc/pgx/v5"
)

type ProductService interface {
	CreateProduct(ctx context.Context, req *dto.CreateProductRequest) error
	GetProducts(ctx context.Context, filter *dto.ProductFilter) ([]dto.GetProductResponse, error)
	GetProductByID(ctx context.Context, productID string) (*dto.GetProductResponse, error)
	UpdateProduct(ctx context.Context, productID string, req *dto.UpdateProductRequest) error
}

type productService struct {
	productRepo repository.ProductRepository
	sizeRepo    repository.ProductSizeRepository
	imageRepo   repository.ProductImageRepository
}

func NewProductService(productRepo repository.ProductRepository, sizeRepo repository.ProductSizeRepository, imageRepo repository.ProductImageRepository) ProductService {
	return &productService{
		productRepo: productRepo,
		sizeRepo:    sizeRepo,
		imageRepo:   imageRepo,
	}
}

func (s *productService) CreateProduct(ctx context.Context, req *dto.CreateProductRequest) error {
	tx, err := s.productRepo.BeginTx(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	product := &model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		SubCategory: req.SubCategory,
		Bestseller:  req.Bestseller,
		Stock:       req.Stock,
	}

	err = s.productRepo.Create(ctx, tx, product)
	if err != nil {
		return err
	}

	if err = s.createSize(ctx, tx, product.ID, req.Sizes); err != nil {
		return err
	}

	if err = s.createImage(ctx, tx, product.ID, req.Images); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *productService) GetProducts(ctx context.Context, filter *dto.ProductFilter) ([]dto.GetProductResponse, error) {
	products, err := s.productRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.GetProductResponse, 0, len(products))

	for _, product := range products {
		sizeValue, err := s.getProductSizes(ctx, product.ID)
		if err != nil {
			return nil, err
		}

		imageValue, err := s.getProductImages(ctx, product.ID)
		if err != nil {
			return nil, err
		}

		response := createGetProductResponse(&product, sizeValue, imageValue)

		responses = append(responses, response)
	}

	return responses, nil
}

func (s *productService) GetProductByID(ctx context.Context, productID string) (*dto.GetProductResponse, error) {
	product, err := s.productRepo.FindByID(ctx, productID)
	if err != nil {
		return nil, err
	}

	productSize, err := s.getProductSizes(ctx, product.ID)
	if err != nil {
		return nil, err
	}

	productImage, err := s.getProductImages(ctx, product.ID)
	if err != nil {
		return nil, err
	}

	response := createGetProductResponse(product, productSize, productImage)

	return &response, nil
}

func (s *productService) UpdateProduct(ctx context.Context, productID string, req *dto.UpdateProductRequest) error {
	existingProduct, err := s.productRepo.FindByID(ctx, productID)
	if err != nil {
		return err
	}

	if existingProduct == nil {
		return errors.New("Product not found")
	}

	tx, err := s.productRepo.BeginTx(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if err != nil {
			tx.Rollback(ctx)
		}
	}()

	product := &model.Product{
		ID:          productID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Category:    req.Category,
		SubCategory: req.SubCategory,
		Bestseller:  req.Bestseller,
		Stock:       req.Stock,
	}

	if err = s.productRepo.Update(ctx, tx, product); err != nil {
		return err
	}

	if err = s.sizeRepo.DeleteByProductID(ctx, tx, product.ID); err != nil {
		return err
	}

	if err = s.createSize(ctx, tx, product.ID, req.Sizes); err != nil {
		return err
	}

	if err = s.imageRepo.DeleteByProductID(ctx, tx, product.ID); err != nil {
		return err
	}

	if err = s.createImage(ctx, tx, product.ID, req.Images); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *productService) getProductSizes(ctx context.Context, productID string) ([]string, error) {
	sizes, err := s.sizeRepo.FindByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}

	sizeValue := make([]string, 0, len(sizes))

	for _, size := range sizes {
		sizeValue = append(sizeValue, size.Size)
	}

	return sizeValue, nil
}

func (s *productService) getProductImages(ctx context.Context, productID string) ([]dto.ImageResponse, error) {
	images, err := s.imageRepo.FindByProductID(ctx, productID)
	if err != nil {
		return nil, err
	}

	imageValue := make([]dto.ImageResponse, 0, len(images))

	for _, image := range images {
		imageValue = append(imageValue, dto.ImageResponse{
			ImageURL: image.ImageURL,
			Position: image.Position,
		})
	}

	return imageValue, nil
}

func createGetProductResponse(product *model.Product, sizes []string, images []dto.ImageResponse) dto.GetProductResponse {
	return dto.GetProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Category:    product.Category,
		SubCategory: product.SubCategory,
		Bestseller:  product.Bestseller,
		Stock:       product.Stock,
		Sizes:       sizes,
		Images:      images,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}
}

func (s *productService) createSize(ctx context.Context, tx pgx.Tx, productID string, sizes []string) error {
	for _, size := range sizes {
		productSize := &model.ProductSize{
			ProductID: productID,
			Size:      size,
		}
		if err := s.sizeRepo.Create(ctx, tx, productSize); err != nil {
			return err
		}
	}

	return nil
}

func (s *productService) createImage(ctx context.Context, tx pgx.Tx, productID string, images []string) error {
	for index, image := range images {
		productImage := &model.ProductImage{
			ProductID: productID,
			ImageURL:  image,
			Position:  index + 1, // Set the position based on the index
		}

		if err := s.imageRepo.Create(ctx, tx, productImage); err != nil {
			return err
		}
	}

	return nil
}
