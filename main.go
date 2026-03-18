package main

import (
	"log"
	"net/http"

	"go-service/config"
	httpDelivery "go-service/delivery/http"
	"go-service/repository"
	"go-service/usecase"
	_ "go-service/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	db := config.ConnectDB()

	userRepo := repository.NewUserRepository(db)
	userUsecase := usecase.NewUserUsecase(userRepo) 
	userHandler := httpDelivery.NewUserHandler(userUsecase) 

	httpDelivery.RegisterRoutes(userHandler)

	// Swagger UI route
	http.Handle("/swagger/", httpSwagger.WrapHandler)

	log.Println("Server running on :3030")
	http.ListenAndServe(":3030", nil)
}