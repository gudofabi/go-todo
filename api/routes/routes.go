package routes

import "net/http"

func RegisterRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	RegisterTodoRoutes(mux)

	return mux
}
