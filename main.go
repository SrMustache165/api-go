package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/SrMustache165/api-go/handlers"
	"github.com/SrMustache165/api-go/routes"
	"github.com/SrMustache165/api-go/storage"
)

func main() {
	store := storage.NewMemoryStore()

	usuarioHandler := handlers.NewUsuarioHandler(store)

	router := routes.ConfigurarRotas(usuarioHandler)

	porta := ":8080"

	fmt.Println("Servidor rodando em http://localhost" + porta)
	fmt.Println("Rotas disponíveis:")
	fmt.Println("GET    /api/usuarios")
	fmt.Println("GET    /api/usuarios/{id}")
	fmt.Println("POST   /api/usuarios")
	fmt.Println("PUT    /api/usuarios/{id}")
	fmt.Println("DELETE /api/usuarios/{id}")

	err := http.ListenAndServe(porta, router)
	if err != nil {
		log.Fatal("Erro ao iniciar servidor:", err)
	}
}
