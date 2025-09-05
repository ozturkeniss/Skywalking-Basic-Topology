package service

import (
	"errors"
	"skywalking-basic/internal/productservice/model"
	"skywalking-basic/internal/productservice/repository"

	"gorm.io/gorm"
)

type ProductService interface {
	CreateProduct(req *model.CreateProductRequest) (*model.ProductResponse, error)
	GetProduct(id uint) (*model.ProductResponse, error)
	GetProducts(limit, offset int) ([]*model.ProductResponse, error)
	GetProductsByCategory(category string, limit, offset int) ([]*model.ProductResponse, error)
	UpdateProduct(id uint, req *model.UpdateProductRequest) (*model.ProductResponse, error)
	DeleteProduct(id uint) error
	UpdateStock(id uint, stock int) error
}

type productService struct {
	productRepo repository.ProductRepository
}

func NewProductService(productRepo repository.ProductRepository) ProductService {
	return &productService{productRepo: productRepo}
}

func (s *productService) CreateProduct(req *model.CreateProductRequest) (*model.ProductResponse, error) {
	// Check if product with SKU already exists
	existingProduct, err := s.productRepo.GetBySKU(req.SKU)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	if existingProduct != nil {
		return nil, errors.New("product with this SKU already exists")
	}

	product := &model.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		Category:    req.Category,
		SKU:         req.SKU,
	}

	if err := s.productRepo.Create(product); err != nil {
		return nil, err
	}

	return s.toProductResponse(product), nil
}

func (s *productService) GetProduct(id uint) (*model.ProductResponse, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	return s.toProductResponse(product), nil
}

func (s *productService) GetProducts(limit, offset int) ([]*model.ProductResponse, error) {
	products, err := s.productRepo.GetAll(limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*model.ProductResponse
	for _, product := range products {
		responses = append(responses, s.toProductResponse(product))
	}

	return responses, nil
}

func (s *productService) GetProductsByCategory(category string, limit, offset int) ([]*model.ProductResponse, error) {
	products, err := s.productRepo.GetByCategory(category, limit, offset)
	if err != nil {
		return nil, err
	}

	var responses []*model.ProductResponse
	for _, product := range products {
		responses = append(responses, s.toProductResponse(product))
	}

	return responses, nil
}

func (s *productService) UpdateProduct(id uint, req *model.UpdateProductRequest) (*model.ProductResponse, error) {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("product not found")
		}
		return nil, err
	}

	// Check if SKU is being updated and if it already exists
	if req.SKU != "" && req.SKU != product.SKU {
		existingProduct, err := s.productRepo.GetBySKU(req.SKU)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		if existingProduct != nil {
			return nil, errors.New("product with this SKU already exists")
		}
		product.SKU = req.SKU
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	if req.Category != "" {
		product.Category = req.Category
	}

	if err := s.productRepo.Update(product); err != nil {
		return nil, err
	}

	return s.toProductResponse(product), nil
}

func (s *productService) DeleteProduct(id uint) error {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		return err
	}

	return s.productRepo.Delete(product.ID)
}

func (s *productService) UpdateStock(id uint, stock int) error {
	product, err := s.productRepo.GetByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("product not found")
		}
		return err
	}

	return s.productRepo.UpdateStock(product.ID, stock)
}

func (s *productService) toProductResponse(product *model.Product) *model.ProductResponse {
	return &model.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		Category:    product.Category,
		SKU:         product.SKU,
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}
}
