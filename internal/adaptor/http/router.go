package http

import (
	"github.com/gorilla/mux"
	"gophKeeper/internal/adaptor/http/handlers"
	"gophKeeper/internal/adaptor/http/middleware"
	"gophKeeper/internal/useCases"
)

type Router struct {
	*mux.Router
}

func NewRouter(
	authUseCase *useCases.AuthService,
	secretUseCase *useCases.SecretService,
) *Router {
	router := mux.NewRouter()
	router.Use(middleware.LoggingMiddleware)

	authHandler := handlers.NewAuthHandler(authUseCase)
	secretHandler := handlers.NewSecretHandler(secretUseCase)
	authMiddleware := middleware.NewAuthMiddleware(authUseCase)

	router.HandleFunc("/api/v1/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/api/v1/login", authHandler.Login).Methods("POST")

	api := router.PathPrefix("/api/v1").Subrouter()
	api.Use(authMiddleware.Handler)

	api.HandleFunc("/secrets", secretHandler.CreateSecret).Methods("POST")
	api.HandleFunc("/secrets", secretHandler.ListSecrets).Methods("GET")
	api.HandleFunc("/secrets/{id}", secretHandler.GetSecret).Methods("GET")
	api.HandleFunc("/secrets/{id}", secretHandler.UpdateSecret).Methods("PUT")
	api.HandleFunc("/secrets/{id}", secretHandler.DeleteSecret).Methods("DELETE")

	return &Router{router}
}
