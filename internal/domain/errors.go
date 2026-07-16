package domain

import "errors"

var (
	ErrProductNotFound = errors.New("Producto no encontrado")
	ErrInvalidName     = errors.New("El nombre del producto no puede estar vacio")
	ErrInvalidPrice    = errors.New("El precio del producto no puede ser menor o igual a 0 ")
)
