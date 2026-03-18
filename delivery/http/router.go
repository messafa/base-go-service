package http

import "net/http"

func RegisterRoutes(handler *UserHandler) {
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler.CreateUser(w, r)
		} else if r.Method == http.MethodGet {
			handler.GetUsers(w, r)
		}
	})
}