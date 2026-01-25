// @title Finance Management System (FMS) API
// @version 1.0
// @description This is a Finance Management System API server.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8081
// @BasePath /

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	_ "fms/docs"
	"fms/Delivery/routers"
	infrastructure "fms/Infrastructure"

	"github.com/gorilla/mux"
	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger"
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

	// Swagger documentation
	r.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)
	r.Handle("/", http.RedirectHandler("/swagger/index.html", http.StatusMovedPermanently))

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
