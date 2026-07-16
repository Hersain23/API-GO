package usecase

import (
	"product-api/internal/domain"
	"time"
)

type ProductUsecase struct {
	repo domain.ProductRepository // Argumento tipo ProductRepository
}

func NewProductUsecase(repo domain.ProductRepository) *ProductUsecase {
	return &ProductUsecase{
		repo: repo,
	}
}

func (uc *ProductUsecase) CreateProduct(name string, price float64, stock int) (*domain.Product, error) {
	if name == "" {
		return nil, domain.ErrInvalidName
	}
	if price <= 0 {
		return nil, domain.ErrInvalidPrice
	}

	product := &domain.Product{
		ID:        generateID(),
		Name:      name,
		Price:     price,
		Stock:     stock,
		CreatedAt: time.Now(),
	}

	if err := uc.repo.Create(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (uc *ProductUsecase) GetProduct(id string) (*domain.Product, error) {
	return uc.repo.FindByID(id)
}

func (uc *ProductUsecase) ListProducts() ([]*domain.Product, error) {
	return uc.repo.FindAll()
}

func (uc *ProductUsecase) UpdateProduct(id string, name *string, price *float64) (*domain.Product, error) {
	product, err := uc.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	if name != nil {
		if *name == "" {
			return nil, domain.ErrInvalidName
		}
		product.Name = *name
	}

	if price != nil {
		if *price <= 0 {
			return nil, domain.ErrInvalidPrice
		}
		product.Price = *price
	}

	if err := uc.repo.Update(product); err != nil {
		return nil, err
	}

	return product, nil
}

func (uc *ProductUsecase) DeleteProduct(id string) error {
	return uc.repo.Delete(id)
}
