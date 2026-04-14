package main

import (
	"fmt"
	"go-crud/internals/handler"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()
	r.Get("/users", handler.GetUsers)
	r.Get("/users/{id}", handler.GetUser)
	r.Post("/users", handler.CreateUser)
	r.Put("/users/{id}", handler.UpdateUser)
	r.Delete("/users/{id}", handler.DeleteUser)
	fmt.Println("App is running at http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
