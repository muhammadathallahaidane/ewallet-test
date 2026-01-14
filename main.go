package main

import (
	"ewallet-test/internal/handler"
	"ewallet-test/internal/repository"
	"ewallet-test/internal/usecase"
	"ewallet-test/db"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found")
	}

	db := db.InitDB()
	defer db.Close()


	walletRepo := repository.NewWalletRepository(db)
	walletUseCase := usecase.NewWalletUseCase(walletRepo)
	
	r := gin.Default()
	handler.NewWalletHandler(r, walletUseCase)

	log.Println("Server running on port 8080")
	r.Run(":8080")
}