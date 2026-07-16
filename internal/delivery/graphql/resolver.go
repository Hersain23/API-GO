package graphql

import (
	generated "product-api/internal/delivery/graphql/generated"
	"product-api/internal/usecase"
)

type Resolver struct {
	ProductUsecase *usecase.ProductUsecase
}

func (r *Resolver) Query() generated.QueryResolver       { return &queryResolver{r} }
func (r *Resolver) Mutation() generated.MutationResolver { return &mutationResolver{r} }
func (r *Resolver) Product() generated.ProductResolver   { return &productResolver{r} }
