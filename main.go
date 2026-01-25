package main

import (
	"fmt"
	"log"
	"net/http"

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

	log.Println("Server running on :8081")
	log.Fatal(http.ListenAndServe(":8081", r))
}
