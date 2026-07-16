# Product API - Go & GraphQL

Esta API de gestión de productos ha sido desarrollada siguiendo los principios de **Clean Architecture**, garantizando una separación clara de responsabilidades entre la lógica de negocio, el almacenamiento y la entrega de datos.

🛠️ Tecnologías Utilizadas

-   **Lenguaje:** Go (Golang)
    
-   **API:** GraphQL (`gqlgen`)
    
-   **Arquitectura:** Clean Architecture (Domain, Usecase, Repository, Delivery)
    
-   **Persistencia:** Almacenamiento en memoria (con seguridad para concurrencia mediante `sync.Mutex`)
    
-   **Contenedor:** Docker & Docker Compose
## 🚀 Cómo ejecutar el proyecto

Para ejecutar esta aplicación, asegúrate de tener instalados **Docker** y **Docker Compose**.

1. Clonar el repositorio:
	`git clone https://github.com/Hersain23/API-GO.git`
	`cd product-api`
2. Levantar el contenedor:
	`docker-compose up --build`
3. Acceder a la API:
	El servidor estará escuchando en el puerto `9595`
	**Playground de GraphQL:** `http://localhost:9595/`

🧪 Ejecución de Tests

Para validar la lógica de negocio, se han implementado tests unitarios en la capa de Casos de Uso. Puedes ejecutarlos con el siguiente comando:
`go test ./internal/usecase/... -v`

📝 Ejemplos de uso (GraphQL)

Puedes probar la API directamente en el Playground (`http://localhost:9595/`) usando las siguientes operaciones:

- Crear un Producto

`mutation { 
	createProduct(input: {
		name: "Laptop Gamer", 	
		price: 1200.00,
		stock: 5 
		}) 
		{ id name price createdAt } }`

**Resultado esperado:** Debe devolverte el producto creado con un ID único generado `
		
- Validar que un producto no sea negativo 
 `mutation {
  createProduct(input: {
    name: "Teclado Mecánico",
    price: -5.00,
    stock: 5
  }) {
    id
    name
  }
}`

**Resultado esperado:** El servidor no debe crear el producto y debe responder con un error claro en el JSON de GraphQL: `"product price must be greater than zero"`

- Consultar todos los productos
`query { products { id name price stock } }`
 
 **Resultado esperado:** Una lista que contenga al menos el producto 
 
 - Obtener un producto por ID
 `query {
  product(id: "copia-aqui-el-id-generado") {
    name
    price
    stock
  }
}`

**Resultado esperado:** El detalle del producto exacto (ID Existente) 

- Actualizar un Producto
`mutation {
  updateProduct(id: "tu-id-de-producto", input: {
    name: "Laptop Gamer Pro",
    price: 1399.99
  }) {
    id
    name
    price
    stock
  }
}`

**Resultado esperado:** Debe actualizar los campos especificados (nombre y precio) y mantener intacto el `stock` anterior

- Eliminar un Producto 
`mutation { deleteProduct(id: "tu-id-de-producto") }`

**Resultado esperado:** Debe retornar un booleano `true` (o un mensaje de confirmación)

### Notas adicionales

-   **Estructura del Proyecto:**
    
    -   `cmd/`: Punto de entrada de la aplicación.
        
    -   `internal/domain/`: Reglas de negocio e interfaces.
        
    -   `internal/repository/`: Implementación del almacenamiento en memoria.
        
    -   `internal/usecase/`: Orquestación de la lógica de negocio.
        
    -   `internal/delivery/`: Implementación de los resolvers de GraphQL.