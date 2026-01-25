package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"fms/Delivery/routers"
	infrastructure "fms/Infrastructure"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found")
	}

	fmt.Println("Finance Management System (FMS) API")

	infrastructure.ConnectDB()

	if err := infrastructure.InitLogger("go.log"); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer infrastructure.CloseLogger()

	db := infrastructure.DB.Database("fms_db")

	r := mux.NewRouter()
	r.Use(infrastructure.LoggingMiddleware)

	routers.SetupUserRoutes(r, db)
	routers.SetupBudgetRoutes(r, db)
	routers.SetupExpenseRoutes(r, db)
	routers.SetupCashRequestRoutes(r, db)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	log.Printf("Server running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}
