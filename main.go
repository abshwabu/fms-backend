package main

import (
	"fmt"
	"log"
	"net/http"

	"fms/Delivery/routers"
	infrastructure "fms/Infrastructure"

	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("Finance Management System (FMS) API")
	infrastructure.ConnectDB()

	r := mux.NewRouter()

	routers.SetupUserRoutes(r)
	database := infrastructure.DB.Database("fms_db")

	routers.SetupExpenseRoutes(r, database)
	// Add other routes here (budget, cash request, report)

	log.Fatal(http.ListenAndServe(":8080", r))
}
