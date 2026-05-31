package main

import (
	"net/http"

	"github.com/Dryluigi/crud/database"
	"github.com/Dryluigi/crud/routes"
)

func main() {
	database.InitDatabase()

	server := http.NewServeMux()

	routes.MapRoutes(server)

	http.ListenAndServe(":8080", server)
}
