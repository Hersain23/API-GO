package repository

import (
	"product-api/internal/domain"
	"sync"
)

var _ domain.ProductRepository = (*MemoryRepository)(nil) // Aseguramos la buena implementacion de la interface

type MemoryRepository struct {
	mu       sync.Mutex // Mutex para aseguar la concurrencia en el acceso a la memoria
	products map[string]*domain.Product
}

func NewMemoryRepository() *MemoryRepository { //Constructor para crear una nueva instancia de MemoryRepository
	return &MemoryRepository{
		products: make(map[string]*domain.Product), // Make inicializa el mapa de productos
	}
}

func (r *MemoryRepository) Create(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.products[product.ID] = product
	return nil
}

func (r *MemoryRepository) FindByID(id string) (*domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	product, exists := r.products[id]
	if !exists {
		return nil, domain.ErrProductNotFound
	}
	return product, nil
}

func (r *MemoryRepository) FindAll() ([]*domain.Product, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	result := make([]*domain.Product, 0, len(r.products)) // Apartamos memoria en el 3 argumento
	for _, p := range r.products {
		result = append(result, p)
	}
	return result, nil
}

func (r *MemoryRepository) Update(product *domain.Product) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exist := r.products[product.ID]; !exist {
		return domain.ErrProductNotFound
	}
	r.products[product.ID] = product
	return nil
}

func (r *MemoryRepository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exist := r.products[id]; !exist {
		return domain.ErrProductNotFound
	}

	delete(r.products, id)
	return nil
}
