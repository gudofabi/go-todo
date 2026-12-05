package routes

import (
	"go-todo/handlers"
	"net/http"
)

func RegisterTodoRoutes(mux *http.ServeMux) {
	handler := &handlers.TodoHandler{}
	prefix := "/api/todos"

	mux.HandleFunc("GET "+prefix, handler.Index)
	mux.HandleFunc("GET "+prefix+"/{id}", handler.Show)
	mux.HandleFunc("POST "+prefix, handler.Store)
	mux.HandleFunc("PUT "+prefix+"/{id}", handler.Update)
	mux.HandleFunc("PATCH "+prefix+"/{id}/complete", handler.Complete)
	mux.HandleFunc("DELETE "+prefix+"/{id}", handler.Destroy)
}
