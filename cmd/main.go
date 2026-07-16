package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"

	graphqlpkg "product-api/internal/delivery/graphql"
	graphqlgen "product-api/internal/delivery/graphql/generated"
	"product-api/internal/repository"
	"product-api/internal/usecase"
)

const defaultPort = "9595"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// 1. Inicializar el repositorio (Capa de Infraestructura)
	repo := repository.NewMemoryRepository()

	// 2. Inicializar el caso de uso con su dependencia (Capa de Aplicación)
	productUsecase := usecase.NewProductUsecase(repo)

	// 3. Inicializar el Resolver de GraphQL inyectando el caso de uso
	resolver := &graphqlpkg.Resolver{
		ProductUsecase: productUsecase,
	}

	// 4. Configuracion d el servidor de GraphQL usando el esquema generado por gqlgen
	srv := handler.NewDefaultServer(graphqlgen.NewExecutableSchema(graphqlgen.Config{
		Resolvers: resolver,
	}))

	// 5. Configurar los endpoints (Rutas)
	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	// 6. Levantar el servidor HTTP
	log.Printf("Servidor corriendo en http://localhost:%s/ para el GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
