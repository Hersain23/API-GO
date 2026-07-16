package domain

//Interfaz que dicta los metodos que se deben de implementar, se guarda en la carpeta domain para que sea independiente de la implementacion de la base de datos
type ProductRepository interface {
	Create(product *Product) error
	FindByID(id string) (*Product, error)
	FindAll() ([]*Product, error)
	Update(product *Product) error
	Delete(id string) error
}
