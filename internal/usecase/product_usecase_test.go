package usecase_test

import (
	"testing"

	"product-api/internal/domain"
	"product-api/internal/usecase"
)

// fakeRepository es un doble de test que cumple domain.ProductRepository.
type fakeRepository struct {
	products map[string]*domain.Product
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{products: make(map[string]*domain.Product)}
}

func (f *fakeRepository) Create(p *domain.Product) error {
	f.products[p.ID] = p
	return nil
}

func (f *fakeRepository) FindByID(id string) (*domain.Product, error) {
	p, ok := f.products[id]
	if !ok {
		return nil, domain.ErrProductNotFound
	}
	return p, nil
}

func (f *fakeRepository) FindAll() ([]*domain.Product, error) {
	result := make([]*domain.Product, 0, len(f.products))
	for _, p := range f.products {
		result = append(result, p)
	}
	return result, nil
}

func (f *fakeRepository) Update(p *domain.Product) error {
	f.products[p.ID] = p
	return nil
}

func (f *fakeRepository) Delete(id string) error {
	delete(f.products, id)
	return nil
}

func TestCreateProduct_Success(t *testing.T) {
	repo := newFakeRepository()
	uc := usecase.NewProductUsecase(repo)

	product, err := uc.CreateProduct("Laptop", 1500.0, 10)

	if err != nil {
		t.Fatalf("Se esperaba que no hubiera error, pero se obtuvo: %v", err)
	}
	if product.Name != "Laptop" {
		t.Errorf("Se esperaba nombre 'Laptop', se obtuvo '%s'", product.Name)
	}
	if product.Price != 1500.0 {
		t.Errorf("Se esperaba precio 1500.0, se obtuvo %f", product.Price)
	}
}

func TestCreateProduct_InvalidPrice(t *testing.T) {
	repo := newFakeRepository()
	uc := usecase.NewProductUsecase(repo)

	_, err := uc.CreateProduct("Mouse", -5.0, 3)

	if err != domain.ErrInvalidPrice {
		t.Errorf("esperaba ErrInvalidPrice, se obtuvo: %v", err)
	}
}

func TestCreateProduct_EmptyName(t *testing.T) {
	repo := newFakeRepository()
	uc := usecase.NewProductUsecase(repo)

	_, err := uc.CreateProduct("", 100.0, 1)

	if err != domain.ErrInvalidName {
		t.Errorf("esperaba ErrInvalidName, se obtuvo: %v", err)
	}
}

func TestGetProduct_NotFound(t *testing.T) {
	repo := newFakeRepository()
	uc := usecase.NewProductUsecase(repo)

	_, err := uc.GetProduct("id-inexistente")

	if err != domain.ErrProductNotFound {
		t.Errorf("esperaba ErrProductNotFound, se obtuvo: %v", err)
	}
}

func TestUpdateProduct_PartialUpdate(t *testing.T) {
	repo := newFakeRepository()
	uc := usecase.NewProductUsecase(repo)

	created, _ := uc.CreateProduct("Teclado", 50.0, 20)

	newPrice := 75.0
	updated, err := uc.UpdateProduct(created.ID, nil, &newPrice)

	if err != nil {
		t.Fatalf("esperaba que no hubiera error, pero se obtuvo: %v", err)
	}
	if updated.Price != 75.0 {
		t.Errorf("esperaba precio 75.0, se obtuvo %f", updated.Price)
	}
	if updated.Name != "Teclado" {
		t.Errorf("el nombre no debía cambiar, pero cambió a '%s'", updated.Name)
	}
}
