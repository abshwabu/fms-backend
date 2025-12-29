package main

import (
	"fmt"
	"log"
	"net/http"

	"fms/Delivery/routers"

	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("Finance Management System (FMS) API")

	r := mux.NewRouter()

	routers.SetupUserRoutes(r)
	// Add other routes here (budget, cash request, expense, report)
	routers.SetupBudgetRoutes(r)

	log.Fatal(http.ListenAndServe(":8081", r))
}
