package routes

import "net/http"

func RegisterRoutes() http.Handler {
	mux := http.NewServeMux()

	RegisterTodoRoutes(mux)

	return withCORS(mux)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")

		switch origin := r.Header.Get("Origin"); origin {
		case "http://127.0.0.1:9245", "http://localhost:9245",
			"wails://localhost", "http://wails.localhost":
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		}

		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
