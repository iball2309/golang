package routes

import (
	"net/http"

	"github.com/Dryluigi/crud/controller"
)

func MapRoutes(server *http.ServeMux) {
	server.HandleFunc("/", controller.NewHelloWorldController())
	server.HandleFunc("/employe", controller.NewIndexEmploye())
}
