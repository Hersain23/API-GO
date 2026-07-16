package graphql

import (
	"context"
	"product-api/internal/delivery/graphql/model"
	"product-api/internal/domain"
	"time"
)

// Products resuelve la query `products`.
func (r *queryResolver) Products(ctx context.Context) ([]*domain.Product, error) {
	return r.ProductUsecase.ListProducts()
}

// Product resuelve la query `product(id: ID!)`.
func (r *queryResolver) Product(ctx context.Context, id string) (*domain.Product, error) {
	return r.ProductUsecase.GetProduct(id)
}

// CreateProduct resuelve la mutation `createProduct`.
func (r *mutationResolver) CreateProduct(ctx context.Context, input model.CreateProductInput) (*domain.Product, error) {
	return r.ProductUsecase.CreateProduct(input.Name, input.Price, input.Stock)
}

// UpdateProduct resuelve la mutation `updateProduct`.
func (r *mutationResolver) UpdateProduct(ctx context.Context, id string, input model.UpdateProductInput) (*domain.Product, error) {
	return r.ProductUsecase.UpdateProduct(id, input.Name, input.Price)
}

// DeleteProduct resuelve la mutation `deleteProduct`.
func (r *mutationResolver) DeleteProduct(ctx context.Context, id string) (bool, error) {
	if err := r.ProductUsecase.DeleteProduct(id); err != nil {
		return false, err
	}
	return true, nil
}
func (r *productResolver) CreatedAt(ctx context.Context, obj *domain.Product) (string, error) {
	return obj.CreatedAt.Format(time.RFC3339), nil
}

type queryResolver struct{ *Resolver }
type mutationResolver struct{ *Resolver }
type productResolver struct{ *Resolver }
